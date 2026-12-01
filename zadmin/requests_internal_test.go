package zadmin

import (
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraAccount"
	"github.com/RaoH37/gosoap/v2/zimbraAdmin"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

func TestCountObjectsRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CountObjectsRequest", `{"num":42,"type":"userAccount"}`)

	resp, err := zcs.CountObjectsRequest(zimbraAdmin.CountObjectsUserAccount)
	if err != nil {
		t.Fatalf("CountObjectsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","type":"userAccount"}`)

	if resp.Content.Num != 42 || resp.Content.Type != zimbraAdmin.CountObjectsUserAccount {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestCountObjectsRequestByDomain(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CountObjectsRequest", `{"num":3,"type":"dl"}`)

	if _, err := zcs.CountObjectsRequest(zimbraAdmin.CountObjectsDistributionList, "a.example.com", "b.example.com"); err != nil {
		t.Fatalf("CountObjectsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","type":"dl","domain":[`+
		`{"by":"name","_content":"a.example.com"},{"by":"name","_content":"b.example.com"}]}`)
}

func TestFlushCacheRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("FlushCacheRequest", `{}`)

	err := zcs.FlushCacheRequest(zimbraAdmin.CacheTypeList{zimbraAdmin.CacheTypeAccount}, true,
		zimbraCommon.NewByNode(zimbraCommon.ID, "account-id"))
	if err != nil {
		t.Fatalf("FlushCacheRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","cache":{"type":"account","allServers":1,`+
		`"entry":[{"by":"id","_content":"account-id"}]}}`)
}

func TestFlushCacheRequestWholeCaches(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("FlushCacheRequest", `{}`)

	err := zcs.FlushCacheRequest(zimbraAdmin.CacheTypeList{zimbraAdmin.CacheTypeCos, zimbraAdmin.CacheTypeDomain}, false)
	if err != nil {
		t.Fatalf("FlushCacheRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","cache":{"type":"cos,domain","allServers":0}}`)
}

func TestGetVersionInfoRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetVersionInfoRequest", `{"info":[{"type":"NETWORK","version":"10.1.0_GA_4655","release":"20240613",`+
		`"buildDate":"20240613-0000","host":"build","majorversion":"10","minorversion":1,"microversion":"0","platform":"RHEL8_64"}]}`)

	resp, err := zcs.GetVersionInfoRequest()
	if err != nil {
		t.Fatalf("GetVersionInfoRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin"}`)

	if len(resp.Content.Info) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content)
	}

	info := resp.Content.Info[0]
	if info.Version != "10.1.0_GA_4655" || info.MajorVersion != "10" || info.MinorVersion != "1" || info.Platform != "RHEL8_64" {
		t.Errorf("unexpected version info: %+v", info)
	}
}

func TestGetMailboxRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetMailboxRequest", `{"mbox":[{"mbxid":12,"s":123456789}]}`)

	resp, err := zcs.GetMailboxRequest("account-id")
	if err != nil {
		t.Fatalf("GetMailboxRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","mbox":{"id":"account-id"}}`)

	if len(resp.Content.Mbox) != 1 || resp.Content.Mbox[0].MailboxID != 12 || resp.Content.Mbox[0].Size != 123456789 {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetAccountMembershipRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetAccountMembershipRequest", `{"dl":[`+
		`{"id":"dl-1","name":"team@example.com","a":[{"n":"zimbraMailStatus","_content":"enabled"}]},`+
		`{"id":"dl-2","name":"all@example.com","via":"team@example.com"}]}`)

	resp, err := zcs.GetAccountMembershipRequest("", "user@example.com")
	if err != nil {
		t.Fatalf("GetAccountMembershipRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","account":{"by":"name","_content":"user@example.com"}}`)

	dls := resp.Content.DistributionLists
	if len(dls) != 2 || dls[0].ID != "dl-1" || len(dls[0].Attrs) != 1 || dls[1].Via != "team@example.com" {
		t.Errorf("unexpected response: %+v", dls)
	}
}

func TestGetDistributionListMembershipRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("GetDistributionListMembershipRequest", `{"dl":[{"id":"dl-2","name":"all@example.com"}]}`)

	resp, err := zcs.GetDistributionListMembershipRequest("dl-1", "", 10, 20)
	if err != nil {
		t.Fatalf("GetDistributionListMembershipRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin","dl":{"by":"id","_content":"dl-1"},"limit":10,"offset":20}`)

	if len(resp.Content.DistributionLists) != 1 || resp.Content.DistributionLists[0].Name != "all@example.com" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestDistributionListActionRequest(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("DistributionListActionRequest", `{}`)

	action := zimbraAccount.NewDistributionListOwnersAction(zimbraAccount.DistributionListRemoveOwners, "a@example.com")

	if err := zcs.DistributionListActionRequest("dl-1", "", action); err != nil {
		t.Fatalf("DistributionListActionRequest: %v", err)
	}

	call := srv.LastCall(t)

	if call.Path != "/service/admin/soap/DistributionListActionRequest" {
		t.Errorf("path = %q, want the admin endpoint", call.Path)
	}

	call.AssertBody(t, `{"_jsns":"urn:zimbraAccount","dl":{"by":"id","_content":"dl-1"},`+
		`"action":{"op":"removeOwners","owner":[{"type":"usr","by":"name","_content":"a@example.com"}]}}`)
}
