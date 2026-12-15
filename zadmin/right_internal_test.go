package zadmin

import (
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraAdmin"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

func TestCheckRightRequestAccountTarget(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CheckRightRequest", `{"allow":true}`)

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetAccount, By: zimbraCommon.ID, Value: "target-id"},
		zimbraAdmin.RightGrantee{Type: zimbraAdmin.RightGranteeUser, By: zimbraCommon.ID, Value: "grantee-id"},
		zimbraAdmin.RightSendAs,
	)
	if err != nil {
		t.Fatalf("CheckRightRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin",`+
		`"target":{"type":"account","by":"id","_content":"target-id"},`+
		`"grantee":{"type":"usr","by":"id","_content":"grantee-id"},`+
		`"right":{"_content":"sendAs"}}`)

	if !resp.Content.Allow {
		t.Error("expected allow to be true")
	}

	if resp.Content.Via != nil {
		t.Errorf("expected no via, got %+v", resp.Content.Via)
	}
}

func TestCheckRightRequestDistributionListTarget(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CheckRightRequest", `{"allow":false}`)

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetDistributionList, By: zimbraCommon.NAME, Value: "list@example.com"},
		zimbraAdmin.RightGrantee{By: zimbraCommon.NAME, Value: "user@example.com"},
		zimbraAdmin.RightSendAsDistList,
	)
	if err != nil {
		t.Fatalf("CheckRightRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin",`+
		`"target":{"type":"dl","by":"name","_content":"list@example.com"},`+
		`"grantee":{"by":"name","_content":"user@example.com"},`+
		`"right":{"_content":"sendAsDistList"}}`)

	if resp.Content.Allow {
		t.Error("expected allow to be false")
	}
}

func TestCheckRightRequestGlobalTargetWithAttrs(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CheckRightRequest", `{"allow":1}`)

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetGlobal},
		zimbraAdmin.RightGrantee{By: zimbraCommon.ID, Value: "grantee-id"},
		"modifyAccount",
		zimbraCommon.AttrNode{Name: "zimbraMailQuota", Value: "0"},
	)
	if err != nil {
		t.Fatalf("CheckRightRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAdmin",`+
		`"target":{"type":"global"},`+
		`"grantee":{"by":"id","_content":"grantee-id"},`+
		`"right":{"_content":"modifyAccount"},`+
		`"a":[{"n":"zimbraMailQuota","_content":"0"}]}`)

	if !resp.Content.Allow {
		t.Error("expected allow to be true")
	}
}

func TestCheckRightResponseVia(t *testing.T) {
	tests := map[string]string{
		"object": `{"allow":true,"via":{` +
			`"target":{"type":"account","_content":"shared@example.com"},` +
			`"grantee":{"type":"usr","_content":"user@example.com"},` +
			`"right":{"_content":"sendAs"}}}`,
		"arrays with deny": `{"allow":"1","via":[{` +
			`"target":[{"type":"account","_content":"shared@example.com"}],` +
			`"grantee":[{"type":"usr","_content":"user@example.com"}],` +
			`"right":[{"_content":"sendAs","deny":false}]}]}`,
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			zcs, srv := newTestAdmin(t)
			srv.Reply("CheckRightRequest", body)

			resp, err := zcs.CheckRightRequest(
				zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetAccount, By: zimbraCommon.NAME, Value: "shared@example.com"},
				zimbraAdmin.RightGrantee{By: zimbraCommon.NAME, Value: "user@example.com"},
				zimbraAdmin.RightSendAs,
			)
			if err != nil {
				t.Fatalf("CheckRightRequest: %v", err)
			}

			if !resp.Content.Allow {
				t.Error("expected allow to be true")
			}

			want := zimbraAdmin.CheckRightVia{
				Target:  zimbraAdmin.CheckRightViaNode{Type: "account", Value: "shared@example.com"},
				Grantee: zimbraAdmin.CheckRightViaNode{Type: "usr", Value: "user@example.com"},
				Right:   zimbraAdmin.CheckRightViaRight{Value: "sendAs"},
			}
			if resp.Content.Via == nil || *resp.Content.Via != want {
				t.Errorf("via = %+v, want %+v", resp.Content.Via, want)
			}
		})
	}
}

func TestCheckRightResponseDeny(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.Reply("CheckRightRequest", `{"allow":false,"via":[{`+
		`"target":[{"type":"account","_content":"shared@example.com"}],`+
		`"grantee":[{"type":"usr","_content":"user@example.com"}],`+
		`"right":[{"_content":"sendAs","deny":true}]}]}`)

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetAccount, By: zimbraCommon.NAME, Value: "shared@example.com"},
		zimbraAdmin.RightGrantee{Type: zimbraAdmin.RightGranteeUser, By: zimbraCommon.NAME, Value: "user@example.com"},
		zimbraAdmin.RightSendAs,
	)
	if err != nil {
		t.Fatalf("CheckRightRequest: %v", err)
	}

	if resp.Content.Allow {
		t.Error("expected allow to be false")
	}

	if resp.Content.Via == nil || !resp.Content.Via.Right.Deny || resp.Content.Via.Right.Value != "sendAs" {
		t.Errorf("unexpected via: %+v", resp.Content.Via)
	}
}

func TestCheckRightRequestFault(t *testing.T) {
	zcs, srv := newTestAdmin(t)
	srv.ReplyFault("CheckRightRequest", "account.NO_SUCH_ACCOUNT", "no such account: unknown@example.com")

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetAccount, By: zimbraCommon.NAME, Value: "unknown@example.com"},
		zimbraAdmin.RightGrantee{By: zimbraCommon.NAME, Value: "user@example.com"},
		zimbraAdmin.RightSendAs,
	)
	if !zimbraConnector.IsFault(err, "account.NO_SUCH_ACCOUNT") {
		t.Fatalf("expected account.NO_SUCH_ACCOUNT, got %v", err)
	}

	if resp != nil {
		t.Errorf("expected nil response, got %+v", resp)
	}
}
