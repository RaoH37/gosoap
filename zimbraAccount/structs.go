package zimbraAccount

import "github.com/RaoH37/gosoap/zimbraCommon"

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
	Version   string                  `json:"version"`
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	Rest      string                  `json:"rest"`
	PublicURL string                  `json:"publicUrl"`
	Used      int                     `json:"used"`
	Attributs []zimbraCommon.AttrNode `json:"attr"`
	Prefs     []zimbraCommon.AttrNode `json:"pref"`
	Cos       zimbraCommon.IdNameNode `json:"cos"`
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
