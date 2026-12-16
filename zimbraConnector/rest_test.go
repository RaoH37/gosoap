package zimbraConnector_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

func newRESTConnector(srv *testutil.RESTServer) *zimbraConnector.Connector {
	return zimbraConnector.NewConnector(srv.URL()+"/base", false, "gosoap-test", false, 5*time.Second)
}

func TestInvokeRESTGet(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/base/items/a%2Fb", http.StatusOK, `{"name":"item","size":12345678901}`)

	header := http.Header{}
	header.Set("X-Api-Version", "2")

	var resp struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}

	err := newRESTConnector(srv).InvokeREST(context.Background(), zimbraConnector.RESTRequest{
		Method: http.MethodGet,
		Path:   "/items/a%2Fb",
		Header: header,
	}, &resp)
	if err != nil {
		t.Fatalf("InvokeREST: %v", err)
	}

	if resp.Name != "item" || resp.Size != 12345678901 {
		t.Errorf("response not decoded: %+v", resp)
	}

	call := srv.LastCall(t)
	if len(call.Body) != 0 {
		t.Errorf("GET sent a body: %s", call.Body)
	}

	for name, want := range map[string]string{
		"X-Api-Version": "2",
		"User-Agent":    "gosoap-test",
		"Content-Type":  "application/json; charset=utf-8",
	} {
		if got := call.Header.Get(name); got != want {
			t.Errorf("header %s = %q, want %q", name, got, want)
		}
	}
}

func TestInvokeRESTPutNoContent(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodPut, "/base/items/1", http.StatusNoContent, "")

	var resp struct{ Name string }

	err := newRESTConnector(srv).InvokeREST(context.Background(), zimbraConnector.RESTRequest{
		Method: http.MethodPut,
		Path:   "/items/1",
		Body:   map[string]any{"limit": map[string]any{"type": "limited", "value": 12}},
	}, &resp)
	if err != nil {
		t.Fatalf("InvokeREST: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"limit":{"type":"limited","value":12}}`)
}

func TestInvokeRESTEmptyResponse(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/base/items/1", http.StatusOK, "")

	var resp struct{}

	err := newRESTConnector(srv).InvokeREST(nil, zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/items/1"}, &resp)
	if !errors.Is(err, zimbraConnector.ErrEmptyResponse) {
		t.Fatalf("err = %v, want ErrEmptyResponse", err)
	}

	// Without a response, an empty body is fine.
	if err := newRESTConnector(srv).InvokeREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/items/1"}, nil); err != nil {
		t.Fatalf("InvokeREST without response: %v", err)
	}
}

func TestInvokeRESTHTTPError(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodPut, "/base/items/1", http.StatusBadRequest, "Limit should be greater than 0")

	err := newRESTConnector(srv).InvokeREST(context.Background(), zimbraConnector.RESTRequest{
		Method: http.MethodPut,
		Path:   "/items/1",
		Body:   map[string]int{"value": 0},
	}, nil)

	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("err = %v (%T), want *HTTPError", err, err)
	}

	if httpErr.StatusCode != http.StatusBadRequest || httpErr.Body != "Limit should be greater than 0" {
		t.Errorf("HTTPError = %+v", httpErr)
	}
}

func TestInvokeRESTInvalidJSON(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/base/items/1", http.StatusOK, "not json")

	var resp struct{}

	err := newRESTConnector(srv).InvokeREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/items/1"}, &resp)
	if err == nil || !strings.Contains(err.Error(), "unmarshal") {
		t.Fatalf("err = %v, want an unmarshal error", err)
	}
}

func TestInvokeRESTMaxResponseSize(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/base/items/1", http.StatusOK, `{"name":"`+strings.Repeat("x", 100)+`"}`)

	c := newRESTConnector(srv)
	c.SetMaxResponseSize(50)

	var resp struct{}

	err := c.InvokeREST(context.Background(), zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/items/1"}, &resp)
	if !errors.Is(err, zimbraConnector.ErrResponseTooLarge) {
		t.Fatalf("err = %v, want ErrResponseTooLarge", err)
	}
}

func TestInvokeRESTContextCanceled(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, "/base/items/1", http.StatusOK, `{}`)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := newRESTConnector(srv).InvokeREST(ctx, zimbraConnector.RESTRequest{Method: http.MethodGet, Path: "/items/1"}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestInvokeRESTDebugTracesHideHeaders(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodPut, "/base/items/1", http.StatusBadRequest, "limit is malformed")

	c, out := newDebugConnector(t, srv.URL()+"/base", slog.LevelDebug)

	header := http.Header{}
	header.Set("Cookie", "ZM_ADMIN_AUTH_TOKEN=cookie-token")

	err := c.InvokeREST(context.Background(), zimbraConnector.RESTRequest{
		Method: http.MethodPut,
		Path:   "/items/1",
		Header: header,
		Body:   map[string]string{"authToken": "body-token", "type": "foo"},
	}, nil)
	if err == nil {
		t.Fatal("InvokeREST should fail")
	}

	trace := out.String()
	for _, secret := range []string{"cookie-token", "body-token"} {
		if strings.Contains(trace, secret) {
			t.Errorf("trace leaks %q:\n%s", secret, trace)
		}
	}

	recs := records(t, out)
	if len(recs) != 2 {
		t.Fatalf("got %d traces, want 2:\n%s", len(recs), trace)
	}

	if recs[0]["msg"] != "rest request" || recs[0]["method"] != "PUT" || recs[0]["path"] != "/items/1" {
		t.Errorf("request trace = %v", recs[0])
	}

	if recs[1]["msg"] != "rest response" || recs[1]["status"] != float64(400) || recs[1]["body"] != "limit is malformed" {
		t.Errorf("response trace = %v", recs[1])
	}
}
