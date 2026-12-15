package zimbraAdmin

import (
	"bytes"
	"encoding/json"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// RightTargetType is the type of entry a right applies to.
type RightTargetType string

const (
	RightTargetAccount          RightTargetType = "account"
	RightTargetCalendarResource RightTargetType = "calresource"
	RightTargetCos              RightTargetType = "cos"
	RightTargetDistributionList RightTargetType = "dl"
	RightTargetGroup            RightTargetType = "group"
	RightTargetDomain           RightTargetType = "domain"
	RightTargetServer           RightTargetType = "server"
	RightTargetConfig           RightTargetType = "config"
	RightTargetGlobal           RightTargetType = "global"
)

// RightGranteeType is the type of grantee whose rights are checked.
type RightGranteeType string

const (
	// RightGranteeUser is an account. It is the only grantee type accepted by
	// CheckRightRequest: the server rejects the others (for example "grp")
	// with an "invalid grantee type" fault.
	RightGranteeUser RightGranteeType = "usr"
)

// Common right names.
const (
	RightSendAs             = "sendAs"
	RightSendOnBehalfOf     = "sendOnBehalfOf"
	RightSendAsDistList     = "sendAsDistList"
	RightSendOnBehalfOfDist = "sendOnBehalfOfDistList"
)

// RightTarget selects the entry a right applies to. By is zimbraCommon.ID or
// zimbraCommon.NAME; By and Value are left empty for the "config" and "global"
// targets.
type RightTarget struct {
	Type  RightTargetType `json:"type"`
	By    string          `json:"by,omitempty"`
	Value string          `json:"_content,omitempty"`
}

// RightGrantee selects the grantee whose rights are checked. By is
// zimbraCommon.ID or zimbraCommon.NAME. Type may be left empty, the server then
// assumes an account.
type RightGrantee struct {
	Type  RightGranteeType `json:"type,omitempty"`
	By    string           `json:"by"`
	Value string           `json:"_content"`
}

type CheckRightRequest struct {
	Content CheckRightRequestContent `json:"CheckRightRequest"`
}

type CheckRightRequestContent struct {
	Urn     string                     `json:"_jsns"`
	Target  RightTarget                `json:"target"`
	Grantee RightGrantee               `json:"grantee"`
	Right   zimbraCommon.ContentString `json:"right"`
	// Attrs are the attribute values to check, for rights on attributes
	// (for example "set" rights).
	Attrs []zimbraCommon.AttrNode `json:"a,omitempty"`
}

type CheckRightResponse struct {
	Content CheckRightResponseContent `json:"CheckRightResponse"`
}

type CheckRightResponseContent struct {
	Allow zimbraCommon.ZBool `json:"allow"`
	// Via is the grant that allows or denies the right, when the server
	// reports it.
	Via *CheckRightVia `json:"via,omitempty"`
}

// CheckRightVia describes the grant behind a CheckRightResponse.
type CheckRightVia struct {
	Target  CheckRightViaNode  `json:"target"`
	Grantee CheckRightViaNode  `json:"grantee"`
	Right   CheckRightViaRight `json:"right"`
}

// CheckRightViaNode is a typed entry ({"type": ..., "_content": ...}).
type CheckRightViaNode struct {
	Type  string `json:"type"`
	Value string `json:"_content"`
}

// CheckRightViaRight is the right of the grant behind a CheckRightResponse.
type CheckRightViaRight struct {
	Value string `json:"_content"`
	// Deny is true when the grant is a negative one, denying the right.
	Deny zimbraCommon.ZBool `json:"deny,omitempty"`
}

// UnmarshalJSON accepts via, and each of its nodes, either as an object or as
// a single-element array, as both forms are produced by Zimbra versions.
func (v *CheckRightVia) UnmarshalJSON(data []byte) error {
	var raw struct {
		Target  json.RawMessage `json:"target"`
		Grantee json.RawMessage `json:"grantee"`
		Right   json.RawMessage `json:"right"`
	}

	if err := unmarshalOneOrFirst(data, &raw); err != nil {
		return err
	}

	if err := unmarshalOneOrFirst(raw.Target, &v.Target); err != nil {
		return err
	}

	if err := unmarshalOneOrFirst(raw.Grantee, &v.Grantee); err != nil {
		return err
	}

	return unmarshalOneOrFirst(raw.Right, &v.Right)
}

// unmarshalOneOrFirst decodes data into v when it is an object, or the first
// element into v when it is an array. Empty data or an empty array leaves v
// unchanged. v must not implement json.Unmarshaler itself, to avoid a
// recursion.
func unmarshalOneOrFirst(data []byte, v any) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}

	if trimmed[0] != '[' {
		return json.Unmarshal(trimmed, v)
	}

	var list []json.RawMessage
	if err := json.Unmarshal(trimmed, &list); err != nil {
		return err
	}

	if len(list) == 0 {
		return nil
	}

	return json.Unmarshal(list[0], v)
}
