package zimbraConnector_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// AuthRequest mimics an admin AuthRequest carrying a password.
type AuthRequest struct {
	Content struct {
		Urn      string `json:"_jsns"`
		Name     string `json:"name"`
		Password string `json:"password"`
	} `json:"AuthRequest"`
}

type AuthResponse struct {
	Content struct {
		Token []struct {
			Content string `json:"_content"`
		} `json:"authToken"`
	} `json:"AuthResponse"`
}

// syncBuffer is a bytes.Buffer safe for concurrent writes.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

// newDebugConnector returns a connector in debug mode whose traces are kept
// in the returned buffer, one JSON record per line.
func newDebugConnector(t *testing.T, url string, level slog.Level) (*zimbraConnector.Connector, *syncBuffer) {
	t.Helper()

	out := &syncBuffer{}
	c := zimbraConnector.NewConnector(url, false, "", true, 5*time.Second)
	c.SetLogger(slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: level})))

	return c, out
}

// records decodes the traces written by a JSON slog handler.
func records(t *testing.T, out *syncBuffer) []map[string]any {
	t.Helper()

	var recs []map[string]any

	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}

		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("invalid trace %q: %v", line, err)
		}

		recs = append(recs, rec)
	}

	return recs
}

func TestDebugTracesMaskSecrets(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK,
		`{"Body":{"AuthResponse":{"authToken":[{"_content":"server-token"}],"lifetime":3600}}}`)

	c, out := newDebugConnector(t, srv.URL, slog.LevelDebug)
	c.SetHeaderContext("header-token", "", nil)

	req := &AuthRequest{}
	req.Content.Urn = "urn:zimbraAdmin"
	req.Content.Name = "admin@example.com"
	req.Content.Password = "p4ssw0rd"

	var resp AuthResponse
	if err := c.Invoke(req, &resp); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	if len(resp.Content.Token) != 1 || resp.Content.Token[0].Content != "server-token" {
		t.Errorf("response not decoded: %+v", resp)
	}

	trace := out.String()
	for _, secret := range []string{"p4ssw0rd", "header-token", "server-token"} {
		if strings.Contains(trace, secret) {
			t.Errorf("trace leaks %q:\n%s", secret, trace)
		}
	}

	recs := records(t, out)
	if len(recs) != 2 {
		t.Fatalf("got %d traces, want 2:\n%s", len(recs), trace)
	}

	for i, want := range []string{"soap request", "soap response"} {
		if recs[i]["msg"] != want || recs[i]["level"] != "DEBUG" || recs[i]["request"] != "AuthRequest" {
			t.Errorf("trace %d = %v, want a DEBUG %q for AuthRequest", i, recs[i], want)
		}
	}

	if body, _ := recs[0]["body"].(string); !strings.Contains(body, `"name":"admin@example.com"`) {
		t.Errorf("request trace lacks the login: %s", body)
	}
}

func TestDebugTracesFault(t *testing.T) {
	srv, _ := newServer(t, http.StatusInternalServerError,
		`{"Body":{"Fault":{"Reason":{"Text":"authentication failed"},"Detail":{"Error":{"Code":"account.AUTH_FAILED"}}}}}`)

	c, out := newDebugConnector(t, srv.URL, slog.LevelDebug)

	req := &AuthRequest{}
	req.Content.Password = "p4ssw0rd"

	if err := c.Invoke(req, nil); err == nil {
		t.Fatal("expected a fault")
	}

	recs := records(t, out)
	if len(recs) != 2 || recs[1]["msg"] != "soap fault" || recs[1]["status"] != float64(500) {
		t.Fatalf("unexpected traces: %v", recs)
	}

	if body, _ := recs[1]["body"].(string); !strings.Contains(body, "account.AUTH_FAILED") {
		t.Errorf("fault trace lacks the code: %s", body)
	}

	if strings.Contains(out.String(), "p4ssw0rd") {
		t.Errorf("trace leaks the password:\n%s", out.String())
	}
}

func TestDebugTracesDisabled(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK, `{"Body":{"PingResponse":{"value":"pong"}}}`)

	t.Run("debug off", func(t *testing.T) {
		c, out := newDebugConnector(t, srv.URL, slog.LevelDebug)
		c.Debug = false

		var resp PingResponse
		if err := c.Invoke(newRequest(), &resp); err != nil {
			t.Fatalf("Invoke: %v", err)
		}

		if out.String() != "" {
			t.Errorf("unexpected traces:\n%s", out)
		}
	})

	t.Run("logger above debug", func(t *testing.T) {
		c, out := newDebugConnector(t, srv.URL, slog.LevelInfo)

		var resp PingResponse
		if err := c.Invoke(newRequest(), &resp); err != nil {
			t.Fatalf("Invoke: %v", err)
		}

		if resp.Content.Value != "pong" {
			t.Errorf("response not decoded: %+v", resp)
		}

		if out.String() != "" {
			t.Errorf("unexpected traces:\n%s", out)
		}
	})
}
