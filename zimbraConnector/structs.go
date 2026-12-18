package zimbraConnector

import "github.com/RaoH37/gosoap/v2/zimbraCommon"

type Envelope struct {
	Header *Header     `json:",omitempty"`
	Body   interface{} `json:"Body,omitempty"`
}

type Header struct {
	Content interface{} `json:"context,omitempty"`
}

type HeaderToken struct {
	TOKEN    string `json:"authToken"`
	Urn      string `json:"_jsns"`
	ServerID string `json:"targetServer,omitempty"`
}

type HeaderContext struct {
	Urn       string                 `json:"_jsns"`
	Token     string                 `json:"authToken,omitempty"`
	UserAgent *zimbraCommon.NameNode `json:"userAgent,omitzero"`
	Account   *zimbraCommon.ByNode   `json:"account,omitzero"`
	ServerID  string                 `json:"targetServer,omitempty"`
	// Session asks for a SOAP session ({} creates one) or references an
	// existing one. It is set by the SessionTracker of the connector.
	Session *SessionHeader `json:"session,omitzero"`
	// Notify acknowledges the session notifications received so far.
	Notify *NotifyHeader `json:"notify,omitzero"`
}

// SessionHeader is the "session" element of a request header context. An
// empty value asks the server to create a session.
type SessionHeader struct {
	ID      string `json:"id,omitempty"`
	Content string `json:"_content,omitempty"`
}

// NotifyHeader is the "notify" element of a request header context: Seq is
// the sequence number of the last notification received.
type NotifyHeader struct {
	Seq int `json:"seq"`
}

type NameNode struct {
	Name string `json:"name,omitempty"`
}

type Fault struct {
	Content FaultContent `json:"Fault,omitempty"`
}

type FaultContent struct {
	Code   interface{} `json:"Code,omitempty"`
	Reason FaultReason `json:"Reason,omitempty"`
	Detail interface{} `json:"Detail,omitempty"`
}

type FaultReason struct {
	Text string `json:"Text,omitempty"`
}

// Error returns the reason of the fault, or its Zimbra code when the server
// sent no reason.
func (f *Fault) Error() string {
	if f.Content.Reason.Text != "" {
		return f.Content.Reason.Text
	}

	if code := f.Code(); code != "" {
		return code
	}

	return "SOAP fault"
}

// isEmpty reports whether the decoded body held no fault at all.
func (f *Fault) isEmpty() bool {
	return f.Content.Reason.Text == "" && f.Code() == "" && f.SoapCode() == ""
}
