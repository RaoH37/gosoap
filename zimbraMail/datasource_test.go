package zimbraMail_test

import (
	"encoding/json"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

func TestGetDataSourcesResponseAll(t *testing.T) {
	var resp zimbraMail.GetDataSourcesResponse

	err := json.Unmarshal([]byte(`{"GetDataSourcesResponse":{
		"imap":[{"id":"ds-1","name":"Work","l":"300","isEnabled":true,"host":"imap.example.com","port":"993",
			"connectionType":"ssl","pollingInterval":3600,"lastError":{"_content":"auth failed"}}],
		"pop3":[{"id":"ds-2","name":"Old","isEnabled":"0","port":110,"leaveOnServer":"1"}],
		"rss":[{"id":"ds-3","name":"Feed"}]
	}}`), &resp)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	all := resp.Content.All()
	if len(all) != 3 {
		t.Fatalf("All() returned %d data sources, want 3", len(all))
	}

	imap := all[0]
	if imap.Type != zimbraMail.DataSourceIMAP || !bool(imap.IsEnabled) || imap.Port != "993" ||
		imap.PollingInterval != "3600" || imap.LastError != "auth failed" {
		t.Errorf("unexpected imap data source: %+v", imap)
	}

	pop3 := all[1]
	if pop3.Type != zimbraMail.DataSourcePOP3 || bool(pop3.IsEnabled) || pop3.Port != "110" || !bool(pop3.LeaveOnServer) {
		t.Errorf("unexpected pop3 data source: %+v", pop3)
	}

	if all[2].Type != zimbraMail.DataSourceRSS {
		t.Errorf("unexpected rss data source: %+v", all[2])
	}
}

func TestModifyDataSourceRequestJSON(t *testing.T) {
	req, _ := zimbraMail.NewModifyDataSourceRequest(zimbraMail.DataSourceIMAP, "ds-1",
		map[string]any{"isEnabled": false, "pollingInterval": "1h"})

	testutil.AssertJSONEqual(t, marshal(t, req), `{"ModifyDataSourceRequest":{"_jsns":"urn:zimbraMail",`+
		`"imap":{"id":"ds-1","isEnabled":false,"pollingInterval":"1h"}}}`)
}

func TestModifyDataSourceRequestWithoutType(t *testing.T) {
	req, _ := zimbraMail.NewModifyDataSourceRequest("", "ds-1", nil)

	if _, err := json.Marshal(req); err == nil {
		t.Error("a request without a data source type must not be encoded")
	}
}

func TestDeleteDataSourceRequestJSON(t *testing.T) {
	req, _ := zimbraMail.NewDeleteDataSourceRequest(
		zimbraMail.DataSourceRef{Type: zimbraMail.DataSourceIMAP, ID: "ds-1"},
		zimbraMail.DataSourceRef{Type: zimbraMail.DataSourceIMAP, ID: "ds-4"},
		zimbraMail.DataSourceRef{Type: zimbraMail.DataSourcePOP3, ID: "ds-2"})

	testutil.AssertJSONEqual(t, marshal(t, req), `{"DeleteDataSourceRequest":{"_jsns":"urn:zimbraMail",`+
		`"imap":[{"id":"ds-1"},{"id":"ds-4"}],"pop3":[{"id":"ds-2"}]}}`)
}

func TestDeleteDataSourceRequestInvalid(t *testing.T) {
	empty, _ := zimbraMail.NewDeleteDataSourceRequest()
	if _, err := json.Marshal(empty); err == nil {
		t.Error("a request without data source must not be encoded")
	}

	untyped, _ := zimbraMail.NewDeleteDataSourceRequest(zimbraMail.DataSourceRef{ID: "ds-1"})
	if _, err := json.Marshal(untyped); err == nil {
		t.Error("a request with an untyped data source must not be encoded")
	}
}
