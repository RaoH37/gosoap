package zimbraConnector

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

const Urn = "urn:zimbra"

// nameCache memoizes SOAP request names computed by reflection.
var nameCache sync.Map

// defaultDebugLogger writes the debug traces on stdout when no logger was set
// with SetLogger.
var defaultDebugLogger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

type Connector struct {
	url       string
	userAgent string
	// header is replaced atomically so that SetHeaderContext can be called
	// while requests are in flight on other goroutines.
	header atomic.Pointer[HeaderContext]
	client *http.Client
	// Debug enables the traces of SOAP requests, responses and faults. They
	// are written at the debug level on the logger set with SetLogger, or on
	// stdout when none was set. Secrets (passwords, tokens, preauth and
	// access keys) are masked.
	Debug   bool
	timeout time.Duration
	logger  atomic.Pointer[slog.Logger]
}

func NewConnector(url string, insecure bool, userAgent string, debug bool, timeout time.Duration) *Connector {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: insecure,
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	return &Connector{
		url:       url,
		userAgent: userAgent,
		timeout:   timeout,
		Debug:     debug,
		client:    &http.Client{Transport: tr, Timeout: timeout},
	}
}

// SetLogger sets the logger receiving the debug traces. A nil logger restores
// the default one, which writes on stdout. Traces are only written when Debug
// is true.
func (connector *Connector) SetLogger(logger *slog.Logger) {
	connector.logger.Store(logger)
}

// debugLogger returns the logger receiving the debug traces, or nil when
// tracing is disabled for ctx.
func (connector *Connector) debugLogger(ctx context.Context) *slog.Logger {
	if !connector.Debug {
		return nil
	}

	logger := connector.logger.Load()
	if logger == nil {
		logger = defaultDebugLogger
	}

	if !logger.Enabled(ctx, slog.LevelDebug) {
		return nil
	}

	return logger
}

func (connector *Connector) SetHeaderContext(token string, serverId string, accountContext *zimbraCommon.ByNode) {
	header := HeaderContext{
		Urn:      Urn,
		Token:    token,
		ServerID: serverId,
		Account:  accountContext,
	}

	if connector.userAgent != "" {
		header.UserAgent = &zimbraCommon.NameNode{Name: connector.userAgent}
	}

	connector.header.Store(&header)
}

// Invoke sends request and decodes the reply into response (which may be nil).
// It is equivalent to InvokeContext with context.Background().
func (connector *Connector) Invoke(request interface{}, response interface{}) error {
	return connector.InvokeContext(context.Background(), request, response)
}

// InvokeContext sends request and decodes the reply into response (which may be nil).
// The connector timeout still applies on top of any deadline carried by ctx.
func (connector *Connector) InvokeContext(ctx context.Context, request interface{}, response interface{}) error {
	if ctx == nil {
		ctx = context.Background()
	}

	envelope := connector.buildEnvelope(request)
	soapRequestName := getSoapRequestName(request)

	if logger := connector.debugLogger(ctx); logger != nil {
		raw, err := json.Marshal(envelope)
		body := redactBody(raw)
		if err != nil {
			body = fmt.Sprintf("<unprintable request: %v>", err)
		}

		logger.LogAttrs(ctx, slog.LevelDebug, "soap request",
			slog.String("request", soapRequestName),
			slog.String("body", body))
	}

	return connector.doRequest(ctx, soapRequestName, envelope, response)
}

func (connector *Connector) buildEnvelope(request interface{}) Envelope {
	env := Envelope{Body: request}
	if header := connector.header.Load(); header != nil {
		env.Header = &Header{Content: header}
	}
	return env
}

func (connector *Connector) doRequest(ctx context.Context, soapRequestName string, envelope Envelope, response interface{}) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(envelope); err != nil {
		return fmt.Errorf("failed to encode envelope: %w", err)
	}

	if connector.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, connector.timeout)
		defer cancel()
	}

	targetURL := fmt.Sprintf("%s/%s", connector.url, soapRequestName)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, &buf)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("SOAPAction", soapRequestName)
	if connector.userAgent != "" {
		req.Header.Set("User-Agent", connector.userAgent)
	}

	res, err := connector.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return connector.handleFault(ctx, soapRequestName, res)
	}

	var bodyReader io.Reader = res.Body
	if logger := connector.debugLogger(ctx); logger != nil {
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}

		logger.LogAttrs(ctx, slog.LevelDebug, "soap response",
			slog.String("request", soapRequestName),
			slog.Int("status", res.StatusCode),
			slog.String("body", redactBody(raw)))

		bodyReader = bytes.NewReader(raw)
	}

	respEnvelope := Envelope{Body: response}
	if err := json.NewDecoder(bodyReader).Decode(&respEnvelope); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

func (connector *Connector) handleFault(ctx context.Context, soapRequestName string, res *http.Response) error {
	raw, _ := io.ReadAll(res.Body)
	if logger := connector.debugLogger(ctx); logger != nil {
		logger.LogAttrs(ctx, slog.LevelDebug, "soap fault",
			slog.String("request", soapRequestName),
			slog.Int("status", res.StatusCode),
			slog.String("body", redactBody(raw)))
	}

	var faultEnv Envelope
	fault := &Fault{}
	faultEnv.Body = fault

	if err := json.Unmarshal(raw, &faultEnv); err != nil {
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, string(raw))
	}
	return fault
}

func getSoapRequestName(v interface{}) string {
	t := reflect.TypeOf(v)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if name, ok := nameCache.Load(t); ok {
		return name.(string)
	}

	name := t.Name()
	if name == "" {
		name = "Request"
	}

	nameCache.Store(t, name)

	return name
}
