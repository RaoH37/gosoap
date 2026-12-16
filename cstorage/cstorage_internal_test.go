package cstorage

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

const (
	accountID = "cdb06114-e33c-4b0f-88dc-38ddd981fb1a"
	cosID     = "3c2308e4-eae6-49ee-980d-aa9cf888c26e"
	token     = "0_admin-token"
)

// Payloads captured on a Carbonio server.
const (
	accountQuotaJSON = `{"modules":{"files":{"used":0},"mailbox":{"used":8735},"wsc":{"used":0}},` +
		`"total":{"computedLimit":{"source":"account","type":"limited","value":10737418240},"status":"UNDERQUOTA","used":8735}}`
	cosQuotaJSON = `{"computedLimit":{"source":"global","type":"unlimited"}}`
	noTokenJSON  = `{"status":400,"title":"Constraint Violation","violations":[` +
		`{"field":"getAccountQuota.req.adminToken","message":"ne doit pas être vide"}]}`
)

func newTestClient(srv *testutil.RESTServer, opts ...Option) *Client {
	return New(srv.URL(), append([]Option{WithToken(token)}, opts...)...)
}

// assertHeaders checks the headers sent with every call.
func assertHeaders(t *testing.T, call testutil.RESTCall) {
	t.Helper()

	for name, want := range map[string]string{
		"Cookie":        "ZM_ADMIN_AUTH_TOKEN=" + token,
		"X-Api-Version": "2",
		"Content-Type":  "application/json; charset=utf-8",
		"User-Agent":    "gosoap",
	} {
		if got := call.Header.Get(name); got != want {
			t.Errorf("header %s = %q, want %q", name, got, want)
		}
	}
}

func TestBuildURL(t *testing.T) {
	for in, want := range map[string]string{
		"proxy.domain.tld":                                 "https://proxy.domain.tld:6071/services/storages/admin/quota",
		"https://proxy.domain.tld":                         "https://proxy.domain.tld:6071/services/storages/admin/quota",
		"https://proxy.domain.tld:6071/service/admin/soap": "https://proxy.domain.tld:6071/services/storages/admin/quota",
		"http://127.0.0.1:8080/":                           "http://127.0.0.1:8080/services/storages/admin/quota",
		"https://[::1]":                                    "https://[::1]:6071/services/storages/admin/quota",
	} {
		if got := buildURL(in); got != want {
			t.Errorf("buildURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetAccountQuota(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, basePath+"/accounts/"+accountID, http.StatusOK, accountQuotaJSON)

	quota, err := newTestClient(srv).GetAccountQuota(accountID)
	if err != nil {
		t.Fatalf("GetAccountQuota: %v", err)
	}

	call := srv.LastCall(t)
	assertHeaders(t, call)

	if len(call.Body) != 0 {
		t.Errorf("GET sent a body: %s", call.Body)
	}

	want := ComputedLimit{Source: SourceAccount, Type: LimitLimited, Value: 10737418240}
	if quota.Total.ComputedLimit != want {
		t.Errorf("computed limit = %+v, want %+v", quota.Total.ComputedLimit, want)
	}

	if quota.Total.Status != StatusUnderQuota || quota.Total.Used != 8735 {
		t.Errorf("total = %+v", quota.Total)
	}

	if len(quota.Modules) != 3 || quota.Modules[ModuleMailbox].Used != 8735 {
		t.Errorf("modules = %+v", quota.Modules)
	}
}

func TestGetCosQuota(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, basePath+"/cos/"+cosID, http.StatusOK, cosQuotaJSON)

	quota, err := newTestClient(srv).GetCosQuota(cosID)
	if err != nil {
		t.Fatalf("GetCosQuota: %v", err)
	}

	assertHeaders(t, srv.LastCall(t))

	want := ComputedLimit{Source: SourceGlobal, Type: LimitUnlimited}
	if quota.ComputedLimit != want {
		t.Errorf("computed limit = %+v, want %+v", quota.ComputedLimit, want)
	}
}

func TestSetQuota(t *testing.T) {
	tests := []struct {
		name  string
		set   func(c *Client) error
		path  string
		limit string
	}{
		{"account limited", func(c *Client) error { return c.SetAccountQuota(accountID, Limited(12345)) },
			"/config/accounts/" + accountID, `{"limit":{"type":"limited","value":12345}}`},
		{"account unlimited", func(c *Client) error { return c.SetAccountQuota(accountID, Unlimited()) },
			"/config/accounts/" + accountID, `{"limit":{"type":"unlimited"}}`},
		{"cos limited", func(c *Client) error { return c.SetCosQuota(cosID, Limited(10737418240)) },
			"/config/cos/" + cosID, `{"limit":{"type":"limited","value":10737418240}}`},
		{"cos unlimited", func(c *Client) error { return c.SetCosQuota(cosID, Unlimited()) },
			"/config/cos/" + cosID, `{"limit":{"type":"unlimited"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := testutil.NewRESTServer(t)
			srv.Reply(http.MethodPut, basePath+tt.path, http.StatusNoContent, "")

			if err := tt.set(newTestClient(srv)); err != nil {
				t.Fatalf("set: %v", err)
			}

			call := srv.LastCall(t)
			assertHeaders(t, call)
			call.AssertBody(t, tt.limit)
		})
	}
}

func TestResetQuota(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodDelete, basePath+"/config/accounts/"+accountID, http.StatusNoContent, "")
	srv.Reply(http.MethodDelete, basePath+"/config/cos/"+cosID, http.StatusNoContent, "")

	client := newTestClient(srv)

	if err := client.ResetAccountQuota(accountID); err != nil {
		t.Fatalf("ResetAccountQuota: %v", err)
	}

	if err := client.ResetCosQuota(cosID); err != nil {
		t.Fatalf("ResetCosQuota: %v", err)
	}

	calls := srv.Calls()
	if len(calls) != 2 {
		t.Fatalf("got %d calls, want 2", len(calls))
	}

	for _, call := range calls {
		assertHeaders(t, call)

		if len(call.Body) != 0 {
			t.Errorf("DELETE sent a body: %s", call.Body)
		}
	}
}

func TestInvalidLimitIsNotSent(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	client := newTestClient(srv)

	for _, limit := range []Limit{
		Limited(0),
		Limited(-1),
		{Type: LimitUnlimited, Value: 12},
		{},
		{Type: "inherited"},
	} {
		if err := client.SetAccountQuota(accountID, limit); !errors.Is(err, ErrInvalidLimit) {
			t.Errorf("SetAccountQuota(%+v) = %v, want ErrInvalidLimit", limit, err)
		}

		if err := client.SetCosQuota(cosID, limit); !errors.Is(err, ErrInvalidLimit) {
			t.Errorf("SetCosQuota(%+v) = %v, want ErrInvalidLimit", limit, err)
		}
	}

	if calls := srv.Calls(); len(calls) != 0 {
		t.Errorf("invalid limits were sent: %+v", calls)
	}
}

func TestEmptyIDIsNotSent(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	client := newTestClient(srv)

	if _, err := client.GetAccountQuota(""); !errors.Is(err, ErrEmptyID) {
		t.Errorf("GetAccountQuota: %v, want ErrEmptyID", err)
	}

	if _, err := client.GetCosQuota(""); !errors.Is(err, ErrEmptyID) {
		t.Errorf("GetCosQuota: %v, want ErrEmptyID", err)
	}

	if err := client.SetAccountQuota("", Unlimited()); !errors.Is(err, ErrEmptyID) {
		t.Errorf("SetAccountQuota: %v, want ErrEmptyID", err)
	}

	if err := client.ResetCosQuota(""); !errors.Is(err, ErrEmptyID) {
		t.Errorf("ResetCosQuota: %v, want ErrEmptyID", err)
	}

	if calls := srv.Calls(); len(calls) != 0 {
		t.Errorf("calls with an empty id were sent: %+v", calls)
	}
}

func TestIDIsEscaped(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, basePath+"/accounts/a%2F..%2Fb", http.StatusOK, accountQuotaJSON)

	if _, err := newTestClient(srv).GetAccountQuota("a/../b"); err != nil {
		t.Fatalf("GetAccountQuota: %v", err)
	}
}

func TestNoToken(t *testing.T) {
	srv := testutil.NewRESTServer(t)

	if _, err := New(srv.URL()).GetAccountQuota(accountID); !errors.Is(err, ErrNoToken) {
		t.Fatalf("err = %v, want ErrNoToken", err)
	}

	if calls := srv.Calls(); len(calls) != 0 {
		t.Errorf("a call without token was sent: %+v", calls)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		message    string
		violations []Violation
		text       string
	}{
		{"plain text", http.StatusBadRequest, "Limit should be greater than 0",
			"Limit should be greater than 0", nil, "cstorage: HTTP 400: Limit should be greater than 0"},
		{"empty", http.StatusUnauthorized, "", "", nil, "cstorage: HTTP 401"},
		{"json", http.StatusBadRequest, noTokenJSON, "Constraint Violation",
			[]Violation{{Field: "getAccountQuota.req.adminToken", Message: "ne doit pas être vide"}},
			"cstorage: HTTP 400: Constraint Violation (getAccountQuota.req.adminToken: ne doit pas être vide)"},
		{"html page", http.StatusNotFound, "<html><body>Not found</body></html>",
			"<html><body>Not found</body></html>", nil, "cstorage: HTTP 404: <html><body>Not found</body></html>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := testutil.NewRESTServer(t)
			srv.Reply(http.MethodGet, basePath+"/accounts/"+accountID, tt.status, tt.body)

			_, err := newTestClient(srv).GetAccountQuota(accountID)

			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v (%T), want *Error", err, err)
			}

			if e.StatusCode != tt.status || e.Message != tt.message || len(e.Violations) != len(tt.violations) {
				t.Errorf("Error = %+v", e)
			}

			for i := range tt.violations {
				if e.Violations[i] != tt.violations[i] {
					t.Errorf("violation %d = %+v, want %+v", i, e.Violations[i], tt.violations[i])
				}
			}

			if e.Error() != tt.text {
				t.Errorf("Error() = %q, want %q", e.Error(), tt.text)
			}

			var httpErr *zimbraConnector.HTTPError
			if !errors.As(err, &httpErr) || httpErr.StatusCode != tt.status {
				t.Errorf("*Error does not unwrap to the HTTPError: %v", err)
			}
		})
	}
}

func TestWithContext(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, basePath+"/cos/"+cosID, http.StatusOK, cosQuotaJSON)

	client := newTestClient(srv)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := client.WithContext(ctx).GetCosQuota(cosID); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}

	// The original client is not bound to the canceled context.
	if _, err := client.GetCosQuota(cosID); err != nil {
		t.Fatalf("GetCosQuota: %v", err)
	}

	// A token set on the original is seen by the copies, and conversely.
	copied := client.WithContext(context.Background())
	client.SetToken("new-token")

	if copied.GetToken() != "new-token" {
		t.Errorf("copy token = %q, want new-token", copied.GetToken())
	}

	copied.SetToken("copy-token")

	if client.GetToken() != "copy-token" {
		t.Errorf("original token = %q, want copy-token", client.GetToken())
	}
}

func TestConcurrentCalls(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodGet, basePath+"/cos/"+cosID, http.StatusOK, cosQuotaJSON)

	client := newTestClient(srv)

	var wg sync.WaitGroup

	for i := range 10 {
		wg.Add(2)

		go func() {
			defer wg.Done()

			if _, err := client.WithContext(context.Background()).GetCosQuota(cosID); err != nil {
				t.Errorf("GetCosQuota: %v", err)
			}
		}()

		go func() {
			defer wg.Done()

			client.SetToken(token + strings.Repeat("x", i))
		}()
	}

	wg.Wait()
}

func TestDebugTracesHideToken(t *testing.T) {
	srv := testutil.NewRESTServer(t)
	srv.Reply(http.MethodPut, basePath+"/config/cos/"+cosID, http.StatusNoContent, "")

	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))

	if err := newTestClient(srv, WithDebugMode(), WithLogger(logger)).SetCosQuota(cosID, Limited(12345)); err != nil {
		t.Fatalf("SetCosQuota: %v", err)
	}

	trace := out.String()
	if strings.Contains(trace, token) {
		t.Errorf("trace leaks the token:\n%s", trace)
	}

	if !strings.Contains(trace, "rest request") || !strings.Contains(trace, "12345") {
		t.Errorf("trace lacks the request:\n%s", trace)
	}
}
