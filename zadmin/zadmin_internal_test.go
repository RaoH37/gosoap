package zadmin

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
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

// newTestAdmin returns a client talking to a fake server.
func newTestAdmin(t *testing.T) (*ZAdmin, *testutil.Server) {
	t.Helper()

	srv := testutil.NewServer(t)

	return NewZAdmin(srv.URL(), "admin@example.com", "secret"), srv
}

func TestAuthRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("AuthRequest", `{"authToken":[{"_content":"abc"}],"lifetime":3600}`)

	resp, err := zcs.AuthRequest()
	if err != nil {
		t.Fatalf("AuthRequest: %v", err)
	}

	if len(resp.Content.TOKEN) != 1 || resp.Content.TOKEN[0].Content != "abc" {
		t.Errorf("unexpected token in response: %+v", resp.Content.TOKEN)
	}

	call := srv.LastCall(t)

	if call.Path != "/service/admin/soap/AuthRequest" {
		t.Errorf("path = %q, want %q", call.Path, "/service/admin/soap/AuthRequest")
	}

	call.AssertBody(t, `{"_jsns":"urn:zimbraAdmin","name":"admin@example.com","password":"secret"}`)
}

func TestFaultIsReturned(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.ReplyFault("GetAccountRequest", "account.NO_SUCH_ACCOUNT", "no such account: foo@example.com")

	_, err := zcs.GetAccountRequest("", "foo@example.com", nil, false)

	if !zimbraConnector.IsFault(err, "account.NO_SUCH_ACCOUNT") {
		t.Fatalf("error = %v, want a account.NO_SUCH_ACCOUNT fault", err)
	}
}

func TestWithContextCanceled(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("NoOpRequest", `{}`)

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
	zcs, srv := newTestAdmin(t)
	srv.Reply("NoOpRequest", `{}`)

	zcs.SetToken("token-value")

	if err := zcs.WithContext(context.Background()).NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	testutil.AssertJSONEqual(t, srv.LastCall(t).Header,
		`{"_jsns":"urn:zimbra","authToken":"token-value","userAgent":{"name":"gosoap"}}`)
}

func TestCopyCosRequestDecodesResponse(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CopyCosRequest", `{"_jsns":"urn:zimbraAdmin","cos":[{"id":"cos-id","name":"copy"}]}`)

	resp, err := zcs.CopyCosRequest("", "default", "copy")
	if err != nil {
		t.Fatalf("CopyCosRequest: %v", err)
	}

	if len(resp.Content.Cos) != 1 || resp.Content.Cos[0].Name != "copy" {
		t.Errorf("unexpected CopyCosResponse: %+v", resp.Content)
	}
}

func TestSetTokenOnCopyIsShared(t *testing.T) {
	zcs, _ := newTestAdmin(t)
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
	zcs, srv := newTestAdmin(t)
	srv.Reply("NoOpRequest", `{}`)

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

func TestWithMaxResponseSize(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.Reply("NoOpRequest", `{"padding":"`+strings.Repeat("x", 2048)+`"}`)

	zcs := NewZAdmin(srv.URL(), "admin@example.com", "secret", WithMaxResponseSize(1024))

	if err := zcs.NoOpRequest(); !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
		t.Errorf("NoOpRequest error = %v, want ErrResponseTooLarge", err)
	}

	// A copy targeting another server keeps the limit.
	if err := zcs.WithTargetServer("server-id").NoOpRequest(); !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
		t.Errorf("NoOpRequest on a target server error = %v, want ErrResponseTooLarge", err)
	}

	if err := NewZAdmin(srv.URL(), "admin@example.com", "secret").NoOpRequest(); err != nil {
		t.Errorf("NoOpRequest without limit: %v", err)
	}
}
