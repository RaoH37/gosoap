package zadmin

import (
	"context"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/RaoH37/gosoap/internal/session"
	"github.com/RaoH37/gosoap/zimbraCommon"
	"github.com/RaoH37/gosoap/zimbraConnector"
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

func WithDebugMode() ZAdminOption {
	return func(client *ZAdmin) {
		client.debug = true
	}
}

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
	return zimbraConnector.NewConnector(s.url, s.insecure, s.userAgent, s.debug, s.timeout)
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
