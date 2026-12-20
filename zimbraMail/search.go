package zimbraMail

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// Search types (types attribute of SearchRequest).
const (
	SearchTypeMessage      = "message"
	SearchTypeConversation = "conversation"
	SearchTypeContact      = "contact"
	SearchTypeAppointment  = "appointment"
	SearchTypeTask         = "task"
	SearchTypeDocument     = "document"
	SearchTypeWiki         = "wiki"
)

// Sort orders (sortBy attribute of SearchRequest).
const (
	SortByNone          = "none"
	SortByDateAsc       = "dateAsc"
	SortByDateDesc      = "dateDesc"
	SortBySubjectAsc    = "subjAsc"
	SortBySubjectDesc   = "subjDesc"
	SortByNameAsc       = "nameAsc"
	SortByNameDesc      = "nameDesc"
	SortByRecipientAsc  = "rcptAsc"
	SortByRecipientDesc = "rcptDesc"
	SortBySizeAsc       = "sizeAsc"
	SortBySizeDesc      = "sizeDesc"
)

// Result modes (resultMode attribute of SearchRequest).
const (
	// ResultModeNormal returns the full items.
	ResultModeNormal = "NORMAL"
	// ResultModeIDs returns only the item ids, in SearchResponse hits.
	ResultModeIDs = "IDS"
	// ResultModeModseq returns the full items, with their modified sequence
	// (MessageInfo.ModifiedSequence) and tag ids (MessageInfo.Tags).
	ResultModeModseq = "MODSEQ"
)

// Recipient modes (recip attribute of SearchRequest): which addresses are
// returned for messages.
const (
	RecipSender     = "0"
	RecipRecipients = "1"
	// RecipBoth returns the sender for received messages and the recipients
	// for sent messages.
	RecipBoth = "2"
)

// Fetch values (fetch attribute of SearchRequest): which message hits are
// expanded, that is returned with their MIME parts and requested headers.
// A comma-separated list of item ids can also be given, to expand only
// these hits.
const (
	FetchNone   = "none"
	FetchFirst  = "first"
	FetchHits   = "hits"
	FetchAll    = "all"
	FetchUnread = "unread"
	// FetchUnreadFirst expands the unread hits, or the first one when none
	// is unread.
	FetchUnreadFirst = "unread-first"
)

type SearchRequest struct {
	Content SearchRequestContent `json:"SearchRequest"`
}

type SearchRequestContent struct {
	Urn string `json:"_jsns"`
	// Types is a comma-separated list of SearchType* values.
	Types  string `json:"types"`
	Offset int    `json:"offset,omitzero"`
	Limit  int    `json:"limit,omitzero"`
	// SortBy is one of the SortBy* values.
	SortBy string `json:"sortBy,omitempty"`
	// ResultMode is ResultModeNormal or ResultModeIDs.
	ResultMode string `json:"resultMode,omitempty"`
	// CalExpandInstStart and CalExpandInstEnd (milliseconds since the epoch)
	// expand the instances of recurring appointments and tasks in this range.
	CalExpandInstStart int64  `json:"calExpandInstStart,omitzero"`
	CalExpandInstEnd   int64  `json:"calExpandInstEnd,omitzero"`
	Query              string `json:"query,omitempty"`
	Locale             string `json:"locale,omitempty"`
	// Headers requests additional message headers by name, e.g.
	// "messageIdHeader" for the Message-ID.
	Headers []AttributeName `json:"header,omitempty"`
	// Recip is one of the Recip* values.
	Recip string `json:"recip,omitempty"`
	// Fetch is one of the Fetch* values, or item ids. Requested Headers
	// are only returned for the expanded hits.
	Fetch string `json:"fetch,omitempty"`
	// MaxInlinedLength truncates the body content of the expanded hits to
	// this many bytes.
	MaxInlinedLength int `json:"max,omitzero"`
}

// InFolderQuery returns a search query matching the items of any of the
// folders folderIDs (subfolders excluded), e.g. `inid:"2" OR inid:"5"`.
func InFolderQuery(folderIDs ...string) string {
	parts := make([]string, len(folderIDs))
	for i, id := range folderIDs {
		parts[i] = fmt.Sprintf("inid:%q", id)
	}

	return strings.Join(parts, " OR ")
}

// ModifiedSinceQuery returns a search query matching the items whose
// modified sequence is greater than modseq, e.g. "modseq:>12345": the items
// created, moved in, or whose flags, tags or read state changed since then.
// Items that left the folders searched, or were deleted, are not returned;
// compare the item ids (ResultModeIDs) to detect them.
//
// Combine it with InFolderQuery, in parentheses when several folders are
// given:
//
//	query := "(" + InFolderQuery("2", "5") + ") " + ModifiedSinceQuery(modseq)
//
// Use ResultModeModseq to get the modified sequence of each message, and
// FolderResponse.ImapModSeq as the next value of modseq.
func ModifiedSinceQuery(modseq int) string {
	return fmt.Sprintf("modseq:>%d", modseq)
}

type SearchResponse struct {
	Content SearchResponseContent `json:"SearchResponse"`
}

type SearchResponseContent struct {
	SortBy string `json:"sortBy"`
	Offset int    `json:"offset,omitzero"`
	// More is true when there are more results after this page.
	More zimbraCommon.ZBool `json:"more"`
	// Hits holds the results in ResultModeIDs.
	Hits         []SearchHit       `json:"hit"`
	Messages     []MessageInfo     `json:"m"`
	Appointments []CalendarItemHit `json:"appt"`
	Tasks        []CalendarItemHit `json:"task"`
	Documents    []DocumentHit     `json:"doc"`
}

// IDs returns the ids of the hits, in ResultModeIDs.
func (c SearchResponseContent) IDs() []string {
	ids := make([]string, len(c.Hits))
	for i, hit := range c.Hits {
		ids[i] = hit.ID
	}

	return ids
}

// SearchHit is a result of a search in ResultModeIDs.
type SearchHit struct {
	ID string `json:"id"`
	// SortField is the value the results are sorted on.
	SortField string `json:"sf,omitempty"`
}

// CalendarOrganizer is the organizer of an appointment or a task.
type CalendarOrganizer struct {
	Address  string `json:"a"`
	Personal string `json:"d,omitempty"`
	SentBy   string `json:"sentBy,omitempty"`
	URL      string `json:"url,omitempty"`
}

// CalendarInstance is an instance of an appointment or a task.
type CalendarInstance struct {
	// Start is the start time in milliseconds since the epoch.
	Start int64 `json:"s"`
	// Duration in milliseconds, when it differs from the item's duration.
	Duration     int64              `json:"dur,omitempty"`
	AllDay       zimbraCommon.ZBool `json:"allDay,omitempty"`
	TZOffset     int64              `json:"tzo,omitempty"`
	RecurrenceID string             `json:"ridZ,omitempty"`
	// Exception is true for an exception instance.
	Exception zimbraCommon.ZBool `json:"ex,omitempty"`
}

// CalendarItemHit is an appointment or a task returned by SearchRequest.
type CalendarItemHit struct {
	ID       string `json:"id"`
	UID      string `json:"uid"`
	FolderID string `json:"l"`
	Flags    string `json:"f"`
	TagNames string `json:"tn"`
	Tags     string `json:"t"`
	Size     int64  `json:"s"`
	// Date is in milliseconds since the epoch.
	Date             int64                    `json:"d"`
	Revision         int                      `json:"rev"`
	ModifiedDate     int64                    `json:"md"`
	ModifiedSequence int                      `json:"ms"`
	Name             string                   `json:"name"`
	Location         string                   `json:"loc"`
	Fragment         zimbraCommon.TextContent `json:"fr"`
	InviteID         string                   `json:"invId"`
	ComponentNum     int                      `json:"compNum"`
	AllDay           zimbraCommon.ZBool       `json:"allDay"`
	// Duration in milliseconds.
	Duration    int64              `json:"dur"`
	Instances   []CalendarInstance `json:"inst"`
	Organizer   *CalendarOrganizer `json:"or"`
	IsOrganizer zimbraCommon.ZBool `json:"isOrg"`
	// Status is e.g. CONF, TENT, CANC (appointments) or NEED, INPR, COMP
	// (tasks).
	Status string `json:"status"`
	// Class is PUB, PRI or CON.
	Class string `json:"class"`
	// ParticipationStatus is the participation of the user (AC, DE, TE...).
	ParticipationStatus string                  `json:"ptst"`
	Transparency        string                  `json:"transp"`
	FreeBusy            string                  `json:"fb"`
	FreeBusyActual      string                  `json:"fba"`
	Alarm               zimbraCommon.ZBool      `json:"alarm"`
	Priority            zimbraCommon.FlexString `json:"priority"`
	PercentComplete     zimbraCommon.FlexString `json:"percentComplete"`
	ContentMatched      zimbraCommon.ZBool      `json:"cm"`
	SortField           string                  `json:"sf"`
}

// DocumentHit is a document (Briefcase file) returned by SearchRequest.
type DocumentHit struct {
	ID   string `json:"id"`
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Size int64  `json:"s"`
	// Date is in milliseconds since the epoch.
	Date             int64  `json:"d"`
	FolderID         string `json:"l"`
	FolderUUID       string `json:"luuid"`
	ModifiedSequence int    `json:"ms"`
	MetadataVersion  int    `json:"mdver"`
	ModifiedDate     int64  `json:"md"`
	Revision         int    `json:"rev"`
	Flags            string `json:"f"`
	TagNames         string `json:"tn"`
	Tags             string `json:"t"`
	// Metadata holds the custom metadata sections, undecoded.
	Metadata           []json.RawMessage  `json:"meta"`
	ContentType        string             `json:"ct"`
	Description        string             `json:"desc"`
	DescriptionEnabled zimbraCommon.ZBool `json:"descEnabled"`
	Version            int                `json:"ver"`
	LastEditedBy       string             `json:"leb"`
	Creator            string             `json:"cr"`
	// CreatedDate is in milliseconds since the epoch.
	CreatedDate    int64                    `json:"cd"`
	ACL            *AclNode                 `json:"acl"`
	LockOwnerID    string                   `json:"loid"`
	LockOwnerEmail string                   `json:"loe"`
	LockTimestamp  int64                    `json:"lt"`
	Fragment       zimbraCommon.TextContent `json:"fr"`
	SortField      string                   `json:"sf"`
}

// NewSearchRequest searches the items of the given types (comma-separated
// SearchType* values) matching query. Other parameters can be set on the
// returned request.
func NewSearchRequest(types string, offset int, limit int, query string) (*SearchRequest, SearchResponse) {
	return &SearchRequest{
		Content: SearchRequestContent{
			Urn:    Urn,
			Types:  types,
			Offset: offset,
			Limit:  limit,
			Query:  query,
		},
	}, SearchResponse{}
}
