package zadmin

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTLSServer starts a TLS server answering every SOAP call with an empty
// body, and returns it with a certificate pool trusting it.
func newTLSServer(t *testing.T) (*httptest.Server, *x509.CertPool) {
	t.Helper()

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"Body":{}}`)
	}))
	t.Cleanup(srv.Close)

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	return srv, pool
}

func TestWithTLSConfig(t *testing.T) {
	srv, pool := newTLSServer(t)

	if err := NewZAdmin(srv.URL, "admin@example.com", "secret").NoOpRequest(); err == nil {
		t.Fatal("NoOpRequest without the server CA should fail the verification")
	}

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret", WithTLSConfig(&tls.Config{RootCAs: pool}))

	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest with the server CA: %v", err)
	}

	if err := zcs.WithTargetServer("server-id").NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest on a target server: %v", err)
	}

	// WithTLSConfig takes precedence over WithInsecureMode.
	zcs = NewZAdmin(srv.URL, "admin@example.com", "secret", WithInsecureMode(), WithTLSConfig(&tls.Config{}))

	if err := zcs.NoOpRequest(); err == nil {
		t.Fatal("WithTLSConfig should take precedence over WithInsecureMode")
	}
}

func TestWithHTTPClient(t *testing.T) {
	srv, _ := newTLSServer(t)

	// WithHTTPClient takes precedence over WithTLSConfig.
	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret",
		WithTLSConfig(&tls.Config{}), WithHTTPClient(srv.Client()))

	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	if err := zcs.WithTargetServer("server-id").NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest on a target server: %v", err)
	}
}
