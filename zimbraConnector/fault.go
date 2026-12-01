package zimbraConnector

import "errors"

// Code returns the Zimbra error code of the fault (for example
// "account.NO_SUCH_ACCOUNT"), or "" when the server did not send one.
func (f *Fault) Code() string {
	return f.errorField("Code")
}

// Trace returns the server-side trace identifier of the fault, or "" when
// the server did not send one. It helps correlating with the mailbox.log.
func (f *Fault) Trace() string {
	return f.errorField("Trace")
}

// SoapCode returns the SOAP fault code ("soap:Sender" or "soap:Receiver"),
// or "" when absent.
func (f *Fault) SoapCode() string {
	code, ok := f.Content.Code.(map[string]interface{})
	if !ok {
		return ""
	}

	value, _ := code["Value"].(string)

	return value
}

// errorField reads Detail.Error.<name> as a string.
func (f *Fault) errorField(name string) string {
	detail, ok := f.Content.Detail.(map[string]interface{})
	if !ok {
		return ""
	}

	zimbraError, ok := detail["Error"].(map[string]interface{})
	if !ok {
		return ""
	}

	value, _ := zimbraError[name].(string)

	return value
}

// FaultCode returns the Zimbra error code carried by err when err is, or
// wraps, a *Fault. It returns "" otherwise.
func FaultCode(err error) string {
	var fault *Fault
	if errors.As(err, &fault) {
		return fault.Code()
	}

	return ""
}

// IsFault reports whether err is, or wraps, a *Fault with the given Zimbra
// error code.
func IsFault(err error, code string) bool {
	return code != "" && FaultCode(err) == code
}
