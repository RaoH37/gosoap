package zimbraConnector_test

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// fakeProxy is a forward proxy: it answers plain HTTP requests itself with
// pong, and tunnels CONNECT requests to their target.
type fakeProxy struct {
	*httptest.Server

	mu    sync.Mutex
	hosts []string
	auths []string
}

func newFakeProxy(t *testing.T) *fakeProxy {
	t.Helper()

	p := &fakeProxy{}
	p.Server = httptest.NewServer(http.HandlerFunc(p.handle))
	t.Cleanup(p.Close)

	return p
}

func (p *fakeProxy) handle(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	p.hosts = append(p.hosts, r.Host)
	p.auths = append(p.auths, r.Header.Get("Proxy-Authorization"))
	p.mu.Unlock()

	if r.Method != http.MethodConnect {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, pong)

		return
	}

	target, err := net.Dial("tcp", r.Host)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.WriteHeader(http.StatusOK)

	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		_ = target.Close()
		return
	}

	go func() {
		_, _ = io.Copy(target, conn)
		_ = target.Close()
	}()

	go func() {
		_, _ = io.Copy(conn, target)
		_ = conn.Close()
	}()
}

// seen returns the hosts requested through the proxy and the
// Proxy-Authorization headers received.
func (p *fakeProxy) seen() ([]string, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	return append([]string(nil), p.hosts...), append([]string(nil), p.auths...)
}

func (p *fakeProxy) proxyURL(t *testing.T, userinfo *url.Userinfo) *url.URL {
	t.Helper()

	u, err := url.Parse(p.URL)
	if err != nil {
		t.Fatal(err)
	}

	u.User = userinfo

	return u
}

func TestSetProxyHTTP(t *testing.T) {
	proxy := newFakeProxy(t)

	var logs bytes.Buffer

	c := zimbraConnector.NewConnector("http://zimbra.invalid:7071/service/admin/soap", false, "", true, 5*time.Second)
	c.SetLogger(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	c.SetProxy(http.ProxyURL(proxy.proxyURL(t, url.UserPassword("user", "proxy-secret"))))

	if err := ping(c); err != nil {
		t.Fatalf("ping through the proxy: %v", err)
	}

	hosts, auths := proxy.seen()
	if len(hosts) != 1 || hosts[0] != "zimbra.invalid:7071" {
		t.Errorf("hosts requested through the proxy = %q", hosts)
	}

	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:proxy-secret"))
	if len(auths) != 1 || auths[0] != wantAuth {
		t.Errorf("Proxy-Authorization = %q, want %q", auths, wantAuth)
	}

	if strings.Contains(logs.String(), "proxy-secret") {
		t.Errorf("the proxy password is in the debug traces:\n%s", logs.String())
	}
}

// TestSetProxyHTTPS checks that HTTPS requests are tunneled with CONNECT,
// the TLS settings set with SetTLSConfig being kept.
func TestSetProxyHTTPS(t *testing.T) {
	srv, pool := newTLSServer(t, 0)
	proxy := newFakeProxy(t)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)
	c.SetProxy(http.ProxyURL(proxy.proxyURL(t, nil)))
	c.SetTLSConfig(&tls.Config{RootCAs: pool})

	if err := ping(c); err != nil {
		t.Fatalf("ping through the proxy: %v", err)
	}

	hosts, _ := proxy.seen()
	if want := strings.TrimPrefix(srv.URL, "https://"); len(hosts) != 1 || hosts[0] != want {
		t.Errorf("hosts requested through the proxy = %q, want [%q]", hosts, want)
	}
}

func TestNoProxy(t *testing.T) {
	srv, pool := newTLSServer(t, 0)
	proxy := newFakeProxy(t)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)
	c.SetTLSConfig(&tls.Config{RootCAs: pool})
	c.SetProxy(http.ProxyURL(proxy.proxyURL(t, nil)))
	c.SetProxy(zimbraConnector.NoProxy)

	if err := ping(c); err != nil {
		t.Fatalf("ping without proxy: %v", err)
	}

	if hosts, _ := proxy.seen(); len(hosts) != 0 {
		t.Errorf("hosts requested through the proxy = %q, want none", hosts)
	}
}
