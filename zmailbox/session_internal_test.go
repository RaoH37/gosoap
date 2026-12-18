package zmailbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

// updateRecorder collects the session updates passed to the handler.
type updateRecorder struct {
	mu      sync.Mutex
	updates []zimbraMail.SessionUpdate
}

func (r *updateRecorder) handle(u zimbraMail.SessionUpdate) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.updates = append(r.updates, u)
}

// take returns the updates received since the last call.
func (r *updateRecorder) take() []zimbraMail.SessionUpdate {
	r.mu.Lock()
	defer r.mu.Unlock()

	updates := r.updates
	r.updates = nil

	return updates
}

// sessionContext returns the session and notify elements of the header
// context of call.
func sessionContext(t *testing.T, call testutil.Call) (session json.RawMessage, notify json.RawMessage) {
	t.Helper()

	var ctx struct {
		Session json.RawMessage `json:"session"`
		Notify  json.RawMessage `json:"notify"`
	}
	if err := json.Unmarshal(call.Header, &ctx); err != nil {
		t.Fatalf("header context: %v\n%s", err, call.Header)
	}

	return ctx.Session, ctx.Notify
}

// Header contexts shaped like those of Carbonio CE 202610.
const (
	refreshContext = `{"session":{"id":"139529","_content":"139529"},"change":{"token":3765},
		"refresh":{"version":"4.36.6_ZEXTRAS_202610 carbonio 202610 FOSS","mbx":[{"s":8735}],
			"tags":{"tag":[{"id":"303","name":"Archiver"}]},
			"folder":[{"id":"1","name":"USER_ROOT","absFolderPath":"/","n":0,"i4ms":1,"folder":[{"id":"2","name":"Inbox","n":1,"i4ms":2800}]}]}}`
	notifyContext1 = `{"session":{"id":"139529","_content":"139529"},"change":{"token":3767},
		"notify":[{"seq":1,
			"created":{"m":[{"id":"306","l":"6","f":"sd","d":1797617361000,"s":687,"su":"Draft"}]},
			"modified":{"folder":[{"id":"6","n":1,"i4ms":3767}],"mbx":[{"s":9422}]}}]}`
	notifyContext2 = `{"session":{"id":"139529","_content":"139529"},"change":{"token":3771},
		"notify":[{"seq":1,"created":{"m":[{"id":"306"}]}},{"seq":2,"deleted":{"id":"306,307"}}]}`
)

func TestSoapSessionLifecycle(t *testing.T) {
	var rec updateRecorder
	zm, srv := newTestMailbox(t, WithToken("session-token"), WithSoapSession(rec.handle))

	// First call: a session is asked for, and created with a refresh.
	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)
	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	call := srv.LastCall(t)
	session, notify := sessionContext(t, call)
	testutil.AssertJSONEqual(t, session, `{}`)
	if notify != nil {
		t.Errorf("notify sent before any notification: %s", notify)
	}

	// The proxy routes the session to the mailbox server with this cookie.
	if got := call.HTTPHeader.Get("Cookie"); got != "ZM_AUTH_TOKEN=session-token" {
		t.Errorf("cookie = %q", got)
	}

	updates := rec.take()
	if len(updates) != 1 || updates[0].Refresh == nil {
		t.Fatalf("updates after creation = %+v", updates)
	}

	refresh := updates[0].Refresh
	if updates[0].SessionID != "139529" || updates[0].ChangeToken != 3765 || refresh.Mailbox[0].Size != 8735 ||
		len(refresh.Tags.Tags) != 1 || refresh.Folders[0].Folders[0].ImapModSeq != 2800 || !strings.Contains(refresh.Version, "carbonio") {
		t.Errorf("unexpected refresh update: %+v", updates[0])
	}

	if zm.SessionID() != "139529" {
		t.Errorf("SessionID() = %q", zm.SessionID())
	}

	// Second call, of another type: the session is referenced, the
	// notification reported.
	srv.ReplyWithContext("GetFolderRequest", notifyContext1, `{"folder":[]}`)
	if _, err := zm.GetFolderRequest(""); err != nil {
		t.Fatalf("GetFolderRequest: %v", err)
	}

	session, notify = sessionContext(t, srv.LastCall(t))
	testutil.AssertJSONEqual(t, session, `{"id":"139529","_content":"139529"}`)
	if notify != nil {
		t.Errorf("notify sent before any notification: %s", notify)
	}

	updates = rec.take()
	if len(updates) != 1 || updates[0].Refresh != nil || len(updates[0].Notifications) != 1 {
		t.Fatalf("updates after the first notification = %+v", updates)
	}

	n := updates[0].Notifications[0]
	if n.Seq != 1 || n.Created == nil || n.Created.Messages[0].ID != "306" || n.Created.Messages[0].Subject != "Draft" ||
		n.Modified == nil || n.Modified.Folders[0].ImapModSeq != 3767 || n.Modified.Mailbox[0].Size != 9422 || updates[0].ChangeToken != 3767 {
		t.Errorf("unexpected notification: %+v", n)
	}

	// Third call: seq 1 is acknowledged; the server sends it again with seq 2,
	// only seq 2 is reported.
	srv.ReplyWithContext("NoOpRequest", notifyContext2, `{}`)
	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	_, notify = sessionContext(t, srv.LastCall(t))
	testutil.AssertJSONEqual(t, notify, `{"seq":1}`)

	updates = rec.take()
	if len(updates) != 1 || len(updates[0].Notifications) != 1 || updates[0].Notifications[0].Seq != 2 {
		t.Fatalf("updates after the second notification = %+v", updates)
	}

	if ids := updates[0].Notifications[0].Deleted.IDList(); len(ids) != 2 || ids[0] != "306" || ids[1] != "307" {
		t.Errorf("deleted ids = %v", ids)
	}

	// Fourth call: nothing new, the handler is not called.
	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"139529"},"change":{"token":3771}}`, `{}`)
	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	_, notify = sessionContext(t, srv.LastCall(t))
	testutil.AssertJSONEqual(t, notify, `{"seq":2}`)

	if updates := rec.take(); len(updates) != 0 {
		t.Errorf("unexpected updates: %+v", updates)
	}
}

func TestSoapSessionExpired(t *testing.T) {
	var rec updateRecorder
	zm, srv := newTestMailbox(t, WithToken("t"), WithSoapSession(rec.handle))

	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)
	_, _ = zm.NoOpRequest()
	srv.ReplyWithContext("NoOpRequest", notifyContext1, `{}`)
	_, _ = zm.NoOpRequest()
	rec.take()

	// The session expired: the server creates another one, with a refresh.
	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"200000"},"refresh":{"version":"v"}}`, `{}`)
	_, _ = zm.NoOpRequest()

	if updates := rec.take(); len(updates) != 1 || updates[0].Refresh == nil || updates[0].SessionID != "200000" {
		t.Fatalf("updates after expiry = %+v", updates)
	}

	// A late response of the previous session changes nothing.
	srv.ReplyWithContext("NoOpRequest", notifyContext2, `{}`)
	_, _ = zm.NoOpRequest()

	if updates := rec.take(); len(updates) != 0 || zm.SessionID() != "200000" {
		t.Errorf("late response: updates %+v, session %q", updates, zm.SessionID())
	}

	// The sequence numbers start again with the new session.
	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"200000"}}`, `{}`)
	_, _ = zm.NoOpRequest()

	session, notify := sessionContext(t, srv.LastCall(t))
	testutil.AssertJSONEqual(t, session, `{"id":"200000","_content":"200000"}`)
	if notify != nil {
		t.Errorf("notify of the previous session sent: %s", notify)
	}
}

func TestSoapSessionNotificationsInFault(t *testing.T) {
	var rec updateRecorder
	zm, srv := newTestMailbox(t, WithToken("t"), WithSoapSession(rec.handle))

	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)
	_, _ = zm.NoOpRequest()
	rec.take()

	// Carbonio sends faults with HTTP 422; their header still carries the
	// notifications.
	srv.ReplyRaw("GetMsgRequest", http.StatusUnprocessableEntity, `{"Header":{"context":`+notifyContext1+`},"Body":{"Fault":{"Code":{"Value":"soap:Sender"},"Reason":{"Text":"no such message"},"Detail":{"Error":{"Code":"mail.NO_SUCH_MSG"}}}}}`)

	_, err := zm.GetMsgRequest("1", nil)
	if err == nil {
		t.Fatal("GetMsgRequest succeeded")
	}

	if updates := rec.take(); len(updates) != 1 || len(updates[0].Notifications) != 1 {
		t.Errorf("updates from the fault = %+v", updates)
	}
}

func TestWithoutSoapSession(t *testing.T) {
	zm, srv := newTestMailbox(t, WithToken("t"))
	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)

	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	call := srv.LastCall(t)
	if session, _ := sessionContext(t, call); session != nil {
		t.Errorf("session asked without WithSoapSession: %s", session)
	}

	if cookie := call.HTTPHeader.Get("Cookie"); cookie != "" {
		t.Errorf("cookie sent without WithSoapSession: %q", cookie)
	}

	if zm.SessionID() != "" {
		t.Errorf("SessionID() = %q", zm.SessionID())
	}

	// Waiting needs a session: the request is not even sent.
	_, err := zm.NoOpRequest(func(req *zimbraMail.NoOpRequest) { req.Content.Wait = true })
	if !errors.Is(err, ErrNoSoapSession) {
		t.Errorf("error = %v, want ErrNoSoapSession", err)
	}

	if n := len(srv.Calls()); n != 1 {
		t.Errorf("%d calls, want 1", n)
	}
}

func TestNoOpRequestFields(t *testing.T) {
	zm, srv := newTestMailbox(t, WithToken("t"), WithSoapSession(nil))
	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"1"}}`, `{"waitDisallowed":true}`)

	resp, err := zm.NoOpRequest(func(req *zimbraMail.NoOpRequest) {
		delegate := zimbraCommon.ZBool(false)
		req.Content.Wait = true
		req.Content.Timeout = 60000
		req.Content.LimitToOneBlocked = true
		req.Content.Delegate = &delegate
	})
	if err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","wait":1,"timeout":60000,"limitToOneBlocked":1,"delegate":0}`)

	if !resp.Content.WaitDisallowed {
		t.Error("WaitDisallowed not decoded")
	}

	srv.ReplyWithContext("NoOpRequest", `{"session":{"id":"1"}}`, `{}`)
	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail"}`)
}

func TestNoOpCallTimeout(t *testing.T) {
	for _, tc := range []struct {
		client    time.Duration
		timeoutMs int64
		want      time.Duration
	}{
		{30 * time.Second, 0, 5*time.Minute + 30*time.Second},                // server default
		{30 * time.Second, 5000, 30*time.Second + 30*time.Second},            // raised to the server minimum
		{30 * time.Second, 120000, 2*time.Minute + 30*time.Second},           // as asked
		{30 * time.Second, 2 * 3600 * 1000, 20*time.Minute + 30*time.Second}, // lowered to the server maximum
		{time.Hour, 60000, time.Hour},                                        // a longer client timeout is kept
		{0, 60000, 0},                                                        // no timeout stays so
	} {
		zm := &ZMailbox{Timeout: tc.client}
		if got := zm.noOpCallTimeout(tc.timeoutMs); got != tc.want {
			t.Errorf("client %v, timeout %d ms: got %v, want %v", tc.client, tc.timeoutMs, got, tc.want)
		}
	}
}

func TestSoapSessionDebugHidesCookie(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	zm, srv := newTestMailbox(t, WithToken("secret-session-token"), WithSoapSession(nil), WithDebugMode(), WithLogger(logger))
	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)

	if _, err := zm.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	if got := srv.LastCall(t).HTTPHeader.Get("Cookie"); got != "ZM_AUTH_TOKEN=secret-session-token" {
		t.Errorf("cookie = %q", got)
	}

	if trace := out.String(); !strings.Contains(trace, `\"session\":{}`) || strings.Contains(trace, "secret-session-token") {
		t.Errorf("unexpected trace:\n%s", trace)
	}
}

func TestSoapSessionConcurrentUse(t *testing.T) {
	var rec updateRecorder
	zm, srv := newTestMailbox(t, WithToken("t"), WithSoapSession(rec.handle))
	srv.ReplyWithContext("NoOpRequest", refreshContext, `{}`)
	_, _ = zm.NoOpRequest()
	srv.ReplyWithContext("NoOpRequest", notifyContext2, `{}`)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := zm.NoOpRequest(); err != nil {
				t.Errorf("NoOpRequest: %v", err)
			}
		}()
	}
	wg.Wait()

	// Each notification is reported once, whatever the number of responses
	// carrying it.
	seen := map[int]int{}
	for _, u := range rec.take() {
		for _, n := range u.Notifications {
			seen[n.Seq]++
		}
	}

	if seen[1] != 1 || seen[2] != 1 {
		t.Errorf("notifications reported %v times, want once each", seen)
	}
}
