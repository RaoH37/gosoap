package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

const getMsgJSON = `{
	"id": "300", "l": "2", "f": "ua", "d": 1700000000000, "s": 2048,
	"su": "Report", "fr": "Please find", "mid": "<abc@example.com>",
	"e": [
		{"t": "f", "a": "boss@example.com", "p": "The Boss", "d": "The"},
		{"t": "t", "a": "me@example.com"},
		{"t": "c", "a": "team@example.com"}
	],
	"mp": [{
		"part": "TEXT", "ct": "multipart/mixed",
		"mp": [
			{"part": "1", "ct": "multipart/alternative", "mp": [
				{"part": "1.1", "ct": "text/plain", "s": 11, "content": "Please find"},
				{"part": "1.2", "ct": "text/html", "s": 30, "body": true, "content": "<p>Please find</p>"}
			]},
			{"part": "2", "ct": "application/pdf", "s": 1000, "cd": "attachment", "filename": "report.pdf"},
			{"part": "3", "ct": "text/plain", "s": 10, "cd": "attachment", "filename": "notes.txt"}
		]
	}]
}`

func decodeMessage(t *testing.T) zimbraMail.MessageInfo {
	t.Helper()

	var m zimbraMail.MessageInfo
	if err := json.Unmarshal([]byte(getMsgJSON), &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	return m
}

func TestMessageInfoDecode(t *testing.T) {
	m := decodeMessage(t)

	if m.ID != "300" || m.Subject != "Report" || m.Fragment != "Please find" || m.MessageID != "<abc@example.com>" {
		t.Errorf("unexpected message: %+v", m)
	}
}

func TestMessageInfoAddresses(t *testing.T) {
	m := decodeMessage(t)

	from := m.Addresses(zimbraMail.EmailAddressFrom)
	if len(from) != 1 || from[0].Personal != "The Boss" {
		t.Errorf("from = %+v", from)
	}

	if got := m.Addresses(zimbraMail.EmailAddressBcc); got != nil {
		t.Errorf("bcc = %+v, want none", got)
	}
}

func TestMessageInfoBodies(t *testing.T) {
	m := decodeMessage(t)

	if got := m.TextBody(); got != "Please find" {
		t.Errorf("TextBody() = %q", got)
	}

	if got := m.HTMLBody(); got != "<p>Please find</p>" {
		t.Errorf("HTMLBody() = %q", got)
	}
}

func TestMessageInfoAttachments(t *testing.T) {
	m := decodeMessage(t)

	attachments := m.Attachments()
	if len(attachments) != 2 || attachments[0].Filename != "report.pdf" || attachments[1].Part != "3" {
		t.Errorf("Attachments() = %+v", attachments)
	}
}

func TestNewMsgToSendTextAndHTML(t *testing.T) {
	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "<p>Hi</p>",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "a@example.com", Personal: "A"},
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressCc, Address: "b@example.com"})

	testutil.AssertJSONEqual(t, marshal(t, msg), `{
		"e": [{"t":"t","a":"a@example.com","p":"A"},{"t":"c","a":"b@example.com"}],
		"su": {"_content":"Hello"},
		"mp": [{"ct":"multipart/alternative","mp":[
			{"ct":"text/plain","content":{"_content":"Hi"}},
			{"ct":"text/html","content":{"_content":"<p>Hi</p>"}}
		]}]
	}`)
}

func TestNewMsgToSendTextOnly(t *testing.T) {
	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "a@example.com"})

	testutil.AssertJSONEqual(t, marshal(t, msg), `{
		"e": [{"t":"t","a":"a@example.com"}],
		"su": {"_content":"Hello"},
		"mp": [{"ct":"text/plain","content":{"_content":"Hi"}}]
	}`)
}

func TestNewMsgToSendNoBody(t *testing.T) {
	msg := zimbraMail.NewMsgToSend("Empty", "", "")

	testutil.AssertJSONEqual(t, marshal(t, msg), `{"su":{"_content":"Empty"}}`)
}
