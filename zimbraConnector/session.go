package zimbraConnector

import (
	"encoding/json"
	"net/http"
)

// SessionTracker keeps the state of a SOAP session for a connector (see
// SetSessionTracker). Its methods are called for every SOAP call, possibly
// from several goroutines at once.
type SessionTracker interface {
	// RequestContext returns the session and notify elements added to the
	// header context of the request, and HTTP headers added to the request,
	// e.g. the ZM_AUTH_TOKEN cookie that lets the proxy route the request to
	// the mailbox server of the account. HTTP headers are never traced.
	RequestContext() (session *SessionHeader, notify *NotifyHeader, header http.Header)
	// ResponseContext receives the raw JSON of the context of the response
	// header, faults included. It is not called when the response has none.
	ResponseContext(raw json.RawMessage)
}

// trackerHolder wraps a SessionTracker so that it can be stored atomically.
type trackerHolder struct {
	tracker SessionTracker
}

// SetSessionTracker makes every SOAP call of the connector carry the
// session state of tracker, and report the response header context to it.
// A nil tracker disables the SOAP session, which is the default.
func (connector *Connector) SetSessionTracker(tracker SessionTracker) {
	if tracker == nil {
		connector.tracker.Store(nil)
		return
	}

	connector.tracker.Store(&trackerHolder{tracker: tracker})
}

func (connector *Connector) sessionTracker() SessionTracker {
	if holder := connector.tracker.Load(); holder != nil {
		return holder.tracker
	}

	return nil
}
