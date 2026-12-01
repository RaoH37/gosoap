package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

const filterTests = `[{"condition":"anyof","headerTest":[{"index":0,"header":"subject","stringComparison":"contains","value":"[list]"}]}]`
const filterActions = `[{"actionFileInto":[{"index":0,"folderPath":"/Lists"}],"actionStop":[{"index":1}]}]`

func TestFilterRulesRoundTrip(t *testing.T) {
	var resp zimbraMail.GetFilterRulesResponse

	err := json.Unmarshal([]byte(`{"GetFilterRulesResponse":{"filterRules":[{"filterRule":[`+
		`{"name":"Lists","active":true,"filterTests":`+filterTests+`,"filterActions":`+filterActions+`},`+
		`{"name":"Off","active":false}]}]}}`), &resp)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	rules := resp.Content.Rules()
	if len(rules) != 2 || rules[0].Name != "Lists" || !bool(rules[0].Active) || bool(rules[1].Active) {
		t.Fatalf("unexpected rules: %+v", rules)
	}

	req, _ := zimbraMail.NewModifyFilterRulesRequest(rules)

	testutil.AssertJSONEqual(t, marshal(t, req), `{"ModifyFilterRulesRequest":{"_jsns":"urn:zimbraMail",`+
		`"filterRules":{"filterRule":[`+
		`{"name":"Lists","active":1,"filterTests":`+filterTests+`,"filterActions":`+filterActions+`},`+
		`{"name":"Off","active":0}]}}}`)
}

func TestFilterRulesEmpty(t *testing.T) {
	var resp zimbraMail.GetOutgoingFilterRulesResponse

	if err := json.Unmarshal([]byte(`{"GetOutgoingFilterRulesResponse":{"filterRules":[{}]}}`), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if rules := resp.Content.Rules(); len(rules) != 0 {
		t.Errorf("expected no rule, got %+v", rules)
	}

	var none zimbraMail.GetFilterRulesResponse
	if rules := none.Content.Rules(); rules != nil {
		t.Errorf("expected nil rules, got %+v", rules)
	}

	req, _ := zimbraMail.NewModifyOutgoingFilterRulesRequest(nil)

	testutil.AssertJSONEqual(t, marshal(t, req),
		`{"ModifyOutgoingFilterRulesRequest":{"_jsns":"urn:zimbraMail","filterRules":{"filterRule":[]}}}`)
}
