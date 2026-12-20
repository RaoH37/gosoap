package zmailbox

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/session"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

// NewZMailbox returns a client for the Zimbra user SOAP API.
//
// Deprecated: use New with options, which also accepts a token.
func NewZMailbox(
	url string,
	insecure bool,
	id string,
	name string,
	password string,
	domainKey string,
	debug bool,
	retryWaitingDuration time.Duration,
	userAgent string,
	timeout time.Duration) ZMailbox {
	client := ZMailbox{
		url:                  buildUrl(url),
		insecure:             insecure,
		id:                   id,
		name:                 name,
		password:             password,
		domainKey:            domainKey,
		Debug:                debug,
		RetryWaitingDuration: retryWaitingDuration,
		UserAgent:            userAgent,
		Timeout:              timeout,
	}

	client.BuildConnector()

	return client
}

func buildUrl(inputUrl string) string {
	if !strings.HasPrefix(inputUrl, "http://") && !strings.HasPrefix(inputUrl, "https://") {
		inputUrl = "https://" + inputUrl
	}

	u, err := url.Parse(inputUrl)
	if err != nil {
		return ""
	}

	if u.Path == "" || u.Path == "/" {
		u.Path = "/service/soap"
	}

	return u.String()
}

// ZMailbox is a client for the Zimbra user SOAP API. Its methods are safe for
// concurrent use once it is configured.
type ZMailbox struct {
	// Token mirrors the last token set with SetToken. Reading it directly is not
	// safe while SetToken may run concurrently.
	//
	// Deprecated: use GetParsedToken, which is safe for concurrent use.
	Token     *zimbraCommon.Token
	url       string
	insecure  bool
	id        string
	name      string
	password  string
	domainKey string
	Debug     bool
	// RetryWaitingDuration is the waiting duration between retries.
	//
	// Deprecated: the client never retries a call, so it has no effect.
	RetryWaitingDuration time.Duration
	UserAgent            string
	Timeout              time.Duration
	Connector            *zimbraConnector.Connector
	initialToken         string
	logger               *slog.Logger
	maxResponseSize      int64
	tlsConfig            *tls.Config
	httpClient           *http.Client
	proxy                func(*http.Request) (*url.URL, error)
	session              *session.Session
	ctx                  context.Context
	soapSessionEnabled   bool
	soapSessionHandler   func(zimbraMail.SessionUpdate)
	// soapSession is the SOAP session state, shared with the copies returned
	// by WithContext; nil without WithSoapSession.
	soapSession *soapSession
}

// GetToken returns the current raw authentication token, or "" when none is set.
func (s *ZMailbox) GetToken() string {
	return s.session.RawToken()
}

// GetParsedToken returns the current authentication token, or nil when none is set.
func (s *ZMailbox) GetParsedToken() *zimbraCommon.Token {
	return s.session.Token()
}

// SetToken sets the authentication token used by this client and all the
// copies returned by WithContext.
func (s *ZMailbox) SetToken(rawToken string) {
	s.session.SetToken(rawToken, func(token *zimbraCommon.Token) { s.Token = token })
}

// IsTokenValid reports whether a token is set and has not expired.
func (s *ZMailbox) IsTokenValid() bool {
	token := s.session.Token()

	return token != nil && !token.IsExpired()
}

// BuildConnector (re)creates the connector from the client configuration.
// The current authentication token, if any, is carried over. It must not be
// called concurrently with other methods.
func (s *ZMailbox) BuildConnector() {
	rawToken := ""
	if s.session != nil {
		rawToken = s.session.RawToken()
	}

	s.Connector = zimbraConnector.NewConnector(s.url, s.insecure, s.UserAgent, s.Debug, s.Timeout)
	s.Connector.SetLogger(s.logger)
	s.Connector.SetMaxResponseSize(s.maxResponseSize)

	if s.httpClient != nil {
		s.Connector.SetHTTPClient(s.httpClient)
	} else {
		if s.proxy != nil {
			s.Connector.SetProxy(s.proxy)
		}

		if s.tlsConfig != nil {
			s.Connector.SetTLSConfig(s.tlsConfig)
		}
	}
	s.session = session.New(s.Connector, "")

	s.soapSession = nil
	if s.soapSessionEnabled {
		s.soapSession = &soapSession{token: s.session.RawToken, handler: s.soapSessionHandler}
		s.Connector.SetSessionTracker(s.soapSession)
	}

	if rawToken != "" {
		s.SetToken(rawToken)
	}
}

// WithContext returns a shallow copy of the client whose SOAP calls use ctx,
// allowing callers to cancel them or set a deadline. The copy shares the
// connector and the authentication state with the original.
// A nil ctx is treated as context.Background().
func (s *ZMailbox) WithContext(ctx context.Context) *ZMailbox {
	var c ZMailbox
	s.session.ReadLocked(func() { c = *s })
	c.ctx = ctx

	return &c
}

// context returns the context bound by WithContext, or context.Background().
func (s *ZMailbox) context() context.Context {
	if s.ctx == nil {
		return context.Background()
	}

	return s.ctx
}
