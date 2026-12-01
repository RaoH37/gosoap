package zimbraMail

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/RaoH37/gosoap/zimbraCommon"
)

// ActionSelector is the "action" element shared by the mail *ActionRequest
// calls (ItemActionRequest, MsgActionRequest, ContactActionRequest,
// FolderActionRequest...). Request-specific selectors embed it, so that its
// fields are flattened in the JSON element.
//
// Build it with NewActionSelector and the With* methods. Optional fields that
// may legitimately be sent empty (flags, tag names, color) are pointers:
// nil means "not sent", while an empty value clears the attribute.
type ActionSelector struct {
	Op ItemOperation `json:"op"`
	// IDs is sent as a comma-separated list.
	IDs zimbraCommon.StringList `json:"id,omitzero"`
	// Constraint restricts the operation to items in some folders, e.g. "-tj"
	// (not in trash nor junk).
	Constraint string `json:"tcon,omitempty"`
	// FolderID is the target folder (move, copy, update...).
	FolderID string `json:"l,omitempty"`
	Name     string `json:"name,omitempty"`
	// Flags is a string of flag characters, e.g. "uf" (unread, flagged).
	Flags    *string                  `json:"f,omitempty"`
	TagNames *zimbraCommon.StringList `json:"tn,omitempty"`
	Color    *int8                    `json:"color,omitempty"`
	RGB      string                   `json:"rgb,omitempty"`
}

// NewActionSelector returns a selector applying op to the given item ids.
func NewActionSelector(op ItemOperation, ids ...string) ActionSelector {
	return ActionSelector{Op: op, IDs: ids}
}

// WithConstraint sets the target constraint (tcon).
func (a ActionSelector) WithConstraint(constraint string) ActionSelector {
	a.Constraint = constraint
	return a
}

// WithFolder sets the target folder id (l).
func (a ActionSelector) WithFolder(folderID string) ActionSelector {
	a.FolderID = folderID
	return a
}

// WithName sets the new name (rename operations).
func (a ActionSelector) WithName(name string) ActionSelector {
	a.Name = name
	return a
}

// WithFlags sets the flags (f). An empty string clears all the flags.
func (a ActionSelector) WithFlags(flags string) ActionSelector {
	a.Flags = &flags
	return a
}

// WithTagNames sets the tag names (tn). No names clears all the tags.
func (a ActionSelector) WithTagNames(names ...string) ActionSelector {
	tags := zimbraCommon.StringList(names)
	a.TagNames = &tags
	return a
}

// WithColor sets the color index (0 to 9, 0 meaning no color).
func (a ActionSelector) WithColor(color int8) ActionSelector {
	a.Color = &color
	return a
}

// WithRGB sets the color as "#RRGGBB".
func (a ActionSelector) WithRGB(rgb string) ActionSelector {
	a.RGB = rgb
	return a
}

// Not returns the negated operation, e.g. ItemOperationRead.Not() is "!read"
// (mark as unread). Negating twice returns the original operation.
func (op ItemOperation) Not() ItemOperation {
	if s := string(op); strings.HasPrefix(s, "!") {
		return ItemOperation(strings.TrimPrefix(s, "!"))
	}

	return "!" + op
}

// UnmarshalJSON accepts the action result either as an object or as a
// single-element array, as both forms are produced by Zimbra versions.
func (r *ActionResult) UnmarshalJSON(data []byte) error {
	type plain ActionResult

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var list []plain
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return err
		}

		if len(list) > 0 {
			*r = ActionResult(list[0])
		}

		return nil
	}

	return json.Unmarshal(trimmed, (*plain)(r))
}
