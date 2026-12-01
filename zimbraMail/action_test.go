package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/internal/testutil"
	"github.com/RaoH37/gosoap/zimbraMail"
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
