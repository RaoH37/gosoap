package zimbraAccount

import "github.com/RaoH37/gosoap/v2/zimbraCommon"

type AuthRequest struct {
	Content AuthRequestContent `json:"AuthRequest"`
}

type AuthRequestContent struct {
	Account  zimbraCommon.ByNode `json:"account"`
	Password string              `json:"password,omitempty"`
	Preauth  Preauth             `json:"preauth,omitzero"`
	Urn      string              `json:"_jsns"`
}

type Preauth struct {
	Timestamp int64  `json:"timestamp"`
	Expires   int    `json:"expires"`
	Value     string `json:"_content"`
}

type AuthResponse struct {
	Content AuthResponseContent `json:"AuthResponse"`
}

type AuthResponseContent struct {
	TOKEN    []AuthResponseToken `json:"authToken"`
	Lifetime int                 `json:"lifetime"`
}

type AuthResponseToken struct {
	Content string `json:"_content"`
}

type GetInfoRequest struct {
	Content GetInfoRequestContent `json:"GetInfoRequest"`
}

type GetInfoRequestContent struct {
	Urn      string                  `json:"_jsns"`
	Rights   zimbraCommon.StringList `json:"rights,omitzero"`
	Sections InfoSectionList         `json:"sections,omitzero"`
}

type GetInfoResponse struct {
	Content GetInfoResponseContent `json:"GetInfoResponse"`
}

type GetInfoResponseContent struct {
	Version   string `json:"version"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Rest      string `json:"rest"`
	PublicURL string `json:"publicURL"`
	// Used is the mailbox size in bytes.
	Used int64 `json:"used"`
	// Attrs and Prefs are returned when the attrs and prefs sections are
	// requested.
	Attrs InfoAttrs               `json:"attrs"`
	Prefs InfoAttrs               `json:"prefs"`
	Cos   zimbraCommon.IdNameNode `json:"cos"`
}

// InfoAttrs holds the attributes or preferences of a GetInfoResponse.
type InfoAttrs struct {
	Attrs map[string]any `json:"_attrs"`
}

// Values returns the values of name: none when it is not set, one for a
// single-valued attribute.
func (a InfoAttrs) Values(name string) []string {
	return zimbraCommon.AttrValues(a.Attrs, name)
}

// Value returns the first value of name, or "".
func (a InfoAttrs) Value(name string) string {
	if values := a.Values(name); len(values) > 0 {
		return values[0]
	}

	return ""
}

type CreateIdentityRequest struct {
	Content CreateIdentityRequestContent `json:"CreateIdentityRequest"`
}

type CreateIdentityRequestContent struct {
	Urn      string         `json:"_jsns"`
	Identity ZimbraIdentity `json:"identity"`
}

type ZimbraIdentity struct {
	ID        string                  `json:"id,omitempty"`
	Name      string                  `json:"name,omitempty"`
	Attributs []zimbraCommon.NameNode `json:"a,omitempty"`
	Attrs     map[string]any          `json:"_attrs,omitempty"`
}

type CreateIdentityResponse struct {
	Content struct {
		Identity []ZimbraIdentity `json:"identity"`
	} `json:"CreateIdentityResponse"`
}

type DeleteIdentityRequest struct {
	Content DeleteIdentityRequestContent `json:"DeleteIdentityRequest"`
}

type DeleteIdentityRequestContent struct {
	Urn      string `json:"_jsns"`
	Identity struct {
		ID string `json:"id,omitempty"`
	} `json:"identity"`
}

type DeleteIdentityResponse struct {
	Content struct{} `json:"DeleteIdentityResponse"`
}

type CreateSignatureRequest struct {
	Content CreateSignatureRequestContent `json:"CreateSignatureRequest"`
}

type CreateSignatureRequestContent struct {
	Urn       string          `json:"_jsns"`
	Signature ZimbraSignature `json:"signature"`
}

type ZimbraSignature struct {
	ID      string                   `json:"id,omitempty"`
	Name    string                   `json:"name,omitempty"`
	Content []ZimbraSignatureContent `json:"content,omitempty"`
}

type ZimbraSignatureContent struct {
	Value       string `json:"_content"`
	ContentType string `json:"type"`
}

type CreateSignatureResponse struct {
	Content struct {
		Signature []ZimbraSignature `json:"signature"`
	} `json:"CreateSignatureResponse"`
}

type DeleteSignatureRequest struct {
	Content DeleteSignatureContent `json:"DeleteSignatureRequest"`
}

type DeleteSignatureContent struct {
	Urn       string `json:"_jsns"`
	Signature struct {
		ID string `json:"id,omitempty"`
	} `json:"signature"`
}

type DeleteSignatureResponse struct {
	Content struct{} `json:"DeleteSignatureResponse"`
}

type ModifyIdentityRequest struct {
	Content ModifyIdentityRequestContent `json:"ModifyIdentityRequest"`
}

type ModifyIdentityRequestContent struct {
	Urn      string         `json:"_jsns"`
	Identity ZimbraIdentity `json:"identity"`
}

type ModifyIdentityResponse struct {
	Content struct{} `json:"ModifyIdentityResponse"`
}

type ModifySignatureRequest struct {
	Content ModifySignatureRequestContent `json:"ModifySignatureRequest"`
}

type ModifySignatureRequestContent struct {
	Urn       string          `json:"_jsns"`
	Signature ZimbraSignature `json:"signature"`
}

type ModifySignatureResponse struct {
	Content struct{} `json:"ModifySignatureResponse"`
}

type ModifyPrefsRequest struct {
	Content ModifyPrefsRequestContent `json:"ModifyPrefsRequest"`
}

type ModifyPrefsRequestContent struct {
	Urn string `json:"_jsns"`
	// Prefs maps a preference name to a string or a []string. A name
	// prefixed with "+" adds a value to a multi-valued preference, and "-"
	// removes one.
	Prefs map[string]interface{} `json:"_attrs"`
}

type ModifyPrefsResponse struct {
	Content struct{} `json:"ModifyPrefsResponse"`
}

type GrantRightsRequest struct {
	Content GrantRightsRequestContent `json:"GrantRightsRequest"`
}

type GrantRightsRequestContent struct {
	Urn    string    `json:"_jsns"`
	Rights []AceNode `json:"ace"`
}

type GrantRightsResponse struct {
	Content struct {
		Rights []AceNode `json:"ace"`
	} `json:"GrantRightsResponse"`
}

type RevokeRightsRequest struct {
	Content RevokeRightsContent `json:"RevokeRightsRequest"`
}

type RevokeRightsContent struct {
	Urn    string    `json:"_jsns"`
	Rights []AceNode `json:"ace"`
}

type RevokeRightsResponse struct {
	Content struct {
		Rights []AceNode `json:"ace"`
	} `json:"RevokeRightsResponse"`
}

type ChangePasswordRequest struct {
	Content ChangePasswordRequestContent `json:"ChangePasswordRequest"`
}

type ChangePasswordRequestContent struct {
	Urn         string              `json:"_jsns"`
	Account     zimbraCommon.ByNode `json:"account"`
	OldPassword string              `json:"oldPassword"`
	Password    string              `json:"password"`
	VirtualHost string              `json:"virtualHost,omitempty"`
	DryRun      bool                `json:"dryRun,omitempty"`
}

type ChangePasswordResponse struct {
	Content ChangePasswordResponseContent `json:"ChangePasswordResponse"`
}

type ChangePasswordResponseContent struct {
	TOKEN    []AuthResponseToken `json:"authToken"`
	Lifetime int                 `json:"lifetime"`
}

type GetSignaturesRequest struct {
	Content GetSignaturesRequestContent `json:"GetSignaturesRequest"`
}

type GetSignaturesRequestContent struct {
	Urn string `json:"_jsns"`
}

type GetSignaturesResponse struct {
	Content struct {
		Signatures []ZimbraSignature `json:"signature"`
	} `json:"GetSignaturesResponse"`
}

type GetIdentitiesRequest struct {
	Content GetIdentitiesRequestContent `json:"GetIdentitiesRequest"`
}

type GetIdentitiesRequestContent struct {
	Urn string `json:"_jsns"`
}

type GetIdentitiesResponse struct {
	Content struct {
		Identities []ZimbraIdentity `json:"identity"`
	} `json:"GetIdentitiesResponse"`
}

// AceNode is an access control entry on an account (GrantRights,
// RevokeRights, GetRights). It differs from the folder grant
// (zimbraCommon.GrantNode): the permission is a named right.
type AceNode struct {
	// Right is the granted right, e.g. "sendAs", "sendOnBehalfOf",
	// "viewFreeBusy", "invite".
	Right       string         `json:"right"`
	GranteeType AceGranteeType `json:"gt"`
	ZID         string         `json:"zid,omitempty"`
	// GranteeName is the grantee email or domain; it can be used instead of ZID.
	GranteeName string              `json:"d,omitempty"`
	AccessKey   string              `json:"key,omitempty"`
	Password    string              `json:"pw,omitempty"`
	Deny        *zimbraCommon.ZBool `json:"deny,omitempty"`
}

type GetAccountInfoRequest struct {
	Content GetAccountInfoRequestContent `json:"GetAccountInfoRequest"`
}

type GetAccountInfoRequestContent struct {
	Urn     string              `json:"_jsns"`
	Account zimbraCommon.ByNode `json:"account"`
}

type GetAccountInfoResponse struct {
	Content struct {
		Name zimbraCommon.TextContent `json:"name"`
		// Attrs holds a few attributes of the account, such as zimbraId and
		// zimbraMailHost.
		Attrs             map[string]any           `json:"_attrs"`
		SoapURL           zimbraCommon.TextContent `json:"soapURL"`
		PublicURL         zimbraCommon.TextContent `json:"publicURL"`
		ChangePasswordURL zimbraCommon.TextContent `json:"changePasswordURL"`
		AdminURL          zimbraCommon.TextContent `json:"adminURL"`
		BoshURL           zimbraCommon.TextContent `json:"boshURL"`
	} `json:"GetAccountInfoResponse"`
}

type GetPrefsRequest struct {
	Content GetPrefsRequestContent `json:"GetPrefsRequest"`
}

type GetPrefsRequestContent struct {
	Urn string `json:"_jsns"`
	// Prefs restricts the response to these preferences; empty returns all.
	Prefs []zimbraCommon.NameNode `json:"pref,omitempty"`
}

type GetPrefsResponse struct {
	Content GetPrefsResponseContent `json:"GetPrefsResponse"`
}

type GetPrefsResponseContent struct {
	// Prefs maps a preference name to a string, or to a []any of strings
	// for multi-valued preferences. Use Values to read them uniformly.
	Prefs map[string]any `json:"_attrs"`
}

// Values returns the values of the preference name: none when it is not
// set, one for a single-valued preference.
func (c GetPrefsResponseContent) Values(name string) []string {
	return zimbraCommon.AttrValues(c.Prefs, name)
}

type GetRightsRequest struct {
	Content GetRightsRequestContent `json:"GetRightsRequest"`
}

type GetRightsRequestContent struct {
	Urn string `json:"_jsns"`
	// Rights restricts the response to these rights; empty returns all.
	Rights []RightNode `json:"ace,omitempty"`
}

// RightNode names a right in a GetRightsRequest.
type RightNode struct {
	Right string `json:"right"`
}

type GetRightsResponse struct {
	Content struct {
		Rights []AceNode `json:"ace"`
	} `json:"GetRightsResponse"`
}

type GetShareInfoRequest struct {
	Content GetShareInfoRequestContent `json:"GetShareInfoRequest"`
}

type GetShareInfoRequestContent struct {
	Urn string `json:"_jsns"`
	// IncludeSelf includes the shares owned by the authenticated account.
	IncludeSelf zimbraCommon.ZBool `json:"includeSelf"`
	// Owner restricts the response to the shares of this account.
	Owner *zimbraCommon.ByNode `json:"owner,omitempty"`
}

type GetShareInfoResponse struct {
	Content struct {
		Shares []ShareInfo `json:"share"`
	} `json:"GetShareInfoResponse"`
}

// ShareInfo describes a folder shared with the authenticated account.
type ShareInfo struct {
	OwnerID    string                  `json:"ownerId"`
	OwnerEmail string                  `json:"ownerEmail"`
	OwnerName  string                  `json:"ownerName"`
	FolderID   zimbraCommon.FlexString `json:"folderId"`
	FolderUUID string                  `json:"folderUuid"`
	FolderPath string                  `json:"folderPath"`
	View       string                  `json:"view"`
	// Rights is a string of right characters, e.g. "rwidx".
	Rights             string `json:"rights"`
	GranteeType        string `json:"granteeType"`
	GranteeID          string `json:"granteeId"`
	GranteeName        string `json:"granteeName"`
	GranteeDisplayName string `json:"granteeDisplayName"`
	// MountpointID is the id of the mountpoint to this share, if any.
	MountpointID zimbraCommon.FlexString `json:"mid"`
}

type DistributionListActionRequest struct {
	Content DistributionListActionRequestContent `json:"DistributionListActionRequest"`
}

type DistributionListActionRequestContent struct {
	Urn              string                     `json:"_jsns"`
	DistributionList zimbraCommon.ByNode        `json:"dl"`
	Action           DistributionListActionNode `json:"action"`
}

// DistributionListActionNode is the action applied by a
// DistributionListActionRequest. Only the fields relevant to Op are sent.
type DistributionListActionNode struct {
	Op DistributionListOperation `json:"op"`
	// Owners is used by addOwners, removeOwners and setOwners.
	Owners []DistributionListGrantee `json:"owner,omitempty"`
	// Members is used by addMembers and removeMembers.
	Members []zimbraCommon.ContentString `json:"dlm,omitempty"`
	// NewName is used by rename.
	NewName *zimbraCommon.ContentString `json:"newName,omitempty"`
	// Attrs is used by modify.
	Attrs []zimbraCommon.AttrNode `json:"a,omitempty"`
}

// DistributionListGrantee identifies an owner of a distribution list.
type DistributionListGrantee struct {
	// Type is the grantee type, usually AceGranteeUser.
	Type  AceGranteeType `json:"type"`
	By    string         `json:"by"`
	Value string         `json:"_content"`
}

type DistributionListActionResponse struct {
	Content struct{} `json:"DistributionListActionResponse"`
}
