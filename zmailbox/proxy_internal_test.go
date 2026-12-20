package zmailbox

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
)

func TestWithProxy(t *testing.T) {
	// The fake server plays the proxy: plain HTTP requests are sent to it with
	// the absolute URL of the target.
	proxy := testutil.NewServer(t)
	proxy.Reply("GetInfoRequest", `{"name":"user@example.com"}`)

	proxyURL, err := url.Parse(proxy.URL())
	if err != nil {
		t.Fatal(err)
	}

	zm := New("http://mail.invalid", WithProxy(http.ProxyURL(proxyURL)), WithToken("token"))

	resp, err := zm.GetInfoRequest(nil, nil)
	if err != nil {
		t.Fatalf("GetInfoRequest through the proxy: %v", err)
	}

	if resp.Content.Name != "user@example.com" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}

	// BuildConnector keeps the proxy.
	zm.BuildConnector()

	if _, err := zm.GetInfoRequest(nil, nil); err != nil {
		t.Fatalf("GetInfoRequest after BuildConnector: %v", err)
	}
}
