package testutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// RESTCall is a request received by a RESTServer.
type RESTCall struct {
	Method string
	// Path is the escaped URL path of the request.
	Path string
	// RawQuery is the encoded query of the request, without "?".
	RawQuery string
	Header   http.Header
	Body     []byte
}

// AssertBody fails the test when the request body is not semantically equal
// to the JSON document want (key order and spacing are ignored).
func (c RESTCall) AssertBody(t *testing.T, want string) {
	t.Helper()

	AssertJSONEqual(t, c.Body, want)
}

// RESTServer is a fake REST server. Replies are registered per method and
// path; a request without a registered reply gets a 404 and fails the test.
type RESTServer struct {
	t      *testing.T
	server *httptest.Server

	mu      sync.Mutex
	replies map[string]reply
	calls   []RESTCall
}

// NewRESTServer starts a fake REST server that is closed when the test ends.
func NewRESTServer(t *testing.T) *RESTServer {
	t.Helper()

	s := &RESTServer{t: t, replies: make(map[string]reply)}
	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(s.server.Close)

	return s
}

// URL returns the base URL of the server.
func (s *RESTServer) URL() string {
	return s.server.URL
}

// Reply registers the status and body sent back for method and path (the
// escaped URL path). A non-empty body is sent as application/json, which is
// what Carbonio does even for its plain text errors.
func (s *RESTServer) Reply(method string, path string, status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.replies[method+" "+path] = reply{status: status, body: body}
}

// Calls returns a copy of the requests received so far.
func (s *RESTServer) Calls() []RESTCall {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]RESTCall(nil), s.calls...)
}

// LastCall returns the last request received, failing the test if none was.
func (s *RESTServer) LastCall(t *testing.T) RESTCall {
	t.Helper()

	calls := s.Calls()
	if len(calls) == 0 {
		t.Fatal("the fake server received no request")
	}

	return calls[len(calls)-1]
}

func (s *RESTServer) handle(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		s.t.Errorf("fake server: read body: %v", err)
	}

	call := RESTCall{
		Method:   r.Method,
		Path:     r.URL.EscapedPath(),
		RawQuery: r.URL.RawQuery,
		Header:   r.Header.Clone(),
		Body:     raw,
	}

	s.mu.Lock()
	s.calls = append(s.calls, call)
	rep, ok := s.replies[call.Method+" "+call.Path]
	s.mu.Unlock()

	if !ok {
		s.t.Errorf("fake server: no reply registered for %s %s", call.Method, call.Path)
		rep = reply{status: http.StatusNotFound}
	}

	if rep.body != "" {
		w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	}

	w.WriteHeader(rep.status)
	_, _ = io.WriteString(w, rep.body)
}
