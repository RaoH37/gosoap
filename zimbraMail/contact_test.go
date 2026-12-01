package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

func TestContactInfoHelpers(t *testing.T) {
	var c zimbraMail.ContactInfo

	err := json.Unmarshal([]byte(`{"id":"800","l":"7","fileAsStr":"Doe, John",`+
		`"_attrs":{"firstName":"John","email":"john@example.com","email2":["a","b"]}}`), &c)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if c.Value("firstName") != "John" || c.Value("missing") != "" {
		t.Errorf("Value: firstName=%q missing=%q", c.Value("firstName"), c.Value("missing"))
	}

	if got := c.Values("email2"); len(got) != 2 {
		t.Errorf("Values(email2) = %v", got)
	}

	if c.IsGroup() {
		t.Error("a plain contact is not a group")
	}
}

func TestContactInfoGroup(t *testing.T) {
	var c zimbraMail.ContactInfo

	err := json.Unmarshal([]byte(`{"id":"801","_attrs":{"type":"group","nickname":"Team"},`+
		`"m":[{"type":"I","value":"a@example.com"},{"type":"C","value":"800"}]}`), &c)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !c.IsGroup() || len(c.Members) != 2 || c.Members[1].Type != zimbraMail.ContactMemberContact {
		t.Errorf("unexpected group: %+v", c)
	}
}
