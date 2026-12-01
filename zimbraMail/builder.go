package zimbraMail

import (
	"github.com/RaoH37/gosoap/zimbraCommon"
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
		Content: zimbraCommon.UrnRequestContent{
			Urn: Urn,
		},
	}, NoOpResponse{}
}

func NewFolderActionRequest(
	op ItemOperation,
	name string,
	view FolderView,
	id string,
	parentId string,
	recursive bool,
	url string,
	excludeFreeBusy bool,
	zid string,
	gt string,
	flags zimbraCommon.StringList,
	color int8,
	rgb string,
	tags zimbraCommon.StringList) (*FolderActionRequest, FolderActionResponse) {
	zrecursive := zimbraCommon.ZBool(recursive)
	zexcludeFreeBusy := zimbraCommon.ZBool(excludeFreeBusy)

	return &FolderActionRequest{
		Content: FolderActionRequestContent{
			Urn: Urn,
			Action: ActioNode{
				Recursive:       &zrecursive,
				Url:             url,
				ExcludeFreeBusy: &zexcludeFreeBusy,
				ZID:             zid,
				GranteeType:     gt,
				View:            view,
				ID:              id,
				Operation:       op,
				ParentID:        parentId,
				Flags:           flags,
				Color:           color,
				RGB:             rgb,
				Name:            name,
				Tags:            tags,
			},
		},
	}, FolderActionResponse{}
}

func NewSearchRequest(types string, offset int, limit int, query string) (*SearchRequest, SearchResponse) {
	content := SearchRequestContent{
		Urn:    Urn,
		Types:  types,
		Offset: offset,
		Limit:  limit,
		Query:  query,
	}

	return &SearchRequest{
		Content: content,
	}, SearchResponse{}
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

// NewItemActionRequest applies action to items of any type.
func NewItemActionRequest(action ActionSelector) (*ItemActionRequest, ItemActionResponse) {
	return &ItemActionRequest{
		Content: ItemActionRequestContent{Urn: Urn, Action: action},
	}, ItemActionResponse{}
}
