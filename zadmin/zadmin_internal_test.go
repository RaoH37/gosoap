package zadmin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestBuildUrl(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"mail.example.com", "https://mail.example.com:7071/service/admin/soap"},
		{"https://mail.example.com", "https://mail.example.com:7071/service/admin/soap"},
		{"https://mail.example.com/", "https://mail.example.com:7071/service/admin/soap"},
		{"https://mail.example.com:9071", "https://mail.example.com:9071/service/admin/soap"},
		{"http://mail.example.com:7071/custom/path", "http://mail.example.com:7071/custom/path"},
	}

	for _, tt := range tests {
		if got := buildUrl(tt.in); got != tt.want {
			t.Errorf("buildUrl(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// fakeServer answers every SOAP call with body and records the requested paths.
func fakeServer(t *testing.T, body string) (*httptest.Server, <-chan string) {
	t.Helper()

	paths := make(chan string, 16)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		paths <- r.URL.Path

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	return srv, paths
}

func TestAuthRequest(t *testing.T) {
	srv, paths := fakeServer(t, `{"Body":{"AuthResponse":{"authToken":[{"_content":"abc"}],"lifetime":3600}}}`)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")

	resp, err := zcs.AuthRequest()
	if err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	if len(resp.Content.TOKEN) != 1 || resp.Content.TOKEN[0].Content != "abc" {
		t.Errorf("unexpected token in response: %+v", resp.Content.TOKEN)
	}

	if got := <-paths; got != "/service/admin/soap/AuthRequest" {
		t.Errorf("path = %q, want %q", got, "/service/admin/soap/AuthRequest")
	}
}

func TestWithContextCanceled(t *testing.T) {
	srv, _ := fakeServer(t, `{"Body":{}}`)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := zcs.WithContext(ctx).NoOpRequest(); !errors.Is(err, context.Canceled) {
		t.Fatalf("NoOpRequest error = %v, want context.Canceled", err)
	}

	// The original client must not be affected by the copy's context.
	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest on original client: %v", err)
	}
}

func TestWithContextSharesAuthentication(t *testing.T) {
	headers := make(chan json.RawMessage, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var env struct {
			Header json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
			t.Errorf("decode request: %v", err)
		}
		headers <- env.Header

		_, _ = io.WriteString(w, `{"Body":{}}`)
	}))
	t.Cleanup(srv.Close)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")
	zcs.SetToken("token-value")

	if err := zcs.WithContext(context.Background()).NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	var header struct {
		Context struct {
			Token string `json:"authToken"`
		} `json:"context"`
	}
	if err := json.Unmarshal(<-headers, &header); err != nil {
		t.Fatalf("decode header: %v", err)
	}

	if header.Context.Token != "token-value" {
		t.Errorf("authToken = %q, want %q", header.Context.Token, "token-value")
	}
}

func TestCopyCosRequestDecodesResponse(t *testing.T) {
	srv, _ := fakeServer(t, `{"Body":{"CopyCosResponse":{"_jsns":"urn:zimbraAdmin","cos":[{"id":"cos-id","name":"copy"}]}}}`)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")

	resp, err := zcs.CopyCosRequest("", "default", "copy")
	if err != nil {
		t.Fatalf("CopyCosRequest: %v", err)
	}

	if len(resp.Content.Cos) != 1 || resp.Content.Cos[0].Name != "copy" {
		t.Errorf("unexpected CopyCosResponse: %+v", resp.Content)
	}
}

func TestSetTokenOnCopyIsShared(t *testing.T) {
	srv, _ := fakeServer(t, `{"Body":{}}`)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")
	zcs.WithContext(context.Background()).SetToken("shared-token")

	if got := zcs.GetToken(); got != "shared-token" {
		t.Errorf("GetToken() = %q, want %q", got, "shared-token")
	}

	if token := zcs.GetParsedToken(); token == nil || token.String() != "shared-token" {
		t.Errorf("GetParsedToken() = %v, want %q", token, "shared-token")
	}
}

// TestConcurrentUse is meant to be run with -race.
func TestConcurrentUse(t *testing.T) {
	// The capture channel is buffered enough for the 8 requests below.
	srv, _ := fakeServer(t, `{"Body":{}}`)

	zcs := NewZAdmin(srv.URL, "admin@example.com", "secret")

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(4)

		go func() { defer wg.Done(); zcs.SetToken("token") }()
		go func() { defer wg.Done(); _ = zcs.GetToken() }()
		go func() { defer wg.Done(); zcs.setServerId("server") }()
		go func() {
			defer wg.Done()
			if err := zcs.WithContext(context.Background()).NoOpRequest(); err != nil {
				t.Errorf("NoOpRequest: %v", err)
			}
		}()
	}

	wg.Wait()
}
