package testutil_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
)

func post(t *testing.T, url string, body string) *http.Response {
	t.Helper()

	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

func TestServerRecordsCalls(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.Reply("PingRequest", `{"value":"pong"}`)

	resp := post(t, srv.URL()+"/service/admin/soap/PingRequest",
		`{"Header":{"context":{"authToken":"tok"}},"Body":{"PingRequest":{"_jsns":"urn:zimbraAdmin"}}}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	call := srv.LastCall(t)

	if call.Name != "PingRequest" {
		t.Errorf("Name = %q, want PingRequest", call.Name)
	}

	call.AssertBody(t, `{"_jsns":"urn:zimbraAdmin"}`)
	testutil.AssertJSONEqual(t, call.Header, `{"authToken":"tok"}`)
}

func TestFaultBody(t *testing.T) {
	testutil.AssertJSONEqual(t, []byte(testutil.FaultBody("account.NO_SUCH_ACCOUNT", "no such account")),
		`{"Body":{"Fault":{"Code":{"Value":"soap:Sender"},"Reason":{"Text":"no such account"},`+
			`"Detail":{"Error":{"Code":"account.NO_SUCH_ACCOUNT","_jsns":"urn:zimbra"}}}}}`)
}
