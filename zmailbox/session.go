package zmailbox

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

// ErrNoSoapSession is returned by NoOpRequest with Wait set on a client
// created without WithSoapSession: the server only waits within a session.
var ErrNoSoapSession = errors.New("NoOpRequest with wait requires WithSoapSession")

// Bounds and default of the NoOpRequest wait applied by the server (local
// config zimbra_noop_min_timeout, zimbra_noop_max_timeout and
// zimbra_noop_default_timeout), used to compute the deadline of the call.
const (
	noOpMinTimeout     = 30 * time.Second
	noOpMaxTimeout     = 20 * time.Minute
	noOpDefaultTimeout = 5 * time.Minute
	// noOpTimeoutMargin is added to the wait for the network and the server.
	noOpTimeoutMargin = 30 * time.Second
)

// WithSoapSession makes the client open a SOAP session on its first call and
// keep it, so that the server reports the changes of the mailbox in the
// header of every response, and NoOpRequest can wait for them.
//
// handler, which may be nil, is called after each call whose response brings
// a refresh (new session: reload the state) or notifications not reported
// yet. It runs on the goroutine of the call, possibly concurrently with other
// calls: it must be safe for concurrent use and return quickly. The
// notifications are acknowledged to the server on the next call.
//
// Session calls also send the token as the ZM_AUTH_TOKEN cookie: the proxy
// needs it to route them to the mailbox server of the account, without which
// the server silently creates no session. Make a first call (for example
// NoOpRequest) before sharing the client between goroutines, so that they
// all use the same session.
func WithSoapSession(handler func(zimbraMail.SessionUpdate)) ZMailboxOption {
	return func(client *ZMailbox) {
		client.soapSessionEnabled = true
		client.soapSessionHandler = handler
	}
}

// SessionID returns the id of the SOAP session, or "" when none was created
// yet or WithSoapSession was not used.
func (s *ZMailbox) SessionID() string {
	if s.soapSession == nil {
		return ""
	}

	s.soapSession.mu.Lock()
	defer s.soapSession.mu.Unlock()

	return s.soapSession.id
}

// NoOpRequest sends a request doing nothing. With Wait set, the server only
// answers once the mailbox changes (or the timeout expires): the changes
// come through the handler of WithSoapSession, which Wait requires. The
// deadline of the call is extended to the wait timeout, whatever WithTimeout.
//
// A new session answers at once, with its refresh: wait again after it.
func (s *ZMailbox) NoOpRequest(options ...func(*zimbraMail.NoOpRequest)) (*zimbraMail.NoOpResponse, error) {
	req, resp := zimbraMail.NewNoOpRequest()

	for _, applyOpt := range options {
		applyOpt(req)
	}

	if !req.Content.Wait {
		return &resp, s.Connector.InvokeContext(s.context(), req, &resp)
	}

	if s.soapSession == nil {
		return nil, ErrNoSoapSession
	}

	return &resp, s.Connector.InvokeContextTimeout(s.context(), s.noOpCallTimeout(req.Content.Timeout), req, &resp)
}

// noOpCallTimeout returns the timeout of a NoOpRequest waiting for timeoutMs
// milliseconds (0: server default).
func (s *ZMailbox) noOpCallTimeout(timeoutMs int64) time.Duration {
	if s.Timeout <= 0 {
		return 0
	}

	wait := noOpDefaultTimeout
	if timeoutMs > 0 {
		wait = min(max(time.Duration(timeoutMs)*time.Millisecond, noOpMinTimeout), noOpMaxTimeout)
	}

	return max(s.Timeout, wait+noOpTimeoutMargin)
}

// soapSession is the zimbraConnector.SessionTracker of a client created with
// WithSoapSession.
type soapSession struct {
	token   func() string
	handler func(zimbraMail.SessionUpdate)

	mu sync.Mutex
	id string
	// lastSeq is the sequence number of the last notification received.
	lastSeq int
}

// RequestContext asks for a session until the server created one, then
// references it and acknowledges the notifications received.
func (t *soapSession) RequestContext() (*zimbraConnector.SessionHeader, *zimbraConnector.NotifyHeader, http.Header) {
	t.mu.Lock()
	id, seq := t.id, t.lastSeq
	t.mu.Unlock()

	session := &zimbraConnector.SessionHeader{ID: id, Content: id}

	var notify *zimbraConnector.NotifyHeader
	if seq > 0 {
		notify = &zimbraConnector.NotifyHeader{Seq: seq}
	}

	header := http.Header{}
	if token := t.token(); token != "" {
		header.Set("Cookie", "ZM_AUTH_TOKEN="+token)
	}

	return session, notify, header
}

// responseContext is the part of a response header context used by the
// session.
type responseContext struct {
	Session *struct {
		ID      string `json:"id"`
		Content string `json:"_content"`
	} `json:"session"`
	Refresh *zimbraMail.SessionRefresh `json:"refresh"`
	Notify  []zimbraMail.Notification  `json:"notify"`
	Change  *struct {
		Token int `json:"token"`
	} `json:"change"`
}

// ResponseContext records the session created by the server and reports the
// refresh and the new notifications to the handler.
func (t *soapSession) ResponseContext(raw json.RawMessage) {
	var ctx responseContext
	if err := json.Unmarshal(raw, &ctx); err != nil || ctx.Session == nil {
		return
	}

	id := ctx.Session.ID
	if id == "" {
		id = ctx.Session.Content
	}

	if id == "" {
		return
	}

	update := zimbraMail.SessionUpdate{SessionID: id, Refresh: ctx.Refresh}
	if ctx.Change != nil {
		update.ChangeToken = ctx.Change.Token
	}

	sort.SliceStable(ctx.Notify, func(i, j int) bool { return ctx.Notify[i].Seq < ctx.Notify[j].Seq })

	t.mu.Lock()
	switch {
	case t.id == "" || ctx.Refresh != nil:
		// A new session: its sequence numbers start again.
		if t.id != id {
			t.id = id
			t.lastSeq = 0
		}
	case t.id != id:
		// A late response of a previous session.
		t.mu.Unlock()
		return
	}

	for _, n := range ctx.Notify {
		// The server sends again the notifications not acknowledged yet.
		if n.Seq > 0 && n.Seq <= t.lastSeq {
			continue
		}

		update.Notifications = append(update.Notifications, n)
		t.lastSeq = max(t.lastSeq, n.Seq)
	}
	t.mu.Unlock()

	if t.handler != nil && (update.Refresh != nil || len(update.Notifications) > 0) {
		t.handler(update)
	}
}
