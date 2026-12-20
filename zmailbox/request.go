package zmailbox

import (
	"errors"
	"strings"

	"github.com/RaoH37/gosoap/v2/zimbraAccount"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

// ErrNoCredentials is returned by AuthRequest when the client has neither a
// password nor a preauth key.
var ErrNoCredentials = errors.New("zmailbox: no password nor preauth key configured")

// AuthRequest authenticates with the password when one is set, otherwise
// with the domain preauth key.
func (s *ZMailbox) AuthRequest() (*zimbraAccount.AuthResponse, error) {
	if s.password != "" {
		return s.AuthRequestByPassword()
	}

	if s.domainKey == "" {
		return nil, ErrNoCredentials
	}

	return s.AuthRequestByPreauth(0)
}

func (s *ZMailbox) AuthRequestByPassword() (*zimbraAccount.AuthResponse, error) {
	req, resp := zimbraAccount.NewAuthRequestByPassword(zimbraCommon.NewByIdOrNameNode(s.id, s.name), s.password)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) AuthRequestByPreauth(expires int) (*zimbraAccount.AuthResponse, error) {
	by := zimbraCommon.NewByIdOrNameNode(s.id, s.name)

	preauth := zimbraAccount.NewPreauth(by, expires, s.domainKey)

	req, resp := zimbraAccount.NewAuthRequestByPreauth(by, preauth)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) ChangePasswordRequest(oldPassword string, password string) (*zimbraAccount.ChangePasswordResponse, error) {
	req, resp := zimbraAccount.NewChangePasswordRequest(zimbraCommon.NewByIdOrNameNode(s.id, s.name), oldPassword, password)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) CreateFolderRequest(name string, view zimbraMail.FolderView, parentId string, options func(*zimbraMail.CreateFolderRequest)) (*zimbraMail.CreateFolderResponse, error) {
	req, resp := zimbraMail.NewCreateFolderRequest(name, view, parentId)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetFolderRequest returns the folder tree, restricted to view when it is not
// empty. options, when not nil, can select a folder, limit the depth or
// request the grantee names.
func (s *ZMailbox) GetFolderRequest(view zimbraMail.FolderView, options ...func(*zimbraMail.GetFolderRequest)) (*zimbraMail.GetFolderResponse, error) {
	req, resp := zimbraMail.NewGetFolderRequest(view, false, false, false)

	for _, option := range options {
		if option != nil {
			option(req)
		}
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) GetIdentitiesRequest() (*zimbraAccount.GetIdentitiesResponse, error) {
	req, resp := zimbraAccount.NewGetIdentitiesRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) GetInfoRequest(rights zimbraCommon.StringList, sections zimbraAccount.InfoSectionList) (*zimbraAccount.GetInfoResponse, error) {
	req, resp := zimbraAccount.NewGetInfoRequest(rights, sections)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *ZMailbox) GetSignaturesRequest() (*zimbraAccount.GetSignaturesResponse, error) {
	req, resp := zimbraAccount.NewGetSignaturesRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// SearchRequest searches the items of the given types (zimbraMail.SearchType*
// values) matching query. options can set the other parameters of the
// request (sortBy, resultMode, headers, recip, calExpandInstStart/End...).
func (s *ZMailbox) SearchRequest(types []string, offset int, limit int, query string, options ...func(*zimbraMail.SearchRequest)) (*zimbraMail.SearchResponse, error) {
	req, resp := zimbraMail.NewSearchRequest(strings.Join(types, ","), offset, limit, query)

	for _, option := range options {
		if option != nil {
			option(req)
		}
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateIdentityRequest creates an identity. attrs holds the identity
// attributes (zimbraPrefFromAddress, zimbraPrefFromDisplay...).
func (s *ZMailbox) CreateIdentityRequest(name string, attrs map[string]any) (*zimbraAccount.CreateIdentityResponse, error) {
	req, resp := zimbraAccount.NewCreateIdentityRequest(name, attrs)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifyIdentityRequest modifies the attributes of the identity id.
func (s *ZMailbox) ModifyIdentityRequest(id string, attrs map[string]any) error {
	req, resp := zimbraAccount.NewModifyIdentityRequest(id, attrs)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// DeleteIdentityRequest deletes the identity id.
func (s *ZMailbox) DeleteIdentityRequest(id string) error {
	req, resp := zimbraAccount.NewDeleteIdentityRequest(id)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// CreateSignatureRequest creates a signature. contentType is
// zimbraAccount.SignatureContentText or zimbraAccount.SignatureContentHTML.
func (s *ZMailbox) CreateSignatureRequest(name string, contentType string, content string) (*zimbraAccount.CreateSignatureResponse, error) {
	req, resp := zimbraAccount.NewCreateSignatureRequest(name, contentType, content)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifySignatureRequest modifies the signature id. An empty name keeps the
// current name; no contents keeps the current content.
func (s *ZMailbox) ModifySignatureRequest(id string, name string, contents ...zimbraAccount.ZimbraSignatureContent) error {
	req, resp := zimbraAccount.NewModifySignatureRequest(id, name, contents...)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// DeleteSignatureRequest deletes the signature id.
func (s *ZMailbox) DeleteSignatureRequest(id string) error {
	req, resp := zimbraAccount.NewDeleteSignatureRequest(id)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// ModifyPrefsRequest modifies preferences. Values are a string or a
// []string; a name prefixed with "+" adds a value to a multi-valued
// preference, and "-" removes one.
func (s *ZMailbox) ModifyPrefsRequest(prefs map[string]any) error {
	req, resp := zimbraAccount.NewModifyPrefsRequest(prefs)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// GrantRightsRequest grants rights on the account.
func (s *ZMailbox) GrantRightsRequest(aces ...zimbraAccount.AceNode) (*zimbraAccount.GrantRightsResponse, error) {
	req, resp := zimbraAccount.NewGrantRightsRequest(aces...)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// RevokeRightsRequest revokes rights on the account.
func (s *ZMailbox) RevokeRightsRequest(aces ...zimbraAccount.AceNode) (*zimbraAccount.RevokeRightsResponse, error) {
	req, resp := zimbraAccount.NewRevokeRightsRequest(aces...)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// AddMsgRequest adds the raw RFC 822 message content to the folder folderID.
// options, when not nil, can set flags, tags or the date.
func (s *ZMailbox) AddMsgRequest(folderID string, content string, options func(*zimbraMail.AddMsgRequest)) (*zimbraMail.AddMsgResponse, error) {
	req, resp := zimbraMail.NewAddMsgRequest(folderID, content)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateMountpointRequest creates, in the folder parentID, a mountpoint to
// the folder remoteID of the account ownerZID. options, when not nil, can set
// the color, flags, or use the owner email / folder path instead.
func (s *ZMailbox) CreateMountpointRequest(name string, parentID string, view zimbraMail.FolderView, ownerZID string, remoteID string, options func(*zimbraMail.CreateMountpointRequest)) (*zimbraMail.CreateMountpointResponse, error) {
	req, resp := zimbraMail.NewCreateMountpointRequest(name, parentID, view, ownerZID, remoteID)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateTagRequest creates a tag. options, when not nil, can set the color.
func (s *ZMailbox) CreateTagRequest(name string, options func(*zimbraMail.CreateTagRequest)) (*zimbraMail.CreateTagResponse, error) {
	req, resp := zimbraMail.NewCreateTagRequest(name)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ItemActionRequest applies action to items of any type (messages,
// contacts, tags, folders...).
func (s *ZMailbox) ItemActionRequest(action zimbraMail.ActionSelector) (*zimbraMail.ItemActionResponse, error) {
	req, resp := zimbraMail.NewItemActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetAccountInfoRequest returns the main attributes (zimbraId,
// zimbraMailHost...) and URLs of an account, by id or by name when id is
// empty.
func (s *ZMailbox) GetAccountInfoRequest(id string, name string) (*zimbraAccount.GetAccountInfoResponse, error) {
	req, resp := zimbraAccount.NewGetAccountInfoRequest(zimbraCommon.NewByIdOrNameNode(id, name))

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetPrefsRequest returns the given preferences, or all of them when names
// is empty.
func (s *ZMailbox) GetPrefsRequest(names ...string) (*zimbraAccount.GetPrefsResponse, error) {
	req, resp := zimbraAccount.NewGetPrefsRequest(names...)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetRightsRequest returns the ACEs granted on the account for the given
// rights, or for all rights when rights is empty.
func (s *ZMailbox) GetRightsRequest(rights ...string) (*zimbraAccount.GetRightsResponse, error) {
	req, resp := zimbraAccount.NewGetRightsRequest(rights...)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetShareInfoRequest returns the folders shared with the account, only
// those of ownerName when it is not empty. includeSelf also returns the
// shares owned by the account.
func (s *ZMailbox) GetShareInfoRequest(ownerName string, includeSelf bool) (*zimbraAccount.GetShareInfoResponse, error) {
	req, resp := zimbraAccount.NewGetShareInfoRequest(ownerName, includeSelf)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// DistributionListActionRequest applies action to a distribution list, by
// id or by name when id is empty. The account must own the list.
func (s *ZMailbox) DistributionListActionRequest(id string, name string, action zimbraAccount.DistributionListActionNode) error {
	req, resp := zimbraAccount.NewDistributionListActionRequest(zimbraCommon.NewByIdOrNameNode(id, name), action)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// FolderActionRequest applies action to folders (rename, move, empty,
// share with a grant, retention policy...). See the zimbraMail.NewFolder*
// helpers.
func (s *ZMailbox) FolderActionRequest(action zimbraMail.FolderActionSelector) (*zimbraMail.FolderActionResponse, error) {
	req, resp := zimbraMail.NewFolderActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateSearchFolderRequest creates, in the folder parentID, a search folder
// running query. options, when not nil, can set the types, sort order or
// color.
func (s *ZMailbox) CreateSearchFolderRequest(name string, query string, parentID string, options func(*zimbraMail.CreateSearchFolderRequest)) (*zimbraMail.CreateSearchFolderResponse, error) {
	req, resp := zimbraMail.NewCreateSearchFolderRequest(name, query, parentID)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetSearchFolderRequest returns all the search folders.
func (s *ZMailbox) GetSearchFolderRequest() (*zimbraMail.GetSearchFolderResponse, error) {
	req, resp := zimbraMail.NewGetSearchFolderRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifySearchFolderRequest changes the query of the search folder id.
// options, when not nil, can set the types or sort order. Use
// FolderActionRequest to rename, move or recolor it.
func (s *ZMailbox) ModifySearchFolderRequest(id string, query string, options func(*zimbraMail.ModifySearchFolderRequest)) error {
	req, resp := zimbraMail.NewModifySearchFolderRequest(id, query)

	if options != nil {
		options(req)
	}

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// GetTagRequest returns all the tags.
func (s *ZMailbox) GetTagRequest() (*zimbraMail.GetTagResponse, error) {
	req, resp := zimbraMail.NewGetTagRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// TagActionRequest applies action to tags (read, rename, color, delete,
// update, retentionpolicy...). See zimbraMail.NewTagActionSelector.
func (s *ZMailbox) TagActionRequest(action zimbraMail.TagActionSelector) (*zimbraMail.TagActionResponse, error) {
	req, resp := zimbraMail.NewTagActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ConvActionRequest applies action to conversations, that is to all their
// messages (read, flag, move, trash, delete, spam, tag...).
func (s *ZMailbox) ConvActionRequest(action zimbraMail.ActionSelector) (*zimbraMail.ConvActionResponse, error) {
	req, resp := zimbraMail.NewConvActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ContactActionRequest applies action to contacts (move, trash, delete,
// flag, tag, update...). See zimbraMail.NewContactActionSelector.
func (s *ZMailbox) ContactActionRequest(action zimbraMail.ContactActionSelector) (*zimbraMail.ContactActionResponse, error) {
	req, resp := zimbraMail.NewContactActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetMsgRequest returns the message id, with its HTML body when there is
// one. options, when not nil, can request headers, the raw content, mark it
// as read...
func (s *ZMailbox) GetMsgRequest(id string, options func(*zimbraMail.GetMsgRequest)) (*zimbraMail.GetMsgResponse, error) {
	req, resp := zimbraMail.NewGetMsgRequest(id)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// MsgActionRequest applies action to messages (read, flag, move, spam,
// trash, delete, update...).
func (s *ZMailbox) MsgActionRequest(action zimbraMail.ActionSelector) (*zimbraMail.MsgActionResponse, error) {
	req, resp := zimbraMail.NewMsgActionRequest(action)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// SendMsgRequest sends msg (see zimbraMail.NewMsgToSend). options, when not
// nil, can for example disable the copy in the Sent folder or set a send id
// so that a retry does not send the message twice:
//
//	zm.SendMsgRequest(msg, func(r *zimbraMail.SendMsgRequest) { r.Content.SendUID = uid })
func (s *ZMailbox) SendMsgRequest(msg zimbraMail.MsgToSend, options func(*zimbraMail.SendMsgRequest)) (*zimbraMail.SendMsgResponse, error) {
	req, resp := zimbraMail.NewSendMsgRequest(msg)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// SaveDraftRequest saves msg as a draft in the Drafts folder, replacing the
// draft msg.ID when it is set (the whole draft is then replaced). Attach
// files with UploadFile and msg.Attach. The response holds the saved draft,
// whose id is resp.Content.Messages[0].ID.
func (s *ZMailbox) SaveDraftRequest(msg zimbraMail.SaveDraftMsg, options func(*zimbraMail.SaveDraftRequest)) (*zimbraMail.SaveDraftResponse, error) {
	req, resp := zimbraMail.NewSaveDraftRequest(msg)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetContactsRequest returns the contacts of the folder folderID, or of all
// folders when it is empty. options, when not nil, can restrict the ids or
// fields returned.
func (s *ZMailbox) GetContactsRequest(folderID string, options func(*zimbraMail.GetContactsRequest)) (*zimbraMail.GetContactsResponse, error) {
	req, resp := zimbraMail.NewGetContactsRequest(folderID)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateContactRequest creates a contact with the given fields in the folder
// folderID (zimbraMail.ContactsFolderID for the default folder). options,
// when not nil, can set tags.
func (s *ZMailbox) CreateContactRequest(folderID string, attrs zimbraCommon.AttrsNode, options func(*zimbraMail.CreateContactRequest)) (*zimbraMail.CreateContactResponse, error) {
	req, resp := zimbraMail.NewCreateContactRequest(folderID, attrs)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateContactGroupRequest creates a contact group named name in the folder
// folderID.
func (s *ZMailbox) CreateContactGroupRequest(folderID string, name string, members ...zimbraMail.ContactGroupMember) (*zimbraMail.CreateContactResponse, error) {
	req, resp := zimbraMail.NewCreateContactGroupRequest(folderID, name, members...)

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifyContactRequest changes the given fields of the contact id (an empty
// value removes a field). options, when not nil, can replace all the fields
// or change the members of a group.
func (s *ZMailbox) ModifyContactRequest(id string, attrs zimbraCommon.AttrsNode, options func(*zimbraMail.ModifyContactRequest)) (*zimbraMail.ModifyContactResponse, error) {
	req, resp := zimbraMail.NewModifyContactRequest(id, attrs)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ImportAppointmentsRequest imports the iCalendar data ics into the calendar
// folderID (zimbraMail.CalendarFolderID for the default calendar). options,
// when not nil, can import from an upload or a message part instead.
func (s *ZMailbox) ImportAppointmentsRequest(folderID string, ics string, options func(*zimbraMail.ImportAppointmentsRequest)) (*zimbraMail.ImportAppointmentsResponse, error) {
	req, resp := zimbraMail.NewImportAppointmentsRequest(folderID, ics)

	if options != nil {
		options(req)
	}

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetDataSourcesRequest returns the external data sources of the account.
// Use resp.Content.All() to list them regardless of their type.
func (s *ZMailbox) GetDataSourcesRequest() (*zimbraMail.GetDataSourcesResponse, error) {
	req, resp := zimbraMail.NewGetDataSourcesRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifyDataSourceRequest changes the given attributes of the data source id
// of type dsType.
func (s *ZMailbox) ModifyDataSourceRequest(dsType zimbraMail.DataSourceType, id string, attrs map[string]any) error {
	req, resp := zimbraMail.NewModifyDataSourceRequest(dsType, id, attrs)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// DeleteDataSourceRequest deletes the given data sources.
func (s *ZMailbox) DeleteDataSourceRequest(sources ...zimbraMail.DataSourceRef) error {
	req, resp := zimbraMail.NewDeleteDataSourceRequest(sources...)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// GetFilterRulesRequest returns the incoming filter rules. Use
// resp.Content.Rules() to read them.
func (s *ZMailbox) GetFilterRulesRequest() (*zimbraMail.GetFilterRulesResponse, error) {
	req, resp := zimbraMail.NewGetFilterRulesRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifyFilterRulesRequest replaces all the incoming filter rules with rules,
// in order. To change one rule, read them all, change it and send them all.
func (s *ZMailbox) ModifyFilterRulesRequest(rules []zimbraMail.FilterRule) error {
	req, resp := zimbraMail.NewModifyFilterRulesRequest(rules)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}

// GetOutgoingFilterRulesRequest returns the outgoing filter rules. Use
// resp.Content.Rules() to read them.
func (s *ZMailbox) GetOutgoingFilterRulesRequest() (*zimbraMail.GetOutgoingFilterRulesResponse, error) {
	req, resp := zimbraMail.NewGetOutgoingFilterRulesRequest()

	if err := s.Connector.InvokeContext(s.context(), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ModifyOutgoingFilterRulesRequest replaces all the outgoing filter rules
// with rules, in order.
func (s *ZMailbox) ModifyOutgoingFilterRulesRequest(rules []zimbraMail.FilterRule) error {
	req, resp := zimbraMail.NewModifyOutgoingFilterRulesRequest(rules)

	return s.Connector.InvokeContext(s.context(), req, &resp)
}
