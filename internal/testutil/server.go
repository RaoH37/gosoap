// Package testutil provides a fake Zimbra SOAP server for unit tests.
package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"
)

// Call is a SOAP request received by the fake server.
type Call struct {
	// Path is the URL path of the request.
	Path string
	// Name is the SOAP request name, taken from the last segment of the URL.
	Name       string
	SOAPAction string
	// Header is the raw content of Header.context, or nil when absent.
	Header json.RawMessage
	// Body is the raw content of Body.<Name>, i.e. the request element.
	Body json.RawMessage
	// HTTPHeader holds the HTTP headers of the request.
	HTTPHeader http.Header
}

// Decode unmarshals the request element into v.
func (c Call) Decode(t *testing.T, v interface{}) {
	t.Helper()

	if err := json.Unmarshal(c.Body, v); err != nil {
		t.Fatalf("decode %s: %v", c.Name, err)
	}
}

// AssertBody fails the test when the request element is not semantically
// equal to the JSON document want (key order and spacing are ignored).
func (c Call) AssertBody(t *testing.T, want string) {
	t.Helper()

	AssertJSONEqual(t, c.Body, want)
}

type reply struct {
	status int
	body   string
}

// Server is a fake Zimbra SOAP server. Replies are registered per request
// name; a request without a registered reply gets a SOAP fault and fails the
// test.
type Server struct {
	t      *testing.T
	server *httptest.Server

	mu      sync.Mutex
	replies map[string]reply
	calls   []Call
}

// NewServer starts a fake server that is closed when the test ends.
func NewServer(t *testing.T) *Server {
	t.Helper()

	s := &Server{t: t, replies: make(map[string]reply)}
	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(s.server.Close)

	return s
}

// URL returns the base URL of the server.
func (s *Server) URL() string {
	return s.server.URL
}

// Reply registers the response element sent back for requestName. content is
// the JSON of the response element only, e.g. `{"account":[...]}`; it is
// wrapped in Body.<responseName>.
func (s *Server) Reply(requestName string, content string) {
	responseName := strings.TrimSuffix(requestName, "Request") + "Response"

	s.ReplyRaw(requestName, http.StatusOK, fmt.Sprintf(`{"Body":{%q:%s}}`, responseName, content))
}

// ReplyWithContext is Reply with context, the JSON of Header.context, added
// to the response, e.g. `{"session":{"id":"12"}}`.
func (s *Server) ReplyWithContext(requestName string, context string, content string) {
	responseName := strings.TrimSuffix(requestName, "Request") + "Response"

	s.ReplyRaw(requestName, http.StatusOK, fmt.Sprintf(`{"Header":{"context":%s},"Body":{%q:%s}}`, context, responseName, content))
}

// ReplyFault registers a SOAP fault sent back for requestName.
func (s *Server) ReplyFault(requestName string, code string, reason string) {
	s.ReplyRaw(requestName, http.StatusInternalServerError, FaultBody(code, reason))
}

// ReplyRaw registers the full HTTP status and body sent back for requestName.
func (s *Server) ReplyRaw(requestName string, status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.replies[requestName] = reply{status: status, body: body}
}

// Calls returns a copy of the requests received so far.
func (s *Server) Calls() []Call {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]Call(nil), s.calls...)
}

// LastCall returns the last request received, failing the test if none was.
func (s *Server) LastCall(t *testing.T) Call {
	t.Helper()

	calls := s.Calls()
	if len(calls) == 0 {
		t.Fatal("the fake server received no request")
	}

	return calls[len(calls)-1]
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		s.t.Errorf("fake server: read body: %v", err)
	}

	var envelope struct {
		Header *struct {
			Context json.RawMessage `json:"context"`
		}
		Body map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		s.t.Errorf("fake server: request is not valid JSON: %v\n%s", err, raw)
	}

	call := Call{
		Path:       r.URL.Path,
		Name:       path.Base(r.URL.Path),
		SOAPAction: r.Header.Get("SOAPAction"),
		Body:       envelope.Body[path.Base(r.URL.Path)],
		HTTPHeader: r.Header.Clone(),
	}
	if envelope.Header != nil {
		call.Header = envelope.Header.Context
	}

	s.mu.Lock()
	s.calls = append(s.calls, call)
	rep, ok := s.replies[call.Name]
	s.mu.Unlock()

	if !ok {
		s.t.Errorf("fake server: no reply registered for %s", call.Name)
		rep = reply{
			status: http.StatusInternalServerError,
			body:   FaultBody("service.UNKNOWN_DOCUMENT", "no reply registered for "+call.Name),
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(rep.status)
	_, _ = io.WriteString(w, rep.body)
}

// FaultBody returns the JSON envelope of a Zimbra SOAP fault.
func FaultBody(code string, reason string) string {
	fault := map[string]interface{}{
		"Body": map[string]interface{}{
			"Fault": map[string]interface{}{
				"Code":   map[string]string{"Value": "soap:Sender"},
				"Reason": map[string]string{"Text": reason},
				"Detail": map[string]interface{}{
					"Error": map[string]string{"Code": code, "_jsns": "urn:zimbra"},
				},
			},
		},
	}

	b, _ := json.Marshal(fault)

	return string(b)
}

// AssertJSONEqual fails the test when got and want are not semantically equal
// JSON documents.
func AssertJSONEqual(t *testing.T, got []byte, want string) {
	t.Helper()

	var g, w interface{}

	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("got is not valid JSON: %v\n%s", err, got)
	}

	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want is not valid JSON: %v\n%s", err, want)
	}

	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)

	if !bytes.Equal(gb, wb) {
		t.Errorf("JSON mismatch\n got: %s\nwant: %s", gb, wb)
	}
}
