package zimbraConnector_test

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

const (
	pong  = `{"Body":{"PingResponse":{"value":"pong"}}}`
	fault = `{"Body":{"Fault":{"Reason":{"Text":"no such account"},"Detail":{"Error":{"Code":"account.NO_SUCH_ACCOUNT"}}}}}`
)

// pad returns body followed by spaces, size bytes long.
func pad(body string, size int) string {
	return body + strings.Repeat(" ", size-len(body))
}

func TestMaxResponseSize(t *testing.T) {
	const limit = 1024

	tests := []struct {
		name     string
		status   int
		body     string
		debug    bool
		tooLarge bool
	}{
		{name: "response at the limit", status: http.StatusOK, body: pad(pong, limit)},
		{name: "response over the limit", status: http.StatusOK, body: pad(pong, limit+1), tooLarge: true},
		{name: "debug response at the limit", status: http.StatusOK, body: pad(pong, limit), debug: true},
		{name: "debug response over the limit", status: http.StatusOK, body: pad(pong, limit+1), debug: true, tooLarge: true},
		{name: "fault at the limit", status: http.StatusInternalServerError, body: pad(fault, limit)},
		{name: "fault over the limit", status: http.StatusInternalServerError, body: pad(fault, limit+1), tooLarge: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := newServer(t, tt.status, tt.body)

			c := zimbraConnector.NewConnector(srv.URL, false, "", tt.debug, 5*time.Second)
			c.SetMaxResponseSize(limit)

			if tt.debug {
				c.SetLogger(discardLogger())
			}

			var resp PingResponse
			err := c.Invoke(newRequest(), &resp)

			if tt.tooLarge {
				if !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
					t.Fatalf("error = %v, want ErrResponseTooLarge", err)
				}

				return
			}

			if tt.status == http.StatusOK {
				if err != nil || resp.Content.Value != "pong" {
					t.Fatalf("Invoke = %v, response %+v", err, resp)
				}

				return
			}

			if !zimbraConnector.IsFault(err, "account.NO_SUCH_ACCOUNT") {
				t.Fatalf("error = %v, want account.NO_SUCH_ACCOUNT", err)
			}
		})
	}
}

func TestNoMaxResponseSizeByDefault(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK, pad(pong, 4<<20))

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	var resp PingResponse
	if err := c.Invoke(newRequest(), &resp); err != nil || resp.Content.Value != "pong" {
		t.Fatalf("Invoke = %v, response %+v", err, resp)
	}
}

func TestHTTPErrorIsBounded(t *testing.T) {
	page := "<html>\r\n<body>\n" + strings.Repeat("Bad Gateway\x00\t", 1000) + "</body></html>"
	srv, _ := newServer(t, http.StatusBadGateway, page)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), nil)

	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error %T is not an *HTTPError: %v", err, err)
	}

	if httpErr.StatusCode != http.StatusBadGateway {
		t.Errorf("StatusCode = %d", httpErr.StatusCode)
	}

	if len(httpErr.Body) > 512 {
		t.Errorf("Body is %d bytes, want at most 512", len(httpErr.Body))
	}

	msg := err.Error()
	if !strings.HasPrefix(msg, "HTTP 502: <html>  <body> Bad Gateway  Bad Gateway") {
		t.Errorf("unexpected message: %q", msg)
	}

	if strings.ContainsAny(msg, "\r\n\t\x00") {
		t.Errorf("message holds control characters: %q", msg)
	}
}

func TestHTTPErrorForJSONWithoutFault(t *testing.T) {
	srv, _ := newServer(t, http.StatusServiceUnavailable, `{"error":"maintenance"}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), nil)

	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("error = %v, want an *HTTPError with status 503", err)
	}

	if err.Error() != `HTTP 503: {"error":"maintenance"}` {
		t.Errorf("unexpected message: %q", err.Error())
	}
}

func TestHTTPErrorWithoutBody(t *testing.T) {
	srv, _ := newServer(t, http.StatusUnauthorized, "")

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	if err := c.Invoke(newRequest(), nil); err == nil || err.Error() != "HTTP 401" {
		t.Fatalf("error = %v, want HTTP 401", err)
	}
}

func TestFaultWithoutReason(t *testing.T) {
	srv, _ := newServer(t, http.StatusInternalServerError,
		`{"Body":{"Fault":{"Detail":{"Error":{"Code":"service.AUTH_EXPIRED"}}}}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), nil)
	if !zimbraConnector.IsFault(err, "service.AUTH_EXPIRED") {
		t.Fatalf("error = %v, want service.AUTH_EXPIRED", err)
	}

	if err.Error() != "service.AUTH_EXPIRED" {
		t.Errorf("message = %q, want the fault code", err.Error())
	}
}

func TestConnectionIsReused(t *testing.T) {
	for name, status := range map[string]int{"response": http.StatusOK, "fault": http.StatusInternalServerError} {
		t.Run(name, func(t *testing.T) {
			body := pong + "\n\n"
			if status != http.StatusOK {
				body = fault + "\n\n"
			}

			var conns atomic.Int32

			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(body))
			}))
			srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
				if state == http.StateNew {
					conns.Add(1)
				}
			}
			srv.Start()
			t.Cleanup(srv.Close)

			c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

			for range 3 {
				_ = c.Invoke(newRequest(), &PingResponse{})
			}

			if n := conns.Load(); n != 1 {
				t.Errorf("%d connections opened, want 1", n)
			}
		})
	}
}

// discardLogger enables the debug traces and drops them.
func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
}
