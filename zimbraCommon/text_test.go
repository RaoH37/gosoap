package zimbraCommon_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

func TestTextContentUnmarshal(t *testing.T) {
	tests := []struct {
		in   string
		want zimbraCommon.TextContent
	}{
		{`"plain"`, "plain"},
		{`{"_content":"object"}`, "object"},
		{`[{"_content":"array"}]`, "array"},
		{`["string in array"]`, "string in array"},
		{`[]`, ""},
		{`null`, ""},
	}

	for _, tt := range tests {
		var got zimbraCommon.TextContent
		if err := json.Unmarshal([]byte(tt.in), &got); err != nil {
			t.Errorf("Unmarshal(%s): %v", tt.in, err)
			continue
		}

		if got != tt.want {
			t.Errorf("Unmarshal(%s) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTextContentUnmarshalInvalid(t *testing.T) {
	var got zimbraCommon.TextContent
	if err := json.Unmarshal([]byte(`42`), &got); err == nil {
		t.Errorf("Unmarshal(42) should fail, got %q", got)
	}
}

func TestZBoolUnmarshal(t *testing.T) {
	tests := map[string]bool{
		`1`: true, `"1"`: true, `true`: true, `"TRUE"`: true,
		`0`: false, `"0"`: false, `false`: false, `null`: false, `"FALSE"`: false,
	}

	for in, want := range tests {
		var got zimbraCommon.ZBool
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("Unmarshal(%s): %v", in, err)
			continue
		}

		if bool(got) != want {
			t.Errorf("Unmarshal(%s) = %v, want %v", in, got, want)
		}
	}
}

func TestAttrValues(t *testing.T) {
	var attrs map[string]any
	if err := json.Unmarshal([]byte(`{"single":"a","multi":["b","c"],"num":1}`), &attrs); err != nil {
		t.Fatal(err)
	}

	if got := zimbraCommon.AttrValues(attrs, "single"); len(got) != 1 || got[0] != "a" {
		t.Errorf("single = %v", got)
	}

	if got := zimbraCommon.AttrValues(attrs, "multi"); len(got) != 2 || got[1] != "c" {
		t.Errorf("multi = %v", got)
	}

	if got := zimbraCommon.AttrValues(attrs, "num"); got != nil {
		t.Errorf("num = %v, want nil", got)
	}

	if got := zimbraCommon.AttrValues(nil, "missing"); got != nil {
		t.Errorf("missing = %v, want nil", got)
	}
}
