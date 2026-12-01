package zimbraAccount

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

const Urn = "urn:zimbraAccount"

func NewAuthRequestByPassword(by zimbraCommon.ByNode, password string) (*AuthRequest, AuthResponse) {
	return &AuthRequest{
		Content: AuthRequestContent{
			Account:  by,
			Password: password,
			Urn:      Urn,
		},
	}, AuthResponse{}
}

func NewAuthRequestByPreauth(by zimbraCommon.ByNode, preauth Preauth) (*AuthRequest, AuthResponse) {
	return &AuthRequest{
		Content: AuthRequestContent{
			Account: by,
			Preauth: preauth,
			Urn:     Urn,
		},
	}, AuthResponse{}
}

func NewPreauth(by zimbraCommon.ByNode, expires int, domainKey string) Preauth {
	ts := time.Now().UnixMilli()
	data := fmt.Sprintf("%s|%s|%d|%d", by.Value, by.By, expires, ts)
	h := hmac.New(sha1.New, []byte(domainKey))
	h.Write([]byte(data))

	return Preauth{
		Timestamp: ts,
		Expires:   expires,
		Value:     hex.EncodeToString(h.Sum(nil)),
	}
}

func NewGetInfoRequest(rights zimbraCommon.StringList, sections InfoSectionList) (*GetInfoRequest, GetInfoResponse) {
	content := GetInfoRequestContent{
		Urn: Urn,
	}

	if len(rights) > 0 {
		content.Rights = rights
	}

	if len(sections) > 0 {
		content.Sections = sections
	}

	return &GetInfoRequest{
		Content: content,
	}, GetInfoResponse{}
}

func NewChangePasswordRequest(by zimbraCommon.ByNode, oldPassword string, password string) (*ChangePasswordRequest, ChangePasswordResponse) {
	return &ChangePasswordRequest{
		Content: ChangePasswordRequestContent{
			Urn:         Urn,
			Account:     by,
			OldPassword: oldPassword,
			Password:    password,
		},
	}, ChangePasswordResponse{}
}

func NewGetSignaturesRequest() (*GetSignaturesRequest, GetSignaturesResponse) {
	return &GetSignaturesRequest{
		Content: GetSignaturesRequestContent{
			Urn: Urn,
		},
	}, GetSignaturesResponse{}
}

func NewGetIdentitiesRequest() (*GetIdentitiesRequest, GetIdentitiesResponse) {
	return &GetIdentitiesRequest{
		Content: GetIdentitiesRequestContent{
			Urn: Urn,
		},
	}, GetIdentitiesResponse{}
}

// NewCreateIdentityRequest creates an identity named name. attrs holds the
// identity attributes (zimbraPrefFromAddress, zimbraPrefFromDisplay...).
func NewCreateIdentityRequest(name string, attrs map[string]any) (*CreateIdentityRequest, CreateIdentityResponse) {
	return &CreateIdentityRequest{
		Content: CreateIdentityRequestContent{
			Urn:      Urn,
			Identity: ZimbraIdentity{Name: name, Attrs: attrs},
		},
	}, CreateIdentityResponse{}
}

// NewModifyIdentityRequest modifies the attributes of the identity id.
func NewModifyIdentityRequest(id string, attrs map[string]any) (*ModifyIdentityRequest, ModifyIdentityResponse) {
	return &ModifyIdentityRequest{
		Content: ModifyIdentityRequestContent{
			Urn:      Urn,
			Identity: ZimbraIdentity{ID: id, Attrs: attrs},
		},
	}, ModifyIdentityResponse{}
}

// NewDeleteIdentityRequest deletes the identity id.
func NewDeleteIdentityRequest(id string) (*DeleteIdentityRequest, DeleteIdentityResponse) {
	req := &DeleteIdentityRequest{Content: DeleteIdentityRequestContent{Urn: Urn}}
	req.Content.Identity.ID = id

	return req, DeleteIdentityResponse{}
}

// NewCreateSignatureRequest creates a signature. contentType is
// SignatureContentText or SignatureContentHTML.
func NewCreateSignatureRequest(name string, contentType string, content string) (*CreateSignatureRequest, CreateSignatureResponse) {
	return &CreateSignatureRequest{
		Content: CreateSignatureRequestContent{
			Urn: Urn,
			Signature: ZimbraSignature{
				Name:    name,
				Content: []ZimbraSignatureContent{{ContentType: contentType, Value: content}},
			},
		},
	}, CreateSignatureResponse{}
}

// NewModifySignatureRequest modifies the signature id. An empty name keeps
// the current name; no contents keeps the current content.
func NewModifySignatureRequest(id string, name string, contents ...ZimbraSignatureContent) (*ModifySignatureRequest, ModifySignatureResponse) {
	return &ModifySignatureRequest{
		Content: ModifySignatureRequestContent{
			Urn:       Urn,
			Signature: ZimbraSignature{ID: id, Name: name, Content: contents},
		},
	}, ModifySignatureResponse{}
}

// NewDeleteSignatureRequest deletes the signature id.
func NewDeleteSignatureRequest(id string) (*DeleteSignatureRequest, DeleteSignatureResponse) {
	req := &DeleteSignatureRequest{Content: DeleteSignatureContent{Urn: Urn}}
	req.Content.Signature.ID = id

	return req, DeleteSignatureResponse{}
}

// NewModifyPrefsRequest modifies preferences. See ModifyPrefsRequestContent
// for the format of prefs.
func NewModifyPrefsRequest(prefs map[string]any) (*ModifyPrefsRequest, ModifyPrefsResponse) {
	return &ModifyPrefsRequest{
		Content: ModifyPrefsRequestContent{Urn: Urn, Prefs: prefs},
	}, ModifyPrefsResponse{}
}

// NewGrantRightsRequest grants rights on the authenticated account.
func NewGrantRightsRequest(aces ...AceNode) (*GrantRightsRequest, GrantRightsResponse) {
	return &GrantRightsRequest{
		Content: GrantRightsRequestContent{Urn: Urn, Rights: aces},
	}, GrantRightsResponse{}
}

// NewRevokeRightsRequest revokes rights on the authenticated account.
func NewRevokeRightsRequest(aces ...AceNode) (*RevokeRightsRequest, RevokeRightsResponse) {
	return &RevokeRightsRequest{
		Content: RevokeRightsContent{Urn: Urn, Rights: aces},
	}, RevokeRightsResponse{}
}

// NewGetAccountInfoRequest returns the main attributes and URLs of an account.
func NewGetAccountInfoRequest(by zimbraCommon.ByNode) (*GetAccountInfoRequest, GetAccountInfoResponse) {
	return &GetAccountInfoRequest{
		Content: GetAccountInfoRequestContent{Urn: Urn, Account: by},
	}, GetAccountInfoResponse{}
}

// NewGetPrefsRequest returns the given preferences, or all of them when
// names is empty.
func NewGetPrefsRequest(names ...string) (*GetPrefsRequest, GetPrefsResponse) {
	content := GetPrefsRequestContent{Urn: Urn}

	for _, name := range names {
		content.Prefs = append(content.Prefs, zimbraCommon.NameNode{Name: name})
	}

	return &GetPrefsRequest{Content: content}, GetPrefsResponse{}
}

// NewGetRightsRequest returns the ACEs of the given rights, or all of them
// when rights is empty.
func NewGetRightsRequest(rights ...string) (*GetRightsRequest, GetRightsResponse) {
	content := GetRightsRequestContent{Urn: Urn}

	for _, right := range rights {
		content.Rights = append(content.Rights, RightNode{Right: right})
	}

	return &GetRightsRequest{Content: content}, GetRightsResponse{}
}

// NewGetShareInfoRequest returns the folders shared with the account, only
// those of ownerName when it is not empty.
func NewGetShareInfoRequest(ownerName string, includeSelf bool) (*GetShareInfoRequest, GetShareInfoResponse) {
	content := GetShareInfoRequestContent{Urn: Urn, IncludeSelf: zimbraCommon.ZBool(includeSelf)}

	if ownerName != "" {
		owner := zimbraCommon.NewByNode(zimbraCommon.NAME, ownerName)
		content.Owner = &owner
	}

	return &GetShareInfoRequest{Content: content}, GetShareInfoResponse{}
}

// NewDistributionListActionRequest applies action to a distribution list.
func NewDistributionListActionRequest(by zimbraCommon.ByNode, action DistributionListActionNode) (*DistributionListActionRequest, DistributionListActionResponse) {
	return &DistributionListActionRequest{
		Content: DistributionListActionRequestContent{Urn: Urn, DistributionList: by, Action: action},
	}, DistributionListActionResponse{}
}

// NewDistributionListOwnersAction returns an action adding, removing or
// setting the owners of a distribution list, given by email.
func NewDistributionListOwnersAction(op DistributionListOperation, emails ...string) DistributionListActionNode {
	action := DistributionListActionNode{Op: op}

	for _, email := range emails {
		action.Owners = append(action.Owners, DistributionListGrantee{
			Type:  AceGranteeUser,
			By:    zimbraCommon.NAME,
			Value: email,
		})
	}

	return action
}
