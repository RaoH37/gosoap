package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

func marshal(t *testing.T, v interface{}) []byte {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	return b
}

func TestActionSelectorMinimal(t *testing.T) {
	a := zimbraMail.NewActionSelector(zimbraMail.ItemOperationTrash, "257", "258")

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"trash","id":"257,258"}`)
}

func TestActionSelectorFull(t *testing.T) {
	a := zimbraMail.NewActionSelector(zimbraMail.ItemOperationUpdate, "300").
		WithConstraint("-tj").
		WithFolder("2").
		WithName("renamed").
		WithFlags("uf").
		WithTagNames("work", "urgent").
		WithColor(3).
		WithRGB("#FF0000")

	testutil.AssertJSONEqual(t, marshal(t, a),
		`{"op":"update","id":"300","tcon":"-tj","l":"2","name":"renamed","f":"uf","tn":"work,urgent","color":3,"rgb":"#FF0000"}`)
}

func TestActionSelectorClearValues(t *testing.T) {
	a := zimbraMail.NewActionSelector(zimbraMail.ItemOperationUpdate, "300").
		WithFlags("").
		WithTagNames().
		WithColor(0)

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"update","id":"300","f":"","tn":"","color":0}`)
}

func TestActionSelectorIsCopiedByWithMethods(t *testing.T) {
	base := zimbraMail.NewActionSelector(zimbraMail.ItemOperationMove, "1")
	_ = base.WithFolder("2")

	if base.FolderID != "" {
		t.Errorf("With* methods must not modify the receiver, FolderID = %q", base.FolderID)
	}
}

func TestItemOperationNot(t *testing.T) {
	tests := []struct {
		op   zimbraMail.ItemOperation
		want zimbraMail.ItemOperation
	}{
		{zimbraMail.ItemOperationRead, "!read"},
		{zimbraMail.ItemOperationFlag, "!flag"},
		{"!tag", "tag"},
		{zimbraMail.ItemOperationGrant, zimbraMail.ItemOperationUnGrant},
	}

	for _, tt := range tests {
		if got := tt.op.Not(); got != tt.want {
			t.Errorf("%q.Not() = %q, want %q", tt.op, got, tt.want)
		}
	}
}

func TestFolderActionUpdateChaining(t *testing.T) {
	a := zimbraMail.NewFolderActionSelector(zimbraMail.ItemOperationUpdate, "257").
		WithName("Renamed").
		WithFolder("1").
		WithColor(4).
		WithFlags("#").
		WithURL("https://example.com/feed").
		WithView(zimbraMail.FolderViewMessage).
		WithExcludeFreeBusy(true)

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"update","id":"257","name":"Renamed","l":"1","color":4,"f":"#",`+
		`"url":"https://example.com/feed","view":"message","excludeFreeBusy":1}`)
}

func TestFolderEmptyAction(t *testing.T) {
	testutil.AssertJSONEqual(t, marshal(t, zimbraMail.NewFolderEmptyAction("2", false)),
		`{"op":"empty","id":"2","recursive":0}`)
}

func TestFolderGrantAction(t *testing.T) {
	a := zimbraMail.NewFolderGrantAction("257", zimbraCommon.GrantNode{
		Perm:        "rwidx",
		GranteeType: zimbraMail.FolderGranteeUser,
		GranteeName: "other@example.com",
	})

	testutil.AssertJSONEqual(t, marshal(t, a),
		`{"op":"grant","id":"257","grant":{"perm":"rwidx","gt":"usr","d":"other@example.com"}}`)
}

func TestFolderRevokeGrantAction(t *testing.T) {
	a := zimbraMail.NewFolderRevokeGrantAction("257", zimbraMail.GranteeZIDPublic)

	testutil.AssertJSONEqual(t, marshal(t, a),
		`{"op":"!grant","id":"257","zid":"99999999-9999-9999-9999-999999999999"}`)
}

func TestFolderRetentionPolicyAction(t *testing.T) {
	a := zimbraMail.NewFolderRetentionPolicyAction("257", zimbraMail.RetentionPolicy{
		Keep: &zimbraMail.RetentionPolicyList{
			Policies: []zimbraMail.Policy{{Type: zimbraMail.PolicyTypeUser, Lifetime: "365d"}},
		},
		Purge: &zimbraMail.RetentionPolicyList{},
	})

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"retentionpolicy","id":"257","retentionPolicy":{`+
		`"keep":{"policy":[{"type":"user","lifetime":"365d"}]},"purge":{}}}`)
}

func TestTagActionChaining(t *testing.T) {
	a := zimbraMail.NewTagActionSelector(zimbraMail.ItemOperationUpdate, "64").
		WithName("Renamed").
		WithColor(4).
		WithRGB("#00FF00")

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"update","id":"64","name":"Renamed","color":4,"rgb":"#00FF00"}`)
}

func TestTagActionByName(t *testing.T) {
	a := zimbraMail.NewTagActionSelector(zimbraMail.ItemOperationDelete).WithTagNames("work")

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"delete","tn":"work"}`)
}

func TestTagRetentionPolicyAction(t *testing.T) {
	a := zimbraMail.NewTagRetentionPolicyAction("64", zimbraMail.RetentionPolicy{
		Purge: &zimbraMail.RetentionPolicyList{
			Policies: []zimbraMail.Policy{{Type: zimbraMail.PolicyTypeUser, Lifetime: "30d"}},
		},
	})

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"retentionpolicy","id":"64","retentionPolicy":{`+
		`"purge":{"policy":[{"type":"user","lifetime":"30d"}]}}}`)
}

func TestContactActionChaining(t *testing.T) {
	a := zimbraMail.NewContactActionSelector(zimbraMail.ItemOperationUpdate, "800").
		WithTagNames("work").
		WithFlags("f").
		WithAttrs(zimbraCommon.AttrsNode{{Name: "email", Value: "john@example.com"}})

	testutil.AssertJSONEqual(t, marshal(t, a), `{"op":"update","id":"800","tn":"work","f":"f",`+
		`"a":[{"n":"email","_content":"john@example.com"}]}`)
}
