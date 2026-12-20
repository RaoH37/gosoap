package cstorage

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/RaoH37/gosoap/v2/internal/testutil"
)

func TestWithProxy(t *testing.T) {
	// The fake server plays the proxy: plain HTTP requests are sent to it with
	// the absolute URL of the target.
	proxy := testutil.NewRESTServer(t)
	proxy.Reply(http.MethodGet, basePath+"/accounts/"+accountID, http.StatusOK, accountQuotaJSON)

	proxyURL, err := url.Parse(proxy.URL())
	if err != nil {
		t.Fatal(err)
	}

	client := New("http://mail.invalid:6071", WithProxy(http.ProxyURL(proxyURL)), WithToken("token"))

	if _, err := client.GetAccountQuota(accountID); err != nil {
		t.Fatalf("GetAccountQuota through the proxy: %v", err)
	}
}
