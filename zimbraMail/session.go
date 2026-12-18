package zimbraMail

import "strings"

// SessionUpdate is what a SOAP session reports in the header of a response
// (see zmailbox.WithSoapSession).
type SessionUpdate struct {
	// SessionID is the id of the session.
	SessionID string
	// Refresh is set when the server created the session, on the first call
	// or because the previous session expired: the notifications sent before
	// are lost, so the client must reload its state.
	Refresh *SessionRefresh
	// Notifications are the changes not reported yet, by increasing Seq.
	Notifications []Notification
	// ChangeToken is the last change id of the mailbox. It grows with every
	// change, whatever the session.
	ChangeToken int
}

// SessionRefresh is the full state sent when a session is created.
type SessionRefresh struct {
	// Version is the server version, e.g. "... carbonio 202610 FOSS".
	Version string        `json:"version"`
	Mailbox []MailboxInfo `json:"mbx"`
	Tags    struct {
		Tags []TagResponse `json:"tag"`
	} `json:"tags"`
	// Folders holds the root folder, with the whole folder tree.
	Folders []FolderResponse `json:"folder"`
}

// MailboxInfo is the state of the mailbox ("mbx" element).
type MailboxInfo struct {
	// Size is the size of the mailbox in bytes.
	Size int64 `json:"s"`
}

// Notification is a set of changes of the mailbox ("notify" element).
type Notification struct {
	// Seq is the sequence number of the notification, acknowledged to the
	// server on the next call.
	Seq      int                  `json:"seq"`
	Deleted  *NotificationDeleted `json:"deleted,omitempty"`
	Created  *NotificationItems   `json:"created,omitempty"`
	Modified *NotificationItems   `json:"modified,omitempty"`
}

// NotificationDeleted lists the ids of the deleted items, of any type.
type NotificationDeleted struct {
	// IDs is a comma-separated list of item ids.
	IDs string `json:"id"`
}

// IDList returns the deleted item ids.
func (d *NotificationDeleted) IDList() []string {
	if d == nil || d.IDs == "" {
		return nil
	}

	return strings.Split(d.IDs, ",")
}

// NotificationItems lists the created or modified items. A modified item
// only carries its id and the fields that changed.
type NotificationItems struct {
	Messages []MessageInfo    `json:"m"`
	Folders  []FolderResponse `json:"folder"`
	Tags     []TagResponse    `json:"tag"`
	Mailbox  []MailboxInfo    `json:"mbx"`
}
