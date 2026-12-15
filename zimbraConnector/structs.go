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
