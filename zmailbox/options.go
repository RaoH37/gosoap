package zmailbox

import (
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// ZMailboxOption configures a ZMailbox created with New.
type ZMailboxOption func(client *ZMailbox)

// New returns a client for the Zimbra user SOAP API.
//
// url may omit the scheme (https is assumed) and the path (/service/soap is
// assumed). Credentials are given with options: either WithToken (for
// example a token obtained by an admin DelegateAuthRequest), or an account
// (WithAccountByName / WithAccountById) together with WithPassword or
// WithPreauthKey, followed by a call to AuthRequest.
func New(url string, opts ...ZMailboxOption) *ZMailbox {
	client := &ZMailbox{
		url:                  buildUrl(url),
		RetryWaitingDuration: 5 * time.Second,
		UserAgent:            "gosoap",
		Timeout:              30 * time.Second,
	}

	for _, applyOpt := range opts {
		applyOpt(client)
	}

	client.BuildConnector()

	if client.initialToken != "" {
		client.SetToken(client.initialToken)
		client.initialToken = ""
	}

	return client
}

// WithLogger sets the logger receiving the traces of WithDebugMode, at the
// debug level. Without it, the traces are written on stdout.
func WithLogger(logger *slog.Logger) ZMailboxOption {
	return func(client *ZMailbox) {
		client.logger = logger
	}
}

// WithTLSConfig sets the TLS settings of the client, for example RootCAs to
// trust an internal certificate authority while keeping the certificate
// verification. It takes precedence over WithInsecureMode, and is ignored
// when WithHTTPClient is used. The config is copied.
func WithTLSConfig(config *tls.Config) ZMailboxOption {
	return func(client *ZMailbox) {
		client.tlsConfig = config
	}
}

// WithProxy sends the requests through the proxy returned by proxy, as
// http.Transport.Proxy does: http.ProxyURL(u) for a fixed proxy such as
// "http://user:password@squid.example.com:3128", or
// zimbraConnector.NoProxy for direct connections. By default, the proxy is
// read from the HTTPS_PROXY, HTTP_PROXY and NO_PROXY environment variables
// (http.ProxyFromEnvironment). It is ignored when WithHTTPClient is used.
func WithProxy(proxy func(*http.Request) (*url.URL, error)) ZMailboxOption {
	return func(client *ZMailbox) {
		client.proxy = proxy
	}
}

// WithHTTPClient makes the client send its requests with httpClient, used as
// is: its transport, proxy and TLS settings replace those of WithProxy,
// WithInsecureMode and WithTLSConfig. WithTimeout still applies to each call, through its context.
// It lets the caller share a connection pool, use a proxy or close the idle
// connections.
func WithHTTPClient(httpClient *http.Client) ZMailboxOption {
	return func(client *ZMailbox) {
		client.httpClient = httpClient
	}
}

// WithMaxResponseSize bounds the size of the response bodies, faults
// included, to maxBytes. A larger response makes the call fail with an error
// wrapping zimbraConnector.ErrResponseTooLarge. There is no limit by default.
func WithMaxResponseSize(maxBytes int64) ZMailboxOption {
	return func(client *ZMailbox) {
		client.maxResponseSize = maxBytes
	}
}

// WithInsecureMode disables TLS certificate verification. Use it only for
// test servers with self-signed certificates.
func WithInsecureMode() ZMailboxOption {
	return func(client *ZMailbox) {
		client.insecure = true
	}
}

// WithDebugMode traces the SOAP requests, responses and faults at the debug
// level, on the logger set with WithLogger or on stdout. Secrets (passwords,
// tokens, preauth and access keys) are masked.
func WithDebugMode() ZMailboxOption {
	return func(client *ZMailbox) {
		client.Debug = true
	}
}

// WithRetryWaitingDuration sets the waiting duration between retries.
//
// Deprecated: the client never retries a call, so this option has no
// effect. Retry in the application if needed: replaying a call that is not
// idempotent, such as SendMsgRequest, could duplicate its effect.
func WithRetryWaitingDuration(duration time.Duration) ZMailboxOption {
	return func(client *ZMailbox) {
		client.RetryWaitingDuration = duration
	}
}

// WithUserAgent sets the user agent sent in HTTP and SOAP headers.
func WithUserAgent(userAgent string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.UserAgent = userAgent
	}
}

// WithTimeout sets the timeout of each SOAP call. Zero means no timeout.
func WithTimeout(timeout time.Duration) ZMailboxOption {
	return func(client *ZMailbox) {
		client.Timeout = timeout
	}
}

// WithAccountByName identifies the account by its email address. It is used
// by AuthRequest and ChangePasswordRequest.
func WithAccountByName(name string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.name = name
	}
}

// WithAccountById identifies the account by its zimbraId. It takes
// precedence over WithAccountByName.
func WithAccountById(id string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.id = id
	}
}

// WithPassword makes AuthRequest authenticate with a password.
func WithPassword(password string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.password = password
	}
}

// WithPreauthKey makes AuthRequest authenticate with the domain preauth key
// (zimbraPreAuthKey) when no password is set.
func WithPreauthKey(domainKey string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.domainKey = domainKey
	}
}

// WithToken sets an authentication token, so that no AuthRequest is needed.
func WithToken(rawToken string) ZMailboxOption {
	return func(client *ZMailbox) {
		client.initialToken = rawToken
	}
}
