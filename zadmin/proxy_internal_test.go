package zadmin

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
	proxy.Reply("NoOpRequest", `{}`)

	proxyURL, err := url.Parse(proxy.URL())
	if err != nil {
		t.Fatal(err)
	}

	zcs := NewZAdmin("http://zimbra.invalid:7071", "admin@example.com", "secret", WithProxy(http.ProxyURL(proxyURL)))

	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest through the proxy: %v", err)
	}

	// The connectors of target servers use the proxy too.
	if err := zcs.WithTargetServer("server-id").NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest on a target server through the proxy: %v", err)
	}

	if n := len(proxy.Calls()); n != 2 {
		t.Errorf("%d calls through the proxy, want 2", n)
	}
}
