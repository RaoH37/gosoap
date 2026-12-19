package zimbraMail

import (
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

const Urn = "urn:zimbraMail"

func NewGetFolderRequest(view FolderView, visible bool, needGranteeName bool, tr bool) (*GetFolderRequest, GetFolderResponse) {
	content := GetFolderRequestContent{
		Visible:         zimbraCommon.ZBool(visible),
		NeedGranteeName: zimbraCommon.ZBool(needGranteeName),
		Tr:              zimbraCommon.ZBool(tr),
		Urn:             Urn,
	}

	if view != "" {
		content.View = view
	}

	return &GetFolderRequest{
		Content: content,
	}, GetFolderResponse{}
}

func NewCreateFolderRequest(
	name string,
	view FolderView,
	parentId string) (*CreateFolderRequest, CreateFolderResponse) {

	folder := Folder{
		Name:     name,
		View:     view,
		ParentID: parentId,
	}

	return &CreateFolderRequest{
		Content: CreateFolderRequestContent{
			Folder: folder,
			Urn:    Urn,
		},
	}, CreateFolderResponse{}
}

func NewNoOpRequest() (*NoOpRequest, NoOpResponse) {
	return &NoOpRequest{
		Content: NoOpRequestContent{
			Urn: Urn,
		},
	}, NoOpResponse{}
}

// NewFolderActionRequest applies action to folders.
func NewFolderActionRequest(action FolderActionSelector) (*FolderActionRequest, FolderActionResponse) {
	return &FolderActionRequest{
		Content: FolderActionRequestContent{Urn: Urn, Action: action},
	}, FolderActionResponse{}
}

// NewAddMsgRequest adds the raw RFC 822 message content to the folder
// folderID. Flags, tags and date can be set on the returned request.
func NewAddMsgRequest(folderID string, content string) (*AddMsgRequest, AddMsgResponse) {
	return &AddMsgRequest{
		Content: AddMsgRequestContent{
			Urn: Urn,
			Message: MessageNode{
				ParentID: folderID,
				Content:  zimbraCommon.ContentString{Content: content},
			},
		},
	}, AddMsgResponse{}
}

// NewCreateMountpointRequest creates, in the folder parentID, a mountpoint
// named name to the folder remoteID of the account ownerZID.
func NewCreateMountpointRequest(name string, parentID string, view FolderView, ownerZID string, remoteID string) (*CreateMountpointRequest, CreateMountpointResponse) {
	return &CreateMountpointRequest{
		Content: CreateMountpointRequestContent{
			Urn: Urn,
			Link: MountpointNode{
				Name:     name,
				ParentID: parentID,
				View:     view,
				OwnerZID: ownerZID,
				RemoteID: remoteID,
			},
		},
	}, CreateMountpointResponse{}
}

// NewCreateTagRequest creates a tag. Color and RGB can be set on the
// returned request.
func NewCreateTagRequest(name string) (*CreateTagRequest, CreateTagResponse) {
	return &CreateTagRequest{
		Content: CreateTagRequestContent{
			Urn: Urn,
			Tag: TagNode{Name: name},
		},
	}, CreateTagResponse{}
}

// NewTagActionRequest applies action to tags.
func NewTagActionRequest(action TagActionSelector) (*TagActionRequest, TagActionResponse) {
	return &TagActionRequest{
		Content: TagActionRequestContent{Urn: Urn, Action: action},
	}, TagActionResponse{}
}

// NewConvActionRequest applies action to conversations.
func NewConvActionRequest(action ActionSelector) (*ConvActionRequest, ConvActionResponse) {
	return &ConvActionRequest{
		Content: ConvActionRequestContent{Urn: Urn, Action: action},
	}, ConvActionResponse{}
}

// NewContactActionRequest applies action to contacts.
func NewContactActionRequest(action ContactActionSelector) (*ContactActionRequest, ContactActionResponse) {
	return &ContactActionRequest{
		Content: ContactActionRequestContent{Urn: Urn, Action: action},
	}, ContactActionResponse{}
}

// NewItemActionRequest applies action to items of any type.
func NewItemActionRequest(action ActionSelector) (*ItemActionRequest, ItemActionResponse) {
	return &ItemActionRequest{
		Content: ItemActionRequestContent{Urn: Urn, Action: action},
	}, ItemActionResponse{}
}

// NewCreateSearchFolderRequest creates, in the folder parentID, a search
// folder running query. Types, sort order and color can be set on the
// returned request.
func NewCreateSearchFolderRequest(name string, query string, parentID string) (*CreateSearchFolderRequest, CreateSearchFolderResponse) {
	return &CreateSearchFolderRequest{
		Content: CreateSearchFolderRequestContent{
			Urn:    Urn,
			Search: SearchFolderNode{Name: name, Query: query, ParentID: parentID},
		},
	}, CreateSearchFolderResponse{}
}

func NewGetSearchFolderRequest() (*GetSearchFolderRequest, GetSearchFolderResponse) {
	return &GetSearchFolderRequest{
		Content: zimbraCommon.UrnRequestContent{Urn: Urn},
	}, GetSearchFolderResponse{}
}

// NewModifySearchFolderRequest changes the query of the search folder id.
// Types and sort order can be set on the returned request.
func NewModifySearchFolderRequest(id string, query string) (*ModifySearchFolderRequest, ModifySearchFolderResponse) {
	return &ModifySearchFolderRequest{
		Content: ModifySearchFolderRequestContent{
			Urn:    Urn,
			Search: SearchFolderNode{ID: id, Query: query},
		},
	}, ModifySearchFolderResponse{}
}

func NewGetTagRequest() (*GetTagRequest, GetTagResponse) {
	return &GetTagRequest{
		Content: zimbraCommon.UrnRequestContent{Urn: Urn},
	}, GetTagResponse{}
}

// NewGetMsgRequest returns the message id, with its HTML body when there is
// one (as zm-ruby-client does). Other options can be set on the returned
// request.
func NewGetMsgRequest(id string) (*GetMsgRequest, GetMsgResponse) {
	html := zimbraCommon.ZBool(true)

	return &GetMsgRequest{
		Content: GetMsgRequestContent{
			Urn:     Urn,
			Message: GetMsgOptions{ID: id, HTML: &html},
		},
	}, GetMsgResponse{}
}

// NewMsgActionRequest applies action to messages.
func NewMsgActionRequest(action ActionSelector) (*MsgActionRequest, MsgActionResponse) {
	return &MsgActionRequest{
		Content: MsgActionRequestContent{Urn: Urn, Action: action},
	}, MsgActionResponse{}
}

// NewSendMsgRequest sends msg, keeping a copy in the Sent folder.
func NewSendMsgRequest(msg MsgToSend) (*SendMsgRequest, SendMsgResponse) {
	return &SendMsgRequest{
		Content: SendMsgRequestContent{Urn: Urn, Message: msg},
	}, SendMsgResponse{}
}

// NewSaveDraftRequest saves msg as a draft, replacing the draft msg.ID when
// it is set.
func NewSaveDraftRequest(msg SaveDraftMsg) (*SaveDraftRequest, SaveDraftResponse) {
	return &SaveDraftRequest{
		Content: SaveDraftRequestContent{Urn: Urn, Message: msg},
	}, SaveDraftResponse{}
}

// NewMsgToSend composes a message. The body is text, HTML, or both as a
// multipart/alternative; an empty body part is left out.
func NewMsgToSend(subject string, text string, html string, emails ...EmailAddress) MsgToSend {
	msg := MsgToSend{
		Emails:  emails,
		Subject: &zimbraCommon.ContentString{Content: subject},
	}

	var parts []MimePartToSend

	if text != "" {
		parts = append(parts, MimePartToSend{ContentType: ContentTypeText, Content: &zimbraCommon.ContentString{Content: text}})
	}

	if html != "" {
		parts = append(parts, MimePartToSend{ContentType: ContentTypeHTML, Content: &zimbraCommon.ContentString{Content: html}})
	}

	switch len(parts) {
	case 1:
		msg.Parts = parts
	case 2:
		msg.Parts = []MimePartToSend{{ContentType: ContentTypeAlternative, Parts: parts}}
	}

	return msg
}

// NewGetContactsRequest returns the contacts of the folder folderID, or of
// all folders when it is empty.
func NewGetContactsRequest(folderID string) (*GetContactsRequest, GetContactsResponse) {
	return &GetContactsRequest{
		Content: GetContactsRequestContent{Urn: Urn, FolderID: folderID},
	}, GetContactsResponse{}
}

// NewCreateContactRequest creates a contact with the given fields in the
// folder folderID (ContactsFolderID for the default folder).
func NewCreateContactRequest(folderID string, attrs zimbraCommon.AttrsNode) (*CreateContactRequest, CreateContactResponse) {
	return &CreateContactRequest{
		Content: CreateContactRequestContent{
			Urn:     Urn,
			Contact: ContactSpec{FolderID: folderID, Attrs: attrs},
		},
	}, CreateContactResponse{}
}

// NewCreateContactGroupRequest creates a contact group named name, with the
// same fields as zm-ruby-client (nickname, fullName, fileAs and type).
func NewCreateContactGroupRequest(folderID string, name string, members ...ContactGroupMember) (*CreateContactRequest, CreateContactResponse) {
	req, resp := NewCreateContactRequest(folderID, zimbraCommon.AttrsNode{
		{Name: "nickname", Value: name},
		{Name: "fullName", Value: name},
		{Name: "fileAs", Value: "8:" + name},
		{Name: "type", Value: "group"},
	})
	req.Content.Contact.Members = members

	return req, resp
}

// NewModifyContactRequest changes the given fields of the contact id; the
// other fields are kept. Group members can be added or removed by setting
// Members with an Op on the returned request.
func NewModifyContactRequest(id string, attrs zimbraCommon.AttrsNode) (*ModifyContactRequest, ModifyContactResponse) {
	return &ModifyContactRequest{
		Content: ModifyContactRequestContent{
			Urn:     Urn,
			Contact: ContactSpec{ID: id, Attrs: attrs},
		},
	}, ModifyContactResponse{}
}

// NewImportAppointmentsRequest imports the iCalendar data ics into the
// calendar folderID (CalendarFolderID for the default calendar).
func NewImportAppointmentsRequest(folderID string, ics string) (*ImportAppointmentsRequest, ImportAppointmentsResponse) {
	return &ImportAppointmentsRequest{
		Content: ImportAppointmentsRequestContent{
			Urn:         Urn,
			FolderID:    folderID,
			ContentType: ContentTypeCalendar,
			Content:     ImportContent{Value: ics},
		},
	}, ImportAppointmentsResponse{}
}

func NewGetDataSourcesRequest() (*GetDataSourcesRequest, GetDataSourcesResponse) {
	return &GetDataSourcesRequest{
		Content: zimbraCommon.UrnRequestContent{Urn: Urn},
	}, GetDataSourcesResponse{}
}

// NewModifyDataSourceRequest changes the given attributes of the data source
// id of type dsType.
func NewModifyDataSourceRequest(dsType DataSourceType, id string, attrs map[string]any) (*ModifyDataSourceRequest, ModifyDataSourceResponse) {
	return &ModifyDataSourceRequest{
		Content: ModifyDataSourceRequestContent{Urn: Urn, Type: dsType, ID: id, Attrs: attrs},
	}, ModifyDataSourceResponse{}
}

// NewDeleteDataSourceRequest deletes the given data sources.
func NewDeleteDataSourceRequest(sources ...DataSourceRef) (*DeleteDataSourceRequest, DeleteDataSourceResponse) {
	return &DeleteDataSourceRequest{
		Content: DeleteDataSourceRequestContent{Urn: Urn, Sources: sources},
	}, DeleteDataSourceResponse{}
}

func NewGetFilterRulesRequest() (*GetFilterRulesRequest, GetFilterRulesResponse) {
	return &GetFilterRulesRequest{
		Content: zimbraCommon.UrnRequestContent{Urn: Urn},
	}, GetFilterRulesResponse{}
}

// NewModifyFilterRulesRequest replaces all the incoming filter rules with
// rules (none removes them all).
func NewModifyFilterRulesRequest(rules []FilterRule) (*ModifyFilterRulesRequest, ModifyFilterRulesResponse) {
	return &ModifyFilterRulesRequest{
		Content: ModifyFilterRulesRequestContent{Urn: Urn, FilterRules: newFilterRules(rules)},
	}, ModifyFilterRulesResponse{}
}

func NewGetOutgoingFilterRulesRequest() (*GetOutgoingFilterRulesRequest, GetOutgoingFilterRulesResponse) {
	return &GetOutgoingFilterRulesRequest{
		Content: zimbraCommon.UrnRequestContent{Urn: Urn},
	}, GetOutgoingFilterRulesResponse{}
}

// NewModifyOutgoingFilterRulesRequest replaces all the outgoing filter rules
// with rules (none removes them all).
func NewModifyOutgoingFilterRulesRequest(rules []FilterRule) (*ModifyOutgoingFilterRulesRequest, ModifyOutgoingFilterRulesResponse) {
	return &ModifyOutgoingFilterRulesRequest{
		Content: ModifyOutgoingFilterRulesRequestContent{Urn: Urn, FilterRules: newFilterRules(rules)},
	}, ModifyOutgoingFilterRulesResponse{}
}
