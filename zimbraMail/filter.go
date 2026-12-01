package zimbraMail

import (
	"encoding/json"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// FilterRule is a mail filter rule. Its tests and actions are kept as raw
// JSON, so that rules read with GetFilterRulesRequest can be written back
// unchanged; decode them into your own types to inspect them, e.g.
//
//	"filterTests": [{"condition": "anyof", "headerTest": [{"index": 0,
//	    "header": "subject", "stringComparison": "contains", "value": "x"}]}]
//	"filterActions": [{"actionFileInto": [{"index": 0, "folderPath": "/X"}]}]
type FilterRule struct {
	Name          string             `json:"name"`
	Active        zimbraCommon.ZBool `json:"active"`
	FilterTests   json.RawMessage    `json:"filterTests,omitempty"`
	FilterActions json.RawMessage    `json:"filterActions,omitempty"`
}

// FilterRules is the "filterRules" element: the ordered list of rules.
type FilterRules struct {
	Rules []FilterRule `json:"filterRule"`
}

// filterRulesOf returns the rules of the first "filterRules" element.
func filterRulesOf(list []FilterRules) []FilterRule {
	if len(list) == 0 {
		return nil
	}

	return list[0].Rules
}

// newFilterRules never returns a nil list, so that an empty list is sent as
// [] (remove all the rules) rather than null.
func newFilterRules(rules []FilterRule) FilterRules {
	if rules == nil {
		rules = []FilterRule{}
	}

	return FilterRules{Rules: rules}
}

type GetFilterRulesRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"GetFilterRulesRequest"`
}

type GetFilterRulesResponse struct {
	Content GetFilterRulesResponseContent `json:"GetFilterRulesResponse"`
}

type GetFilterRulesResponseContent struct {
	FilterRules []FilterRules `json:"filterRules"`
}

// Rules returns the incoming filter rules, in order.
func (c GetFilterRulesResponseContent) Rules() []FilterRule {
	return filterRulesOf(c.FilterRules)
}

type ModifyFilterRulesRequest struct {
	Content ModifyFilterRulesRequestContent `json:"ModifyFilterRulesRequest"`
}

type ModifyFilterRulesRequestContent struct {
	Urn         string      `json:"_jsns"`
	FilterRules FilterRules `json:"filterRules"`
}

type ModifyFilterRulesResponse struct {
	Content struct{} `json:"ModifyFilterRulesResponse"`
}

type GetOutgoingFilterRulesRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"GetOutgoingFilterRulesRequest"`
}

type GetOutgoingFilterRulesResponse struct {
	Content GetOutgoingFilterRulesResponseContent `json:"GetOutgoingFilterRulesResponse"`
}

type GetOutgoingFilterRulesResponseContent struct {
	FilterRules []FilterRules `json:"filterRules"`
}

// Rules returns the outgoing filter rules, in order.
func (c GetOutgoingFilterRulesResponseContent) Rules() []FilterRule {
	return filterRulesOf(c.FilterRules)
}

type ModifyOutgoingFilterRulesRequest struct {
	Content ModifyOutgoingFilterRulesRequestContent `json:"ModifyOutgoingFilterRulesRequest"`
}

type ModifyOutgoingFilterRulesRequestContent struct {
	Urn         string      `json:"_jsns"`
	FilterRules FilterRules `json:"filterRules"`
}

type ModifyOutgoingFilterRulesResponse struct {
	Content struct{} `json:"ModifyOutgoingFilterRulesResponse"`
}
