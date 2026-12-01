package zadmin

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraAdmin"
)

func TestGetAccountRequestSendsApplyCosFalse(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetAccountRequest", `{"account":[{"id":"a1","name":"user@example.com"}]}`)

	if _, err := zcs.GetAccountRequest("", "user@example.com", nil, false); err != nil {
		t.Fatalf("GetAccountRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","account":{"by":"name","_content":"user@example.com"},"applyCos":0}`)
}

func TestGetServerAndDomainSendApplyConfigFalse(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetServerRequest", `{"server":[{"id":"s1"}]}`)
	srv.Reply("GetDomainRequest", `{"domain":[{"id":"d1"}]}`)

	if _, err := zcs.GetServerRequest("s1", "", nil, false); err != nil {
		t.Fatalf("GetServerRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","server":{"by":"id","_content":"s1"},"applyConfig":0}`)

	if _, err := zcs.GetDomainRequest("d1", "", nil, false); err != nil {
		t.Fatalf("GetDomainRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","domain":{"by":"id","_content":"d1"},"applyConfig":0}`)
}

func TestSearchDirectoryRequestExplicitBooleans(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("SearchDirectoryRequest", `{"num":0,"more":true,"searchTotal":250,`+
		`"account":[{"id":"a1","name":"a@example.com"}],"alias":[{"id":"x1","name":"alias@example.com"}]}`)

	resp, err := zcs.SearchDirectoryRequest("(mail=*)", 0, 100, 0, "example.com", false, false, "name",
		zimbraAdmin.SearchTypeList{zimbraAdmin.SearchTypeAccounts, zimbraAdmin.SearchTypeAliases}, false, nil, false)
	if err != nil {
		t.Fatalf("SearchDirectoryRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","query":"(mail=*)","limit":100,"domain":"example.com",`+
		`"applyCos":0,"applyConfig":0,"sortBy":"name","types":"accounts,aliases","sortAscending":0}`)

	c := resp.Content
	if !bool(c.More) || c.SearchTotal != 250 || len(c.Accounts) != 1 || len(c.Aliases) != 1 {
		t.Errorf("unexpected response: %+v", c)
	}
}

func TestGetQuotaUsageRequestOptions(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetQuotaUsageRequest", `{"account":[{"id":"a1","name":"a@example.com","used":10,"limit":100}],"more":true,"searchTotal":2}`)

	resp, err := zcs.GetQuotaUsageRequest("", "example.com", true, func(req *zimbraAdmin.GetQuotaUsageRequest) {
		req.Content.Limit = 1
		req.Content.SortBy = "percentUsed"
		req.Content.SortAscending = false
	})
	if err != nil {
		t.Fatalf("GetQuotaUsageRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","allServers":1,"domain":"example.com","limit":1,`+
		`"sortBy":"percentUsed","sortAscending":0}`)

	if !bool(resp.Content.More) || resp.Content.SearchTotal != 2 || resp.Content.Account[0].Used != 10 {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetQuotaUsageRequestTargetsServer(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetQuotaUsageRequest", `{}`)
	zcs.SetToken("tok")

	if _, err := zcs.GetQuotaUsageRequest("server-2", "", false); err != nil {
		t.Fatalf("GetQuotaUsageRequest: %v", err)
	}

	testutil.AssertJSONEqual(t, srv.LastCall(t).Header,
		`{"_jsns":"urn:zimbra","authToken":"tok","targetServer":"server-2","userAgent":{"name":"gosoap"}}`)
}

func TestWithTargetServer(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("BackupQueryRequest", `{"backup":[{"label":"full-20240101.000000.000","accounts":[{"total":3,"completionCount":3}]}]}`)
	srv.Reply("NoOpRequest", `{}`)
	zcs.SetToken("tok")

	resp, err := zcs.WithTargetServer("server-2").BackupQueryRequest()
	if err != nil {
		t.Fatalf("BackupQueryRequest: %v", err)
	}

	testutil.AssertJSONEqual(t, srv.LastCall(t).Header,
		`{"_jsns":"urn:zimbra","authToken":"tok","targetServer":"server-2","userAgent":{"name":"gosoap"}}`)

	backup := resp.Content.Backups[0]
	if backup.Date() != "20240101" || backup.Account().DiffTotalCompletionCount() != 0 {
		t.Errorf("unexpected backup: %+v", backup)
	}

	// The original client keeps sending requests without target server.
	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("NoOpRequest: %v", err)
	}

	testutil.AssertJSONEqual(t, srv.LastCall(t).Header,
		`{"_jsns":"urn:zimbra","authToken":"tok","userAgent":{"name":"gosoap"}}`)
}

func TestZBackupHelpersDoNotPanic(t *testing.T) {
	var b zimbraAdmin.ZBackup

	if b.Account() != nil {
		t.Error("Account() of a backup without accounts should be nil")
	}

	b.Label = "short"
	if b.Date() != "" {
		t.Errorf("Date() of a short label = %q, want empty", b.Date())
	}
}

func TestModifyDistributionListResponse(t *testing.T) {
	var resp zimbraAdmin.ModifyDistributionListResponse

	if err := json.Unmarshal([]byte(`{"ModifyDistributionListResponse":{"dl":[{"id":"dl-1","name":"team@example.com"}]}}`), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Content.Dls) != 1 || resp.Content.Dls[0].ID != "dl-1" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetLicenseResponse(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetLicenseRequest", `{"license":[{"attr":[{"name":"AccountsLimit","_content":"100"}]}]}`)

	resp, err := zcs.GetLicenseRequest()
	if err != nil {
		t.Fatalf("GetLicenseRequest: %v", err)
	}

	attrs := resp.Content.License[0].Attributs
	if len(attrs) != 1 || attrs[0].Name != "AccountsLimit" || attrs[0].Value != "100" {
		t.Errorf("unexpected license attributes: %+v", attrs)
	}
}

func TestCreateAccountWithoutAttrs(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CreateAccountRequest", `{"account":[{"id":"a1"}]}`)

	if _, err := zcs.CreateAccountRequest("user@example.com", "secret", nil); err != nil {
		t.Fatalf("CreateAccountRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","name":"user@example.com","password":"secret"}`)
}
