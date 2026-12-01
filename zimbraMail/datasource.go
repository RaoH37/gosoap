package zimbraMail

import (
	"encoding/json"
	"fmt"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// DataSource is an external account (IMAP, POP3, CalDAV...) whose data is
// imported into the mailbox.
type DataSource struct {
	// Type is set by GetDataSourcesResponseContent.All; it is not sent.
	Type DataSourceType `json:"-"`

	ID   string `json:"id"`
	Name string `json:"name"`
	// FolderID is the folder the data is imported into.
	FolderID   string             `json:"l"`
	IsEnabled  zimbraCommon.ZBool `json:"isEnabled"`
	ImportOnly zimbraCommon.ZBool `json:"importOnly"`

	Host string                  `json:"host"`
	Port zimbraCommon.FlexString `json:"port"`
	// ConnectionType is "cleartext", "ssl", "tls" or "tls_is_available".
	ConnectionType  string                  `json:"connectionType"`
	Username        string                  `json:"username"`
	PollingInterval zimbraCommon.FlexString `json:"pollingInterval"`
	LeaveOnServer   zimbraCommon.ZBool      `json:"leaveOnServer"`

	EmailAddress              string             `json:"emailAddress"`
	UseAddressForForwardReply zimbraCommon.ZBool `json:"useAddressForForwardReply"`
	DefaultSignature          string             `json:"defaultSignature"`
	ForwardReplySignature     string             `json:"forwardReplySignature"`
	FromDisplay               string             `json:"fromDisplay"`
	ReplyToAddress            string             `json:"replyToAddress"`
	ReplyToDisplay            string             `json:"replyToDisplay"`
	ImportClass               string             `json:"importClass"`

	SMTPEnabled        zimbraCommon.ZBool      `json:"smtpEnabled"`
	SMTPHost           string                  `json:"smtpHost"`
	SMTPPort           zimbraCommon.FlexString `json:"smtpPort"`
	SMTPConnectionType string                  `json:"smtpConnectionType"`
	SMTPAuthRequired   zimbraCommon.ZBool      `json:"smtpAuthRequired"`
	SMTPUsername       string                  `json:"smtpUsername"`

	// FailingSince is the time of the first failure, in seconds since the epoch.
	FailingSince zimbraCommon.FlexString  `json:"failingSince"`
	LastError    zimbraCommon.TextContent `json:"lastError"`
	// Attributes holds the extra properties of the data source.
	Attributes []zimbraCommon.ContentString `json:"a"`
}

// DataSourceRef identifies a data source by type and id.
type DataSourceRef struct {
	Type DataSourceType
	ID   string
}

type GetDataSourcesRequest struct {
	Content zimbraCommon.UrnRequestContent `json:"GetDataSourcesRequest"`
}

type GetDataSourcesResponse struct {
	Content GetDataSourcesResponseContent `json:"GetDataSourcesResponse"`
}

// GetDataSourcesResponseContent lists the data sources by type.
type GetDataSourcesResponseContent struct {
	IMAP    []DataSource `json:"imap"`
	POP3    []DataSource `json:"pop3"`
	CalDAV  []DataSource `json:"caldav"`
	YAB     []DataSource `json:"yab"`
	RSS     []DataSource `json:"rss"`
	GAL     []DataSource `json:"gal"`
	Cal     []DataSource `json:"cal"`
	Unknown []DataSource `json:"unknown"`
}

// All returns the data sources of every type, with their Type set.
func (c GetDataSourcesResponseContent) All() []DataSource {
	var all []DataSource

	for _, group := range []struct {
		t       DataSourceType
		sources []DataSource
	}{
		{DataSourceIMAP, c.IMAP}, {DataSourcePOP3, c.POP3}, {DataSourceCalDAV, c.CalDAV},
		{DataSourceYAB, c.YAB}, {DataSourceRSS, c.RSS}, {DataSourceGAL, c.GAL},
		{DataSourceCal, c.Cal}, {DataSourceUnknown, c.Unknown},
	} {
		for _, ds := range group.sources {
			ds.Type = group.t
			all = append(all, ds)
		}
	}

	return all
}

type ModifyDataSourceRequest struct {
	Content ModifyDataSourceRequestContent `json:"ModifyDataSourceRequest"`
}

// ModifyDataSourceRequestContent is sent as {"_jsns": ..., "<type>": {"id":
// ..., <attrs>}}.
type ModifyDataSourceRequestContent struct {
	Urn  string
	Type DataSourceType
	ID   string
	// Attrs maps attribute names (host, port, isEnabled, pollingInterval...)
	// to their new values.
	Attrs map[string]any
}

func (c ModifyDataSourceRequestContent) MarshalJSON() ([]byte, error) {
	if c.Type == "" {
		return nil, fmt.Errorf("ModifyDataSourceRequest: data source type is required")
	}

	element := make(map[string]any, len(c.Attrs)+1)
	for k, v := range c.Attrs {
		element[k] = v
	}
	element["id"] = c.ID

	return json.Marshal(map[string]any{"_jsns": c.Urn, string(c.Type): element})
}

type ModifyDataSourceResponse struct {
	Content struct{} `json:"ModifyDataSourceResponse"`
}

type DeleteDataSourceRequest struct {
	Content DeleteDataSourceRequestContent `json:"DeleteDataSourceRequest"`
}

// DeleteDataSourceRequestContent is sent as {"_jsns": ..., "<type>":
// [{"id": ...}, ...]}.
type DeleteDataSourceRequestContent struct {
	Urn     string
	Sources []DataSourceRef
}

func (c DeleteDataSourceRequestContent) MarshalJSON() ([]byte, error) {
	if len(c.Sources) == 0 {
		return nil, fmt.Errorf("DeleteDataSourceRequest: no data source to delete")
	}

	content := map[string]any{"_jsns": c.Urn}

	for _, ref := range c.Sources {
		if ref.Type == "" {
			return nil, fmt.Errorf("DeleteDataSourceRequest: data source type is required for id %q", ref.ID)
		}

		list, _ := content[string(ref.Type)].([]map[string]string)
		content[string(ref.Type)] = append(list, map[string]string{"id": ref.ID})
	}

	return json.Marshal(content)
}

type DeleteDataSourceResponse struct {
	Content struct{} `json:"DeleteDataSourceResponse"`
}
