package zmailbox

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraAccount"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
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

func TestGetAccountInfoRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetAccountInfoRequest", `{"name":[{"_content":"user@example.com"}],`+
		`"_attrs":{"zimbraId":"zid-1","zimbraMailHost":"mbx1.example.com"},`+
		`"soapURL":[{"_content":"https://mbx1.example.com/service/soap/"}],"publicURL":"https://mail.example.com"}`)

	resp, err := zm.GetAccountInfoRequest("", "user@example.com")
	if err != nil {
		t.Fatalf("GetAccountInfoRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","account":{"by":"name","_content":"user@example.com"}}`)

	c := resp.Content
	if c.Name != "user@example.com" || c.Attrs["zimbraMailHost"] != "mbx1.example.com" ||
		c.SoapURL != "https://mbx1.example.com/service/soap/" || c.PublicURL != "https://mail.example.com" {
		t.Errorf("unexpected response: %+v", c)
	}
}

func TestGetPrefsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetPrefsRequest", `{"_attrs":{"zimbraPrefLocale":"fr",`+
		`"zimbraPrefMailForwardingAddress":["a@example.com","b@example.com"]}}`)

	resp, err := zm.GetPrefsRequest("zimbraPrefLocale", "zimbraPrefMailForwardingAddress")
	if err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","pref":[{"name":"zimbraPrefLocale"},{"name":"zimbraPrefMailForwardingAddress"}]}`)

	if got := resp.Content.Values("zimbraPrefLocale"); len(got) != 1 || got[0] != "fr" {
		t.Errorf("Values(zimbraPrefLocale) = %v", got)
	}

	if got := resp.Content.Values("zimbraPrefMailForwardingAddress"); len(got) != 2 || got[1] != "b@example.com" {
		t.Errorf("Values(zimbraPrefMailForwardingAddress) = %v", got)
	}

	if got := resp.Content.Values("unknown"); got != nil {
		t.Errorf("Values(unknown) = %v, want nil", got)
	}
}

func TestGetPrefsRequestAll(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetPrefsRequest", `{"_attrs":{}}`)

	if _, err := zm.GetPrefsRequest(); err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount"}`)
}

func TestGetRightsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetRightsRequest", `{"ace":[{"right":"sendAs","gt":"usr","zid":"zid-2","d":"other@example.com"}]}`)

	resp, err := zm.GetRightsRequest("sendAs", "sendOnBehalfOf")
	if err != nil {
		t.Fatalf("GetRightsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","ace":[{"right":"sendAs"},{"right":"sendOnBehalfOf"}]}`)

	if len(resp.Content.Rights) != 1 || resp.Content.Rights[0].GranteeName != "other@example.com" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetShareInfoRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetShareInfoRequest", `{"share":[{"ownerId":"zid-2","ownerEmail":"owner@example.com",`+
		`"folderId":257,"folderPath":"/Shared","view":"message","rights":"r","granteeType":"usr","mid":"400"}]}`)

	resp, err := zm.GetShareInfoRequest("owner@example.com", false)
	if err != nil {
		t.Fatalf("GetShareInfoRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraAccount","includeSelf":0,"owner":{"by":"name","_content":"owner@example.com"}}`)

	if len(resp.Content.Shares) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content)
	}

	share := resp.Content.Shares[0]
	if share.FolderID != "257" || share.MountpointID != "400" || share.OwnerEmail != "owner@example.com" {
		t.Errorf("unexpected share: %+v", share)
	}
}

func TestGetShareInfoRequestAllOwners(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetShareInfoRequest", `{}`)

	resp, err := zm.GetShareInfoRequest("", true)
	if err != nil {
		t.Fatalf("GetShareInfoRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","includeSelf":1}`)

	if len(resp.Content.Shares) != 0 {
		t.Errorf("expected no share, got %+v", resp.Content.Shares)
	}
}

func TestDistributionListActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("DistributionListActionRequest", `{}`)

	action := zimbraAccount.NewDistributionListOwnersAction(zimbraAccount.DistributionListAddOwners,
		"a@example.com", "b@example.com")

	if err := zm.DistributionListActionRequest("dl-1", "", action); err != nil {
		t.Fatalf("DistributionListActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","dl":{"by":"id","_content":"dl-1"},`+
		`"action":{"op":"addOwners","owner":[`+
		`{"type":"usr","by":"name","_content":"a@example.com"},{"type":"usr","by":"name","_content":"b@example.com"}]}}`)
}

func TestDistributionListActionRequestRename(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("DistributionListActionRequest", `{}`)

	action := zimbraAccount.DistributionListActionNode{
		Op:      zimbraAccount.DistributionListRename,
		NewName: &zimbraCommon.ContentString{Content: "new@example.com"},
	}

	if err := zm.DistributionListActionRequest("", "old@example.com", action); err != nil {
		t.Fatalf("DistributionListActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraAccount","dl":{"by":"name","_content":"old@example.com"},`+
		`"action":{"op":"rename","newName":{"_content":"new@example.com"}}}`)
}

func TestFolderActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("FolderActionRequest", `{"action":{"id":"257","op":"grant","zid":"zid-2"}}`)

	action := zimbraMail.NewFolderGrantAction("257", zimbraCommon.GrantNode{
		Perm:        "r",
		GranteeType: zimbraMail.FolderGranteeUser,
		GranteeName: "other@example.com",
	})

	resp, err := zm.FolderActionRequest(action)
	if err != nil {
		t.Fatalf("FolderActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail",`+
		`"action":{"op":"grant","id":"257","grant":{"perm":"r","gt":"usr","d":"other@example.com"}}}`)

	if resp.Content.Action.IDs != "257" || resp.Content.Action.Op != zimbraMail.ItemOperationGrant {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestTagActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("TagActionRequest", `{"action":{"id":"64","op":"rename"}}`)

	resp, err := zm.TagActionRequest(zimbraMail.NewTagActionSelector(zimbraMail.ItemOperationRename, "64").WithName("Renamed"))
	if err != nil {
		t.Fatalf("TagActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"rename","id":"64","name":"Renamed"}}`)

	if resp.Content.Action.IDs != "64" || resp.Content.Action.Op != zimbraMail.ItemOperationRename {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestConvActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ConvActionRequest", `{"action":{"id":"-300","op":"!read"}}`)

	resp, err := zm.ConvActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationRead.Not(), "-300").WithConstraint("-tj"))
	if err != nil {
		t.Fatalf("ConvActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"!read","id":"-300","tcon":"-tj"}}`)

	if resp.Content.Action.IDs != "-300" || resp.Content.Action.Op != zimbraMail.ItemOperationRead.Not() {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestContactActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ContactActionRequest", `{"action":{"id":"800","op":"update"}}`)

	action := zimbraMail.NewContactActionSelector(zimbraMail.ItemOperationUpdate, "800").
		WithFolder("7").
		WithAttrs(zimbraCommon.AttrsNode{{Name: "company", Value: "Example"}})

	resp, err := zm.ContactActionRequest(action)
	if err != nil {
		t.Fatalf("ContactActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"update","id":"800","l":"7",`+
		`"a":[{"n":"company","_content":"Example"}]}}`)

	if resp.Content.Action.IDs != "800" || resp.Content.Action.Op != zimbraMail.ItemOperationUpdate {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestCreateSearchFolderRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateSearchFolderRequest", `{"search":[{"id":"500","name":"Unread","l":"1",`+
		`"query":"is:unread","types":"message","sortBy":"dateDesc","absFolderPath":"/Unread"}]}`)

	resp, err := zm.CreateSearchFolderRequest("Unread", "is:unread", "1", func(req *zimbraMail.CreateSearchFolderRequest) {
		req.Content.Search.Types = "message"
		req.Content.Search.SortBy = "dateDesc"
		req.Content.Search.Color = 2
	})
	if err != nil {
		t.Fatalf("CreateSearchFolderRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","search":{"name":"Unread","query":"is:unread",`+
		`"types":"message","sortBy":"dateDesc","l":"1","color":2}}`)

	if len(resp.Content.Search) != 1 || resp.Content.Search[0].ID != "500" || resp.Content.Search[0].Query != "is:unread" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetSearchFolderRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetSearchFolderRequest", `{"search":[{"id":"500","name":"Unread","query":"is:unread"},`+
		`{"id":"501","name":"Flagged","query":"is:flagged"}]}`)

	resp, err := zm.GetSearchFolderRequest()
	if err != nil {
		t.Fatalf("GetSearchFolderRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail"}`)

	if len(resp.Content.Search) != 2 || resp.Content.Search[1].Name != "Flagged" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestModifySearchFolderRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifySearchFolderRequest", `{}`)

	err := zm.ModifySearchFolderRequest("500", "is:unread in:inbox", func(req *zimbraMail.ModifySearchFolderRequest) {
		req.Content.Search.Types = "conversation"
	})
	if err != nil {
		t.Fatalf("ModifySearchFolderRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraMail","search":{"id":"500","query":"is:unread in:inbox","types":"conversation"}}`)
}

func TestGetTagRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetTagRequest", `{"tag":[{"id":"64","name":"work","color":3,"u":2,"n":10},{"id":"65","name":"home","rgb":"#00FF00"}]}`)

	resp, err := zm.GetTagRequest()
	if err != nil {
		t.Fatalf("GetTagRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail"}`)

	tags := resp.Content.Tags
	if len(tags) != 2 || tags[0].Count != 10 || tags[0].Unread != 2 || tags[1].RGB != "#00FF00" {
		t.Errorf("unexpected response: %+v", tags)
	}
}

func TestCreateFolderRequestFlags(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateFolderRequest", `{"folder":[{"id":"600","name":"Checked","l":"1"}]}`)

	_, err := zm.CreateFolderRequest("Checked", zimbraMail.FolderViewMessage, "1", func(req *zimbraMail.CreateFolderRequest) {
		req.Content.Folder.Flags = "#"
	})
	if err != nil {
		t.Fatalf("CreateFolderRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","folder":{"name":"Checked","view":"message","f":"#","l":"1"}}`)
}

func TestGetMsgRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetMsgRequest", `{"m":[{"id":"300","su":"Report","mp":[{"part":"1","ct":"text/plain","body":true,"content":"Hi"}]}]}`)

	resp, err := zm.GetMsgRequest("300", nil)
	if err != nil {
		t.Fatalf("GetMsgRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{"id":"300","html":1}}`)

	if len(resp.Content.Messages) != 1 || resp.Content.Messages[0].TextBody() != "Hi" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetMsgRequestOptions(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetMsgRequest", `{"m":[{"id":"300"}]}`)

	_, err := zm.GetMsgRequest("300", func(req *zimbraMail.GetMsgRequest) {
		read := zimbraCommon.ZBool(true)
		req.Content.Message.Read = &read
		req.Content.Message.MaxLength = 1024
		req.Content.Message.Headers = []zimbraMail.AttributeName{{Name: "List-Id"}}
	})
	if err != nil {
		t.Fatalf("GetMsgRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraMail","m":{"id":"300","html":1,"read":1,"max":1024,"header":[{"n":"List-Id"}]}}`)
}

func TestGetMsgRequestHeaders(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetMsgRequest", `{"m":[{"id":"300","_attrs":{`+
		`"To":"=?UTF-8?Q?Ren=C3=A9?= <rene@example.com>","Received":["from a","from b"]}}]}`)

	resp, err := zm.GetMsgRequest("300", func(req *zimbraMail.GetMsgRequest) {
		req.Content.Message.Headers = []zimbraMail.AttributeName{{Name: "To"}, {Name: "Cc"}, {Name: "Received"}}
	})
	if err != nil {
		t.Fatalf("GetMsgRequest: %v", err)
	}

	m := resp.Content.Messages[0]
	if to := m.HeaderValues("to"); len(to) != 1 || to[0] != "=?UTF-8?Q?Ren=C3=A9?= <rene@example.com>" {
		t.Errorf("To = %q", to)
	}

	if received := m.HeaderValues("Received"); len(received) != 2 || received[1] != "from b" {
		t.Errorf("Received = %q", received)
	}

	if cc := m.HeaderValues("Cc"); cc != nil {
		t.Errorf("Cc = %q, want none", cc)
	}
}

func TestMsgActionRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("MsgActionRequest", `{"action":{"id":"300,301","op":"spam"}}`)

	resp, err := zm.MsgActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationSpam, "300", "301"))
	if err != nil {
		t.Fatalf("MsgActionRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","action":{"op":"spam","id":"300,301"}}`)

	if resp.Content.Action.IDs != "300,301" {
		t.Errorf("unexpected response: %+v", resp.Content.Action)
	}
}

func TestSendMsgRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SendMsgRequest", `{"m":[{"id":"700"}]}`)

	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "a@example.com"})
	msg.Attach = &zimbraMail.AttachmentsToSend{
		Parts: []zimbraMail.MessagePartRef{{MessageID: "300", Part: "2"}},
	}

	resp, err := zm.SendMsgRequest(msg, nil)
	if err != nil {
		t.Fatalf("SendMsgRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{
		"e":[{"t":"t","a":"a@example.com"}],
		"su":{"_content":"Hello"},
		"mp":[{"ct":"text/plain","content":{"_content":"Hi"}}],
		"attach":{"mp":[{"mid":"300","part":"2"}]}}}`)

	if len(resp.Content.Messages) != 1 || resp.Content.Messages[0].ID != "700" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

// TestSaveDraftRequest creates a draft with an uploaded attachment, then
// replaces it; the replies are those of Carbonio CE 202610.
func TestSaveDraftRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SaveDraftRequest", `{"m":[{"s":687,"d":1797617361000,"l":"6","cid":"-304","f":"sad","rev":3758,"id":"304",
		"fr":"draft 1","su":"unittest.capture","e":[{"a":"unittest.capture@example.invalid","p":"unittest capture","t":"t"}],
		"mp":[{"part":"TEXT","ct":"multipart/mixed","mp":[
			{"part":"1","ct":"text/plain","s":7,"body":true,"content":"draft 1"},
			{"part":"2","ct":"text/plain","s":13,"cd":"attachment","filename":"capture.txt"}]}]}]}`)

	msg := zimbraMail.NewMsgToSend("unittest.capture", "draft 1", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "unittest.capture@example.invalid"})
	msg.Attach = &zimbraMail.AttachmentsToSend{UploadIDs: "667eba23:ad8f92ed"}

	resp, err := zm.SaveDraftRequest(zimbraMail.SaveDraftMsg{MsgToSend: msg}, nil)
	if err != nil {
		t.Fatalf("SaveDraftRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{
		"e":[{"t":"t","a":"unittest.capture@example.invalid"}],
		"su":{"_content":"unittest.capture"},
		"mp":[{"ct":"text/plain","content":{"_content":"draft 1"}}],
		"attach":{"aid":"667eba23:ad8f92ed"}}}`)

	if len(resp.Content.Messages) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content)
	}

	draft := resp.Content.Messages[0]
	if draft.ID != "304" || draft.FolderID != "6" || draft.Revision != 3758 || len(draft.Parts) != 1 || len(draft.Parts[0].Parts) != 2 ||
		draft.Parts[0].Parts[1].Filename != "capture.txt" {
		t.Errorf("unexpected draft: %+v", draft)
	}

	// Replacing the draft: its id is sent, and kept by the server.
	srv.Reply("SaveDraftRequest", `{"m":[{"id":"304","l":"6","rev":3760,"su":"unittest.capture"}]}`)

	resp, err = zm.SaveDraftRequest(zimbraMail.SaveDraftMsg{
		ID:        "304",
		MsgToSend: zimbraMail.NewMsgToSend("unittest.capture", "draft 2", ""),
	}, nil)
	if err != nil {
		t.Fatalf("SaveDraftRequest (replace): %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","m":{"id":"304",
		"su":{"_content":"unittest.capture"},
		"mp":[{"ct":"text/plain","content":{"_content":"draft 2"}}]}}`)

	if resp.Content.Messages[0].ID != "304" || resp.Content.Messages[0].Revision != 3760 {
		t.Errorf("unexpected replaced draft: %+v", resp.Content.Messages[0])
	}
}

// TestSendMsgRequestSendUID sends the same message twice with the same send
// id, as a retry after a lost response would: the server answers the
// duplicate with the id of the first send.
func TestSendMsgRequestSendUID(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SendMsgRequest", `{"m":[{"id":"701"}]}`)

	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "a@example.com"})
	withUID := func(req *zimbraMail.SendMsgRequest) { req.Content.SendUID = "3f2c9e1a-uid" }

	for attempt := 1; attempt <= 2; attempt++ {
		resp, err := zm.SendMsgRequest(msg, withUID)
		if err != nil {
			t.Fatalf("SendMsgRequest (attempt %d): %v", attempt, err)
		}

		srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","suid":"3f2c9e1a-uid","m":{
			"e":[{"t":"t","a":"a@example.com"}],
			"su":{"_content":"Hello"},
			"mp":[{"ct":"text/plain","content":{"_content":"Hi"}}]}}`)

		if len(resp.Content.Messages) != 1 || resp.Content.Messages[0].ID != "701" {
			t.Errorf("attempt %d: unexpected response: %+v", attempt, resp.Content)
		}
	}
}

func TestSendMsgRequestNoSave(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SendMsgRequest", `{}`)

	msg := zimbraMail.NewMsgToSend("Hello", "Hi", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: "a@example.com"})

	_, err := zm.SendMsgRequest(msg, func(req *zimbraMail.SendMsgRequest) {
		noSave := zimbraCommon.ZBool(true)
		req.Content.NoSave = &noSave
	})
	if err != nil {
		t.Fatalf("SendMsgRequest: %v", err)
	}

	var body struct {
		NoSave int `json:"noSave"`
	}
	srv.LastCall(t).Decode(t, &body)

	if body.NoSave != 1 {
		t.Errorf("noSave = %d, want 1", body.NoSave)
	}
}

func TestGetContactsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetContactsRequest", `{"cn":[{"id":"800","l":"7","fileAsStr":"Doe, John","_attrs":{"email":"john@example.com"}}]}`)

	resp, err := zm.GetContactsRequest(zimbraMail.ContactsFolderID, nil)
	if err != nil {
		t.Fatalf("GetContactsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","l":"7"}`)

	if len(resp.Content.Contacts) != 1 || resp.Content.Contacts[0].Value("email") != "john@example.com" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestGetContactsRequestOptions(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetContactsRequest", `{}`)

	_, err := zm.GetContactsRequest("", func(req *zimbraMail.GetContactsRequest) {
		req.Content.Contacts = []zimbraMail.MessageRef{{ID: "800"}, {ID: "801"}}
		req.Content.Attrs = []zimbraMail.AttributeName{{Name: "email"}}
	})
	if err != nil {
		t.Fatalf("GetContactsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","cn":[{"id":"800"},{"id":"801"}],"a":[{"n":"email"}]}`)
}

func TestCreateContactRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateContactRequest", `{"cn":[{"id":"800","l":"7"}]}`)

	attrs := zimbraCommon.AttrsNode{
		{Name: "firstName", Value: "John"},
		{Name: "email", Value: "john@example.com"},
	}

	resp, err := zm.CreateContactRequest(zimbraMail.ContactsFolderID, attrs, func(req *zimbraMail.CreateContactRequest) {
		req.Content.Contact.TagNames = "work"
	})
	if err != nil {
		t.Fatalf("CreateContactRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","cn":{"l":"7","tn":"work","a":[`+
		`{"n":"firstName","_content":"John"},{"n":"email","_content":"john@example.com"}]}}`)

	if len(resp.Content.Contacts) != 1 || resp.Content.Contacts[0].ID != "800" {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

func TestCreateContactGroupRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("CreateContactRequest", `{"cn":[{"id":"801","l":"7"}]}`)

	_, err := zm.CreateContactGroupRequest(zimbraMail.ContactsFolderID, "Team",
		zimbraMail.ContactGroupMember{Type: zimbraMail.ContactMemberInline, Value: "a@example.com"},
		zimbraMail.ContactGroupMember{Type: zimbraMail.ContactMemberContact, Value: "800"})
	if err != nil {
		t.Fatalf("CreateContactGroupRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","cn":{"l":"7","a":[`+
		`{"n":"nickname","_content":"Team"},{"n":"fullName","_content":"Team"},`+
		`{"n":"fileAs","_content":"8:Team"},{"n":"type","_content":"group"}],`+
		`"m":[{"type":"I","value":"a@example.com"},{"type":"C","value":"800"}]}}`)
}

func TestModifyContactRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyContactRequest", `{"cn":[{"id":"801"}]}`)

	_, err := zm.ModifyContactRequest("801", nil, func(req *zimbraMail.ModifyContactRequest) {
		req.Content.Contact.Members = []zimbraMail.ContactGroupMember{
			{Type: zimbraMail.ContactMemberInline, Value: "b@example.com", Op: zimbraMail.ContactMemberAdd},
			{Type: zimbraMail.ContactMemberInline, Value: "a@example.com", Op: zimbraMail.ContactMemberRemove},
		}
	})
	if err != nil {
		t.Fatalf("ModifyContactRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","cn":{"id":"801","m":[`+
		`{"type":"I","value":"b@example.com","op":"+"},{"type":"I","value":"a@example.com","op":"-"}]}}`)
}

func TestModifyContactRequestReplace(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyContactRequest", `{"cn":[{"id":"800"}]}`)

	_, err := zm.ModifyContactRequest("800", zimbraCommon.AttrsNode{{Name: "company", Value: "ACME"}},
		func(req *zimbraMail.ModifyContactRequest) {
			replace := zimbraCommon.ZBool(true)
			req.Content.Replace = &replace
		})
	if err != nil {
		t.Fatalf("ModifyContactRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraMail","replace":1,"cn":{"id":"800","a":[{"n":"company","_content":"ACME"}]}}`)
}

const testICS = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:unit-1\r\n" +
	"DTSTART:20270101T100000Z\r\nDTEND:20270101T110000Z\r\nSUMMARY:Unit\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

func TestImportAppointmentsRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ImportAppointmentsRequest", `{"appt":[{"ids":"900","n":1}]}`)

	resp, err := zm.ImportAppointmentsRequest(zimbraMail.CalendarFolderID, testICS, nil)
	if err != nil {
		t.Fatalf("ImportAppointmentsRequest: %v", err)
	}

	var body struct {
		FolderID    string `json:"l"`
		ContentType string `json:"ct"`
		Content     struct {
			Value string `json:"_content"`
		} `json:"content"`
	}
	srv.LastCall(t).Decode(t, &body)

	if body.FolderID != "10" || body.ContentType != "text/calendar" || body.Content.Value != testICS {
		t.Errorf("unexpected request: %+v", body)
	}

	if resp.Content.Result.IDs != "900" || resp.Content.Result.Count != 1 {
		t.Errorf("unexpected response: %+v", resp.Content.Result)
	}
}

func TestImportAppointmentsRequestFromUpload(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ImportAppointmentsRequest", `{"appt":{"ids":"900,901","n":2}}`)

	resp, err := zm.ImportAppointmentsRequest("10", "", func(req *zimbraMail.ImportAppointmentsRequest) {
		req.Content.Content = zimbraMail.ImportContent{UploadID: "upload-1"}
	})
	if err != nil {
		t.Fatalf("ImportAppointmentsRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t,
		`{"_jsns":"urn:zimbraMail","l":"10","ct":"text/calendar","content":{"aid":"upload-1"}}`)

	if resp.Content.Result.Count != 2 {
		t.Errorf("unexpected response: %+v", resp.Content.Result)
	}
}

func TestGetDataSourcesRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetDataSourcesRequest", `{"imap":[{"id":"ds-1","name":"Work"}]}`)

	resp, err := zm.GetDataSourcesRequest()
	if err != nil {
		t.Fatalf("GetDataSourcesRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail"}`)

	if all := resp.Content.All(); len(all) != 1 || all[0].Name != "Work" {
		t.Errorf("unexpected response: %+v", all)
	}
}

func TestModifyDataSourceRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyDataSourceRequest", `{}`)

	if err := zm.ModifyDataSourceRequest(zimbraMail.DataSourcePOP3, "ds-2", map[string]any{"leaveOnServer": true}); err != nil {
		t.Fatalf("ModifyDataSourceRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","pop3":{"id":"ds-2","leaveOnServer":true}}`)
}

func TestDeleteDataSourceRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("DeleteDataSourceRequest", `{}`)

	if err := zm.DeleteDataSourceRequest(zimbraMail.DataSourceRef{Type: zimbraMail.DataSourceIMAP, ID: "ds-1"}); err != nil {
		t.Fatalf("DeleteDataSourceRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","imap":[{"id":"ds-1"}]}`)
}

func TestDeleteDataSourceRequestEmptyIsNotSent(t *testing.T) {
	zm, srv := newTestMailbox(t)

	if err := zm.DeleteDataSourceRequest(); err == nil {
		t.Fatal("DeleteDataSourceRequest without data source should fail")
	}

	if calls := srv.Calls(); len(calls) != 0 {
		t.Errorf("no request should be sent, got %d", len(calls))
	}
}

func TestGetFilterRulesRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetFilterRulesRequest", `{"filterRules":[{"filterRule":[{"name":"Lists","active":true}]}]}`)

	resp, err := zm.GetFilterRulesRequest()
	if err != nil {
		t.Fatalf("GetFilterRulesRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail"}`)

	if rules := resp.Content.Rules(); len(rules) != 1 || rules[0].Name != "Lists" {
		t.Errorf("unexpected rules: %+v", rules)
	}
}

func TestModifyFilterRulesRequest(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("ModifyFilterRulesRequest", `{}`)

	rules := []zimbraMail.FilterRule{{
		Name:          "Discard spam",
		Active:        true,
		FilterTests:   json.RawMessage(`[{"condition":"allof","headerTest":[{"index":0,"header":"X-Spam-Flag","stringComparison":"is","value":"YES"}]}]`),
		FilterActions: json.RawMessage(`[{"actionDiscard":[{"index":0}]}]`),
	}}

	if err := zm.ModifyFilterRulesRequest(rules); err != nil {
		t.Fatalf("ModifyFilterRulesRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","filterRules":{"filterRule":[{"name":"Discard spam","active":1,`+
		`"filterTests":[{"condition":"allof","headerTest":[{"index":0,"header":"X-Spam-Flag","stringComparison":"is","value":"YES"}]}],`+
		`"filterActions":[{"actionDiscard":[{"index":0}]}]}]}}`)
}

func TestOutgoingFilterRulesRequests(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetOutgoingFilterRulesRequest", `{"filterRules":[{"filterRule":[{"name":"Copy","active":true}]}]}`)
	srv.Reply("ModifyOutgoingFilterRulesRequest", `{}`)

	resp, err := zm.GetOutgoingFilterRulesRequest()
	if err != nil {
		t.Fatalf("GetOutgoingFilterRulesRequest: %v", err)
	}

	rules := resp.Content.Rules()
	if len(rules) != 1 {
		t.Fatalf("unexpected rules: %+v", rules)
	}

	if err := zm.ModifyOutgoingFilterRulesRequest(rules); err != nil {
		t.Fatalf("ModifyOutgoingFilterRulesRequest: %v", err)
	}

	call := srv.LastCall(t)

	// Outgoing rules must never be saved as incoming rules (zm-ruby-client bug).
	if call.Name != "ModifyOutgoingFilterRulesRequest" {
		t.Errorf("request = %s, want ModifyOutgoingFilterRulesRequest", call.Name)
	}

	call.AssertBody(t, `{"_jsns":"urn:zimbraMail","filterRules":{"filterRule":[{"name":"Copy","active":1}]}}`)
}

func TestGetInfoRequestAttrsAndPrefs(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetInfoRequest", `{"id":"zid-1","name":"user@example.com","publicURL":"https://mail.example.com",`+
		`"used":5368709120,"rest":"https://mail.example.com/home/user@example.com",`+
		`"attrs":{"_attrs":{"zimbraMailQuota":"0","zimbraMailAlias":["a@example.com","b@example.com"]}},`+
		`"prefs":{"_attrs":{"zimbraPrefLocale":"fr"}},"cos":{"id":"cos-1","name":"default"}}`)

	resp, err := zm.GetInfoRequest(nil, zimbraAccount.InfoSectionList{zimbraAccount.InfoSectionAttrs, zimbraAccount.InfoSectionPrefs})
	if err != nil {
		t.Fatalf("GetInfoRequest: %v", err)
	}

	c := resp.Content
	if c.PublicURL != "https://mail.example.com" || c.Used != 5368709120 || c.Cos.ID != "cos-1" {
		t.Errorf("unexpected response: %+v", c)
	}

	if got := c.Attrs.Values("zimbraMailAlias"); len(got) != 2 {
		t.Errorf("zimbraMailAlias = %v", got)
	}

	if got := c.Prefs.Value("zimbraPrefLocale"); got != "fr" {
		t.Errorf("zimbraPrefLocale = %q", got)
	}
}

func TestGetFolderRequestOptions(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetFolderRequest", `{"folder":[{"id":"2","name":"Inbox","search":[{"id":"500","name":"Unread","query":"is:unread"}]}]}`)

	resp, err := zm.GetFolderRequest("", func(req *zimbraMail.GetFolderRequest) {
		depth := 0
		req.Content.Depth = &depth
		req.Content.Folder = &zimbraMail.FolderSelector{ID: "2"}
	})
	if err != nil {
		t.Fatalf("GetFolderRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","depth":0,"folder":{"l":"2"}}`)

	if len(resp.Content.Folders) != 1 || len(resp.Content.Folders[0].SearchFolders) != 1 {
		t.Errorf("unexpected response: %+v", resp.Content)
	}
}

// TestGetFolderRequestChangeIndicators decodes the change indicators of a
// GetFolderResponse captured on Carbonio (CE 202610).
func TestGetFolderRequestChangeIndicators(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("GetFolderRequest", `{"folder":[{"id":"1","name":"USER_ROOT","absFolderPath":"/","l":"11","rev":1,"ms":1,"n":0,"s":0,"i4ms":1,"i4next":2,
		"folder":[
			{"id":"6","name":"Drafts","absFolderPath":"/Drafts","l":"1","view":"message","rev":1,"ms":1,"n":1,"u":1,"s":688,"i4ms":3769,"i4next":307},
			{"id":"300","name":"Restored","absFolderPath":"/Restored","l":"1","view":"message","rev":3727,"ms":3727,"n":0,"s":0,"i4ms":3727,"i4next":301}
		],
		"link":[{"id":"258","name":"Calendar of other","l":"1","view":"appointment","rev":6,"ms":149,"zid":"a8d8a6de-d579-4090-a757-1729f97952c4","rid":10}]}]}`)

	resp, err := zm.GetFolderRequest("")
	if err != nil {
		t.Fatalf("GetFolderRequest: %v", err)
	}

	root := resp.Content.Folders[0]
	if len(root.Folders) != 2 || len(root.Links) != 1 {
		t.Fatalf("unexpected tree: %+v", root)
	}

	drafts := root.Folders[0]
	if drafts.Count != 1 || drafts.UnRead != 1 || drafts.Size != 688 || drafts.ImapModSeq != 3769 || drafts.ImapUIDNext != 307 ||
		drafts.ModifiedSequence != 1 || drafts.Revision != 1 {
		t.Errorf("unexpected Drafts indicators: %+v", drafts)
	}

	if restored := root.Folders[1]; restored.ModifiedSequence != 3727 || restored.Revision != 3727 {
		t.Errorf("unexpected folder metadata versions: %+v", restored)
	}

	if link := root.Links[0]; link.ModifiedSequence != 149 || link.Revision != 6 || link.RemoteID != 10 {
		t.Errorf("unexpected link: %+v", link)
	}
}

// TestSearchRequestModifiedSince searches the messages modified in a folder
// since a modified sequence, with ResultModeModseq; the reply is shaped like
// the one of Carbonio (CE 202610).
func TestSearchRequestModifiedSince(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SearchRequest", `{"sortBy":"dateDesc","offset":0,"more":false,"m":[{"id":"306","l":"6","cid":"-306","d":1797617361000,"s":255,"f":"suf","t":"303","tn":"Archiver","rev":3766,"ms":3769,"su":"Draft","fr":"capture","sf":"1797617361000","meta":[{}]}]}`)

	query := zimbraMail.InFolderQuery("6") + " " + zimbraMail.ModifiedSinceQuery(3768)

	resp, err := zm.SearchRequest([]string{zimbraMail.SearchTypeMessage}, 0, 100, query, func(req *zimbraMail.SearchRequest) {
		req.Content.ResultMode = zimbraMail.ResultModeModseq
	})
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","types":"message","limit":100,"query":"inid:\"6\" modseq:>3768","resultMode":"MODSEQ"}`)

	if len(resp.Content.Messages) != 1 {
		t.Fatalf("unexpected response: %+v", resp.Content)
	}

	m := resp.Content.Messages[0]
	if m.ID != "306" || m.ModifiedSequence != 3769 || m.Revision != 3766 || m.Tags != "303" || m.TagNames != "Archiver" || m.Flags != "suf" {
		t.Errorf("unexpected message: %+v", m)
	}
}

func TestSearchRequestOptionsAndMessages(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SearchRequest", `{"sortBy":"dateDesc","offset":0,"more":true,"m":[{"id":"300","l":"2","d":1700000000000,"s":1234,"f":"u","tn":"work","su":"Report","fr":"Please find","mid":"<abc@example.com>","sf":"1700000000000","e":[{"t":"f","a":"alice@example.com","p":"Alice"}]}]}`)

	resp, err := zm.SearchRequest([]string{zimbraMail.SearchTypeMessage}, 0, 50, zimbraMail.InFolderQuery("2", "5"), func(req *zimbraMail.SearchRequest) {
		req.Content.SortBy = zimbraMail.SortByDateDesc
		req.Content.Headers = []zimbraMail.AttributeName{{Name: "messageIdHeader"}}
		req.Content.Recip = zimbraMail.RecipBoth
	})
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","types":"message","limit":50,"query":"inid:\"2\" OR inid:\"5\"","sortBy":"dateDesc","header":[{"n":"messageIdHeader"}],"recip":"2"}`)

	c := resp.Content
	if !c.More || len(c.Messages) != 1 {
		t.Fatalf("unexpected response: %+v", c)
	}

	m := c.Messages[0]
	if m.Subject != "Report" || m.Fragment != "Please find" || m.MessageID != "<abc@example.com>" || m.Size != 1234 || m.SortField != "1700000000000" {
		t.Errorf("unexpected message: %+v", m)
	}

	if from := m.Addresses(zimbraMail.EmailAddressFrom); len(from) != 1 || from[0].Address != "alice@example.com" {
		t.Errorf("from = %+v", from)
	}
}

func TestSearchRequestFetchHeaders(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SearchRequest", `{"sortBy":"dateDesc","offset":0,"more":false,"m":[{"id":"300","ms":42,`+
		`"_attrs":{"To":"bob@example.com","Cc":"carol@example.com"}}]}`)

	resp, err := zm.SearchRequest([]string{zimbraMail.SearchTypeMessage}, 0, 100, "in:inbox", func(req *zimbraMail.SearchRequest) {
		req.Content.ResultMode = zimbraMail.ResultModeModseq
		req.Content.Fetch = zimbraMail.FetchAll
		req.Content.MaxInlinedLength = 1
		req.Content.Headers = []zimbraMail.AttributeName{{Name: "To"}, {Name: "Cc"}}
	})
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","types":"message","limit":100,"query":"in:inbox",`+
		`"resultMode":"MODSEQ","header":[{"n":"To"},{"n":"Cc"}],"fetch":"all","max":1}`)

	m := resp.Content.Messages[0]
	if m.ModifiedSequence != 42 || m.HeaderValues("To")[0] != "bob@example.com" || m.HeaderValues("Cc")[0] != "carol@example.com" {
		t.Errorf("unexpected message: %+v", m)
	}
}

func TestSearchRequestIDs(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SearchRequest", `{"more":false,"hit":[{"id":"300","sf":"a"},{"id":"301"}]}`)

	resp, err := zm.SearchRequest([]string{zimbraMail.SearchTypeMessage}, 0, 0, "is:unread", func(req *zimbraMail.SearchRequest) {
		req.Content.ResultMode = zimbraMail.ResultModeIDs
	})
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","types":"message","query":"is:unread","resultMode":"IDS"}`)

	if ids := resp.Content.IDs(); len(ids) != 2 || ids[0] != "300" || ids[1] != "301" {
		t.Errorf("IDs() = %v", ids)
	}
}

func TestSearchRequestCalendarItemsAndDocuments(t *testing.T) {
	zm, srv := newTestMailbox(t)
	srv.Reply("SearchRequest", `{
		"appt":[{"id":"400","uid":"u-1","l":"10","name":"Meeting","fr":"Agenda","invId":"400-399","compNum":0,"allDay":false,"dur":3600000,
			"inst":[{"s":1800000000000,"ridZ":"20270115T100000Z"}],"or":{"a":"bob@example.com","d":"Bob"},"isOrg":true,"status":"CONF","ptst":"AC","alarm":true}],
		"task":[{"id":"500","uid":"u-2","l":"15","name":"Todo","priority":"1","percentComplete":"50","status":"INPR","invId":"500-499"}],
		"doc":[{"id":"600","uuid":"d-1","name":"report.pdf","s":2048,"l":"16","ct":"application/pdf","ver":3,"leb":"alice","cr":"bob","cd":1700000000000,"descEnabled":true,
			"acl":{"grant":[{"gt":"usr","zid":"z-1","perm":"r"}]}}]
	}`)

	resp, err := zm.SearchRequest([]string{zimbraMail.SearchTypeAppointment, zimbraMail.SearchTypeTask, zimbraMail.SearchTypeDocument}, 0, 0, "", func(req *zimbraMail.SearchRequest) {
		req.Content.CalExpandInstStart = 1800000000000
		req.Content.CalExpandInstEnd = 1900000000000
	})
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	srv.LastCall(t).AssertBody(t, `{"_jsns":"urn:zimbraMail","types":"appointment,task,document","calExpandInstStart":1800000000000,"calExpandInstEnd":1900000000000}`)

	c := resp.Content
	if len(c.Appointments) != 1 || len(c.Tasks) != 1 || len(c.Documents) != 1 {
		t.Fatalf("unexpected response: %+v", c)
	}

	a := c.Appointments[0]
	if a.Name != "Meeting" || a.Fragment != "Agenda" || a.InviteID != "400-399" || a.Duration != 3600000 || !bool(a.IsOrganizer) || !bool(a.Alarm) {
		t.Errorf("unexpected appointment: %+v", a)
	}

	if len(a.Instances) != 1 || a.Instances[0].Start != 1800000000000 || a.Organizer == nil || a.Organizer.Address != "bob@example.com" {
		t.Errorf("unexpected appointment instances or organizer: %+v", a)
	}

	if task := c.Tasks[0]; task.Priority != "1" || task.PercentComplete != "50" || task.Status != "INPR" {
		t.Errorf("unexpected task: %+v", task)
	}

	d := c.Documents[0]
	if d.Name != "report.pdf" || d.Size != 2048 || d.Version != 3 || d.LastEditedBy != "alice" || !bool(d.DescriptionEnabled) || d.ACL == nil || len(d.ACL.Grants) != 1 {
		t.Errorf("unexpected document: %+v", d)
	}
}
