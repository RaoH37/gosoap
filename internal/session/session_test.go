package session_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/session"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

type NoOpRequest struct {
	Content struct{} `json:"NoOpRequest"`
}

// headerServer returns a connector whose requests send their SOAP header on
// the returned channel.
func headerServer(t *testing.T) (*zimbraConnector.Connector, <-chan zimbraConnector.HeaderContext) {
	t.Helper()

	headers := make(chan zimbraConnector.HeaderContext, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var env struct {
			Header struct {
				Context zimbraConnector.HeaderContext `json:"context"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
			t.Errorf("decode request: %v", err)
		}
		headers <- env.Header.Context

		_, _ = io.WriteString(w, `{"Body":{}}`)
	}))
	t.Cleanup(srv.Close)

	return zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second), headers
}

func TestSessionRefreshesHeader(t *testing.T) {
	c, headers := headerServer(t)
	s := session.New(c, "server-1")

	var mirrored *zimbraCommon.Token
	s.SetToken("raw-token", func(token *zimbraCommon.Token) { mirrored = token })

	if mirrored == nil || mirrored.String() != "raw-token" {
		t.Fatalf("onUpdate received %v, want the parsed token", mirrored)
	}

	by := zimbraCommon.NewByIdOrNameNode("", "user@example.com")
	s.SetAccount(&by)
	s.SetServerID("server-2")

	if err := c.Invoke(&NoOpRequest{}, nil); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	header := <-headers

	if header.Token != "raw-token" {
		t.Errorf("authToken = %q, want %q", header.Token, "raw-token")
	}

	if header.ServerID != "server-2" {
		t.Errorf("targetServer = %q, want %q", header.ServerID, "server-2")
	}

	if header.Account == nil {
		t.Error("account context is missing")
	}

	if got := s.RawToken(); got != "raw-token" {
		t.Errorf("RawToken() = %q, want %q", got, "raw-token")
	}

	if got := s.ServerID(); got != "server-2" {
		t.Errorf("ServerID() = %q, want %q", got, "server-2")
	}
}

func TestSessionEmpty(t *testing.T) {
	c, _ := headerServer(t)
	s := session.New(c, "")

	if s.Token() != nil || s.RawToken() != "" {
		t.Errorf("new session should have no token, got %q", s.RawToken())
	}
}

// TestSessionConcurrentAccess is meant to be run with -race.
func TestSessionConcurrentAccess(t *testing.T) {
	c, _ := headerServer(t)
	s := session.New(c, "")

	var wg sync.WaitGroup

	for i := 0; i < 16; i++ {
		wg.Add(4)

		go func() { defer wg.Done(); s.SetToken("token", nil) }()
		go func() { defer wg.Done(); _ = s.RawToken() }()
		go func() { defer wg.Done(); s.SetServerID("server") }()
		go func() { defer wg.Done(); _ = s.ServerID() }()
	}

	wg.Wait()
}
