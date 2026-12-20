package zimbraMail_test

import (
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

func TestSendMsgRequestSendUID(t *testing.T) {
	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "")

	req, _ := zimbraMail.NewSendMsgRequest(msg)
	testutil.AssertJSONEqual(t, marshal(t, req.Content), `{"_jsns":"urn:zimbraMail","m":{
		"su":{"_content":"Hello"},
		"mp":[{"ct":"text/plain","content":{"_content":"Hi"}}]}}`)

	req.Content.SendUID = "3f2c9e1a-uid"
	testutil.AssertJSONEqual(t, marshal(t, req.Content), `{"_jsns":"urn:zimbraMail","suid":"3f2c9e1a-uid","m":{
		"su":{"_content":"Hello"},
		"mp":[{"ct":"text/plain","content":{"_content":"Hi"}}]}}`)
}
