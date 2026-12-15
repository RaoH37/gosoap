package zimbraConnector_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// newTLSServer starts a TLS server answering pong after delay, and returns it
// with a certificate pool trusting it.
func newTLSServer(t *testing.T, delay time.Duration) (*httptest.Server, *x509.CertPool) {
	t.Helper()

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		time.Sleep(delay)
		_, _ = io.WriteString(w, pong)
	}))
	t.Cleanup(srv.Close)

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	return srv, pool
}

func ping(c *zimbraConnector.Connector) error {
	var resp PingResponse
	if err := c.Invoke(newRequest(), &resp); err != nil {
		return err
	}

	if resp.Content.Value != "pong" {
		return errors.New("unexpected response")
	}

	return nil
}

func TestTLSVerifiedByDefault(t *testing.T) {
	srv, _ := newTLSServer(t, 0)

	var certErr *tls.CertificateVerificationError
	if err := ping(zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)); !errors.As(err, &certErr) {
		t.Fatalf("error = %v, want a certificate verification error", err)
	}
}

func TestSetTLSConfig(t *testing.T) {
	srv, pool := newTLSServer(t, 0)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)
	config := &tls.Config{RootCAs: pool}
	c.SetTLSConfig(config)

	// The config is copied: later changes do not affect the connector.
	config.RootCAs = x509.NewCertPool()

	if err := ping(c); err != nil {
		t.Fatalf("ping with the server CA: %v", err)
	}

	c.SetTLSConfig(nil)

	if err := ping(c); err == nil {
		t.Fatal("ping after SetTLSConfig(nil) should fail the verification")
	}
}

func TestSetTLSConfigOverridesInsecure(t *testing.T) {
	srv, _ := newTLSServer(t, 0)

	c := zimbraConnector.NewConnector(srv.URL, true, "", false, 5*time.Second)
	if err := ping(c); err != nil {
		t.Fatalf("insecure ping: %v", err)
	}

	c.SetTLSConfig(&tls.Config{})
	if err := ping(c); err == nil {
		t.Fatal("SetTLSConfig should restore the certificate verification")
	}

	c.SetTLSConfig(nil)
	if err := ping(c); err != nil {
		t.Fatalf("SetTLSConfig(nil) should restore the insecure mode: %v", err)
	}
}

func TestSetHTTPClient(t *testing.T) {
	srv, _ := newTLSServer(t, 0)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)
	c.SetHTTPClient(srv.Client())

	if err := ping(c); err != nil {
		t.Fatalf("ping with the server client: %v", err)
	}

	c.SetHTTPClient(nil)

	if err := ping(c); err == nil {
		t.Fatal("ping after SetHTTPClient(nil) should fail the verification")
	}
}

func TestSetHTTPClientKeepsConnectorTimeout(t *testing.T) {
	srv, _ := newTLSServer(t, 500*time.Millisecond)

	httpClient := srv.Client()
	httpClient.Timeout = 0

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 50*time.Millisecond)
	c.SetHTTPClient(httpClient)

	if err := ping(c); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want the connector timeout", err)
	}
}
