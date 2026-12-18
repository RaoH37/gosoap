package zimbraConnector_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

type NoOpRequest struct {
	Content struct {
		Urn string `json:"_jsns"`
	} `json:"NoOpRequest"`
}

// fakeTracker records the response contexts it receives.
type fakeTracker struct {
	mu       sync.Mutex
	contexts []string
}

func (f *fakeTracker) RequestContext() (*zimbraConnector.SessionHeader, *zimbraConnector.NotifyHeader, http.Header) {
	header := http.Header{}
	header.Set("Cookie", "ZM_AUTH_TOKEN=tracker-token")

	return &zimbraConnector.SessionHeader{ID: "42", Content: "42"}, &zimbraConnector.NotifyHeader{Seq: 3}, header
}

func (f *fakeTracker) ResponseContext(raw json.RawMessage) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.contexts = append(f.contexts, string(raw))
}

func TestSessionTrackerHeaderAndResponseContext(t *testing.T) {
	srv := testutil.NewServer(t)
	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"42"},"change":{"token":7}}`, `{}`)

	c := zimbraConnector.NewConnector(srv.URL(), false, "agent", false, 5*time.Second)
	c.SetHeaderContext("auth-token", "server-1", &zimbraCommon.ByNode{By: "name", Value: "user@example.com"})

	tracker := &fakeTracker{}
	c.SetSessionTracker(tracker)

	if err := c.Invoke(&NoOpRequest{}, &struct{}{}); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	call := srv.LastCall(t)

	// The session state completes the header context set by the client.
	testutil.AssertJSONEqual(t, call.Header, `{"_jsns":"urn:zimbra","authToken":"auth-token","userAgent":{"name":"agent"},
		"account":{"by":"name","_content":"user@example.com"},"targetServer":"server-1",
		"session":{"id":"42","_content":"42"},"notify":{"seq":3}}`)

	if got := call.HTTPHeader.Get("Cookie"); got != "ZM_AUTH_TOKEN=tracker-token" {
		t.Errorf("cookie = %q", got)
	}

	if len(tracker.contexts) != 1 {
		t.Fatalf("contexts = %v", tracker.contexts)
	}
	testutil.AssertJSONEqual(t, []byte(tracker.contexts[0]), `{"session":{"id":"42"},"change":{"token":7}}`)

	// Without a header context in the response, the tracker is not called.
	srv.Reply("NoOpRequest", `{}`)
	_ = c.Invoke(&NoOpRequest{}, &struct{}{})

	if len(tracker.contexts) != 1 {
		t.Errorf("tracker called without a response context: %v", tracker.contexts)
	}

	// Removing the tracker removes the session from the header.
	c.SetSessionTracker(nil)
	_ = c.Invoke(&NoOpRequest{}, &struct{}{})

	var ctx map[string]any
	_ = json.Unmarshal(srv.LastCall(t).Header, &ctx)
	if _, ok := ctx["session"]; ok {
		t.Errorf("session sent after SetSessionTracker(nil): %v", ctx)
	}
}

func TestInvokeContextTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)

		select {
		case <-time.After(200 * time.Millisecond):
		case <-r.Context().Done():
			return
		}

		_, _ = io.WriteString(w, `{"Body":{"NoOpResponse":{}}}`)
	}))
	t.Cleanup(srv.Close)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 50*time.Millisecond)

	if err := c.InvokeContext(context.Background(), &NoOpRequest{}, &struct{}{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("InvokeContext error = %v, want the connector timeout", err)
	}

	if err := c.InvokeContextTimeout(context.Background(), 2*time.Second, &NoOpRequest{}, &struct{}{}); err != nil {
		t.Fatalf("InvokeContextTimeout: %v", err)
	}

	if err := c.InvokeContextTimeout(context.Background(), 0, &NoOpRequest{}, &struct{}{}); err != nil {
		t.Fatalf("InvokeContextTimeout without timeout: %v", err)
	}
}
