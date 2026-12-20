package zimbraConnector

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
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
	client atomic.Pointer[http.Client]
	// insecure is the InsecureSkipVerify given to NewConnector, restored by
	// SetTLSConfig(nil) and SetHTTPClient(nil).
	insecure bool
	// transportMu guards tlsConfig and proxy, the settings of the default
	// client rebuilt by SetTLSConfig and SetProxy.
	transportMu sync.Mutex
	tlsConfig   *tls.Config
	proxy       func(*http.Request) (*url.URL, error)
	// Debug enables the traces of SOAP requests, responses and faults. They
	// are written at the debug level on the logger set with SetLogger, or on
	// stdout when none was set. Secrets (passwords, tokens, preauth and
	// access keys) are masked.
	Debug   bool
	timeout time.Duration
	logger  atomic.Pointer[slog.Logger]
	// maxResponseSize bounds the response bodies, in bytes; 0 means no limit.
	maxResponseSize atomic.Int64
	// tracker holds the SessionTracker set with SetSessionTracker, if any.
	tracker atomic.Pointer[trackerHolder]
}

// maxDrainSize bounds what is read from an unconsumed response body before it
// is closed, so that the connection can be reused without reading a large or
// endless body.
const maxDrainSize = 4 << 10

func NewConnector(url string, insecure bool, userAgent string, debug bool, timeout time.Duration) *Connector {
	connector := &Connector{
		url:       url,
		userAgent: userAgent,
		timeout:   timeout,
		Debug:     debug,
		insecure:  insecure,
	}

	connector.SetTLSConfig(nil)

	return connector
}

// SetTLSConfig makes the connector use a new HTTP client whose TLS settings
// are a copy of config, for example to trust an internal certificate
// authority with RootCAs while keeping the certificate verification. It
// replaces the insecure flag given to NewConnector; a nil config restores
// it. The proxy set with SetProxy is kept, and the client set with
// SetHTTPClient is replaced.
func (connector *Connector) SetTLSConfig(config *tls.Config) {
	connector.transportMu.Lock()
	defer connector.transportMu.Unlock()

	if config != nil {
		config = config.Clone()
	}

	connector.tlsConfig = config
	connector.storeDefaultClient()
}

// SetProxy makes the connector use a new HTTP client sending its requests
// through the proxy returned by proxy, as http.Transport.Proxy does: for
// example http.ProxyURL(u) for a fixed proxy, or NoProxy for direct
// connections. HTTPS requests are tunneled with CONNECT, and the proxy
// credentials can be given in the URL ("http://user:password@host:3128").
// A nil proxy restores the default, http.ProxyFromEnvironment, which reads
// the HTTPS_PROXY, HTTP_PROXY and NO_PROXY environment variables. The TLS
// settings set with SetTLSConfig are kept, and the client set with
// SetHTTPClient is replaced.
func (connector *Connector) SetProxy(proxy func(*http.Request) (*url.URL, error)) {
	connector.transportMu.Lock()
	defer connector.transportMu.Unlock()

	connector.proxy = proxy
	connector.storeDefaultClient()
}

// NoProxy is a proxy function for SetProxy that connects directly, whatever
// the environment variables.
func NoProxy(*http.Request) (*url.URL, error) {
	return nil, nil
}

// storeDefaultClient builds the default client from tlsConfig and proxy. The
// caller must hold transportMu.
func (connector *Connector) storeDefaultClient() {
	config := connector.tlsConfig
	if config == nil {
		config = &tls.Config{InsecureSkipVerify: connector.insecure}
	}

	proxy := connector.proxy
	if proxy == nil {
		proxy = http.ProxyFromEnvironment
	}

	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}

	// Same settings as http.DefaultTransport, except the connection pool.
	transport := &http.Transport{
		Proxy:                 proxy,
		DialContext:           dialer.DialContext,
		TLSClientConfig:       config,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	// No http.Client.Timeout: the connector timeout is applied to each call
	// through its context, which lets OpenREST stream long downloads.
	connector.client.Store(&http.Client{Transport: transport})
}

// SetHTTPClient makes the connector send its requests with client, which is
// used as is: its transport, proxy and TLS settings replace those of the
// connector. The connector timeout still applies to each call, through its
// context. A nil client restores the default one, with the default TLS
// settings and the proxy set with SetProxy.
func (connector *Connector) SetHTTPClient(client *http.Client) {
	if client == nil {
		connector.SetTLSConfig(nil)
		return
	}

	connector.client.Store(client)
}

// SetLogger sets the logger receiving the debug traces. A nil logger restores
// the default one, which writes on stdout. Traces are only written when Debug
// is true.
func (connector *Connector) SetLogger(logger *slog.Logger) {
	connector.logger.Store(logger)
}

// SetMaxResponseSize bounds the size of the response bodies, faults included,
// to maxBytes. A larger response makes the call fail with an error wrapping
// ErrResponseTooLarge. 0 or a negative value removes the limit, which is the
// default.
func (connector *Connector) SetMaxResponseSize(maxBytes int64) {
	connector.maxResponseSize.Store(max(maxBytes, 0))
}

// limitBody returns body bounded by the limit set with SetMaxResponseSize.
func (connector *Connector) limitBody(body io.Reader) io.Reader {
	limit := connector.maxResponseSize.Load()
	if limit <= 0 {
		return body
	}

	return &limitedReader{r: body, max: limit}
}

// limitedReader returns an error wrapping ErrResponseTooLarge once more than
// max bytes are read.
type limitedReader struct {
	r    io.Reader
	read int64
	max  int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.read > l.max {
		return 0, l.tooLarge()
	}

	// Read at most one byte past the limit, to detect an oversized body.
	if remaining := l.max - l.read + 1; int64(len(p)) > remaining {
		p = p[:remaining]
	}

	n, err := l.r.Read(p)
	l.read += int64(n)

	if l.read > l.max {
		return n - int(l.read-l.max), l.tooLarge()
	}

	return n, err
}

func (l *limitedReader) tooLarge() error {
	return fmt.Errorf("%w: more than %d bytes", ErrResponseTooLarge, l.max)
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
	return connector.invoke(ctx, connector.timeout, request, response)
}

// InvokeContextTimeout is InvokeContext with timeout replacing the connector
// timeout for this call only; 0 means no timeout. It is meant for calls that
// legitimately last longer than the others, such as a NoOpRequest waiting
// for notifications.
func (connector *Connector) InvokeContextTimeout(ctx context.Context, timeout time.Duration, request interface{}, response interface{}) error {
	return connector.invoke(ctx, timeout, request, response)
}

func (connector *Connector) invoke(ctx context.Context, timeout time.Duration, request interface{}, response interface{}) error {
	if ctx == nil {
		ctx = context.Background()
	}

	tracker := connector.sessionTracker()
	envelope, httpHeader := connector.buildEnvelope(request, tracker)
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

	return connector.doRequest(ctx, timeout, soapRequestName, envelope, httpHeader, tracker, response)
}

// buildEnvelope wraps request with the header context of the connector,
// completed by the session state of tracker when not nil. It also returns
// the HTTP headers asked by tracker.
func (connector *Connector) buildEnvelope(request interface{}, tracker SessionTracker) (Envelope, http.Header) {
	env := Envelope{Body: request}
	header := connector.header.Load()

	var httpHeader http.Header
	if tracker != nil {
		var withSession HeaderContext
		if header != nil {
			withSession = *header
		} else {
			withSession = HeaderContext{Urn: Urn}
		}

		withSession.Session, withSession.Notify, httpHeader = tracker.RequestContext()
		header = &withSession
	}

	if header != nil {
		env.Header = &Header{Content: header}
	}

	return env, httpHeader
}

// responseEnvelope returns the envelope decoding a reply into body, and the
// raw response header context when tracker is not nil.
func responseEnvelope(body interface{}, tracker SessionTracker) (Envelope, *json.RawMessage) {
	env := Envelope{Body: body}
	if tracker == nil {
		return env, nil
	}

	raw := new(json.RawMessage)
	env.Header = &Header{Content: raw}

	return env, raw
}

// reportContext passes the raw response header context to tracker.
func reportContext(tracker SessionTracker, raw *json.RawMessage) {
	if tracker != nil && raw != nil && len(*raw) > 0 && string(*raw) != "null" {
		tracker.ResponseContext(*raw)
	}
}

func (connector *Connector) doRequest(ctx context.Context, timeout time.Duration, soapRequestName string, envelope Envelope, httpHeader http.Header, tracker SessionTracker, response interface{}) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(envelope); err != nil {
		return fmt.Errorf("failed to encode envelope: %w", err)
	}

	targetURL := fmt.Sprintf("%s/%s", connector.url, soapRequestName)

	header := httpHeader.Clone()
	if header == nil {
		header = http.Header{}
	}
	header.Set("SOAPAction", soapRequestName)

	return connector.send(ctx, timeout, http.MethodPost, targetURL, &buf, header, func(res *http.Response) error {
		if res.StatusCode != http.StatusOK {
			return connector.handleFault(ctx, soapRequestName, res, tracker)
		}

		bodyReader := connector.limitBody(res.Body)
		if logger := connector.debugLogger(ctx); logger != nil {
			raw, err := io.ReadAll(bodyReader)
			if err != nil {
				return fmt.Errorf("failed to read response: %w", err)
			}

			logger.LogAttrs(ctx, slog.LevelDebug, "soap response",
				slog.String("request", soapRequestName),
				slog.Int("status", res.StatusCode),
				slog.String("body", redactBody(raw)))

			bodyReader = bytes.NewReader(raw)
		}

		respEnvelope, rawContext := responseEnvelope(response, tracker)
		if err := json.NewDecoder(bodyReader).Decode(&respEnvelope); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}

		reportContext(tracker, rawContext)

		// The decoder stops after the JSON value: with a size limit, the rest of
		// the body is read through the limit, so that an oversized response is
		// always rejected and the connection can be reused.
		if connector.maxResponseSize.Load() > 0 {
			if _, err := io.Copy(io.Discard, bodyReader); err != nil {
				return fmt.Errorf("failed to read response: %w", err)
			}
		}

		return nil
	})
}

// send sends an HTTP request bounded by timeout (0: none), then passes the
// response to handle. header is added to the default headers
// (Content-Type and User-Agent), which it may override. The response body is
// drained and closed once handle returns.
func (connector *Connector) send(ctx context.Context, timeout time.Duration, method string, targetURL string, body io.Reader, header http.Header, handle func(*http.Response) error) error {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if connector.userAgent != "" {
		req.Header.Set("User-Agent", connector.userAgent)
	}

	for key, values := range header {
		req.Header[http.CanonicalHeaderKey(key)] = values
	}

	res, err := connector.client.Load().Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxDrainSize))
		_ = res.Body.Close()
	}()

	return handle(res)
}

func (connector *Connector) handleFault(ctx context.Context, soapRequestName string, res *http.Response, tracker SessionTracker) error {
	raw, err := io.ReadAll(connector.limitBody(res.Body))
	if err != nil {
		return fmt.Errorf("HTTP %d: failed to read fault: %w", res.StatusCode, err)
	}

	if logger := connector.debugLogger(ctx); logger != nil {
		logger.LogAttrs(ctx, slog.LevelDebug, "soap fault",
			slog.String("request", soapRequestName),
			slog.Int("status", res.StatusCode),
			slog.String("body", redactBody(raw)))
	}

	fault := &Fault{}
	faultEnv, rawContext := responseEnvelope(fault, tracker)

	if err := json.Unmarshal(raw, &faultEnv); err != nil || fault.isEmpty() {
		return newHTTPError(res.StatusCode, raw)
	}

	reportContext(tracker, rawContext)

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
