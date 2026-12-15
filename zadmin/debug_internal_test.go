package zadmin

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
)

// lockedBuffer is a bytes.Buffer safe for concurrent writes.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

func TestDebugTracesUseLoggerAndMaskCredentials(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.Reply("AuthRequest", `{"authToken":[{"_content":"server-token"}],"lifetime":3600}`)
	srv.Reply("NoOpRequest", `{}`)

	out := &lockedBuffer{}
	logger := slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	zcs := NewZAdmin(srv.URL(), "admin@example.com", "p4ssw0rd", WithDebugMode(), WithLogger(logger))

	resp, err := zcs.AuthRequest()
	if err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	zcs.SetToken(resp.Content.TOKEN[0].Content)

	// A copy targeting another server must trace on the same logger.
	if err := zcs.WithTargetServer("server-id").NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	trace := out.String()

	for _, want := range []string{"request=AuthRequest", "request=NoOpRequest", "admin@example.com"} {
		if !strings.Contains(trace, want) {
			t.Errorf("trace lacks %q:\n%s", want, trace)
		}
	}

	for _, secret := range []string{"p4ssw0rd", "server-token"} {
		if strings.Contains(trace, secret) {
			t.Errorf("trace leaks %q:\n%s", secret, trace)
		}
	}
}

func TestNoTracesWithoutDebugMode(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.Reply("NoOpRequest", `{}`)

	out := &lockedBuffer{}
	logger := slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	zcs := NewZAdmin(srv.URL(), "admin@example.com", "p4ssw0rd", WithLogger(logger))
	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	if out.String() != "" {
		t.Errorf("unexpected traces:\n%s", out)
	}
}
