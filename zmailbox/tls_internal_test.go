package zmailbox

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithTLSConfigAndHTTPClient(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"Body":{"GetInfoResponse":{"name":"user@example.com"}}}`)
	}))
	t.Cleanup(srv.Close)

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	tests := map[string][]ZMailboxOption{
		"tls config":  {WithTLSConfig(&tls.Config{RootCAs: pool})},
		"http client": {WithTLSConfig(&tls.Config{}), WithHTTPClient(srv.Client())},
	}

	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			zm := New(srv.URL, append(opts, WithToken("token"))...)

			resp, err := zm.GetInfoRequest(nil, nil)
			if err != nil {
				t.Fatalf("GetInfoRequest: %v", err)
			}

			if resp.Content.Name != "user@example.com" {
				t.Errorf("unexpected response: %+v", resp.Content)
			}

			// BuildConnector keeps the settings.
			zm.BuildConnector()

			if _, err := zm.GetInfoRequest(nil, nil); err != nil {
				t.Fatalf("GetInfoRequest after BuildConnector: %v", err)
			}
		})
	}

	if _, err := New(srv.URL, WithToken("token")).GetInfoRequest(nil, nil); err == nil {
		t.Fatal("GetInfoRequest without the server CA should fail the verification")
	}
}
