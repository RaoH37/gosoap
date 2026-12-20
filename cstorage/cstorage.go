// Package cstorage is a client for the quota API of the Carbonio "Services
// Storage" service.
//
// Carbonio no longer enforces the zimbraMailQuota attribute: the quota of
// accounts and classes of service is held by this service, which is reached
// through REST calls on the proxy (port 6071 by default), not on the
// mailstores.
//
// The calls are authenticated with the admin token of a real admin account
// (zimbraIsAdminAccount=TRUE), for example obtained with
// zadmin.ZAdmin.AuthRequest. The token of the "zimbra" user is refused.
package cstorage

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// DefaultPort is the port used when the URL given to New has none.
const DefaultPort = "6071"

// basePath is the path of the quota API, appended to the proxy URL.
const basePath = "/services/storages/admin/quota"

// Client is a client for the Carbonio Services Storage quota API. Its
// methods are safe for concurrent use once it is configured.
type Client struct {
	url             string
	insecure        bool
	debug           bool
	logger          *slog.Logger
	maxResponseSize int64
	tlsConfig       *tls.Config
	httpClient      *http.Client
	proxy           func(*http.Request) (*url.URL, error)
	userAgent       string
	timeout         time.Duration
	initialToken    string

	connector *zimbraConnector.Connector
	// token is shared by the client and its copies returned by WithContext.
	token *atomic.Pointer[string]
	ctx   context.Context
}

// Option configures a Client created with New.
type Option func(client *Client)

// New returns a client for the Carbonio Services Storage quota API.
//
// rawURL is the URL of the proxy. It may omit the scheme (https is assumed)
// and the port (6071 is assumed); its path is ignored, so that the URL of the
// admin SOAP API can be given as is. The admin token is given with WithToken
// or SetToken.
func New(rawURL string, opts ...Option) *Client {
	client := &Client{
		url:       buildURL(rawURL),
		userAgent: "gosoap",
		timeout:   30 * time.Second,
		token:     &atomic.Pointer[string]{},
	}

	for _, applyOpt := range opts {
		applyOpt(client)
	}

	client.connector = zimbraConnector.NewConnector(client.url, client.insecure, client.userAgent, client.debug, client.timeout)
	client.connector.SetLogger(client.logger)
	client.connector.SetMaxResponseSize(client.maxResponseSize)

	if client.httpClient != nil {
		client.connector.SetHTTPClient(client.httpClient)
	} else {
		if client.proxy != nil {
			client.connector.SetProxy(client.proxy)
		}

		if client.tlsConfig != nil {
			client.connector.SetTLSConfig(client.tlsConfig)
		}
	}

	client.SetToken(client.initialToken)
	client.initialToken = ""

	return client
}

// buildURL returns the base URL of the quota API: the scheme and host of
// rawURL, with the default port when it has none, followed by basePath.
func buildURL(rawURL string) string {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}

	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), DefaultPort)
	}

	return (&url.URL{Scheme: u.Scheme, Host: host, Path: basePath}).String()
}

// WithToken sets the admin authentication token (ZM_ADMIN_AUTH_TOKEN).
func WithToken(rawToken string) Option {
	return func(client *Client) {
		client.initialToken = rawToken
	}
}

// WithInsecureMode disables TLS certificate verification. Use it only for
// test servers with self-signed certificates.
func WithInsecureMode() Option {
	return func(client *Client) {
		client.insecure = true
	}
}

// WithTLSConfig sets the TLS settings of the client, for example RootCAs to
// trust an internal certificate authority while keeping the certificate
// verification. It takes precedence over WithInsecureMode, and is ignored
// when WithHTTPClient is used. The config is copied.
func WithTLSConfig(config *tls.Config) Option {
	return func(client *Client) {
		client.tlsConfig = config
	}
}

// WithProxy sends the requests through the proxy returned by proxy, as
// http.Transport.Proxy does: http.ProxyURL(u) for a fixed proxy such as
// "http://user:password@squid.example.com:3128", or
// zimbraConnector.NoProxy for direct connections. By default, the proxy is
// read from the HTTPS_PROXY, HTTP_PROXY and NO_PROXY environment variables
// (http.ProxyFromEnvironment). It is ignored when WithHTTPClient is used.
func WithProxy(proxy func(*http.Request) (*url.URL, error)) Option {
	return func(client *Client) {
		client.proxy = proxy
	}
}

// WithHTTPClient makes the client send its requests with httpClient, used as
// is: its transport, proxy and TLS settings replace those of WithProxy,
// WithInsecureMode and WithTLSConfig. WithTimeout still applies to each call, through its context.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		client.httpClient = httpClient
	}
}

// WithDebugMode traces the requests and responses at the debug level, on the
// logger set with WithLogger or on stdout. HTTP headers, which carry the
// token, are never traced.
func WithDebugMode() Option {
	return func(client *Client) {
		client.debug = true
	}
}

// WithLogger sets the logger receiving the traces of WithDebugMode, at the
// debug level. Without it, the traces are written on stdout.
func WithLogger(logger *slog.Logger) Option {
	return func(client *Client) {
		client.logger = logger
	}
}

// WithMaxResponseSize bounds the size of the response bodies, errors
// included, to maxBytes. A larger response makes the call fail with an error
// wrapping zimbraConnector.ErrResponseTooLarge. There is no limit by default.
func WithMaxResponseSize(maxBytes int64) Option {
	return func(client *Client) {
		client.maxResponseSize = maxBytes
	}
}

// WithUserAgent sets the User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(client *Client) {
		client.userAgent = userAgent
	}
}

// WithTimeout sets the timeout of each call. Zero means no timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(client *Client) {
		client.timeout = timeout
	}
}

// GetToken returns the current admin token, or "" when none is set.
func (c *Client) GetToken() string {
	if token := c.token.Load(); token != nil {
		return *token
	}

	return ""
}

// SetToken sets the admin token used by this client and all the copies
// returned by WithContext.
func (c *Client) SetToken(rawToken string) {
	c.token.Store(&rawToken)
}

// WithContext returns a shallow copy of the client whose calls use ctx,
// allowing callers to cancel them or set a deadline. The copy shares the
// connection and the token with the original. A nil ctx is treated as
// context.Background().
func (c *Client) WithContext(ctx context.Context) *Client {
	copied := *c
	copied.ctx = ctx

	return &copied
}

// context returns the context bound by WithContext, or context.Background().
func (c *Client) context() context.Context {
	if c.ctx == nil {
		return context.Background()
	}

	return c.ctx
}

// invoke sends a request to the quota API, authenticated with the token.
func (c *Client) invoke(method string, path string, body any, response any) error {
	token := c.GetToken()
	if token == "" {
		return ErrNoToken
	}

	header := http.Header{}
	header.Set("Cookie", "ZM_ADMIN_AUTH_TOKEN="+token)
	header.Set("X-Api-Version", "2")

	err := c.connector.InvokeREST(c.context(), zimbraConnector.RESTRequest{
		Method: method,
		Path:   path,
		Header: header,
		Body:   body,
	}, response)

	return newError(err)
}
