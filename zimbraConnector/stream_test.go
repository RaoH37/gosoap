package zimbraConnector_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// newChunkServer starts a server writing first, then waiting for release to
// be closed (or the request to be canceled) before writing second.
func newChunkServer(t *testing.T, first string, second string, release <-chan struct{}) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, first)
		w.(http.Flusher).Flush()

		select {
		case <-release:
		case <-r.Context().Done():
			return
		}

		_, _ = io.WriteString(w, second)
	}))
	t.Cleanup(srv.Close)

	return srv
}

func TestOpenRESTStreamsBody(t *testing.T) {
	release := make(chan struct{})
	srv := newChunkServer(t, "first chunk;", "second chunk", release)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/file"})
	if err != nil {
		t.Fatalf("OpenREST: %v", err)
	}
	defer stream.Close()

	// The server is still blocked: this read only succeeds if the body is
	// handed over as it arrives, not buffered until its end.
	first := make([]byte, len("first chunk;"))
	read := make(chan error, 1)
	go func() {
		_, err := io.ReadFull(stream, first)
		read <- err
	}()

	select {
	case err := <-read:
		if err != nil || string(first) != "first chunk;" {
			t.Fatalf("first chunk = %q, %v", first, err)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("the first chunk was not delivered before the end of the body: the body is buffered")
	}

	close(release)

	rest, err := io.ReadAll(stream)
	if err != nil || string(rest) != "second chunk" {
		t.Fatalf("rest = %q, %v", rest, err)
	}

	if stream.StatusCode != http.StatusOK || stream.ContentType != "text/plain" {
		t.Errorf("unexpected stream metadata: %+v", stream)
	}
}

func TestOpenRESTIgnoresConnectorTimeoutAndSizeLimit(t *testing.T) {
	release := make(chan struct{})
	srv := newChunkServer(t, "0123456789", "abcdefghij", release)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 50*time.Millisecond)
	c.SetMaxResponseSize(5)

	stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/file"})
	if err != nil {
		t.Fatalf("OpenREST: %v", err)
	}
	defer stream.Close()

	// Outlive the connector timeout in the middle of the body.
	time.AfterFunc(200*time.Millisecond, func() { close(release) })

	body, err := io.ReadAll(stream)
	if err != nil || string(body) != "0123456789abcdefghij" {
		t.Fatalf("body = %q, %v", body, err)
	}
}

func TestOpenRESTContextCancel(t *testing.T) {
	srv := newChunkServer(t, "first", "never sent", make(chan struct{}))

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := c.OpenREST(ctx, zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/file"})
	if err != nil {
		t.Fatalf("OpenREST: %v", err)
	}
	defer stream.Close()

	time.AfterFunc(50*time.Millisecond, cancel)

	if _, err := io.ReadAll(stream); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestOpenRESTHTTPError(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/file", http.StatusNotFound, "<html>"+strings.Repeat("x", 4000)+"</html>")

	c := zimbraConnector.NewConnector(srv.URL(), false, "", false, 5*time.Second)

	stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/file"})
	if stream != nil {
		t.Fatal("a stream was returned on error")
	}

	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("error = %v, want an *HTTPError 404", err)
	}

	if len(httpErr.Body) > 512 || !strings.HasPrefix(httpErr.Body, "<html>") {
		t.Errorf("unexpected error body (%d bytes): %.40q", len(httpErr.Body), httpErr.Body)
	}
}

func TestOpenRESTFromServerRoot(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/service/home/~/", http.StatusOK, "raw")
	srv.Reply(http.MethodGet, "/service/soap/relative", http.StatusOK, "raw")

	c := zimbraConnector.NewConnector(srv.URL()+"/service/soap", false, "", false, 5*time.Second)

	stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{
		Method:         http.MethodGet,
		Path:           "/service/home/~/?id=280&part=2",
		FromServerRoot: true,
	})
	if err != nil {
		t.Fatalf("OpenREST from root: %v", err)
	}
	_ = stream.Close()

	if call := srv.LastCall(t); call.Path != "/service/home/~/" || call.RawQuery != "id=280&part=2" {
		t.Errorf("request = %s?%s", call.Path, call.RawQuery)
	}

	// Without FromServerRoot, the path stays relative to the connector URL.
	stream, err = c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/relative"})
	if err != nil {
		t.Fatalf("OpenREST relative: %v", err)
	}
	_ = stream.Close()

	if call := srv.LastCall(t); call.Path != "/service/soap/relative" {
		t.Errorf("relative request path = %s", call.Path)
	}
}

func TestInvokeRESTFromServerRoot(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/root/path", http.StatusOK, `{}`)

	c := zimbraConnector.NewConnector(srv.URL()+"/service/soap", false, "", false, 5*time.Second)

	err := c.InvokeREST(context.Background(), zimbraConnector.RESTRequest{
		Method:         http.MethodGet,
		Path:           "/root/path",
		FromServerRoot: true,
	}, nil)
	if err != nil {
		t.Fatalf("InvokeREST: %v", err)
	}
}

func TestOpenRESTSendsBodyReader(t *testing.T) {
	type received struct {
		body          string
		contentType   string
		contentLength int64
	}

	got := make(chan received, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got <- received{string(body), r.Header.Get("Content-Type"), r.ContentLength}
	}))
	t.Cleanup(srv.Close)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	header := http.Header{}
	header.Set("Content-Type", "text/plain; name=a.txt")

	for _, tc := range []struct {
		name       string
		body       io.Reader
		length     int64
		wantLength int64
	}{
		{"known length", strings.NewReader("hello"), 0, 5},
		{"explicit length", io.MultiReader(strings.NewReader("hello")), 5, 5},
		{"unknown length", io.MultiReader(strings.NewReader("hello")), 0, -1},
	} {
		stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{
			Method:        http.MethodPost,
			Path:          "/upload",
			Header:        header,
			BodyReader:    tc.body,
			ContentLength: tc.length,
		})
		if err != nil {
			t.Fatalf("%s: OpenREST: %v", tc.name, err)
		}
		_ = stream.Close()

		r := <-got
		if r.body != "hello" || r.contentType != "text/plain; name=a.txt" || r.contentLength != tc.wantLength {
			t.Errorf("%s: server received %+v", tc.name, r)
		}
	}
}

func TestRESTBodyFieldsAreExclusive(t *testing.T) {
	c := zimbraConnector.NewConnector("http://127.0.0.1:1", false, "", false, time.Second)

	if _, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodPost, Body: map[string]string{}}); err == nil {
		t.Error("OpenREST accepted a JSON Body")
	}

	if err := c.InvokeREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodPost, BodyReader: strings.NewReader("x")}, nil); err == nil {
		t.Error("InvokeREST accepted a BodyReader")
	}
}

func TestOpenRESTDebugHidesCookie(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/file", http.StatusOK, "raw")

	var logs syncBuffer
	c := zimbraConnector.NewConnector(srv.URL(), false, "", true, 5*time.Second)
	c.SetLogger(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))

	header := http.Header{}
	header.Set("Cookie", "ZM_AUTH_TOKEN=secret-token-value")

	stream, err := c.OpenREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/file", Header: header})
	if err != nil {
		t.Fatalf("OpenREST: %v", err)
	}
	_ = stream.Close()

	if got := srv.LastCall(t).Header.Get("Cookie"); got != "ZM_AUTH_TOKEN=secret-token-value" {
		t.Errorf("cookie sent = %q", got)
	}

	out := logs.String()
	if !strings.Contains(out, "rest stream") || !strings.Contains(out, "status=200") {
		t.Errorf("missing trace: %s", out)
	}

	if strings.Contains(out, "secret-token-value") {
		t.Errorf("the token leaked in the trace: %s", out)
	}
}

func TestRESTStreamFilename(t *testing.T) {
	for disposition, want := range map[string]string{
		"":                                  "",
		`attachment; filename="report.pdf"`: "report.pdf",
		"attachment; filename*=utf-8''r%C3%A9sum%C3%A9.txt": "résumé.txt",
		"not a ; valid = header":                            "",
	} {
		s := &zimbraConnector.RESTStream{ContentDisposition: disposition}
		if got := s.Filename(); got != want {
			t.Errorf("Filename(%q) = %q, want %q", disposition, got, want)
		}
	}
}
