package zadmin

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/session"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

const Equipment = "Equipment"
const Emplacement = "Emplacement"

func NewZAdmin(url string, login string, password string, opts ...ZAdminOption) *ZAdmin {
	client := &ZAdmin{
		url:                  buildUrl(url),
		insecure:             false,
		login:                login,
		password:             password,
		debug:                false,
		retryWaitingDuration: time.Second * 5,
		userAgent:            "gosoap",
		timeout:              time.Second * 30,
	}

	for _, applyOpt := range opts {
		applyOpt(client)
	}

	client.buildConnector()
	client.session = session.New(client.Connector, client.serverId)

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
		u.Path = "/service/admin/soap"
	}

	if u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), "7071")
	}

	return u.String()
}

type ZAdminOption func(admin *ZAdmin)

func WithInsecureMode() ZAdminOption {
	return func(client *ZAdmin) {
		client.insecure = true
	}
}

// WithDebugMode traces the SOAP requests, responses and faults at the debug
// level, on the logger set with WithLogger or on stdout. Secrets (passwords,
// tokens, preauth and access keys) are masked.
func WithDebugMode() ZAdminOption {
	return func(client *ZAdmin) {
		client.debug = true
	}
}

// WithLogger sets the logger receiving the traces of WithDebugMode, at the
// debug level. Without it, the traces are written on stdout.
func WithLogger(logger *slog.Logger) ZAdminOption {
	return func(client *ZAdmin) {
		client.logger = logger
	}
}

// WithTLSConfig sets the TLS settings of the client, for example RootCAs to
// trust an internal certificate authority while keeping the certificate
// verification. It takes precedence over WithInsecureMode, and is ignored
// when WithHTTPClient is used. The config is copied.
func WithTLSConfig(config *tls.Config) ZAdminOption {
	return func(client *ZAdmin) {
		client.tlsConfig = config
	}
}

// WithProxy sends the requests through the proxy returned by proxy, as
// http.Transport.Proxy does: http.ProxyURL(u) for a fixed proxy such as
// "http://user:password@squid.example.com:3128", or
// zimbraConnector.NoProxy for direct connections. By default, the proxy is
// read from the HTTPS_PROXY, HTTP_PROXY and NO_PROXY environment variables
// (http.ProxyFromEnvironment). It is ignored when WithHTTPClient is used.
func WithProxy(proxy func(*http.Request) (*url.URL, error)) ZAdminOption {
	return func(client *ZAdmin) {
		client.proxy = proxy
	}
}

// WithHTTPClient makes the client send its requests with httpClient, used as
// is: its transport, proxy and TLS settings replace those of WithProxy,
// WithInsecureMode and WithTLSConfig. WithTimeout still applies to each call, through its context.
// It lets the caller share a connection pool, use a proxy or close the idle
// connections.
func WithHTTPClient(httpClient *http.Client) ZAdminOption {
	return func(client *ZAdmin) {
		client.httpClient = httpClient
	}
}

// WithMaxResponseSize bounds the size of the response bodies, faults
// included, to maxBytes. A larger response makes the call fail with an error
// wrapping zimbraConnector.ErrResponseTooLarge. There is no limit by default.
func WithMaxResponseSize(maxBytes int64) ZAdminOption {
	return func(client *ZAdmin) {
		client.maxResponseSize = maxBytes
	}
}

// WithRetryWaitingDuration sets the waiting duration between retries.
//
// Deprecated: the client never retries a call, so this option has no
// effect. Retry in the application if needed: replaying a call that is not
// idempotent, such as CreateAccountRequest, could duplicate its effect.
func WithRetryWaitingDuration(duration time.Duration) ZAdminOption {
	return func(client *ZAdmin) {
		client.retryWaitingDuration = duration
	}
}

func WithUserAgent(userAgent string) ZAdminOption {
	return func(client *ZAdmin) {
		client.userAgent = userAgent
	}
}

func WithTimeout(timeout time.Duration) ZAdminOption {
	return func(client *ZAdmin) {
		client.timeout = timeout
	}
}

func WithServerId(serverId string) ZAdminOption {
	return func(client *ZAdmin) {
		client.serverId = serverId
	}
}

// ZAdmin is a client for the Zimbra admin SOAP API. Its methods are safe for
// concurrent use once it is configured.
type ZAdmin struct {
	// Token mirrors the last token set with SetToken. Reading it directly is not
	// safe while SetToken may run concurrently.
	//
	// Deprecated: use GetParsedToken, which is safe for concurrent use.
	Token                *zimbraCommon.Token
	url                  string
	insecure             bool
	login                string
	password             string
	debug                bool
	logger               *slog.Logger
	maxResponseSize      int64
	tlsConfig            *tls.Config
	httpClient           *http.Client
	proxy                func(*http.Request) (*url.URL, error)
	retryWaitingDuration time.Duration
	userAgent            string
	timeout              time.Duration
	// serverId is only the initial value set by WithServerId; the live value
	// is held by session.
	serverId  string
	Connector *zimbraConnector.Connector
	session   *session.Session
	ctx       context.Context
}

// GetToken returns the current raw authentication token, or "" when none is set.
func (s *ZAdmin) GetToken() string {
	return s.session.RawToken()
}

// GetParsedToken returns the current authentication token, or nil when none is set.
func (s *ZAdmin) GetParsedToken() *zimbraCommon.Token {
	return s.session.Token()
}

// SetToken sets the authentication token used by this client and all the
// copies returned by WithContext.
func (s *ZAdmin) SetToken(rawToken string) {
	s.session.SetToken(rawToken, func(token *zimbraCommon.Token) { s.Token = token })
}

func (s *ZAdmin) buildConnector() {
	s.Connector = s.newConnector()
}

func (s *ZAdmin) newConnector() *zimbraConnector.Connector {
	connector := zimbraConnector.NewConnector(s.url, s.insecure, s.userAgent, s.debug, s.timeout)
	connector.SetLogger(s.logger)
	connector.SetMaxResponseSize(s.maxResponseSize)

	if s.httpClient != nil {
		connector.SetHTTPClient(s.httpClient)
	} else {
		if s.proxy != nil {
			connector.SetProxy(s.proxy)
		}

		if s.tlsConfig != nil {
			connector.SetTLSConfig(s.tlsConfig)
		}
	}

	return connector
}

func (s *ZAdmin) setAccountContext(id string, name string) {
	by := zimbraCommon.NewByIdOrNameNode(id, name)
	s.session.SetAccount(&by)
}

func (s *ZAdmin) setServerId(serverId string) {
	s.session.SetServerID(serverId)
}

// WithContext returns a shallow copy of the client whose SOAP calls use ctx,
// allowing callers to cancel them or set a deadline. The copy shares the
// connector and the authentication state with the original.
// A nil ctx is treated as context.Background().
func (s *ZAdmin) WithContext(ctx context.Context) *ZAdmin {
	var c ZAdmin
	s.session.ReadLocked(func() { c = *s })
	c.ctx = ctx

	return &c
}

// context returns the context bound by WithContext, or context.Background().
func (s *ZAdmin) context() context.Context {
	if s.ctx == nil {
		return context.Background()
	}

	return s.ctx
}

// WithTargetServer returns a copy of the client whose SOAP calls are executed
// by the server serverID (zimbraId of the server), like a "targetServer"
// header. It is needed by calls that only act on the server receiving them,
// such as BackupQueryRequest. The copy has its own connector and
// authentication state, initialized with the current token: a token set on
// the copy is not seen by the original.
func (s *ZAdmin) WithTargetServer(serverID string) *ZAdmin {
	c := s.WithContext(s.ctx)
	c.serverId = serverID
	c.Connector = s.newConnector()
	c.session = session.New(c.Connector, serverID)

	if token := s.GetToken(); token != "" {
		c.session.SetToken(token, nil)
	}

	return c
}

// forServer returns the client itself when serverID is already its target
// server, and a copy targeting serverID otherwise (an empty serverID meaning
// no target server).
func (s *ZAdmin) forServer(serverID string) *ZAdmin {
	if serverID == s.session.ServerID() {
		return s
	}

	return s.WithTargetServer(serverID)
}
