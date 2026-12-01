package zmailbox

import (
	"testing"

	"github.com/RaoH37/gosoap/zimbraAccount"
	"github.com/RaoH37/gosoap/zimbraCommon"
	"github.com/RaoH37/gosoap/zimbraMail"
)

func TestCreateIdentityRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateIdentityRequest",
		`{"identity":[{"id":"ident-1","name":"work","_attrs":{"zimbraPrefFromAddress":"work@example.com"}}]}`)

	resp, err := zm.CreateIdentityRequest("work", map[string]any{"zimbraPrefFromAddress": "work@example.com"})
	if err != nil {
		t.Fatalf("CreateIdentityRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","identity":{"name":"work","_attrs":{"zimbraPrefFromAddress":"work@example.com"}}}`)

	if len(resp.Content.Identity) != 1 || resp.Content.Identity[0].ID != "ident-1" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestModifyIdentityRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyIdentityRequest", `{}`)

	if err := zm.ModifyIdentityRequest("ident-1", map[string]any{"zimbraPrefFromDisplay": "Work"}); err != nil {
		t.Fatalf("ModifyIdentityRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","identity":{"id":"ident-1","_attrs":{"zimbraPrefFromDisplay":"Work"}}}`)
}

func TestDeleteIdentityRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("DeleteIdentityRequest", `{}`)

	if err := zm.DeleteIdentityRequest("ident-1"); err != nil {
		t.Fatalf("DeleteIdentityRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","identity":{"id":"ident-1"}}`)
}

func TestCreateSignatureRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateSignatureRequest", `{"signature":[{"id":"sig-1","name":"default"}]}`)

	resp, err := zm.CreateSignatureRequest("default", zimbraAccount.SignatureContentHTML, "<b>Me</b>")
	if err != nil {
		t.Fatalf("CreateSignatureRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","signature":{"name":"default","content":[{"type":"text/html","_content":"<b>Me</b>"}]}}`)

	if len(resp.Content.Signature) != 1 || resp.Content.Signature[0].ID != "sig-1" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestModifySignatureRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifySignatureRequest", `{}`)

	content := zimbraAccount.ZimbraSignatureContent{ContentType: zimbraAccount.SignatureContentText, Value: "Me"}

	if err := zm.ModifySignatureRequest("sig-1", "renamed", content); err != nil {
		t.Fatalf("ModifySignatureRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","signature":{"id":"sig-1","name":"renamed","content":[{"type":"text/plain","_content":"Me"}]}}`)
}

func TestModifySignatureRequestRenameOnly(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifySignatureRequest", `{}`)

	if err := zm.ModifySignatureRequest("sig-1", "renamed"); err != nil {
		t.Fatalf("ModifySignatureRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","signature":{"id":"sig-1","name":"renamed"}}`)
}

func TestDeleteSignatureRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("DeleteSignatureRequest", `{}`)

	if err := zm.DeleteSignatureRequest("sig-1"); err != nil {
		t.Fatalf("DeleteSignatureRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","signature":{"id":"sig-1"}}`)
}

func TestModifyPrefsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyPrefsRequest", `{}`)

	err := zm.ModifyPrefsRequest(map[string]any{
		"zimbraPrefLocale":                   "fr",
		"+zimbraPrefMailForwardingAddress":   "other@example.com",
		"zimbraPrefOutOfOfficeDirectAddress": []string{"a@example.com", "b@example.com"},
	})
	if err != nil {
		t.Fatalf("ModifyPrefsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","_attrs":{`+
		`"zimbraPrefLocale":"fr",`+
		`"+zimbraPrefMailForwardingAddress":"other@example.com",`+
		`"zimbraPrefOutOfOfficeDirectAddress":["a@example.com","b@example.com"]}}`)
}

func TestGrantRightsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GrantRightsRequest", `{"ace":[{"right":"sendAs","gt":"usr","zid":"zid-1","d":"other@example.com"}]}`)

	resp, err := zm.GrantRightsRequest(zimbraAccount.AceNode{
		Right:       "sendAs",
		GranteeType: zimbraAccount.AceGranteeUser,
		GranteeName: "other@example.com",
	})
	if err != nil {
		t.Fatalf("GrantRightsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","ace":[{"right":"sendAs","gt":"usr","d":"other@example.com"}]}`)

	if len(resp.Content.Rights) != 1 || resp.Content.Rights[0].ZID != "zid-1" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestRevokeRightsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("RevokeRightsRequest", `{"ace":[{"right":"sendAs","gt":"usr","zid":"zid-1"}]}`)

	resp, err := zm.RevokeRightsRequest(zimbraAccount.AceNode{
		Right:       "sendAs",
		GranteeType: zimbraAccount.AceGranteeUser,
		ZID:         "zid-1",
	})
	if err != nil {
		t.Fatalf("RevokeRightsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","ace":[{"right":"sendAs","gt":"usr","zid":"zid-1"}]}`)

	if len(resp.Content.Rights) != 1 {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestAddMsgRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("AddMsgRequest", `{"m":[{"id":"300"}]}`)

	const eml = "From: a@example.com\r\nSubject: hi\r\n\r\nbody"

	resp, err := zm.AddMsgRequest("2", eml, func(req *zimbraMail.AddMsgRequest) {
		req.Content.Message.Flags = "u"
		req.Content.Message.Tags = zimbraCommon.StringList{"work", "urgent"}
		req.Content.Message.Date = 1700000000000
	})
	if err != nil {
		t.Fatalf("AddMsgRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{"l":"2","f":"u","tn":"work,urgent","d":1700000000000,`+
		`"content":{"_content":"From: a@example.com\r\nSubject: hi\r\n\r\nbody"}}}`)

	if len(resp.Content.Message) != 1 || resp.Content.Message[0].ID != "300" {
		t.Errorf("unexpected response: %+v", resp.Content.Message)
	}
}

func TestAddMsgRequestMinimal(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("AddMsgRequest", `{"m":[{"id":"300"}]}`)

	if _, err := zm.AddMsgRequest("2", "eml", nil); err != nil {
		t.Fatalf("AddMsgRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{"l":"2","content":{"_content":"eml"}}}`)
}

func TestCreateMountpointRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateMountpointRequest",
		`{"link":[{"id":"400","name":"Shared","l":"1","view":"message","zid":"owner-zid","rid":"257","owner":"owner@example.com"}]}`)

	resp, err := zm.CreateMountpointRequest("Shared", "1", zimbraMail.FolderViewMessage, "owner-zid", "257",
		func(req *zimbraMail.CreateMountpointRequest) {
			req.Content.Link.Color = 2
		})
	if err != nil {
		t.Fatalf("CreateMountpointRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraMail","link":{"name":"Shared","l":"1","view":"message","zid":"owner-zid","rid":"257","color":2}}`)

	if len(resp.Content.Link) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content.Link)
	}

	link := resp.Content.Link[0]
	if link.ID != "400" || link.OwnerName != "owner@example.com" || link.RemoteID != "257" {
		t.Errorf("unexpected response: %+v", link)
	}
}

func TestCreateTagRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateTagRequest", `{"tag":[{"id":"64","name":"work","color":3,"rgb":"#FF0000","n":0}]}`)

	resp, err := zm.CreateTagRequest("work", func(req *zimbraMail.CreateTagRequest) {
		req.Content.Tag.RGB = "#FF0000"
	})
	if err != nil {
		t.Fatalf("CreateTagRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","tag":{"name":"work","rgb":"#FF0000"}}`)

	if len(resp.Content.Tag) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content.Tag)
	}

	tag := resp.Content.Tag[0]
	if tag.ID != "64" || tag.Name != "work" || tag.RGB != "#FF0000" {
		t.Errorf("unexpected response: %+v", tag)
	}
}

func TestItemActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ItemActionRequest", `{"action":{"id":"300,301","op":"move","nei":"999"}}`)

	action := zimbraMail.NewActionSelector(zimbraMail.ItemOperationMove, "300", "301", "999").WithFolder("5")

	resp, err := zm.ItemActionRequest(action)
	if err != nil {
		t.Fatalf("ItemActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"move","id":"300,301,999","l":"5"}}`)

	if resp.Content.Action.IDs != "300,301" || resp.Content.Action.NonExistentIDs != "999" {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestItemActionRequestUnread(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ItemActionRequest", `{"action":{"id":"300","op":"!read"}}`)

	if _, err := zm.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationRead.Not(), "300")); err != nil {
		t.Fatalf("ItemActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"!read","id":"300"}}`)
}

func TestItemActionRequestArrayResult(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ItemActionRequest", `{"action":[{"id":"300","op":"trash"}]}`)

	resp, err := zm.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationTrash, "300"))
	if err != nil {
		t.Fatalf("ItemActionRequest: %v", err)
	}

	if resp.Content.Action.IDs != "300" || resp.Content.Action.Op != zimbraMail.ItemOperationTrash {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}
