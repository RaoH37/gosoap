package zmailbox

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestDebugTracesUseLoggerAndMaskCredentials(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	for name, opt := range map[string]ZMailboxOption{
		"password": WithPassword("p4ssw0rd"),
		"preauth":  WithPreauthKey("d0main-key"),
	} {
		t.Run(name, func(t *testing.T) {
			out.Reset()

			zm, srv := newTestMailbox(t, WithAccountByName("user@example.com"), opt, WithDebugMode(), WithLogger(logger))
			srv.Reply("AuthRequest", `{"authToken":[{"_content":"server-token"}],"lifetime":3600}`)

			if _, err := zm.AuthRequest(); err != nil {
				t.Fatalf("AuthRequest: %v", err)
			}

			trace := out.String()
			if !strings.Contains(trace, "request=AuthRequest") || !strings.Contains(trace, "user@example.com") {
				t.Errorf("unexpected trace:\n%s", trace)
			}

			for _, secret := range []string{"p4ssw0rd", "d0main-key", "server-token"} {
				if strings.Contains(trace, secret) {
					t.Errorf("trace leaks %q:\n%s", secret, trace)
				}
			}
		})
	}
}
