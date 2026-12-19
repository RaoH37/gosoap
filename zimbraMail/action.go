package zimbraMail

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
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

	return unmarshalOneOrFirst(data, (*plain)(r))
}

// unmarshalOneOrFirst decodes data into v when it is an object, or the first
// element into v when it is an array (an empty array leaves v unchanged). v
// must not implement json.Unmarshaler itself, to avoid a recursion.
func unmarshalOneOrFirst(data []byte, v any) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' {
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

// NewFolderActionSelector returns a folder action applying op to the given
// folder ids. Folder-specific attributes can be set on the result.
func NewFolderActionSelector(op ItemOperation, ids ...string) FolderActionSelector {
	return FolderActionSelector{ActionSelector: NewActionSelector(op, ids...)}
}

// NewFolderEmptyAction empties the folder, and its subfolders when
// recursive is true.
func NewFolderEmptyAction(folderID string, recursive bool) FolderActionSelector {
	action := NewFolderActionSelector(ItemOperationEmpty, folderID)
	r := zimbraCommon.ZBool(recursive)
	action.Recursive = &r

	return action
}

// NewFolderGrantAction shares the folder: it adds the grant, or updates the
// existing grant of the same grantee.
func NewFolderGrantAction(folderID string, grant zimbraCommon.GrantNode) FolderActionSelector {
	action := NewFolderActionSelector(ItemOperationGrant, folderID)
	action.Grant = &grant

	return action
}

// NewFolderRevokeGrantAction revokes the grant of granteeZID on the folder.
// Use GranteeZIDAuthUsers or GranteeZIDPublic for the "all" and "pub"
// grantees.
func NewFolderRevokeGrantAction(folderID string, granteeZID string) FolderActionSelector {
	action := NewFolderActionSelector(ItemOperationUnGrant, folderID)
	action.GranteeZID = granteeZID

	return action
}

// NewFolderRetentionPolicyAction sets the retention policy of the folder.
func NewFolderRetentionPolicyAction(folderID string, policy RetentionPolicy) FolderActionSelector {
	action := NewFolderActionSelector(ItemOperationRetentionpolicy, folderID)
	action.RetentionPolicy = &policy

	return action
}

// The With* methods below shadow those of the embedded ActionSelector so that
// chaining keeps a FolderActionSelector.

// WithConstraint sets the target constraint (tcon).
func (a FolderActionSelector) WithConstraint(constraint string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithConstraint(constraint)
	return a
}

// WithFolder sets the target parent folder id (l).
func (a FolderActionSelector) WithFolder(folderID string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithFolder(folderID)
	return a
}

// WithName sets the new name (rename and update operations).
func (a FolderActionSelector) WithName(name string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithName(name)
	return a
}

// WithFlags sets the flags (f). An empty string clears all the flags.
func (a FolderActionSelector) WithFlags(flags string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithFlags(flags)
	return a
}

// WithTagNames sets the tag names (tn). No names clears all the tags.
func (a FolderActionSelector) WithTagNames(names ...string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithTagNames(names...)
	return a
}

// WithColor sets the color index (0 to 9, 0 meaning no color).
func (a FolderActionSelector) WithColor(color int8) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithColor(color)
	return a
}

// WithRGB sets the color as "#RRGGBB".
func (a FolderActionSelector) WithRGB(rgb string) FolderActionSelector {
	a.ActionSelector = a.ActionSelector.WithRGB(rgb)
	return a
}

// WithURL sets the remote URL of a feed or remote calendar folder.
func (a FolderActionSelector) WithURL(url string) FolderActionSelector {
	a.URL = url
	return a
}

// WithView sets the default view of the folder.
func (a FolderActionSelector) WithView(view FolderView) FolderActionSelector {
	a.View = view
	return a
}

// WithExcludeFreeBusy sets whether the folder is excluded from free/busy.
func (a FolderActionSelector) WithExcludeFreeBusy(exclude bool) FolderActionSelector {
	e := zimbraCommon.ZBool(exclude)
	a.ExcludeFreeBusy = &e
	return a
}

// NewTagActionSelector returns a tag action applying op to the given tag
// ids. Tags can be selected by name instead: pass no id and set the names
// with WithTagNames.
func NewTagActionSelector(op ItemOperation, ids ...string) TagActionSelector {
	return TagActionSelector{ActionSelector: NewActionSelector(op, ids...)}
}

// NewTagRetentionPolicyAction sets the retention policy of the tag.
func NewTagRetentionPolicyAction(tagID string, policy RetentionPolicy) TagActionSelector {
	action := NewTagActionSelector(ItemOperationRetentionpolicy, tagID)
	action.RetentionPolicy = &policy

	return action
}

// The With* methods below shadow those of the embedded ActionSelector so that
// chaining keeps a TagActionSelector.

// WithConstraint sets the target constraint (tcon).
func (a TagActionSelector) WithConstraint(constraint string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithConstraint(constraint)
	return a
}

// WithFolder sets the target folder id (l).
func (a TagActionSelector) WithFolder(folderID string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithFolder(folderID)
	return a
}

// WithName sets the new name (rename and update operations).
func (a TagActionSelector) WithName(name string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithName(name)
	return a
}

// WithFlags sets the flags (f). An empty string clears all the flags.
func (a TagActionSelector) WithFlags(flags string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithFlags(flags)
	return a
}

// WithTagNames sets the tag names (tn). With no ids, they select the tags
// the action applies to.
func (a TagActionSelector) WithTagNames(names ...string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithTagNames(names...)
	return a
}

// WithColor sets the color index (0 to 9, 0 meaning no color).
func (a TagActionSelector) WithColor(color int8) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithColor(color)
	return a
}

// WithRGB sets the color as "#RRGGBB".
func (a TagActionSelector) WithRGB(rgb string) TagActionSelector {
	a.ActionSelector = a.ActionSelector.WithRGB(rgb)
	return a
}

// NewContactActionSelector returns a contact action applying op to the given
// contact ids. Contact fields can be set on the result with WithAttrs.
func NewContactActionSelector(op ItemOperation, ids ...string) ContactActionSelector {
	return ContactActionSelector{ActionSelector: NewActionSelector(op, ids...)}
}

// WithAttrs sets the contact fields to change (update operation).
func (a ContactActionSelector) WithAttrs(attrs zimbraCommon.AttrsNode) ContactActionSelector {
	a.Attrs = attrs
	return a
}

// The With* methods below shadow those of the embedded ActionSelector so that
// chaining keeps a ContactActionSelector.

// WithConstraint sets the target constraint (tcon).
func (a ContactActionSelector) WithConstraint(constraint string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithConstraint(constraint)
	return a
}

// WithFolder sets the target folder id (l).
func (a ContactActionSelector) WithFolder(folderID string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithFolder(folderID)
	return a
}

// WithName sets the name (rename operations).
func (a ContactActionSelector) WithName(name string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithName(name)
	return a
}

// WithFlags sets the flags (f). An empty string clears all the flags.
func (a ContactActionSelector) WithFlags(flags string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithFlags(flags)
	return a
}

// WithTagNames sets the tag names (tn). No names clears all the tags.
func (a ContactActionSelector) WithTagNames(names ...string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithTagNames(names...)
	return a
}

// WithColor sets the color index (0 to 9, 0 meaning no color).
func (a ContactActionSelector) WithColor(color int8) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithColor(color)
	return a
}

// WithRGB sets the color as "#RRGGBB".
func (a ContactActionSelector) WithRGB(rgb string) ContactActionSelector {
	a.ActionSelector = a.ActionSelector.WithRGB(rgb)
	return a
}
