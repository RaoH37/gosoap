package zmailbox

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraAccount"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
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

// newTestMailbox returns a client talking to a fake server.
func newTestMailbox(t *testing.T, opts ...ZMailboxOption) (*ZMailbox, *testutil.Server) {
	t.Helper()

	srv := testutil.NewServer(t)

	return New(srv.URL(), opts...), srv
}

func TestNewDefaults(t *testing.T) {
	zm := New("mail.example.com")

	if zm.url != "https://mail.example.com/service/soap" {
		t.Errorf("url = %q", zm.url)
	}

	if zm.UserAgent != "gosoap" || zm.Timeout != 30*time.Second || zm.RetryWaitingDuration != 5*time.Second {
		t.Errorf("unexpected defaults: ua=%q timeout=%v retry=%v", zm.UserAgent, zm.Timeout, zm.RetryWaitingDuration)
	}

	if zm.GetToken() != "" {
		t.Errorf("a new client should have no token, got %q", zm.GetToken())
	}
}

func TestNewOptions(t *testing.T) {
	zm := New("mail.example.com",
		WithInsecureMode(),
		WithDebugMode(),
		WithRetryWaitingDuration(time.Second),
		WithUserAgent("my-agent"),
		WithTimeout(time.Minute),
		WithAccountByName("user@example.com"),
		WithAccountById("zimbra-id"),
		WithPassword("secret"),
		WithPreauthKey("key"),
	)

	if !zm.insecure || !zm.Debug || zm.RetryWaitingDuration != time.Second || zm.UserAgent != "my-agent" ||
		zm.Timeout != time.Minute || zm.name != "user@example.com" || zm.id != "zimbra-id" ||
		zm.password != "secret" || zm.domainKey != "key" {
		t.Errorf("options not applied: %+v", zm)
	}
}

func TestNewWithTokenSendsIt(t *testing.T) {
	zm, srv := newTestMailbox(t, WithToken("delegated-token"))
	srv.Reply("GetInfoRequest", `{"name":"user@example.com"}`)

	if got := zm.GetToken(); got != "delegated-token" {
		t.Errorf("GetToken() = %q, want %q", got, "delegated-token")
	}

	if _, err := zm.GetInfoRequest(nil, zimbraAccount.InfoSectionList{}); err != nil {
		t.Fatalf("GetInfoRequest: %v", err)
	}

	testutil.AssertJSONEqual(t, srv.LastCall(t).Header,
		`{"_jsns":"urn:zimbra","authToken":"delegated-token","userAgent":{"name":"gosoap"}}`)
}

func TestAuthRequestByPassword(t *testing.T) {
	zm, srv := newTestMailbox(t, WithAccountByName("user@example.com"), WithPassword("secret"))
	srv.Reply("AuthRequest", `{"authToken":[{"_content":"abc"}],"lifetime":3600}`)

	resp, err := zm.AuthRequest()
	if err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	if len(resp.Content.TOKEN) != 1 || resp.Content.TOKEN[0].Content != "abc" {
		t.Errorf("unexpected token in response: %+v", resp.Content.TOKEN)
	}

	call := srv.LastCall(t)

	if call.Path != "/service/soap/AuthRequest" {
		t.Errorf("path = %q, want %q", call.Path, "/service/soap/AuthRequest")
	}

	if !strings.Contains(string(call.Body), `"secret"`) {
		t.Errorf("password not sent: %s", call.Body)
	}
}

func TestAuthRequestByPreauth(t *testing.T) {
	zm, srv := newTestMailbox(t, WithAccountByName("user@example.com"), WithPreauthKey("domain-key"))
	srv.Reply("AuthRequest", `{"authToken":[{"_content":"abc"}],"lifetime":3600}`)

	if _, err := zm.AuthRequest(); err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	if !strings.Contains(string(srv.LastCall(t).Body), `"preauth"`) {
		t.Errorf("preauth not sent: %s", srv.LastCall(t).Body)
	}
}

func TestAuthRequestWithoutCredentials(t *testing.T) {
	zm, srv := newTestMailbox(t, WithAccountByName("user@example.com"))

	if _, err := zm.AuthRequest(); !errors.Is(err, ErrNoCredentials) {
		t.Fatalf("AuthRequest error = %v, want ErrNoCredentials", err)
	}

	if calls := srv.Calls(); len(calls) != 0 {
		t.Errorf("no request should be sent, got %d", len(calls))
	}
}

func TestDeprecatedConstructor(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.Reply("AuthRequest", `{"authToken":[{"_content":"abc"}],"lifetime":3600}`)

	zm := NewZMailbox(srv.URL(), false, "", "user@example.com", "secret", "", false, 0, "gosoap-test", 5*time.Second)

	if _, err := zm.AuthRequest(); err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}
}

func TestWithContextCanceled(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetInfoRequest", `{"name":"user@example.com"}`)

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

func TestBuildConnectorKeepsToken(t *testing.T) {
	zm, _ := newTestMailbox(t, WithToken("kept-token"))

	zm.BuildConnector()

	if got := zm.GetToken(); got != "kept-token" {
		t.Errorf("GetToken() after BuildConnector = %q, want %q", got, "kept-token")
	}
}

// TestConcurrentUse is meant to be run with -race.
func TestConcurrentUse(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetInfoRequest", `{}`)

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(4)

		go func() { defer wg.Done(); zm.SetToken("token") }()
		go func() { defer wg.Done(); _ = zm.IsTokenValid() }()
		go func() { defer wg.Done(); _ = zm.GetParsedToken() }()
		go func() {
			defer wg.Done()
			if _, err := zm.WithContext(context.Background()).GetInfoRequest(nil, zimbraAccount.InfoSectionList{}); err != nil {
				t.Errorf("GetInfoRequest: %v", err)
			}
		}()
	}

	wg.Wait()
}

func TestWithMaxResponseSize(t *testing.T) {
	zm, srv := newTestMailbox(t, WithToken("token"), WithMaxResponseSize(1024))
	srv.Reply("GetInfoRequest", `{"name":"`+strings.Repeat("x", 2048)+`"}`)

	if _, err := zm.GetInfoRequest(nil, nil); !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
		t.Errorf("GetInfoRequest error = %v, want ErrResponseTooLarge", err)
	}

	// BuildConnector keeps the limit.
	zm.BuildConnector()

	if _, err := zm.GetInfoRequest(nil, nil); !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
		t.Errorf("GetInfoRequest after BuildConnector error = %v, want ErrResponseTooLarge", err)
	}
}
