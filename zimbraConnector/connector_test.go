package zimbraConnector_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

type PingRequest struct {
	Content struct {
		Urn string `json:"_jsns"`
	} `json:"PingRequest"`
}

type PingResponse struct {
	Content struct {
		Value string `json:"value"`
	} `json:"PingResponse"`
}

// capturedRequest is what the fake server saw.
type capturedRequest struct {
	Path       string
	SOAPAction string
	UserAgent  string
	Envelope   map[string]json.RawMessage
}

// newServer starts a fake SOAP server replying with status and body, and
// sends every received request on the returned channel.
func newServer(t *testing.T, status int, body string) (*httptest.Server, <-chan capturedRequest) {
	t.Helper()

	captured := make(chan capturedRequest, 16)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}

		var env map[string]json.RawMessage
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Errorf("request body is not valid JSON: %v", err)
		}

		captured <- capturedRequest{
			Path:       r.URL.Path,
			SOAPAction: r.Header.Get("SOAPAction"),
			UserAgent:  r.Header.Get("User-Agent"),
			Envelope:   env,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	return srv, captured
}

func newRequest() *PingRequest {
	req := &PingRequest{}
	req.Content.Urn = "urn:zimbraAdmin"

	return req
}

func TestInvokeSuccess(t *testing.T) {
	srv, captured := newServer(t, http.StatusOK, `{"Body":{"PingResponse":{"value":"pong"}}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "gosoap-test", false, 5*time.Second)
	c.SetHeaderContext("secret-token", "server-id", nil)

	var resp PingResponse
	if err := c.Invoke(newRequest(), &resp); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	if resp.Content.Value != "pong" {
		t.Errorf("response value = %q, want %q", resp.Content.Value, "pong")
	}

	got := <-captured

	if got.Path != "/PingRequest" {
		t.Errorf("path = %q, want %q", got.Path, "/PingRequest")
	}

	if got.SOAPAction != "PingRequest" {
		t.Errorf("SOAPAction = %q, want %q", got.SOAPAction, "PingRequest")
	}

	if got.UserAgent != "gosoap-test" {
		t.Errorf("User-Agent = %q, want %q", got.UserAgent, "gosoap-test")
	}

	var header struct {
		Context zimbraConnector.HeaderContext `json:"context"`
	}
	if err := json.Unmarshal(got.Envelope["Header"], &header); err != nil {
		t.Fatalf("decode header: %v", err)
	}

	if header.Context.Token != "secret-token" {
		t.Errorf("header token = %q, want %q", header.Context.Token, "secret-token")
	}

	if header.Context.ServerID != "server-id" {
		t.Errorf("header targetServer = %q, want %q", header.Context.ServerID, "server-id")
	}

	if header.Context.Urn != zimbraConnector.Urn {
		t.Errorf("header _jsns = %q, want %q", header.Context.Urn, zimbraConnector.Urn)
	}

	if header.Context.UserAgent == nil || header.Context.UserAgent.Name != "gosoap-test" {
		t.Errorf("header userAgent = %+v, want name %q", header.Context.UserAgent, "gosoap-test")
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(got.Envelope["Body"], &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if _, ok := body["PingRequest"]; !ok {
		t.Errorf("body has no PingRequest key: %s", got.Envelope["Body"])
	}
}

func TestInvokeWithoutHeader(t *testing.T) {
	srv, captured := newServer(t, http.StatusOK, `{"Body":{}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	if err := c.Invoke(newRequest(), nil); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	got := <-captured

	if _, ok := got.Envelope["Header"]; ok {
		t.Errorf("envelope has a Header although none was set: %s", got.Envelope["Header"])
	}
}

func TestInvokeAccountContext(t *testing.T) {
	srv, captured := newServer(t, http.StatusOK, `{"Body":{}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)
	by := zimbraCommon.NewByIdOrNameNode("", "user@example.com")
	c.SetHeaderContext("token", "", &by)

	if err := c.Invoke(newRequest(), nil); err != nil {
		t.Fatalf("Invoke: %v", err)
	}

	got := <-captured

	var header struct {
		Context zimbraConnector.HeaderContext `json:"context"`
	}
	if err := json.Unmarshal(got.Envelope["Header"], &header); err != nil {
		t.Fatalf("decode header: %v", err)
	}

	if header.Context.Account == nil {
		t.Fatalf("header has no account context")
	}
}

func TestInvokeSoapFault(t *testing.T) {
	const fault = `{"Body":{"Fault":{"Code":{"Value":"soap:Sender"},` +
		`"Reason":{"Text":"no such account: foo@example.com"},` +
		`"Detail":{"Error":{"Code":"account.NO_SUCH_ACCOUNT"}}}}}`

	srv, _ := newServer(t, http.StatusInternalServerError, fault)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), &PingResponse{})
	if err == nil {
		t.Fatal("Invoke: expected an error, got nil")
	}

	var soapFault *zimbraConnector.Fault
	if !errors.As(err, &soapFault) {
		t.Fatalf("error %T is not a *Fault: %v", err, err)
	}

	if soapFault.Error() != "no such account: foo@example.com" {
		t.Errorf("fault message = %q", soapFault.Error())
	}
}

func TestInvokeHTTPErrorWithoutFault(t *testing.T) {
	srv, _ := newServer(t, http.StatusBadGateway, "bad gateway")

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), nil)
	if err == nil {
		t.Fatal("Invoke: expected an error, got nil")
	}

	var soapFault *zimbraConnector.Fault
	if errors.As(err, &soapFault) {
		t.Errorf("error should not be a *Fault: %v", err)
	}
}

func TestInvokeInvalidJSONResponse(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK, "not json")

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	if err := c.Invoke(newRequest(), &PingResponse{}); err == nil {
		t.Fatal("Invoke: expected an error, got nil")
	}
}

func TestInvokeContextCanceled(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK, `{"Body":{}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := c.InvokeContext(ctx, newRequest(), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("InvokeContext error = %v, want context.Canceled", err)
	}
}

func TestInvokeContextDeadline(t *testing.T) {
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := c.InvokeContext(ctx, newRequest(), nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("InvokeContext error = %v, want context.DeadlineExceeded", err)
	}
}

func TestInvokeContextNil(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK, `{"Body":{}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	var nilCtx context.Context // a nil context must be tolerated

	if err := c.InvokeContext(nilCtx, newRequest(), nil); err != nil {
		t.Fatalf("InvokeContext(nil): %v", err)
	}
}

// TestConcurrentHeaderUpdate is meant to be run with -race.
func TestConcurrentHeaderUpdate(t *testing.T) {
	// The capture channel is buffered enough for the 8 requests below.
	srv, _ := newServer(t, http.StatusOK, `{"Body":{}}`)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(2)

		go func() {
			defer wg.Done()
			c.SetHeaderContext("token", "", nil)
		}()

		go func() {
			defer wg.Done()
			if err := c.Invoke(newRequest(), nil); err != nil {
				t.Errorf("Invoke: %v", err)
			}
		}()
	}

	wg.Wait()
}

func TestFaultAccessors(t *testing.T) {
	const fault = `{"Body":{"Fault":{"Code":{"Value":"soap:Sender"},` +
		`"Reason":{"Text":"no such account: foo@example.com"},` +
		`"Detail":{"Error":{"Code":"account.NO_SUCH_ACCOUNT","Trace":"qtp-1:abc","_jsns":"urn:zimbra"}}}}}`

	srv, _ := newServer(t, http.StatusInternalServerError, fault)

	c := zimbraConnector.NewConnector(srv.URL, false, "", false, 5*time.Second)

	err := c.Invoke(newRequest(), nil)

	var soapFault *zimbraConnector.Fault
	if !errors.As(err, &soapFault) {
		t.Fatalf("error %T is not a *Fault: %v", err, err)
	}

	if got := soapFault.Code(); got != "account.NO_SUCH_ACCOUNT" {
		t.Errorf("Code() = %q, want %q", got, "account.NO_SUCH_ACCOUNT")
	}

	if got := soapFault.Trace(); got != "qtp-1:abc" {
		t.Errorf("Trace() = %q, want %q", got, "qtp-1:abc")
	}

	if got := soapFault.SoapCode(); got != "soap:Sender" {
		t.Errorf("SoapCode() = %q, want %q", got, "soap:Sender")
	}

	wrapped := fmt.Errorf("get account: %w", err)

	if got := zimbraConnector.FaultCode(wrapped); got != "account.NO_SUCH_ACCOUNT" {
		t.Errorf("FaultCode(wrapped) = %q, want %q", got, "account.NO_SUCH_ACCOUNT")
	}

	if !zimbraConnector.IsFault(wrapped, "account.NO_SUCH_ACCOUNT") {
		t.Error("IsFault(wrapped, account.NO_SUCH_ACCOUNT) = false, want true")
	}

	if zimbraConnector.IsFault(wrapped, "service.PERM_DENIED") {
		t.Error("IsFault(wrapped, service.PERM_DENIED) = true, want false")
	}
}

func TestFaultAccessorsWithoutDetail(t *testing.T) {
	f := &zimbraConnector.Fault{}

	if f.Code() != "" || f.Trace() != "" || f.SoapCode() != "" {
		t.Errorf("empty fault should have empty accessors, got %q %q %q", f.Code(), f.Trace(), f.SoapCode())
	}

	if zimbraConnector.FaultCode(errors.New("plain")) != "" {
		t.Error("FaultCode of a non-fault error should be empty")
	}

	if zimbraConnector.IsFault(f, "") {
		t.Error("IsFault with an empty code should be false")
	}
}
