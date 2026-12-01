package zimbraMail

import "strings"

// Addresses returns the addresses of the message with the given role.
func (m MessageInfo) Addresses(t EmailAddressType) []EmailAddress {
	var addresses []EmailAddress

	for _, e := range m.Emails {
		if e.Type == t {
			addresses = append(addresses, e)
		}
	}

	return addresses
}

// TextBody returns the content of the first text/plain body part, or "".
func (m MessageInfo) TextBody() string {
	return findBody(m.Parts, ContentTypeText)
}

// HTMLBody returns the content of the first text/html body part, or "".
// The server only inlines it when GetMsgOptions.HTML is set.
func (m MessageInfo) HTMLBody() string {
	return findBody(m.Parts, ContentTypeHTML)
}

// Attachments returns the parts whose disposition is "attachment", at any
// depth.
func (m MessageInfo) Attachments() []MimePart {
	var attachments []MimePart

	walkParts(m.Parts, func(p MimePart) {
		if strings.EqualFold(p.ContentDisposition, "attachment") {
			attachments = append(attachments, p)
		}
	})

	return attachments
}

func findBody(parts []MimePart, contentType string) string {
	body := ""
	found := false

	walkParts(parts, func(p MimePart) {
		if found || !strings.EqualFold(p.ContentType, contentType) ||
			strings.EqualFold(p.ContentDisposition, "attachment") {
			return
		}

		body = string(p.Content)
		found = true
	})

	return body
}

// walkParts calls f on every part, depth first, in document order.
func walkParts(parts []MimePart, f func(MimePart)) {
	for _, p := range parts {
		f(p)
		walkParts(p.Parts, f)
	}
}
