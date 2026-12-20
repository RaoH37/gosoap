package zmailbox_test

import (
	"encoding/json"
	"errors"
	"math/rand"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraAccount"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
	"github.com/RaoH37/gosoap/v2/zmailbox"
)

const defaultLetters = "abcdefghijklmnopqrstuvwxyz0123456789"

const rootFolderId = "1"
const inboxFolderId = "2"

var (
	mailboxOnce sync.Once
	mailbox     *zmailbox.ZMailbox
	mailboxErr  error
)

// env returns the value of an environment variable, or skips the test when it is not set.
func env(t *testing.T, name string) string {
	t.Helper()

	value := os.Getenv(name)

	if value == "" {
		t.Skipf("%s is not set", name)
	}

	return value
}

func randString(n int) string {
	letters := os.Getenv("GOSOAP_LETTERS")

	if letters == "" {
		letters = defaultLetters
	}

	b := make([]byte, n)

	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

// newTestMailbox returns an authenticated client shared by all the tests.
func newTestMailbox(t *testing.T) *zmailbox.ZMailbox {
	t.Helper()

	url := env(t, "GOSOAP_URL")
	token := os.Getenv("GOSOAP_TOKEN")

	if token == "" {
		env(t, "GOSOAP_LOGIN")
		env(t, "GOSOAP_PWD")
	}

	mailboxOnce.Do(func() {
		zcs := zmailbox.NewZMailbox(url, true, "", os.Getenv("GOSOAP_LOGIN"), os.Getenv("GOSOAP_PWD"), "", testing.Verbose(), time.Second*5, "zsoap", time.Second*30)

		if token == "" {
			resp, err := zcs.AuthRequest()

			if err != nil {
				mailboxErr = err
				return
			}

			if len(resp.Content.TOKEN) == 0 {
				mailboxErr = errors.New("AuthResponse has no token")
				return
			}

			token = resp.Content.TOKEN[0].Content
		}

		zcs.SetToken(token)
		mailbox = &zcs
	})

	if mailboxErr != nil {
		t.Fatalf("auth: %v", mailboxErr)
	}

	return mailbox
}

func deleteFolder(zcs *zmailbox.ZMailbox, id string) error {
	_, err := zcs.FolderActionRequest(zimbraMail.NewFolderActionSelector(zimbraMail.ItemOperationDelete, id))

	return err
}

func findFolder(folders []zimbraMail.FolderResponse, id string) *zimbraMail.FolderResponse {
	for i := range folders {
		if folders[i].ID == id {
			return &folders[i]
		}

		if folder := findFolder(folders[i].Folders, id); folder != nil {
			return folder
		}
	}

	return nil
}

func TestAuth(t *testing.T) {
	zcs := newTestMailbox(t)

	if zcs.GetToken() == "" {
		t.Fatalf("token is empty")
	}

	if !zcs.IsTokenValid() {
		t.Errorf("token is not valid")
	}
}

func TestGetFolderRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetFolderRequest(zimbraMail.FolderViewMessage)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.Folders) != 1 {
		t.Fatalf("expected 1 root folder, got %d", len(resp.Content.Folders))
	}

	root := resp.Content.Folders[0]

	if root.ID != rootFolderId {
		t.Errorf("expected root folder id %q, got %q", rootFolderId, root.ID)
	}

	if findFolder(root.Folders, inboxFolderId) == nil {
		t.Errorf("inbox folder not found")
	}

	for _, folder := range root.Folders {
		t.Logf("%s %s (%d subfolders)", folder.ID, folder.AbsFolderPath, len(folder.Folders))
	}
}

func TestCreateFolderRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	name := "test_" + randString(6)

	resp, err := zcs.CreateFolderRequest(name, zimbraMail.FolderViewMessage, rootFolderId, func(req *zimbraMail.CreateFolderRequest) {
		req.Content.Folder.Color = 1
	})

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.Folder) != 1 {
		t.Fatalf("expected 1 folder in response, got %d", len(resp.Content.Folder))
	}

	folder := resp.Content.Folder[0]

	if folder.ID == "" {
		t.Fatalf("folder %q has no id", folder.Name)
	}

	t.Cleanup(func() {
		if err := deleteFolder(zcs, folder.ID); err != nil {
			t.Errorf("cleanup folder: %v", err)
		}
	})

	if folder.Name != name {
		t.Errorf("expected name %q, got %q", name, folder.Name)
	}

	if folder.ParentID != rootFolderId {
		t.Errorf("expected parent id %q, got %q", rootFolderId, folder.ParentID)
	}

	if folder.Color != 1 {
		t.Errorf("expected color 1, got %d", folder.Color)
	}

	list, err := zcs.GetFolderRequest(zimbraMail.FolderViewMessage)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if findFolder(list.Content.Folders, folder.ID) == nil {
		t.Errorf("folder %s not found in GetFolderResponse", folder.ID)
	}
}

func TestGetInfoRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	sections := zimbraAccount.InfoSectionList{
		zimbraAccount.InfoSectionAttrs,
		zimbraAccount.InfoSectionPrefs,
	}

	resp, err := zcs.GetInfoRequest(zimbraCommon.StringList{}, sections)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if resp.Content.ID == "" {
		t.Errorf("id is empty")
	}

	if resp.Content.Name == "" {
		t.Errorf("name is empty")
	}

	if resp.Content.Version == "" {
		t.Errorf("version is empty")
	}

	if id := zcs.GetParsedToken().ZimbraID(); id != "" && id != resp.Content.ID {
		t.Errorf("expected the id of the token %q, got %q", id, resp.Content.ID)
	}

	t.Logf("%s (%s) %s", resp.Content.Name, resp.Content.ID, resp.Content.Version)
}

func TestGetIdentitiesRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetIdentitiesRequest()

	if err != nil {
		t.Fatalf("%v", err)
	}

	// Every account has at least its default identity
	if len(resp.Content.Identities) == 0 {
		t.Fatalf("GetIdentitiesRequest is empty !")
	}

	for _, identity := range resp.Content.Identities {
		if identity.ID == "" || identity.Name == "" {
			t.Errorf("identity without id or name: %v", identity)
		}

		if len(identity.Attrs) == 0 {
			t.Errorf("identity %q has no attributes", identity.Name)
		}

		t.Logf("%s (%s) %d attributes", identity.Name, identity.ID, len(identity.Attrs))
	}
}

func TestGetSignaturesRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetSignaturesRequest()

	if err != nil {
		t.Fatalf("%v", err)
	}

	for _, signature := range resp.Content.Signatures {
		if signature.ID == "" || signature.Name == "" {
			t.Errorf("signature without id or name: %v", signature)
		}

		t.Logf("%s (%s)", signature.Name, signature.ID)
	}
}

func TestSearchRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	types := []string{"message"}
	query := "inid:" + inboxFolderId
	limit := 500

	resp, err := zcs.SearchRequest(types, 0, limit, query)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.Messages) > limit {
		t.Errorf("expected at most %d messages, got %d", limit, len(resp.Content.Messages))
	}

	for _, message := range resp.Content.Messages {
		if message.ID == "" {
			t.Errorf("message without id: %v", message)
		}

		if message.FolderID != inboxFolderId {
			t.Errorf("message %s is in folder %q, expected %q", message.ID, message.FolderID, inboxFolderId)
		}
	}

	t.Logf("%d messages", len(resp.Content.Messages))
}

const testPrefix = "unittest."

func TestIdentityLifecycle(t *testing.T) {
	zcs := newTestMailbox(t)

	name := testPrefix + randString(6)

	created, err := zcs.CreateIdentityRequest(name, map[string]any{"zimbraPrefFromDisplay": "Unit Test"})
	if err != nil {
		t.Fatalf("CreateIdentityRequest: %v", err)
	}

	if len(created.Content.Identity) != 1 || created.Content.Identity[0].ID == "" {
		t.Fatalf("unexpected CreateIdentityResponse: %+v", created.Content)
	}

	id := created.Content.Identity[0].ID
	deleted := false

	t.Cleanup(func() {
		if deleted {
			return
		}

		if err := zcs.DeleteIdentityRequest(id); err != nil {
			t.Errorf("cleanup identity: %v", err)
		}
	})

	if err := zcs.ModifyIdentityRequest(id, map[string]any{"zimbraPrefFromDisplay": "Unit Test 2"}); err != nil {
		t.Fatalf("ModifyIdentityRequest: %v", err)
	}

	list, err := zcs.GetIdentitiesRequest()
	if err != nil {
		t.Fatalf("GetIdentitiesRequest: %v", err)
	}

	found := false

	for _, identity := range list.Content.Identities {
		if identity.ID == id {
			found = true

			if got := identity.Attrs["zimbraPrefFromDisplay"]; got != "Unit Test 2" {
				t.Errorf("zimbraPrefFromDisplay = %v, want %q", got, "Unit Test 2")
			}
		}
	}

	if !found {
		t.Fatalf("identity %s not found", id)
	}

	if err := zcs.DeleteIdentityRequest(id); err != nil {
		t.Fatalf("DeleteIdentityRequest: %v", err)
	}

	deleted = true
}

func TestSignatureLifecycle(t *testing.T) {
	zcs := newTestMailbox(t)

	name := testPrefix + randString(6)

	created, err := zcs.CreateSignatureRequest(name, zimbraAccount.SignatureContentText, "Unit Test")
	if err != nil {
		t.Fatalf("CreateSignatureRequest: %v", err)
	}

	if len(created.Content.Signature) != 1 || created.Content.Signature[0].ID == "" {
		t.Fatalf("unexpected CreateSignatureResponse: %+v", created.Content)
	}

	id := created.Content.Signature[0].ID
	deleted := false

	t.Cleanup(func() {
		if deleted {
			return
		}

		if err := zcs.DeleteSignatureRequest(id); err != nil {
			t.Errorf("cleanup signature: %v", err)
		}
	})

	renamed := name + ".renamed"
	content := zimbraAccount.ZimbraSignatureContent{ContentType: zimbraAccount.SignatureContentHTML, Value: "<b>Unit Test</b>"}

	if err := zcs.ModifySignatureRequest(id, renamed, content); err != nil {
		t.Fatalf("ModifySignatureRequest: %v", err)
	}

	list, err := zcs.GetSignaturesRequest()
	if err != nil {
		t.Fatalf("GetSignaturesRequest: %v", err)
	}

	found := false

	for _, signature := range list.Content.Signatures {
		if signature.ID == id {
			found = true

			if signature.Name != renamed {
				t.Errorf("name = %q, want %q", signature.Name, renamed)
			}
		}
	}

	if !found {
		t.Fatalf("signature %s not found", id)
	}

	if err := zcs.DeleteSignatureRequest(id); err != nil {
		t.Fatalf("DeleteSignatureRequest: %v", err)
	}

	deleted = true
}

func TestTagAndMessageActions(t *testing.T) {
	zcs := newTestMailbox(t)

	tagName := testPrefix + randString(6)

	tagResp, err := zcs.CreateTagRequest(tagName, func(req *zimbraMail.CreateTagRequest) {
		req.Content.Tag.Color = 3
	})
	if err != nil {
		t.Fatalf("CreateTagRequest: %v", err)
	}

	if len(tagResp.Content.Tag) != 1 || tagResp.Content.Tag[0].ID == "" {
		t.Fatalf("unexpected CreateTagResponse: %+v", tagResp.Content)
	}

	tag := tagResp.Content.Tag[0]

	t.Cleanup(func() {
		if _, err := zcs.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, tag.ID)); err != nil {
			t.Errorf("cleanup tag: %v", err)
		}
	})

	if tag.Name != tagName || tag.Color != 3 {
		t.Errorf("unexpected tag: %+v", tag)
	}

	subject := testPrefix + randString(6)
	eml := "From: unittest@example.com\r\nTo: unittest@example.com\r\nSubject: " + subject + "\r\n\r\nUnit test body\r\n"

	msgResp, err := zcs.AddMsgRequest(inboxFolderId, eml, func(req *zimbraMail.AddMsgRequest) {
		req.Content.Message.Flags = "u"
	})
	if err != nil {
		t.Fatalf("AddMsgRequest: %v", err)
	}

	if len(msgResp.Content.Message) != 1 || msgResp.Content.Message[0].ID == "" {
		t.Fatalf("unexpected AddMsgResponse: %+v", msgResp.Content)
	}

	msgID := msgResp.Content.Message[0].ID

	t.Cleanup(func() {
		if _, err := zcs.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, msgID)); err != nil {
			t.Errorf("cleanup message: %v", err)
		}
	})

	actions := []zimbraMail.ActionSelector{
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationRead, msgID),
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationFlag, msgID),
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationTag, msgID).WithTagNames(tagName),
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationRead.Not(), msgID),
	}

	for _, action := range actions {
		resp, err := zcs.ItemActionRequest(action)
		if err != nil {
			t.Fatalf("ItemActionRequest %s: %v", action.Op, err)
		}

		if resp.Content.Action.IDs != msgID {
			t.Errorf("ItemActionRequest %s applied to %q, want %q", action.Op, resp.Content.Action.IDs, msgID)
		}
	}

	search, err := zcs.SearchRequest([]string{"message"}, 0, 10, "tag:"+tagName)
	if err != nil {
		t.Fatalf("SearchRequest: %v", err)
	}

	if len(search.Content.Messages) != 1 || search.Content.Messages[0].ID != msgID {
		t.Errorf("expected message %s tagged %q, got %+v", msgID, tagName, search.Content.Messages)
	}
}

func TestGetAccountInfoRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	info, err := zcs.GetInfoRequest(zimbraCommon.StringList{}, zimbraAccount.InfoSectionList{zimbraAccount.InfoSectionAttrs})
	if err != nil {
		t.Fatalf("GetInfoRequest: %v", err)
	}

	resp, err := zcs.GetAccountInfoRequest("", info.Content.Name)
	if err != nil {
		t.Fatalf("GetAccountInfoRequest: %v", err)
	}

	if !strings.EqualFold(string(resp.Content.Name), info.Content.Name) {
		t.Errorf("name = %q, want %q", resp.Content.Name, info.Content.Name)
	}

	if resp.Content.Attrs["zimbraMailHost"] == nil {
		t.Errorf("zimbraMailHost is missing: %v", resp.Content.Attrs)
	}

	t.Logf("%s on %v (%s)", resp.Content.Name, resp.Content.Attrs["zimbraMailHost"], resp.Content.SoapURL)
}

func TestGetPrefsRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	all, err := zcs.GetPrefsRequest()
	if err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	if len(all.Content.Prefs) == 0 {
		t.Fatalf("no preference returned")
	}

	one, err := zcs.GetPrefsRequest("zimbraPrefMailItemsPerPage")
	if err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	if len(one.Content.Prefs) != 1 || len(one.Content.Values("zimbraPrefMailItemsPerPage")) != 1 {
		t.Errorf("expected only zimbraPrefMailItemsPerPage, got %v", one.Content.Prefs)
	}

	t.Logf("%d preferences", len(all.Content.Prefs))
}

func TestModifyPrefsRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	const pref = "zimbraPrefMailItemsPerPage"

	before, err := zcs.GetPrefsRequest(pref)
	if err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	values := before.Content.Values(pref)
	if len(values) != 1 {
		t.Fatalf("unexpected %s: %v", pref, values)
	}

	original := values[0]

	t.Cleanup(func() {
		if err := zcs.ModifyPrefsRequest(map[string]any{pref: original}); err != nil {
			t.Errorf("cleanup %s: %v", pref, err)
		}
	})

	changed := "50"
	if original == changed {
		changed = "25"
	}

	if err := zcs.ModifyPrefsRequest(map[string]any{pref: changed}); err != nil {
		t.Fatalf("ModifyPrefsRequest: %v", err)
	}

	after, err := zcs.GetPrefsRequest(pref)
	if err != nil {
		t.Fatalf("GetPrefsRequest: %v", err)
	}

	if got := after.Content.Values(pref); len(got) != 1 || got[0] != changed {
		t.Errorf("%s = %v, want %q", pref, got, changed)
	}
}

func TestGetRightsRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetRightsRequest()
	if err != nil {
		t.Fatalf("GetRightsRequest: %v", err)
	}

	for _, ace := range resp.Content.Rights {
		if ace.Right == "" || ace.GranteeType == "" {
			t.Errorf("incomplete ACE: %+v", ace)
		}

		t.Logf("%s granted to %s %s", ace.Right, ace.GranteeType, ace.GranteeName)
	}
}

func TestGetShareInfoRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetShareInfoRequest("", false)
	if err != nil {
		t.Fatalf("GetShareInfoRequest: %v", err)
	}

	for _, share := range resp.Content.Shares {
		if share.OwnerID == "" || share.FolderID == "" {
			t.Errorf("incomplete share: %+v", share)
		}

		t.Logf("%s:%s (%s)", share.OwnerEmail, share.FolderPath, share.Rights)
	}
}

// createTestFolder creates a message folder under the root, deleted at the
// end of the test.
func createTestFolder(t *testing.T, zcs *zmailbox.ZMailbox) zimbraMail.Folder {
	t.Helper()

	resp, err := zcs.CreateFolderRequest(testPrefix+randString(6), zimbraMail.FolderViewMessage, rootFolderId, nil)
	if err != nil {
		t.Fatalf("CreateFolderRequest: %v", err)
	}

	if len(resp.Content.Folder) != 1 || resp.Content.Folder[0].ID == "" {
		t.Fatalf("unexpected CreateFolderResponse: %+v", resp.Content)
	}

	folder := resp.Content.Folder[0]

	t.Cleanup(func() {
		if err := deleteFolder(zcs, folder.ID); err != nil {
			t.Errorf("cleanup folder: %v", err)
		}
	})

	return folder
}

func TestFolderActions(t *testing.T) {
	zcs := newTestMailbox(t)

	folder := createTestFolder(t, zcs)
	renamed := folder.Name + ".renamed"

	steps := []struct {
		name   string
		action zimbraMail.FolderActionSelector
	}{
		{"update", zimbraMail.NewFolderActionSelector(zimbraMail.ItemOperationUpdate, folder.ID).WithName(renamed).WithColor(5)},
		{"grant", zimbraMail.NewFolderGrantAction(folder.ID, zimbraCommon.GrantNode{
			Perm:        "r",
			GranteeType: zimbraMail.FolderGranteeAuthUsers,
		})},
		{"!grant", zimbraMail.NewFolderRevokeGrantAction(folder.ID, zimbraMail.GranteeZIDAuthUsers)},
		{"retentionpolicy", zimbraMail.NewFolderRetentionPolicyAction(folder.ID, zimbraMail.RetentionPolicy{
			Keep: &zimbraMail.RetentionPolicyList{
				Policies: []zimbraMail.Policy{{Type: zimbraMail.PolicyTypeUser, Lifetime: "365d"}},
			},
		})},
		{"empty", zimbraMail.NewFolderEmptyAction(folder.ID, false)},
	}

	for _, step := range steps {
		resp, err := zcs.FolderActionRequest(step.action)
		if err != nil {
			t.Fatalf("FolderActionRequest %s: %v", step.name, err)
		}

		if resp.Content.Action.IDs != folder.ID {
			t.Errorf("FolderActionRequest %s applied to %q, want %q", step.name, resp.Content.Action.IDs, folder.ID)
		}
	}

	list, err := zcs.GetFolderRequest(zimbraMail.FolderViewMessage)
	if err != nil {
		t.Fatalf("GetFolderRequest: %v", err)
	}

	found := findFolder(list.Content.Folders, folder.ID)
	if found == nil {
		t.Fatalf("folder %s not found", folder.ID)
	}

	if found.Name != renamed || found.Color != 5 {
		t.Errorf("folder not updated: name=%q color=%d", found.Name, found.Color)
	}

	if len(found.Acls.Grants) != 0 {
		t.Errorf("grant not revoked: %+v", found.Acls.Grants)
	}
}

func TestSearchFolderLifecycle(t *testing.T) {
	zcs := newTestMailbox(t)

	name := testPrefix + randString(6)

	created, err := zcs.CreateSearchFolderRequest(name, "is:unread", rootFolderId, func(req *zimbraMail.CreateSearchFolderRequest) {
		req.Content.Search.Types = "message"
	})
	if err != nil {
		t.Fatalf("CreateSearchFolderRequest: %v", err)
	}

	if len(created.Content.Search) != 1 || created.Content.Search[0].ID == "" {
		t.Fatalf("unexpected CreateSearchFolderResponse: %+v", created.Content)
	}

	id := created.Content.Search[0].ID

	t.Cleanup(func() {
		if err := deleteFolder(zcs, id); err != nil {
			t.Errorf("cleanup search folder: %v", err)
		}
	})

	if err := zcs.ModifySearchFolderRequest(id, "is:flagged", nil); err != nil {
		t.Fatalf("ModifySearchFolderRequest: %v", err)
	}

	list, err := zcs.GetSearchFolderRequest()
	if err != nil {
		t.Fatalf("GetSearchFolderRequest: %v", err)
	}

	found := false

	for _, search := range list.Content.Search {
		if search.ID == id {
			found = true

			if search.Query != "is:flagged" {
				t.Errorf("query = %q, want %q", search.Query, "is:flagged")
			}
		}
	}

	if !found {
		t.Fatalf("search folder %s not found", id)
	}
}

func TestGetTagRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	name := testPrefix + randString(6)

	created, err := zcs.CreateTagRequest(name, nil)
	if err != nil {
		t.Fatalf("CreateTagRequest: %v", err)
	}

	if len(created.Content.Tag) != 1 {
		t.Fatalf("unexpected CreateTagResponse: %+v", created.Content)
	}

	id := created.Content.Tag[0].ID

	t.Cleanup(func() {
		if _, err := zcs.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, id)); err != nil {
			t.Errorf("cleanup tag: %v", err)
		}
	})

	resp, err := zcs.GetTagRequest()
	if err != nil {
		t.Fatalf("GetTagRequest: %v", err)
	}

	found := false

	for _, tag := range resp.Content.Tags {
		if tag.ID == id && tag.Name == name {
			found = true
		}
	}

	if !found {
		t.Errorf("tag %s (%s) not found in %+v", name, id, resp.Content.Tags)
	}
}

func TestGetMsgAndMsgAction(t *testing.T) {
	zcs := newTestMailbox(t)

	subject := testPrefix + randString(6)
	eml := "From: unittest@example.com\r\n" +
		"To: unittest@example.com\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=\"b1\"\r\n\r\n" +
		"--b1\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nUnit test body\r\n" +
		"--b1\r\nContent-Type: text/plain; name=\"notes.txt\"\r\n" +
		"Content-Disposition: attachment; filename=\"notes.txt\"\r\n\r\nnotes\r\n" +
		"--b1--\r\n"

	added, err := zcs.AddMsgRequest(inboxFolderId, eml, nil)
	if err != nil {
		t.Fatalf("AddMsgRequest: %v", err)
	}

	if len(added.Content.Message) != 1 {
		t.Fatalf("unexpected AddMsgResponse: %+v", added.Content)
	}

	id := added.Content.Message[0].ID

	t.Cleanup(func() {
		if _, err := zcs.MsgActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, id)); err != nil {
			t.Errorf("cleanup message: %v", err)
		}
	})

	resp, err := zcs.GetMsgRequest(id, nil)
	if err != nil {
		t.Fatalf("GetMsgRequest: %v", err)
	}

	if len(resp.Content.Messages) != 1 {
		t.Fatalf("unexpected GetMsgResponse: %+v", resp.Content)
	}

	msg := resp.Content.Messages[0]

	if string(msg.Subject) != subject {
		t.Errorf("subject = %q, want %q", msg.Subject, subject)
	}

	if !strings.Contains(msg.TextBody(), "Unit test body") {
		t.Errorf("text body = %q", msg.TextBody())
	}

	if attachments := msg.Attachments(); len(attachments) != 1 || attachments[0].Filename != "notes.txt" {
		t.Errorf("attachments = %+v", attachments)
	}

	for _, action := range []zimbraMail.ActionSelector{
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationRead, id),
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationFlag, id),
		zimbraMail.NewActionSelector(zimbraMail.ItemOperationUpdate, id).WithFlags(""),
	} {
		if _, err := zcs.MsgActionRequest(action); err != nil {
			t.Fatalf("MsgActionRequest %s: %v", action.Op, err)
		}
	}

	after, err := zcs.GetMsgRequest(id, nil)
	if err != nil {
		t.Fatalf("GetMsgRequest: %v", err)
	}

	if flags := after.Content.Messages[0].Flags; strings.ContainsAny(flags, "fu") {
		t.Errorf("flags = %q, expected neither flagged nor unread", flags)
	}
}

func TestSendMsgToSelf(t *testing.T) {
	zcs := newTestMailbox(t)

	info, err := zcs.GetInfoRequest(zimbraCommon.StringList{}, zimbraAccount.InfoSectionList{zimbraAccount.InfoSectionAttrs})
	if err != nil {
		t.Fatalf("GetInfoRequest: %v", err)
	}

	subject := testPrefix + randString(6)
	msg := zimbraMail.NewMsgToSend(subject, "Unit test body", "<p>Unit test body</p>",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: info.Content.Name})

	_, err = zcs.SendMsgRequest(msg, func(req *zimbraMail.SendMsgRequest) {
		noSave := zimbraCommon.ZBool(true)
		req.Content.NoSave = &noSave
	})
	if err != nil {
		t.Fatalf("SendMsgRequest: %v", err)
	}

	// Delivery is asynchronous: wait for the message to reach the inbox.
	var ids []string

	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		search, err := zcs.SearchRequest([]string{"message"}, 0, 10, `subject:"`+subject+`"`)
		if err != nil {
			t.Fatalf("SearchRequest: %v", err)
		}

		ids = ids[:0]
		for _, m := range search.Content.Messages {
			ids = append(ids, m.ID)
		}

		if len(ids) > 0 {
			break
		}
	}

	if len(ids) == 0 {
		t.Fatalf("message %q not delivered within 30s", subject)
	}

	if _, err := zcs.MsgActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, ids...)); err != nil {
		t.Errorf("cleanup messages: %v", err)
	}
}

// TestSendMsgSendUID sends the same message twice with the same send id, as
// a retry after a lost response would: the server must deliver it once and
// answer both sends with the same saved message.
func TestSendMsgSendUID(t *testing.T) {
	zcs := newTestMailbox(t)

	info, err := zcs.GetInfoRequest(zimbraCommon.StringList{}, zimbraAccount.InfoSectionList{zimbraAccount.InfoSectionAttrs})
	if err != nil {
		t.Fatalf("GetInfoRequest: %v", err)
	}

	subject := testPrefix + randString(6)
	msg := zimbraMail.NewMsgToSend(subject, "Unit test body", "",
		zimbraMail.EmailAddress{Type: zimbraMail.EmailAddressTo, Address: info.Content.Name})
	withUID := func(req *zimbraMail.SendMsgRequest) { req.Content.SendUID = subject }

	var sentIDs []string

	for attempt := 1; attempt <= 2; attempt++ {
		resp, err := zcs.SendMsgRequest(msg, withUID)
		if err != nil {
			t.Fatalf("SendMsgRequest (attempt %d): %v", attempt, err)
		}

		if len(resp.Content.Messages) != 1 || resp.Content.Messages[0].ID == "" {
			t.Fatalf("attempt %d: no saved message in response: %+v", attempt, resp.Content)
		}

		sentIDs = append(sentIDs, resp.Content.Messages[0].ID)
	}

	t.Cleanup(func() {
		if _, err := zcs.MsgActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, sentIDs[0])); err != nil {
			t.Errorf("cleanup sent message: %v", err)
		}
	})

	if sentIDs[0] != sentIDs[1] {
		t.Errorf("saved message ids = %v, want the same id twice", sentIDs)
	}

	// Delivery is asynchronous: wait for the first copy, then leave time for
	// a second one to arrive.
	var ids []string

	search := func() {
		resp, err := zcs.SearchRequest([]string{"message"}, 0, 10, `in:inbox subject:"`+subject+`"`)
		if err != nil {
			t.Fatalf("SearchRequest: %v", err)
		}

		ids = ids[:0]
		for _, m := range resp.Content.Messages {
			ids = append(ids, m.ID)
		}
	}

	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline) && len(ids) == 0; time.Sleep(time.Second) {
		search()
	}

	if len(ids) == 0 {
		t.Fatalf("message %q not delivered within 30s", subject)
	}

	time.Sleep(10 * time.Second)
	search()

	if len(ids) != 1 {
		t.Errorf("received %d messages, want 1", len(ids))
	}

	if _, err := zcs.MsgActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, ids...)); err != nil {
		t.Errorf("cleanup received messages: %v", err)
	}
}

func TestContactLifecycle(t *testing.T) {
	zcs := newTestMailbox(t)

	name := testPrefix + randString(6)
	email := name + "@example.com"

	deleteItem := func(id string) {
		if _, err := zcs.ItemActionRequest(zimbraMail.NewActionSelector(zimbraMail.ItemOperationDelete, id)); err != nil {
			t.Errorf("cleanup %s: %v", id, err)
		}
	}

	created, err := zcs.CreateContactRequest(zimbraMail.ContactsFolderID, zimbraCommon.AttrsNode{
		{Name: "firstName", Value: name},
		{Name: "email", Value: email},
	}, nil)
	if err != nil {
		t.Fatalf("CreateContactRequest: %v", err)
	}

	if len(created.Content.Contacts) != 1 || created.Content.Contacts[0].ID == "" {
		t.Fatalf("unexpected CreateContactResponse: %+v", created.Content)
	}

	contactID := created.Content.Contacts[0].ID
	t.Cleanup(func() { deleteItem(contactID) })

	if _, err := zcs.ModifyContactRequest(contactID, zimbraCommon.AttrsNode{{Name: "company", Value: "ACME"}}, nil); err != nil {
		t.Fatalf("ModifyContactRequest: %v", err)
	}

	group, err := zcs.CreateContactGroupRequest(zimbraMail.ContactsFolderID, name+".group",
		zimbraMail.ContactGroupMember{Type: zimbraMail.ContactMemberContact, Value: contactID},
		zimbraMail.ContactGroupMember{Type: zimbraMail.ContactMemberInline, Value: "other@example.com"})
	if err != nil {
		t.Fatalf("CreateContactGroupRequest: %v", err)
	}

	if len(group.Content.Contacts) != 1 || group.Content.Contacts[0].ID == "" {
		t.Fatalf("unexpected CreateContactResponse: %+v", group.Content)
	}

	groupID := group.Content.Contacts[0].ID
	t.Cleanup(func() { deleteItem(groupID) })

	_, err = zcs.ModifyContactRequest(groupID, nil, func(req *zimbraMail.ModifyContactRequest) {
		req.Content.Contact.Members = []zimbraMail.ContactGroupMember{
			{Type: zimbraMail.ContactMemberInline, Value: "other@example.com", Op: zimbraMail.ContactMemberRemove},
		}
	})
	if err != nil {
		t.Fatalf("ModifyContactRequest (group): %v", err)
	}

	resp, err := zcs.GetContactsRequest("", func(req *zimbraMail.GetContactsRequest) {
		req.Content.Contacts = []zimbraMail.MessageRef{{ID: contactID}, {ID: groupID}}
	})
	if err != nil {
		t.Fatalf("GetContactsRequest: %v", err)
	}

	if len(resp.Content.Contacts) != 2 {
		t.Fatalf("expected 2 contacts, got %+v", resp.Content.Contacts)
	}

	for _, c := range resp.Content.Contacts {
		switch c.ID {
		case contactID:
			if c.Value("email") != email || c.Value("company") != "ACME" {
				t.Errorf("unexpected contact: %+v", c)
			}
		case groupID:
			if !c.IsGroup() || len(c.Members) != 1 || c.Members[0].Type != zimbraMail.ContactMemberContact {
				t.Errorf("unexpected group: %+v", c)
			}
		default:
			t.Errorf("unexpected contact id %s", c.ID)
		}
	}
}

func TestImportAppointmentsRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	created, err := zcs.CreateFolderRequest(testPrefix+randString(6), zimbraMail.FolderViewAppointment, rootFolderId, nil)
	if err != nil {
		t.Fatalf("CreateFolderRequest: %v", err)
	}

	if len(created.Content.Folder) != 1 {
		t.Fatalf("unexpected CreateFolderResponse: %+v", created.Content)
	}

	calendarID := created.Content.Folder[0].ID

	t.Cleanup(func() {
		if err := deleteFolder(zcs, calendarID); err != nil {
			t.Errorf("cleanup calendar: %v", err)
		}
	})

	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//gosoap//unittest//EN\r\n" +
		"BEGIN:VEVENT\r\nUID:" + testPrefix + randString(12) + "\r\n" +
		"DTSTAMP:20270101T090000Z\r\nDTSTART:20270101T100000Z\r\nDTEND:20270101T110000Z\r\n" +
		"SUMMARY:Unit test\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

	resp, err := zcs.ImportAppointmentsRequest(calendarID, ics, nil)
	if err != nil {
		t.Fatalf("ImportAppointmentsRequest: %v", err)
	}

	if resp.Content.Result.Count != 1 || resp.Content.Result.IDs == "" {
		t.Errorf("unexpected ImportAppointmentsResponse: %+v", resp.Content.Result)
	}
}

func TestGetDataSourcesRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetDataSourcesRequest()
	if err != nil {
		t.Fatalf("GetDataSourcesRequest: %v", err)
	}

	for _, ds := range resp.Content.All() {
		if ds.ID == "" {
			t.Errorf("data source without id: %+v", ds)
		}

		t.Logf("%s %s (%s) enabled=%v", ds.Type, ds.Name, ds.ID, ds.IsEnabled)
	}
}

// TestModifyDataSourceRequestUnknown checks that the server parses the
// request, without modifying any data: the id does not exist.
func TestModifyDataSourceRequestUnknown(t *testing.T) {
	zcs := newTestMailbox(t)

	err := zcs.ModifyDataSourceRequest(zimbraMail.DataSourceIMAP, "00000000-0000-0000-0000-000000000000",
		map[string]any{"isEnabled": false})

	var fault *zimbraConnector.Fault
	if !errors.As(err, &fault) {
		t.Fatalf("expected a SOAP fault, got %v", err)
	}

	t.Logf("%s: %s", fault.Code(), fault.Error())
}

// TestModifyFilterRulesRequest appends an inactive rule, then restores the
// original rules, whatever the outcome.
func TestModifyFilterRulesRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	before, err := zcs.GetFilterRulesRequest()
	if err != nil {
		t.Fatalf("GetFilterRulesRequest: %v", err)
	}

	original := before.Content.Rules()

	t.Cleanup(func() {
		if err := zcs.ModifyFilterRulesRequest(original); err != nil {
			t.Errorf("restore filter rules: %v", err)
		}
	})

	name := testPrefix + randString(6)
	rule := zimbraMail.FilterRule{
		Name:          name,
		Active:        false,
		FilterTests:   json.RawMessage(`[{"condition":"anyof","headerTest":[{"index":0,"header":"subject","stringComparison":"contains","value":"` + name + `"}]}]`),
		FilterActions: json.RawMessage(`[{"actionKeep":[{"index":0}]}]`),
	}

	rules := append(append([]zimbraMail.FilterRule{}, original...), rule)

	if err := zcs.ModifyFilterRulesRequest(rules); err != nil {
		t.Fatalf("ModifyFilterRulesRequest: %v", err)
	}

	after, err := zcs.GetFilterRulesRequest()
	if err != nil {
		t.Fatalf("GetFilterRulesRequest: %v", err)
	}

	got := after.Content.Rules()
	if len(got) != len(original)+1 {
		t.Fatalf("expected %d rules, got %d", len(original)+1, len(got))
	}

	last := got[len(got)-1]
	if last.Name != name || bool(last.Active) {
		t.Errorf("unexpected rule: %+v", last)
	}
}

func TestGetOutgoingFilterRulesRequest(t *testing.T) {
	zcs := newTestMailbox(t)

	resp, err := zcs.GetOutgoingFilterRulesRequest()
	if err != nil {
		t.Fatalf("GetOutgoingFilterRulesRequest: %v", err)
	}

	for _, rule := range resp.Content.Rules() {
		t.Logf("%s (active=%v)", rule.Name, rule.Active)
	}
}
