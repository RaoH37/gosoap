package zmailbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/zimbraAccount"
)

func TestBuildUrl(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"mail.example.com", "https://mail.example.com/service/soap"},
		{"https://mail.example.com/", "https://mail.example.com/service/soap"},
		{"http://mail.example.com:8080", "http://mail.example.com:8080/service/soap"},
		{"https://mail.example.com/custom/path", "https://mail.example.com/custom/path"},
	}

	for _, tt := range tests {
		if got := buildUrl(tt.in); got != tt.want {
			t.Errorf("buildUrl(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func newTestMailbox(t *testing.T, body string) (*ZMailbox, <-chan string) {
	t.Helper()

	paths := make(chan string, 16)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		paths <- r.URL.Path

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	zm := NewZMailbox(srv.URL, false, "", "user@example.com", "secret", "", false, 0, "gosoap-test", 5*time.Second)

	return &zm, paths
}

func TestAuthRequestByPassword(t *testing.T) {
	zm, paths := newTestMailbox(t, `{"Body":{"AuthResponse":{"authToken":[{"_content":"abc"}],"lifetime":3600}}}`)

	resp, err := zm.AuthRequest()
	if err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	if len(resp.Content.TOKEN) != 1 || resp.Content.TOKEN[0].Content != "abc" {
		t.Errorf("unexpected token in response: %+v", resp.Content.TOKEN)
	}

	if got := <-paths; got != "/service/soap/AuthRequest" {
		t.Errorf("path = %q, want %q", got, "/service/soap/AuthRequest")
	}
}

func TestWithContextCanceled(t *testing.T) {
	zm, _ := newTestMailbox(t, `{"Body":{"GetInfoResponse":{"name":"user@example.com"}}}`)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := zm.WithContext(ctx).GetInfoRequest(nil, zimbraAccount.InfoSectionList{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetInfoRequest error = %v, want context.Canceled", err)
	}

	// The original client must not be affected by the copy's context.
	resp, err := zm.GetInfoRequest(nil, zimbraAccount.InfoSectionList{})
	if err != nil {
		t.Fatalf("GetInfoRequest on original client: %v", err)
	}

	if resp.Content.Name != "user@example.com" {
		t.Errorf("name = %q, want %q", resp.Content.Name, "user@example.com")
	}
}
