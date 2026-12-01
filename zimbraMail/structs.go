package zimbraMail

import (
	"github.com/RaoH37/gosoap/zimbraCommon"
)

type GetFolderRequest struct {
	Content GetFolderRequestContent `json:"GetFolderRequest"`
}

type GetFolderRequestContent struct {
	Visible         zimbraCommon.ZBool `json:"visible,omitzero"`
	NeedGranteeName zimbraCommon.ZBool `json:"needGranteeName,omitzero"`
	View            FolderView         `json:"view,omitempty"`
	Tr              zimbraCommon.ZBool `json:"tr,omitzero"`
	Urn             string             `json:"_jsns"`
}

type GetFolderResponse struct {
	Content GetFolderResponseContent `json:"GetFolderResponse"`
}

type GetFolderResponseContent struct {
	Folders []FolderResponse `json:"folder"`
}

type FolderResponse struct {
	ID            string           `json:"id"`
	UUID          string           `json:"uuid"`
	Name          string           `json:"name"`
	AbsFolderPath string           `json:"absFolderPath"`
	ParentID      string           `json:"l"`
	Flags         string           `json:"f"`
	Color         int              `json:"color"`
	RGB           string           `json:"rgb"`
	UnRead        int              `json:"u,omitempty"`
	View          string           `json:"view,omitempty"`
	Size          int              `json:"s,omitempty"`
	Folders       []FolderResponse `json:"folder"`
	Acls          AclNode          `json:"acl"`
	Links         []LinkResponse   `json:"link"`
}

type AclNode struct {
	Grants []zimbraCommon.GrantNode `json:"grant"`
}

type LinkResponse struct {
	Owner         string             `json:"owner"`
	ZID           string             `json:"zid"`
	RemoteID      int                `json:"rid"`
	Broken        zimbraCommon.ZBool `json:"broken"`
	ID            string             `json:"id"`
	UUID          string             `json:"uuid"`
	Name          string             `json:"name"`
	AbsFolderPath string             `json:"absFolderPath"`
	ParentID      string             `json:"l"`
	Flags         string             `json:"f"`
	Color         int                `json:"color"`
	RGB           string             `json:"rgb"`
	UnRead        int                `json:"u,omitempty"`
	View          string             `json:"view,omitempty"`
	Size          int                `json:"s,omitempty"`
}

type CreateFolderRequest struct {
	Content CreateFolderRequestContent `json:"CreateFolderRequest"`
}

type CreateFolderRequestContent struct {
	Folder Folder `json:"folder"`
	Urn    string `json:"_jsns"`
}

type CreateFolderResponse struct {
	Content struct {
		Folder []Folder `json:"folder"`
	} `json:"CreateFolderResponse"`
}

type Folder struct {
	ID       string                  `json:"id"`
	Name     string                  `json:"name"`
	View     FolderView              `json:"view,omitempty"`
	Flags    zimbraCommon.StringList `json:"f,omitzero"`
	Color    int                     `json:"color,omitzero"`
	RGB      string                  `json:"rgb,omitempty"`
	Url      string                  `json:"url,omitempty"`
	ParentID string                  `json:"l"`
	Fie      *zimbraCommon.ZBool     `json:"fie,omitempty"`
	Sync     *zimbraCommon.ZBool     `json:"sync,omitempty"`
	Acls     *AclNode                `json:"acl,omitempty"`
	Size     int                     `json:"s,omitempty"`
	Count    int                     `json:"n,omitempty"`
}

type ItemActionRequest struct {
	Content ItemActionRequestContent `json:"ItemActionRequest"`
}

type ItemActionRequestContent struct {
	Urn    string         `json:"_jsns"`
	Action ActionSelector `json:"action"`
}

type ItemActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"ItemActionResponse"`
}

// ActionResult is the "action" element returned by the *ActionRequest calls.
type ActionResult struct {
	// IDs holds the comma-separated ids of the items the action was applied to.
	IDs string        `json:"id"`
	Op  ItemOperation `json:"op"`
	// NonExistentIDs holds the comma-separated ids that were not found.
	NonExistentIDs string `json:"nei,omitempty"`
}

// FolderActionRequest applies an action to folders.
//
// The selector (ActioNode) will be replaced in a later version by a type
// embedding ActionSelector.
type FolderActionRequest struct {
	Content FolderActionRequestContent `json:"FolderActionRequest"`
}

type FolderActionRequestContent struct {
	Urn    string    `json:"_jsns"`
	Action ActioNode `json:"action"`
}

type ActioNode struct {
	Recursive       *zimbraCommon.ZBool     `json:"recursive,omitempty"`
	Url             string                  `json:"url,omitempty"`
	ExcludeFreeBusy *zimbraCommon.ZBool     `json:"excludeFreeBusy,omitempty"`
	ZID             string                  `json:"zid,omitempty"`
	GranteeType     string                  `json:"gt,omitempty"`
	View            FolderView              `json:"view,omitzero"`
	ID              string                  `json:"id,omitempty"`
	Operation       ItemOperation           `json:"op"`
	ParentID        string                  `json:"l,omitempty"`
	Flags           zimbraCommon.StringList `json:"f,omitzero"`
	Color           int8                    `json:"color,omitzero"`
	RGB             string                  `json:"rgb,omitempty"`
	Name            string                  `json:"name,omitempty"`
	Tags            zimbraCommon.StringList `json:"tn,omitzero"`
}

type FolderActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"FolderActionResponse"`
}

type NoOpRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"NoOpRequest"`
}

type NoOpResponse struct {
	Content struct{} `json:"NoOpResponse"`
}

type CreateMountpointRequest struct {
	Content CreateMountpointRequestContent `json:"CreateMountpointRequest"`
}

type CreateMountpointRequestContent struct {
	Urn  string         `json:"_jsns"`
	Link MountpointNode `json:"link"`
}

// MountpointNode describes a mountpoint (link to a folder shared by another
// account). The owner is given by OwnerZID or OwnerName, and the shared
// folder by RemoteID or Path.
type MountpointNode struct {
	Name     string     `json:"name"`
	ParentID string     `json:"l"`
	View     FolderView `json:"view,omitzero"`
	// OwnerZID is the zimbraId of the owner of the shared folder.
	OwnerZID string `json:"zid,omitempty"`
	// OwnerName is the email of the owner of the shared folder.
	OwnerName string `json:"owner,omitempty"`
	// RemoteID is the id of the shared folder in the owner's mailbox.
	RemoteID string `json:"rid,omitempty"`
	// Path is the path of the shared folder in the owner's mailbox.
	Path  string `json:"path,omitempty"`
	Flags string `json:"f,omitempty"`
	Color int8   `json:"color,omitzero"`
	RGB   string `json:"rgb,omitempty"`
	URL   string `json:"url,omitempty"`
}

type CreateMountpointResponse struct {
	Content struct {
		Link []struct {
			ID        string     `json:"id"`
			Name      string     `json:"name"`
			ParentID  string     `json:"l"`
			View      FolderView `json:"view"`
			OwnerZID  string     `json:"zid"`
			OwnerName string     `json:"owner"`
			RemoteID  string     `json:"rid"`
		} `json:"link"`
	} `json:"CreateMountpointResponse"`
}

type CreateTagRequest struct {
	Content CreateTagRequestContent `json:"CreateTagRequest"`
}

type CreateTagRequestContent struct {
	Urn string  `json:"_jsns"`
	Tag TagNode `json:"tag"`
}

type TagNode struct {
	Name  string `json:"name"`
	Color int8   `json:"color,omitzero"` // 0=none, 1=blue, 2=cyan, etc.
	RGB   string `json:"rgb,omitempty"`  // "#RRGGBB", takes precedence over Color
}

type CreateTagResponse struct {
	Content struct {
		Tag []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Color int    `json:"color"`
			RGB   string `json:"rgb"`
		} `json:"tag"`
	} `json:"CreateTagResponse"`
}

type AddMsgRequest struct {
	Content AddMsgRequestContent `json:"AddMsgRequest"`
}

type AddMsgRequestContent struct {
	Urn     string      `json:"_jsns"`
	Message MessageNode `json:"m"`
}

type MessageNode struct {
	// ParentID is the folder the message is added to.
	ParentID string `json:"l"`
	// Flags is a string of flag characters, e.g. "uf" (unread, flagged).
	Flags string                  `json:"f,omitempty"`
	Tags  zimbraCommon.StringList `json:"tn,omitzero"`
	// Date is the received date in milliseconds since the epoch.
	Date    int64                      `json:"d,omitzero"`
	Content zimbraCommon.ContentString `json:"content"`
}

type AddMsgResponse struct {
	Content struct {
		Message []struct {
			ID string `json:"id"`
		} `json:"m"`
	} `json:"AddMsgResponse"`
}

type SearchRequest struct {
	Content SearchRequestContent `json:"SearchRequest"`
}

type SearchRequestContent struct {
	Urn                string `json:"_jsns"`
	Types              string `json:"types"`
	Offset             int    `json:"offset,omitzero"`
	Limit              int    `json:"limit,omitzero"`
	SortBy             string `json:"sortBy,omitempty"`
	ResultMode         string `json:"resultMode,omitempty"`
	CalExpandInstStart int    `json:"calExpandInstStart,omitzero"`
	CalExpandInstEnd   int    `json:"calExpandInstEnd,omitzero"`
	Query              string `json:"query,omitempty"`
	Locale             string `json:"locale,omitempty"`
}

type SearchResponse struct {
	Content struct {
		SortBy string `json:"sortBy"`
		Offset int    `json:"offset,omitzero"`
		More   bool   `json:"more"`
		Hit    struct {
			ID string `json:"id"`
			Sf string `json:"sf"`
		} `json:"hit"`
		Messages []struct {
			ID       string `json:"id"`
			Date     int64  `json:"d"`
			FolderID string `json:"l"`
			Subject  string `json:"fr"`
			Summary  string `json:"su"`
			Flags    string `json:"f"`
			Tags     string `json:"tn"`
			Size     int    `json:"s"`
		} `json:"m"`
	} `json:"SearchResponse"`
}
