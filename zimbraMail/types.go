package zimbraMail

type FolderView string

const (
	FolderViewAll         FolderView = ""
	FolderViewUnknown     FolderView = "unknown"
	FolderViewMessage     FolderView = "message"
	FolderViewAppointment FolderView = "appointment"
	FolderViewContact     FolderView = "contact"
	FolderViewDocument    FolderView = "document"
	FolderViewTask        FolderView = "task"
)

// ItemOperation is the "op" attribute of a mail action. Most operations can
// be negated with a "!" prefix: see ItemOperation.Not.
type ItemOperation string

const (
	ItemOperationCheck               ItemOperation = "check"
	ItemOperationUnCheck             ItemOperation = "!check"
	ItemOperationDisableactivesync   ItemOperation = "disableactivesync"
	ItemOperationUnDisableactivesync ItemOperation = "!disableactivesync"
	ItemOperationGrant               ItemOperation = "grant"
	ItemOperationUnGrant             ItemOperation = "!grant"
	ItemOperationSyncon              ItemOperation = "syncon"
	ItemOperationUnSyncon            ItemOperation = "!syncon"
	ItemOperationAcceptsubsreq       ItemOperation = "acceptSubsReq"
	ItemOperationAddmembers          ItemOperation = "addMembers"
	ItemOperationAddowners           ItemOperation = "addOwners"
	ItemOperationColor               ItemOperation = "color"
	ItemOperationCopy                ItemOperation = "copy"
	ItemOperationDelete              ItemOperation = "delete"
	ItemOperationDumpsterdelete      ItemOperation = "dumpsterdelete"
	ItemOperationEmpty               ItemOperation = "empty"
	ItemOperationFb                  ItemOperation = "fb"
	ItemOperationFlag                ItemOperation = "flag"
	ItemOperationGrantrights         ItemOperation = "grantRights"
	ItemOperationImport              ItemOperation = "import"
	ItemOperationLock                ItemOperation = "lock"
	ItemOperationModify              ItemOperation = "modify"
	ItemOperationMove                ItemOperation = "move"
	ItemOperationMute                ItemOperation = "mute"
	ItemOperationPriority            ItemOperation = "priority"
	ItemOperationRead                ItemOperation = "read"
	ItemOperationRecover             ItemOperation = "recover"
	ItemOperationRejectsubsreq       ItemOperation = "rejectSubsReq"
	ItemOperationRemovemembers       ItemOperation = "removeMembers"
	ItemOperationRemoveowners        ItemOperation = "removeOwners"
	ItemOperationRename              ItemOperation = "rename"
	ItemOperationResetimapuid        ItemOperation = "resetimapuid"
	ItemOperationRetentionpolicy     ItemOperation = "retentionpolicy"
	ItemOperationRevokerights        ItemOperation = "revokeRights"
	ItemOperationRevokeorphangrants  ItemOperation = "revokeorphangrants"
	ItemOperationSetowners           ItemOperation = "setOwners"
	ItemOperationSetrights           ItemOperation = "setRights"
	ItemOperationSpam                ItemOperation = "spam"
	ItemOperationSync                ItemOperation = "sync"
	ItemOperationTag                 ItemOperation = "tag"
	ItemOperationTrash               ItemOperation = "trash"
	ItemOperationUnlock              ItemOperation = "unlock"
	ItemOperationUpdate              ItemOperation = "update"
	ItemOperationUrl                 ItemOperation = "url"
	ItemOperationWebofflinesyncdays  ItemOperation = "webofflinesyncdays"
)

// PolicyType is the type of a retention policy.
type PolicyType string

const (
	PolicyTypeUser   PolicyType = "user"
	PolicyTypeSystem PolicyType = "system"
)

// Grantee types of a folder grant (zimbraCommon.GrantNode.GranteeType).
const (
	FolderGranteeUser      = "usr"
	FolderGranteeGroup     = "grp"
	FolderGranteeDomain    = "dom"
	FolderGranteeCos       = "cos"
	FolderGranteeAuthUsers = "all"
	FolderGranteePublic    = "pub"
	FolderGranteeGuest     = "guest"
	FolderGranteeKey       = "key"
)

// Special grantee ids used to revoke the grants to all authenticated users
// and to the public, which have no real zimbraId.
const (
	GranteeZIDAuthUsers = "00000000-0000-0000-0000-000000000000"
	GranteeZIDPublic    = "99999999-9999-9999-9999-999999999999"
)

// EmailAddressType is the role of an address in a message ("t" attribute).
type EmailAddressType string

const (
	EmailAddressFrom        EmailAddressType = "f"
	EmailAddressTo          EmailAddressType = "t"
	EmailAddressCc          EmailAddressType = "c"
	EmailAddressBcc         EmailAddressType = "b"
	EmailAddressReplyTo     EmailAddressType = "r"
	EmailAddressSender      EmailAddressType = "s"
	EmailAddressReadReceipt EmailAddressType = "n"
)

// MIME types of message parts.
const (
	ContentTypeText        = "text/plain"
	ContentTypeHTML        = "text/html"
	ContentTypeAlternative = "multipart/alternative"
	ContentTypeMixed       = "multipart/mixed"
	ContentTypeCalendar    = "text/calendar"
)

// ContactsFolderID is the id of the default Contacts folder.
const ContactsFolderID = "7"

// Types of contact group members (ContactGroupMember.Type).
const (
	// ContactMemberContact is a contact of a mailbox: its value is the
	// contact id, or "<accountId>:<id>" for a shared contact.
	ContactMemberContact = "C"
	// ContactMemberGAL is a GAL entry: its value is the LDAP DN.
	ContactMemberGAL = "G"
	// ContactMemberInline is a free email address.
	ContactMemberInline = "I"
)

// Operations on contact group members in ModifyContactRequest
// (ContactGroupMember.Op).
const (
	ContactMemberAdd    = "+"
	ContactMemberRemove = "-"
	// ContactMemberReset removes all the members before the others are applied.
	ContactMemberReset = "reset"
)

// CalendarFolderID is the id of the default Calendar folder.
const CalendarFolderID = "10"

// DataSourceType is the type of an external data source, which is also the
// name of its JSON element.
type DataSourceType string

const (
	DataSourceIMAP    DataSourceType = "imap"
	DataSourcePOP3    DataSourceType = "pop3"
	DataSourceCalDAV  DataSourceType = "caldav"
	DataSourceYAB     DataSourceType = "yab"
	DataSourceRSS     DataSourceType = "rss"
	DataSourceGAL     DataSourceType = "gal"
	DataSourceCal     DataSourceType = "cal"
	DataSourceUnknown DataSourceType = "unknown"
)
