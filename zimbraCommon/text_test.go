package zimbraCommon_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/zimbraCommon"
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
