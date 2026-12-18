package zmailbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

const restTestToken = "user-token-value"

// newRESTMailbox returns a client whose URL is the fake server, to which
// New appends /service/soap.
func newRESTMailbox(t *testing.T, opts ...ZMailboxOption) (*ZMailbox, *testutil.RESTServer) {
	t.Helper()

	srv := testutil.NewRESTServer(t)

	return New(srv.URL(), append([]ZMailboxOption{WithToken(restTestToken)}, opts...)...), srv
}

func TestGetMessageContent(t *testing.T) {
	zm, srv := newRESTMailbox(t)
	srv.Reply(http.MethodGet, "/service/home/~/", http.StatusOK, "From: a@example.com\r\nSubject: hi\r\n\r\nbody")

	content, err := zm.GetMessageContent("280")
	if err != nil {
		t.Fatalf("GetMessageContent: %v", err)
	}
	defer content.Close()

	raw, err := io.ReadAll(content)
	if err != nil || !strings.HasPrefix(string(raw), "From: a@example.com") {
		t.Fatalf("content = %q, %v", raw, err)
	}

	call := srv.LastCall(t)
	if call.Path != "/service/home/~/" || call.RawQuery != "id=280" {
		t.Errorf("request = %s?%s, want the server root, not /service/soap", call.Path, call.RawQuery)
	}

	if got := call.Header.Get("Cookie"); got != "ZM_AUTH_TOKEN="+restTestToken {
		t.Errorf("cookie = %q", got)
	}
}

func TestGetAttachment(t *testing.T) {
	zm, srv := newRESTMailbox(t)
	srv.Reply(http.MethodGet, "/service/home/~/", http.StatusOK, "attachment content")

	stream, err := zm.GetAttachment("280", "2.1")
	if err != nil {
		t.Fatalf("GetAttachment: %v", err)
	}
	defer stream.Close()

	if call := srv.LastCall(t); call.RawQuery != "id=280&part=2.1" {
		t.Errorf("query = %s", call.RawQuery)
	}

	if stream.ContentLength != int64(len("attachment content")) {
		t.Errorf("ContentLength = %d", stream.ContentLength)
	}
}

func TestGetMessageContentHTTPError(t *testing.T) {
	zm, srv := newRESTMailbox(t)
	srv.Reply(http.MethodGet, "/service/home/~/", http.StatusNotFound, "<html>no such item</html>")

	_, err := zm.GetMessageContent("999999999")

	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("error = %v, want an *HTTPError 404", err)
	}
}

func TestGetMessageContentIgnoresClientTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := newSlowServer(t, release)

	zm := New(srv, WithToken(restTestToken), WithTimeout(50*time.Millisecond))

	content, err := zm.GetMessageContent("280")
	if err != nil {
		t.Fatalf("GetMessageContent: %v", err)
	}
	defer content.Close()

	time.AfterFunc(200*time.Millisecond, func() { close(release) })

	if raw, err := io.ReadAll(content); err != nil || string(raw) != "beginend" {
		t.Fatalf("content = %q, %v", raw, err)
	}
}

func TestGetMessageContentUsesContext(t *testing.T) {
	srv := newSlowServer(t, make(chan struct{}))

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	content, err := New(srv, WithToken(restTestToken)).WithContext(ctx).GetMessageContent("280")
	if err != nil {
		t.Fatalf("GetMessageContent: %v", err)
	}
	defer content.Close()

	if _, err := io.ReadAll(content); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}

// newSlowServer starts a server sending "begin", then "end" once release is
// closed, and returns its URL.
func newSlowServer(t *testing.T, release <-chan struct{}) string {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/service/home/~/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "begin")
		w.(http.Flusher).Flush()

		select {
		case <-release:
			_, _ = io.WriteString(w, "end")
		case <-r.Context().Done():
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv.URL
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()

	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	return raw
}

func TestRESTDebugHidesToken(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	zm, srv := newRESTMailbox(t, WithDebugMode(), WithLogger(logger))
	srv.Reply(http.MethodGet, "/service/home/~/", http.StatusOK, "raw")

	content, err := zm.GetMessageContent("280")
	if err != nil {
		t.Fatalf("GetMessageContent: %v", err)
	}
	_ = content.Close()

	if trace := out.String(); !strings.Contains(trace, "rest stream") || strings.Contains(trace, restTestToken) {
		t.Errorf("unexpected trace:\n%s", trace)
	}
}

func TestUploadFile(t *testing.T) {
	zm, srv := newRESTMailbox(t)
	srv.Reply(http.MethodPost, "/service/upload", http.StatusOK,
		`200,'null',[{"aid":"667eba23-3ef1-40f9-aa41-a7e8756475af:ad8f92ed-e4eb-4cfc-989c-a344cebd6ff1","ct":"text/plain","filename":"résumé.txt","s":14}]`+"\n")

	aid, err := zm.UploadFile("résumé.txt", "text/plain", strings.NewReader("gosoap capture"))
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}

	if aid != "667eba23-3ef1-40f9-aa41-a7e8756475af:ad8f92ed-e4eb-4cfc-989c-a344cebd6ff1" {
		t.Errorf("aid = %q", aid)
	}

	call := srv.LastCall(t)
	if call.Path != "/service/upload" || call.RawQuery != "fmt=extended,raw" {
		t.Errorf("request = %s?%s", call.Path, call.RawQuery)
	}

	// Carbonio decodes a non-ASCII name only in the RFC 2231 form.
	if got := call.Header.Get("Content-Type"); got != "text/plain; name*=utf-8''r%C3%A9sum%C3%A9.txt" {
		t.Errorf("Content-Type = %q", got)
	}

	if got := call.Header.Get("Cookie"); got != "ZM_AUTH_TOKEN="+restTestToken {
		t.Errorf("cookie = %q", got)
	}

	if string(call.Body) != "gosoap capture" {
		t.Errorf("body = %q", call.Body)
	}

	// The upload id is then referenced by the message to send.
	msg := zimbraMail.MsgToSend{Attach: &zimbraMail.AttachmentsToSend{UploadIDs: aid}}
	testutil.AssertJSONEqual(t, mustMarshal(t, msg), `{"attach":{"aid":"`+aid+`"}}`)
}

func TestUploadFileDefaultsAndSeeker(t *testing.T) {
	zm, srv := newRESTMailbox(t)
	srv.Reply(http.MethodPost, "/service/upload", http.StatusOK, `200,'null',[{"aid":"a:1"}]`)

	path := filepath.Join(t.TempDir(), "file.bin")
	if err := os.WriteFile(path, []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	// Only what is left after the current offset is sent.
	if _, err := f.Seek(4, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	if _, err := zm.UploadFile("my file.bin", "", f); err != nil {
		t.Fatalf("UploadFile: %v", err)
	}

	call := srv.LastCall(t)
	if got := call.Header.Get("Content-Type"); got != `application/octet-stream; name="my file.bin"` {
		t.Errorf("Content-Type = %q", got)
	}

	if string(call.Body) != "456789" {
		t.Errorf("body = %q", call.Body)
	}
}

func TestUploadFileErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		reply      string
		wantStatus int
	}{
		{"not authenticated", "401,'null'\n", http.StatusUnauthorized},
		{"no file name", "204,'null'\n", http.StatusNoContent},
		{"too large", "413,'null'\n", http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			zm, srv := newRESTMailbox(t)
			srv.Reply(http.MethodPost, "/service/upload", http.StatusOK, tc.reply)

			_, err := zm.UploadFile("a.txt", "text/plain", strings.NewReader("x"))

			var httpErr *zimbraConnector.HTTPError
			if !errors.As(err, &httpErr) || httpErr.StatusCode != tc.wantStatus {
				t.Fatalf("error = %v, want an *HTTPError %d", err, tc.wantStatus)
			}
		})
	}
}

func TestParseUploadResponseInvalid(t *testing.T) {
	for _, raw := range []string{
		"",
		"<html>proxy error</html>",
		"200",
		"200,null",
		"200,'null'",
		"200,'null',[]",
		"200,'null',[{}]",
		"200,'null',not json",
	} {
		if _, err := parseUploadResponse([]byte(raw)); !errors.Is(err, ErrInvalidUploadResponse) {
			t.Errorf("parseUploadResponse(%q) error = %v, want ErrInvalidUploadResponse", raw, err)
		}
	}
}

func TestUploadFileInvalidContentType(t *testing.T) {
	zm, _ := newRESTMailbox(t)

	if _, err := zm.UploadFile("a.txt", "not a type;;", strings.NewReader("x")); err == nil {
		t.Fatal("an invalid content type was accepted")
	}
}
