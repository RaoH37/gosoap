package zimbraMail

import (
	"strings"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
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
	// Depth limits the depth of the returned subfolders (nil: unlimited).
	Depth *int `json:"depth,omitempty"`
	// Folder returns only this folder and its subfolders.
	Folder *FolderSelector `json:"folder,omitempty"`
}

// FolderSelector selects a folder by id, path or UUID.
type FolderSelector struct {
	ID   string `json:"l,omitempty"`
	Path string `json:"path,omitempty"`
	UUID string `json:"uuid,omitempty"`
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
	// SearchFolders holds the search folders (saved searches) of the folder.
	SearchFolders []SearchFolderResponse `json:"search"`
	// Count is the number of items in the folder (subfolders excluded).
	Count int `json:"n"`
	// ImapModSeq is the highest modified sequence of the items of the folder.
	// It changes whenever an item enters or leaves the folder, or when the
	// flags, tags or read state of one of its items change: comparing it with
	// the value of a previous call tells whether the folder content changed.
	// It does not require IMAP access to be enabled on the account.
	ImapModSeq int `json:"i4ms"`
	// ImapUIDNext is the next IMAP UID of the folder. It changes whenever an
	// item enters the folder.
	ImapUIDNext int `json:"i4next"`
	// ModifiedSequence and Revision change with the metadata of the folder
	// itself (rename, move, color...), not with its content.
	ModifiedSequence int `json:"ms"`
	Revision         int `json:"rev"`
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
	// ModifiedSequence and Revision change with the metadata of the
	// mountpoint itself. The content of the remote folder is not tracked.
	ModifiedSequence int `json:"ms"`
	Revision         int `json:"rev"`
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
	ID   string     `json:"id,omitempty"`
	Name string     `json:"name"`
	View FolderView `json:"view,omitempty"`
	// Flags is a string of flag characters, e.g. "#" (checked in UI).
	Flags    string              `json:"f,omitempty"`
	Color    int                 `json:"color,omitzero"`
	RGB      string              `json:"rgb,omitempty"`
	Url      string              `json:"url,omitempty"`
	ParentID string              `json:"l"`
	Fie      *zimbraCommon.ZBool `json:"fie,omitempty"`
	Sync     *zimbraCommon.ZBool `json:"sync,omitempty"`
	Acls     *AclNode            `json:"acl,omitempty"`
	Size     int                 `json:"s,omitempty"`
	Count    int                 `json:"n,omitempty"`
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
type FolderActionRequest struct {
	Content FolderActionRequestContent `json:"FolderActionRequest"`
}

type FolderActionRequestContent struct {
	Urn    string               `json:"_jsns"`
	Action FolderActionSelector `json:"action"`
}

type FolderActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"FolderActionResponse"`
}

// TagActionRequest applies an action to tags.
type TagActionRequest struct {
	Content TagActionRequestContent `json:"TagActionRequest"`
}

type TagActionRequestContent struct {
	Urn    string            `json:"_jsns"`
	Action TagActionSelector `json:"action"`
}

type TagActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"TagActionResponse"`
}

// ConvActionRequest applies an action to conversations, that is to all
// their messages.
type ConvActionRequest struct {
	Content ConvActionRequestContent `json:"ConvActionRequest"`
}

type ConvActionRequestContent struct {
	Urn    string         `json:"_jsns"`
	Action ActionSelector `json:"action"`
}

type ConvActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"ConvActionResponse"`
}

// ContactActionRequest applies an action to contacts.
type ContactActionRequest struct {
	Content ContactActionRequestContent `json:"ContactActionRequest"`
}

type ContactActionRequestContent struct {
	Urn    string                `json:"_jsns"`
	Action ContactActionSelector `json:"action"`
}

type ContactActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"ContactActionResponse"`
}

type NoOpRequest struct {
	Content NoOpRequestContent `json:"NoOpRequest"`
}

type NoOpRequestContent struct {
	Urn string `json:"_jsns"`
	// Wait blocks until the mailbox changes or Timeout expires. It requires
	// a SOAP session (zmailbox.WithSoapSession).
	Wait zimbraCommon.ZBool `json:"wait,omitzero"`
	// Timeout of Wait in milliseconds. The server bounds it, by default to
	// [30 s, 20 min], and uses 5 min when it is not set.
	Timeout int64 `json:"timeout,omitempty"`
	// LimitToOneBlocked ends any other NoOpRequest waiting for the same
	// account, which then returns at once.
	LimitToOneBlocked zimbraCommon.ZBool `json:"limitToOneBlocked,omitzero"`
	// Delegate also wakes up on changes of the delegated mailboxes the session
	// follows (server default: true).
	Delegate *zimbraCommon.ZBool `json:"delegate,omitempty"`
}

type NoOpResponse struct {
	Content NoOpResponseContent `json:"NoOpResponse"`
}

type NoOpResponseContent struct {
	// WaitDisallowed is true when the server could not block (the wait was
	// canceled on its side): the caller should poll instead of waiting.
	WaitDisallowed zimbraCommon.ZBool `json:"waitDisallowed"`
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

// FolderActionSelector is the action of a FolderActionRequest. It extends
// ActionSelector with the folder-specific attributes. Build it with
// NewFolderActionSelector or the NewFolder*Action helpers.
type FolderActionSelector struct {
	ActionSelector

	// Recursive applies empty to the subfolders too.
	Recursive *zimbraCommon.ZBool `json:"recursive,omitempty"`
	// URL is the remote feed or calendar URL (url and update operations).
	URL string `json:"url,omitempty"`
	// ExcludeFreeBusy excludes the folder from free/busy (fb operation).
	ExcludeFreeBusy *zimbraCommon.ZBool `json:"excludeFreeBusy,omitempty"`
	// GranteeZID is the grantee whose grant is revoked (!grant operation).
	GranteeZID string     `json:"zid,omitempty"`
	View       FolderView `json:"view,omitempty"`
	// Grant is the grant to add or update (grant operation).
	Grant *zimbraCommon.GrantNode `json:"grant,omitempty"`
	// RetentionPolicy is the policy to set (retentionpolicy operation).
	RetentionPolicy *RetentionPolicy `json:"retentionPolicy,omitempty"`
}

// TagActionSelector is the action of a TagActionRequest. It extends
// ActionSelector with the tag-specific attributes. Build it with
// NewTagActionSelector or NewTagRetentionPolicyAction.
type TagActionSelector struct {
	ActionSelector

	// RetentionPolicy is the policy to set (retentionpolicy operation).
	RetentionPolicy *RetentionPolicy `json:"retentionPolicy,omitempty"`
}

// ContactActionSelector is the action of a ContactActionRequest. It extends
// ActionSelector with the contact fields. Build it with
// NewContactActionSelector.
type ContactActionSelector struct {
	ActionSelector

	// Attrs are the contact fields to set (update operation).
	Attrs zimbraCommon.AttrsNode `json:"a,omitempty"`
}

// RetentionPolicy holds the keep and purge policies of a folder. An empty
// list removes the corresponding policies.
type RetentionPolicy struct {
	Keep  *RetentionPolicyList `json:"keep,omitempty"`
	Purge *RetentionPolicyList `json:"purge,omitempty"`
}

type RetentionPolicyList struct {
	Policies []Policy `json:"policy,omitempty"`
}

// Policy is a retention policy. A user policy has a lifetime such as "30d";
// a system policy is referenced by id.
type Policy struct {
	Type     PolicyType `json:"type"`
	Lifetime string     `json:"lifetime,omitempty"`
	ID       string     `json:"id,omitempty"`
	Name     string     `json:"name,omitempty"`
}

// SearchFolderNode describes a search folder in Create/ModifySearchFolder.
type SearchFolderNode struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Query string `json:"query,omitempty"`
	// Types is a comma-separated list of item types, e.g. "message,conversation".
	Types  string `json:"types,omitempty"`
	SortBy string `json:"sortBy,omitempty"`
	// ParentID is the folder the search folder is created in.
	ParentID string `json:"l,omitempty"`
	Flags    string `json:"f,omitempty"`
	Color    int8   `json:"color,omitzero"`
	RGB      string `json:"rgb,omitempty"`
}

// SearchFolderResponse is a search folder returned by the server.
type SearchFolderResponse struct {
	ID            string `json:"id"`
	UUID          string `json:"uuid"`
	Name          string `json:"name"`
	AbsFolderPath string `json:"absFolderPath"`
	ParentID      string `json:"l"`
	Flags         string `json:"f"`
	Color         int    `json:"color"`
	RGB           string `json:"rgb"`
	Query         string `json:"query"`
	Types         string `json:"types"`
	SortBy        string `json:"sortBy"`
}

type CreateSearchFolderRequest struct {
	Content CreateSearchFolderRequestContent `json:"CreateSearchFolderRequest"`
}

type CreateSearchFolderRequestContent struct {
	Urn    string           `json:"_jsns"`
	Search SearchFolderNode `json:"search"`
}

type CreateSearchFolderResponse struct {
	Content struct {
		Search []SearchFolderResponse `json:"search"`
	} `json:"CreateSearchFolderResponse"`
}

type GetSearchFolderRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"GetSearchFolderRequest"`
}

type GetSearchFolderResponse struct {
	Content struct {
		Search []SearchFolderResponse `json:"search"`
	} `json:"GetSearchFolderResponse"`
}

type ModifySearchFolderRequest struct {
	Content ModifySearchFolderRequestContent `json:"ModifySearchFolderRequest"`
}

type ModifySearchFolderRequestContent struct {
	Urn    string           `json:"_jsns"`
	Search SearchFolderNode `json:"search"`
}

type ModifySearchFolderResponse struct {
	Content struct{} `json:"ModifySearchFolderResponse"`
}

type GetTagRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"GetTagRequest"`
}

type GetTagResponse struct {
	Content struct {
		Tags []TagResponse `json:"tag"`
	} `json:"GetTagResponse"`
}

// TagResponse is a tag returned by the server.
type TagResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color int    `json:"color"`
	RGB   string `json:"rgb"`
	// Unread is the number of unread items with this tag.
	Unread int `json:"u"`
	// Count is the number of items with this tag.
	Count int `json:"n"`
}

// EmailAddress is an address of a message ("e" element).
type EmailAddress struct {
	Type    EmailAddressType `json:"t"`
	Address string           `json:"a"`
	// Personal is the display name, e.g. "John Doe".
	Personal string `json:"p,omitempty"`
	// Display is the short display name computed by the server (responses only).
	Display string `json:"d,omitempty"`
}

// MimePart is a MIME part of a message returned by the server.
type MimePart struct {
	// Part is the part name, e.g. "1" or "2.1", used to download it.
	Part               string `json:"part"`
	ContentType        string `json:"ct"`
	Size               int64  `json:"s"`
	ContentDisposition string `json:"cd"`
	Filename           string `json:"filename"`
	ContentID          string `json:"ci"`
	// Body is true for the part(s) the server considers the message body.
	Body zimbraCommon.ZBool `json:"body"`
	// Content is the text of a body part, when requested.
	Content zimbraCommon.TextContent `json:"content"`
	Parts   []MimePart               `json:"mp"`
}

// MessageInfo is a message returned by GetMsgRequest.
type MessageInfo struct {
	ID             string `json:"id"`
	FolderID       string `json:"l"`
	ConversationID string `json:"cid"`
	// Flags is a string of flag characters, e.g. "ua" (unread, attachment).
	Flags    string `json:"f"`
	TagNames string `json:"tn"`
	// Tags is a comma-separated list of tag ids. SearchRequest only returns
	// it with ResultModeModseq.
	Tags string `json:"t"`
	// ModifiedSequence changes whenever the message metadata change (folder,
	// flags, tags, read state). SearchRequest only returns it with
	// ResultModeModseq.
	ModifiedSequence int `json:"ms"`
	// Revision changes when the message content changes, e.g. a draft saved
	// again.
	Revision int `json:"rev"`
	// Date is the received date in milliseconds since the epoch.
	Date int64 `json:"d"`
	Size int64 `json:"s"`
	// Subject and Fragment (beginning of the body).
	Subject  zimbraCommon.TextContent `json:"su"`
	Fragment zimbraCommon.TextContent `json:"fr"`
	// MessageID is the Message-ID header.
	MessageID    zimbraCommon.TextContent `json:"mid"`
	IdentityID   string                   `json:"idnt"`
	AutoSendTime int64                    `json:"autoSendTime"`
	Emails       []EmailAddress           `json:"e"`
	Parts        []MimePart               `json:"mp"`
	// SortField is the value the search results are sorted on (SearchRequest
	// only).
	SortField string `json:"sf,omitempty"`
	// Headers holds the headers requested with GetMsgOptions.Headers or
	// SearchRequestContent.Headers, by name as requested: a string, or a
	// []any of strings for a repeated header. Headers missing from the
	// message are absent. Use HeaderValues to read them. SearchRequest only
	// returns them for the hits expanded by SearchRequestContent.Fetch.
	// Carbonio was not seen returning the Cc header.
	Headers map[string]any `json:"_attrs,omitempty"`
}

// HeaderValues returns the values of the header name, as returned in
// Headers: none when it is absent, several for a repeated header. The name
// is matched case-insensitively.
func (m MessageInfo) HeaderValues(name string) []string {
	if values := zimbraCommon.AttrValues(m.Headers, name); values != nil {
		return values
	}

	for key := range m.Headers {
		if strings.EqualFold(key, name) {
			return zimbraCommon.AttrValues(m.Headers, key)
		}
	}

	return nil
}

type GetMsgRequest struct {
	Content GetMsgRequestContent `json:"GetMsgRequest"`
}

type GetMsgRequestContent struct {
	Urn     string        `json:"_jsns"`
	Message GetMsgOptions `json:"m"`
}

// GetMsgOptions selects the message and what is returned about it.
type GetMsgOptions struct {
	ID string `json:"id"`
	// HTML returns the HTML body (defanged) when there is one.
	HTML *zimbraCommon.ZBool `json:"html,omitempty"`
	// Read marks the message as read.
	Read *zimbraCommon.ZBool `json:"read,omitempty"`
	// Raw returns the raw RFC 822 content instead of the parsed parts.
	Raw *zimbraCommon.ZBool `json:"raw,omitempty"`
	// MaxLength truncates the inlined body content to this many bytes.
	MaxLength int `json:"max,omitempty"`
	// Part returns only this MIME part.
	Part string `json:"part,omitempty"`
	// Headers requests additional headers by name.
	Headers []AttributeName `json:"header,omitempty"`
}

// AttributeName names a header or attribute to return ({"n": name}).
type AttributeName struct {
	Name string `json:"n"`
}

type GetMsgResponse struct {
	Content struct {
		Messages []MessageInfo `json:"m"`
	} `json:"GetMsgResponse"`
}

type MsgActionRequest struct {
	Content MsgActionRequestContent `json:"MsgActionRequest"`
}

type MsgActionRequestContent struct {
	Urn    string         `json:"_jsns"`
	Action ActionSelector `json:"action"`
}

type MsgActionResponse struct {
	Content struct {
		Action ActionResult `json:"action"`
	} `json:"MsgActionResponse"`
}

type SendMsgRequest struct {
	Content SendMsgRequestContent `json:"SendMsgRequest"`
}

type SendMsgRequestContent struct {
	Urn     string    `json:"_jsns"`
	Message MsgToSend `json:"m"`
	// NoSave does not save a copy in the Sent folder.
	NoSave *zimbraCommon.ZBool `json:"noSave,omitempty"`
	// SendUID lets the server ignore a new send of the same message, such as
	// a retry after a lost response: it then answers with the result of the
	// first send instead of sending the message again. The id must be the
	// same from one attempt to the next and unique per message. Leave it
	// empty to send unconditionally.
	//
	// Checked on Carbonio CE: two identical sends with the same id deliver a
	// single message, and both responses hold the same saved message id.
	//
	// According to the Zimbra source (SendMsg.java), the server remembers
	// the last 5 send ids of each mailbox, in memory: an id is forgotten
	// after 5 other sends with an id from the same mailbox, or when the
	// mailbox server restarts, but not after a delay. A retry received
	// while the first send is still in progress waits up to 4 seconds, then
	// fails with the fault code mail.SENDING_MESSAGE_IN_PENDING_STATE_TRY_AGAIN.
	// With NoSave, the response to a duplicate holds no message id.
	SendUID string `json:"suid,omitempty"`
}

// MsgToSend is the message composed by SendMsgRequest. Build it with
// NewMsgToSend.
type MsgToSend struct {
	// DraftID is the id of a draft to delete once the message is sent.
	DraftID string                      `json:"did,omitempty"`
	Emails  []EmailAddress              `json:"e,omitempty"`
	Subject *zimbraCommon.ContentString `json:"su,omitempty"`
	Parts   []MimePartToSend            `json:"mp,omitempty"`
	Attach  *AttachmentsToSend          `json:"attach,omitempty"`
	// IdentityID is the identity used to send the message.
	IdentityID string `json:"idnt,omitempty"`
	// OrigID and ReplyType ("r" reply, "w" forward) link the message to the
	// one it answers.
	OrigID    string `json:"origid,omitempty"`
	ReplyType string `json:"rt,omitempty"`
}

// MimePartToSend is a MIME part of a message to send.
type MimePartToSend struct {
	ContentType string                      `json:"ct"`
	Content     *zimbraCommon.ContentString `json:"content,omitempty"`
	Parts       []MimePartToSend            `json:"mp,omitempty"`
}

// AttachmentsToSend lists the attachments of a message to send.
type AttachmentsToSend struct {
	// UploadIDs is a comma-separated list of ids returned by the upload servlet.
	UploadIDs string `json:"aid,omitempty"`
	// Parts are parts of existing messages.
	Parts []MessagePartRef `json:"mp,omitempty"`
	// Messages are existing messages attached as message/rfc822.
	Messages []MessageRef `json:"m,omitempty"`
}

// MessagePartRef references a MIME part of an existing message.
type MessagePartRef struct {
	MessageID string `json:"mid"`
	Part      string `json:"part"`
}

// MessageRef references an existing message.
type MessageRef struct {
	ID string `json:"id"`
}

type SendMsgResponse struct {
	Content struct {
		// Messages holds the saved copy in the Sent folder, unless NoSave.
		Messages []struct {
			ID string `json:"id"`
		} `json:"m"`
	} `json:"SendMsgResponse"`
}

type SaveDraftRequest struct {
	Content SaveDraftRequestContent `json:"SaveDraftRequest"`
}

type SaveDraftRequestContent struct {
	Urn     string       `json:"_jsns"`
	Message SaveDraftMsg `json:"m"`
}

// SaveDraftMsg is the draft saved by SaveDraftRequest: the same message as
// SendMsgRequest (MsgToSend, whose DraftID is ignored here), plus the id of
// the draft to replace.
type SaveDraftMsg struct {
	MsgToSend
	// ID is the draft to replace, which keeps its id. The new content
	// replaces the whole draft: recipients and attachments left out are
	// removed. Leave it empty to create a draft.
	ID string `json:"id,omitempty"`
}

type SaveDraftResponse struct {
	Content struct {
		// Messages holds the saved draft, in the Drafts folder.
		Messages []MessageInfo `json:"m"`
	} `json:"SaveDraftResponse"`
}

// ContactSpec describes a contact to create or modify ("cn" element).
type ContactSpec struct {
	// ID is the contact to modify (ModifyContactRequest).
	ID string `json:"id,omitempty"`
	// FolderID is the folder the contact is created in (CreateContactRequest).
	FolderID string `json:"l,omitempty"`
	TagNames string `json:"tn,omitempty"`
	// Attrs holds the contact fields (firstName, email, company...). A
	// multi-valued field is repeated.
	Attrs   zimbraCommon.AttrsNode `json:"a,omitempty"`
	Members []ContactGroupMember   `json:"m,omitempty"`
}

// ContactGroupMember is a member of a contact group.
type ContactGroupMember struct {
	// Type is ContactMemberContact, ContactMemberGAL or ContactMemberInline.
	Type  string `json:"type"`
	Value string `json:"value"`
	// Op is used by ModifyContactRequest: ContactMemberAdd,
	// ContactMemberRemove or ContactMemberReset.
	Op string `json:"op,omitempty"`
}

// ContactInfo is a contact returned by the server.
type ContactInfo struct {
	// ID is the contact id, or "<accountId>:<id>" for a shared contact.
	ID       string `json:"id"`
	FolderID string `json:"l"`
	Flags    string `json:"f"`
	TagNames string `json:"tn"`
	// FileAsStr is the display name computed from the fileAs field.
	FileAsStr string `json:"fileAsStr"`
	// Date is the modification date in milliseconds since the epoch.
	Date int64 `json:"d"`
	// Attrs maps a field name to a string, or to a []any of strings for a
	// multi-valued field. Use Values to read them uniformly.
	Attrs   map[string]any       `json:"_attrs"`
	Members []ContactGroupMember `json:"m"`
}

type GetContactsRequest struct {
	Content GetContactsRequestContent `json:"GetContactsRequest"`
}

type GetContactsRequestContent struct {
	Urn string `json:"_jsns"`
	// FolderID restricts the response to a folder; empty returns all.
	FolderID string `json:"l,omitempty"`
	// Contacts restricts the response to these contact ids.
	Contacts []MessageRef `json:"cn,omitempty"`
	// Attrs restricts the returned fields.
	Attrs  []AttributeName `json:"a,omitempty"`
	SortBy string          `json:"sortBy,omitempty"`
	// DerefGroupMember returns the details of the group members.
	DerefGroupMember *zimbraCommon.ZBool `json:"derefGroupMember,omitempty"`
}

type GetContactsResponse struct {
	Content struct {
		Contacts []ContactInfo `json:"cn"`
	} `json:"GetContactsResponse"`
}

type CreateContactRequest struct {
	Content CreateContactRequestContent `json:"CreateContactRequest"`
}

type CreateContactRequestContent struct {
	Urn     string      `json:"_jsns"`
	Contact ContactSpec `json:"cn"`
}

type CreateContactResponse struct {
	Content struct {
		Contacts []ContactInfo `json:"cn"`
	} `json:"CreateContactResponse"`
}

type ModifyContactRequest struct {
	Content ModifyContactRequestContent `json:"ModifyContactRequest"`
}

type ModifyContactRequestContent struct {
	Urn string `json:"_jsns"`
	// Replace replaces all the fields with Attrs; otherwise only the given
	// fields are changed (an empty value removes a field).
	Replace *zimbraCommon.ZBool `json:"replace,omitempty"`
	Contact ContactSpec         `json:"cn"`
}

type ModifyContactResponse struct {
	Content struct {
		Contacts []ContactInfo `json:"cn"`
	} `json:"ModifyContactResponse"`
}

type ImportAppointmentsRequest struct {
	Content ImportAppointmentsRequestContent `json:"ImportAppointmentsRequest"`
}

type ImportAppointmentsRequestContent struct {
	Urn string `json:"_jsns"`
	// FolderID is the calendar the appointments are imported into.
	FolderID string `json:"l"`
	// ContentType is ContentTypeCalendar (the "ics" alias is also accepted).
	ContentType string `json:"ct"`
	// Content is the iCalendar data, given inline, as an upload or as a part
	// of an existing message.
	Content ImportContent `json:"content"`
}

// ImportContent is the data imported by ImportAppointmentsRequest. Exactly
// one of Value, UploadID or MessageID/Part must be set.
type ImportContent struct {
	Value     string `json:"_content,omitempty"`
	UploadID  string `json:"aid,omitempty"`
	MessageID string `json:"mid,omitempty"`
	Part      string `json:"part,omitempty"`
}

type ImportAppointmentsResponse struct {
	Content struct {
		Result ImportResult `json:"appt"`
	} `json:"ImportAppointmentsResponse"`
}

// ImportResult summarizes an import.
type ImportResult struct {
	// IDs holds the comma-separated ids of the imported items.
	IDs string `json:"ids"`
	// Count is the number of imported items.
	Count int `json:"n"`
}

// UnmarshalJSON accepts the result either as an object or as a
// single-element array.
func (r *ImportResult) UnmarshalJSON(data []byte) error {
	type plain ImportResult

	return unmarshalOneOrFirst(data, (*plain)(r))
}
