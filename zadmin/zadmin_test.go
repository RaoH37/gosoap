package zadmin_test

import (
	"errors"
	"math/rand"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/RaoH37/gosoap/v2/zadmin"
	"github.com/RaoH37/gosoap/v2/zimbraAdmin"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

const prefix = "unittest."

const defaultLetters = "abcdefghijklmnopqrstuvwxyz0123456789"

var (
	adminOnce sync.Once
	admin     *zadmin.ZAdmin
	adminErr  error
)

// env returns the value of an environment variable, or skips the test when it is not set.
func env(t *testing.T, name string) string {
	t.Helper()

	value := os.Getenv(name)

	if value == "" {
		t.Skipf("%s is not set", name)
	}

	return value
}

func randString(n int) string {
	letters := os.Getenv("GOSOAP_LETTERS")

	if letters == "" {
		letters = defaultLetters
	}

	b := make([]byte, n)

	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

// newTestAdmin returns an authenticated client shared by all the tests.
func newTestAdmin(t *testing.T) *zadmin.ZAdmin {
	t.Helper()

	url := env(t, "GOSOAP_URL")
	token := os.Getenv("GOSOAP_TOKEN")

	if token == "" {
		env(t, "GOSOAP_LOGIN")
		env(t, "GOSOAP_PWD")
	}

	adminOnce.Do(func() {
		zcs := zadmin.NewZAdmin(
			url,
			os.Getenv("GOSOAP_LOGIN"),
			os.Getenv("GOSOAP_PWD"),
			zadmin.WithInsecureMode(),
			//zadmin.WithDebugMode(),
		)

		if token == "" {
			resp, err := zcs.AuthRequest()

			if err != nil {
				adminErr = err
				return
			}

			if len(resp.Content.TOKEN) == 0 {
				adminErr = errors.New("AuthResponse has no token")
				return
			}

			token = resp.Content.TOKEN[0].Content
		}

		zcs.SetToken(token)
		admin = zcs
	})

	if adminErr != nil {
		t.Fatalf("auth: %v", adminErr)
	}

	return admin
}

// cleanup runs fn at the end of the test and reports its error.
func cleanup(t *testing.T, what string, fn func() error) {
	t.Helper()

	t.Cleanup(func() {
		if err := fn(); err != nil {
			t.Errorf("cleanup %s: %v", what, err)
		}
	})
}

// first returns the only object of a response, checking its id and its name.
func first(t *testing.T, objs []zimbraAdmin.GenericResponse, name string) zimbraAdmin.GenericResponse {
	t.Helper()

	if len(objs) != 1 {
		t.Fatalf("expected 1 object in response, got %d", len(objs))
	}

	if objs[0].ID == "" {
		t.Fatalf("object %q has no id", objs[0].Name)
	}

	if name != "" && !strings.EqualFold(objs[0].Name, name) {
		t.Errorf("expected name %q, got %q", name, objs[0].Name)
	}

	return objs[0]
}

func attrValues(attrs []zimbraCommon.AttrNode, name string) []string {
	var values []string

	for _, attr := range attrs {
		if attr.Name == name {
			values = append(values, attr.Value)
		}
	}

	return values
}

func expectAttr(t *testing.T, attrs []zimbraCommon.AttrNode, name string, value string) {
	t.Helper()

	for _, v := range attrValues(attrs, name) {
		if strings.EqualFold(v, value) {
			return
		}
	}

	t.Errorf("expected %s to contain %q, got %v", name, value, attrValues(attrs, name))
}

func createAccount(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	name := prefix + randString(10) + "@" + env(t, "GOSOAP_DOMAIN_NAME")

	attrs := zimbraCommon.AttrsNode{
		zimbraCommon.AttrNode{
			Name:  "sn",
			Value: "Désécot",
		},
		zimbraCommon.AttrNode{
			Name:  "givenName",
			Value: "Maxime",
		},
	}

	resp, err := zcs.CreateAccountRequest(name, randString(10), attrs)

	if err != nil {
		t.Fatalf("%v", err)
	}

	return first(t, resp.Content.Account, name)
}

func createCalendarResource(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	name := prefix + randString(10) + "@" + env(t, "GOSOAP_DOMAIN_NAME")

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"displayName":      "resource test",
		"zimbraCalResType": zadmin.Equipment,
	})

	resp, err := zcs.CreateCalendarResourceRequest(name, randString(10), attrs)

	if err != nil {
		t.Fatalf("%v", err)
	}

	return first(t, resp.Content.Calresource, name)
}

func createCos(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	name := prefix + randString(10)

	resp, err := zcs.CreateCosRequest(name, zimbraCommon.AttrsNode{})

	if err != nil {
		t.Fatalf("%v", err)
	}

	return first(t, resp.Content.Cos, name)
}

func createDistributionList(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	name := prefix + randString(10) + "@" + env(t, "GOSOAP_DOMAIN_NAME")

	resp, err := zcs.CreateDistributionListRequest(name, false, zimbraCommon.AttrsNode{})

	if err != nil {
		t.Fatalf("%v", err)
	}

	return first(t, resp.Content.Dl, name)
}

func createDomain(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	name := prefix + randString(10) + ".com"

	resp, err := zcs.CreateDomainRequest(name, zimbraCommon.AttrsNode{})

	if err != nil {
		t.Fatalf("%v", err)
	}

	return first(t, resp.Content.Domain, name)
}

func tempAccount(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	account := createAccount(t, zcs)
	cleanup(t, "account", func() error { return zcs.DeleteAccountRequest(account.ID) })

	return account
}

func tempCalendarResource(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	resource := createCalendarResource(t, zcs)
	cleanup(t, "calendar resource", func() error { return zcs.DeleteCalendarResourceRequest(resource.ID) })

	return resource
}

func tempCos(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	cos := createCos(t, zcs)
	cleanup(t, "cos", func() error { return zcs.DeleteCosRequest(cos.ID) })

	return cos
}

func tempDistributionList(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	dl := createDistributionList(t, zcs)
	cleanup(t, "distribution list", func() error { return zcs.DeleteDistributionListRequest(dl.ID, false) })

	return dl
}

func tempDomain(t *testing.T, zcs *zadmin.ZAdmin) zimbraAdmin.GenericResponse {
	t.Helper()

	domain := createDomain(t, zcs)
	cleanup(t, "domain", func() error { return zcs.DeleteDomainRequest(domain.ID) })

	return domain
}

func TestAddAccountAliasRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := tempAccount(t, zcs)

	newAlias := prefix + randString(6) + "_" + account.Name

	if err := zcs.AddAccountAliasRequest(account.ID, newAlias); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetAccountRequest(account.ID, "", zimbraCommon.StringList{"zimbraMailAlias"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Account, "").Attrs, "zimbraMailAlias", newAlias)
}

func TestAddDistributionListAliasRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	dl := tempDistributionList(t, zcs)

	newAlias := prefix + randString(6) + "_" + dl.Name

	if err := zcs.AddDistributionListAliasRequest(dl.ID, newAlias); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetDistributionListRequest(dl.ID, "", zimbraCommon.StringList{"zimbraMailAlias"})

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Dl, "").Attrs, "zimbraMailAlias", newAlias)
}

func TestAddDistributionListMemberRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	dl := tempDistributionList(t, zcs)

	domainName := env(t, "GOSOAP_DOMAIN_NAME")

	newMembers := make([]string, 5)

	for i := range newMembers {
		newMembers[i] = prefix + randString(6) + "@" + domainName
	}

	if err := zcs.AddDistributionListMemberRequest(dl.ID, newMembers); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestCheckRightRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	accountName := env(t, "GOSOAP_ACCOUNT_NAME")
	grantee := zimbraAdmin.RightGrantee{Type: zimbraAdmin.RightGranteeUser, By: zimbraCommon.NAME, Value: accountName}

	resp, err := zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetAccount, By: zimbraCommon.NAME, Value: accountName},
		grantee,
		zimbraAdmin.RightSendAs,
	)

	if err != nil {
		t.Fatalf("account target: %v", err)
	}

	t.Logf("sendAs on %s: allow=%v via=%+v", accountName, resp.Content.Allow, resp.Content.Via)

	dlName := env(t, "GOSOAP_DL_NAME")

	resp, err = zcs.CheckRightRequest(
		zimbraAdmin.RightTarget{Type: zimbraAdmin.RightTargetDistributionList, By: zimbraCommon.NAME, Value: dlName},
		grantee,
		zimbraAdmin.RightSendAsDistList,
	)

	if err != nil {
		t.Fatalf("distribution list target: %v", err)
	}

	t.Logf("sendAsDistList on %s: allow=%v via=%+v", dlName, resp.Content.Allow, resp.Content.Via)
}

func TestCopyCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	newCosName := prefix + randString(6)

	if _, err := zcs.CopyCosRequest("", "default", newCosName); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetCosRequest("", newCosName, zimbraCommon.StringList{"description"})

	if err != nil {
		t.Fatalf("copied cos not found: %v", err)
	}

	cos := first(t, resp.Content.Cos, newCosName)

	cleanup(t, "cos", func() error { return zcs.DeleteCosRequest(cos.ID) })
}

func TestCreateAccountRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := tempAccount(t, zcs)

	expectAttr(t, account.Attrs, "sn", "Désécot")
	expectAttr(t, account.Attrs, "givenName", "Maxime")
}

func TestCreateCalendarResourceRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	resource := tempCalendarResource(t, zcs)

	expectAttr(t, resource.Attrs, "displayName", "resource test")
	expectAttr(t, resource.Attrs, "zimbraCalResType", zadmin.Equipment)
}

func TestCreateCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	tempCos(t, zcs)
}

func TestCreateDistributionListRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	tempDistributionList(t, zcs)
}

func TestCreateDomainRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	tempDomain(t, zcs)
}

func TestDelegateAuthRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.DelegateAuthRequest("", env(t, "GOSOAP_ACCOUNT_NAME"))

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.TOKEN) == 0 || resp.Content.TOKEN[0].Content == "" {
		t.Fatalf("DelegateAuthResponse has no token")
	}
}

func TestDeleteAccountRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := createAccount(t, zcs)

	if err := zcs.DeleteAccountRequest(account.ID); err != nil {
		t.Fatalf("%v", err)
	}

	if _, err := zcs.GetAccountRequest(account.ID, "", nil, false); err == nil {
		t.Errorf("account %s still exists", account.ID)
	}
}

func TestDeleteCalendarResourceRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	resource := createCalendarResource(t, zcs)

	if err := zcs.DeleteCalendarResourceRequest(resource.ID); err != nil {
		t.Fatalf("%v", err)
	}

	if _, err := zcs.GetCalendarResourceRequest(resource.ID, "", nil, false); err == nil {
		t.Errorf("calendar resource %s still exists", resource.ID)
	}
}

func TestDeleteCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	cos := createCos(t, zcs)

	if err := zcs.DeleteCosRequest(cos.ID); err != nil {
		t.Fatalf("%v", err)
	}

	if _, err := zcs.GetCosRequest(cos.ID, "", nil); err == nil {
		t.Errorf("cos %s still exists", cos.ID)
	}
}

func TestDeleteDistributionListRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	dl := createDistributionList(t, zcs)

	if err := zcs.DeleteDistributionListRequest(dl.ID, false); err != nil {
		t.Fatalf("%v", err)
	}

	if _, err := zcs.GetDistributionListRequest(dl.ID, "", nil); err == nil {
		t.Errorf("distribution list %s still exists", dl.ID)
	}
}

func TestDeleteDomainRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	domain := createDomain(t, zcs)

	if err := zcs.DeleteDomainRequest(domain.ID); err != nil {
		t.Fatalf("%v", err)
	}

	if _, err := zcs.GetDomainRequest(domain.ID, "", nil, false); err == nil {
		t.Errorf("domain %s still exists", domain.ID)
	}
}

func TestGetAllServersRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetAllServersRequest("")

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.Servers) == 0 {
		t.Fatalf("GetAllServersRequest is empty !")
	}

	for _, server := range resp.Content.Servers {
		t.Logf("%s (%s)", server.Name, server.ID)
	}
}

func TestGetAccountRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetAccountRequest("", env(t, "GOSOAP_ACCOUNT_NAME"), zimbraCommon.StringList{}, true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.Account, "").Name)
}

func TestGetCalendarResourceRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetCalendarResourceRequest("", env(t, "GOSOAP_RES_NAME"), zimbraCommon.StringList{}, true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.CalResource, "").Name)
}

func TestGetDistributionListRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetDistributionListRequest("", env(t, "GOSOAP_DL_NAME"), zimbraCommon.StringList{})

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.Dl, "").Name)
}

func TestGetCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	attrs := zimbraCommon.StringList{
		"zimbraMailHostPool",
	}

	resp, err := zcs.GetCosRequest("", "default", attrs)

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.Cos, "default"))
}

func TestGetDomainRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetDomainRequest("", env(t, "GOSOAP_DOMAIN_NAME"), zimbraCommon.StringList{}, true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.Domains, "").Name)
}

func TestGetQuotaUsageRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetQuotaUsageRequest("", "", true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	for _, account := range resp.Content.Account {
		t.Logf("%v", account.Name)
	}
}

func TestGetServerRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetServerRequest("", env(t, "GOSOAP_SERVER_NAME"), zimbraCommon.StringList{}, true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	t.Logf("%v", first(t, resp.Content.Server, "").Name)
}

func TestModifyAccountRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := tempAccount(t, zcs)

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"displayName": "modified",
		"sn":          "modified",
		"givenName":   "modified",
		"description": "modified",
	})

	if err := zcs.ModifyAccountRequest(account.ID, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetAccountRequest(account.ID, "", zimbraCommon.StringList{"displayName", "sn", "givenName", "description"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	modified := first(t, resp.Content.Account, "")

	for _, attr := range attrs {
		expectAttr(t, modified.Attrs, attr.Name, attr.Value)
	}
}

func TestModifyCalendarResourceRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	resource := tempCalendarResource(t, zcs)

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"displayName": "modified",
	})

	if err := zcs.ModifyCalendarResourceRequest(resource.ID, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetCalendarResourceRequest(resource.ID, "", zimbraCommon.StringList{"displayName"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.CalResource, "").Attrs, "displayName", "modified")
}

func TestModifyCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	cos := tempCos(t, zcs)

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"description": "modified",
	})

	if err := zcs.ModifyCosRequest(cos.ID, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetCosRequest(cos.ID, "", zimbraCommon.StringList{"description"})

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Cos, "").Attrs, "description", "modified")
}

func TestModifyDistributionListRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	dl := tempDistributionList(t, zcs)

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"displayName": "modified",
	})

	if err := zcs.ModifyDistributionListRequest(dl.ID, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetDistributionListRequest(dl.ID, "", zimbraCommon.StringList{"displayName"})

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Dl, "").Attrs, "displayName", "modified")
}

func TestModifyDomainRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	domain := tempDomain(t, zcs)

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"description": "modified",
	})

	if err := zcs.ModifyDomainRequest(domain.ID, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetDomainRequest(domain.ID, "", zimbraCommon.StringList{"description"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Domains, "").Attrs, "description", "modified")
}

func TestModifyServerRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	serverId := env(t, "GOSOAP_SERVER_ID")

	resp, err := zcs.GetServerRequest(serverId, "", zimbraCommon.StringList{"description"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	// The server is not created by the test: its description is restored at the end
	restore := zimbraCommon.AttrsNode{}

	for _, value := range attrValues(first(t, resp.Content.Server, "").Attrs, "description") {
		restore = append(restore, zimbraCommon.AttrNode{Name: "description", Value: value})
	}

	if len(restore) == 0 {
		restore = append(restore, zimbraCommon.AttrNode{Name: "description", Value: ""})
	}

	cleanup(t, "server description", func() error { return zcs.ModifyServerRequest(serverId, restore) })

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{
		"description": "modified",
	})

	if err := zcs.ModifyServerRequest(serverId, attrs); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err = zcs.GetServerRequest(serverId, "", zimbraCommon.StringList{"description"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	expectAttr(t, first(t, resp.Content.Server, "").Attrs, "description", "modified")
}

func TestNoOpRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	if err := zcs.NoOpRequest(); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestRenameAccountRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := tempAccount(t, zcs)

	newAccountName := prefix + randString(10) + "@" + env(t, "GOSOAP_DOMAIN_NAME")

	if err := zcs.RenameAccountRequest(account.ID, newAccountName); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetAccountRequest(account.ID, "", zimbraCommon.StringList{"mail"}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	first(t, resp.Content.Account, newAccountName)
}

func TestRenameCosRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	cos := tempCos(t, zcs)

	newCosName := prefix + randString(10)

	if err := zcs.RenameCosRequest(cos.ID, newCosName); err != nil {
		t.Fatalf("%v", err)
	}

	resp, err := zcs.GetCosRequest(cos.ID, "", zimbraCommon.StringList{"description"})

	if err != nil {
		t.Fatalf("%v", err)
	}

	first(t, resp.Content.Cos, newCosName)
}

func TestSearchDirectoryRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	types := zimbraAdmin.SearchTypeList{
		zimbraAdmin.SearchTypeAccounts,
	}

	resp, err := zcs.SearchDirectoryRequest("", 1_000_000, 100, 0, "", true, true, "mail", types, true, zimbraCommon.StringList{}, false)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if len(resp.Content.Accounts) == 0 {
		t.Fatalf("SearchDirectoryRequest is empty !")
	}

	if len(resp.Content.Accounts) > 100 {
		t.Errorf("expected at most 100 accounts, got %d", len(resp.Content.Accounts))
	}

	for _, account := range resp.Content.Accounts {
		t.Logf("%v", account.Name)
	}
}

func TestSearchDirectoryRequestCount(t *testing.T) {
	zcs := newTestAdmin(t)

	types := zimbraAdmin.SearchTypeList{
		zimbraAdmin.SearchTypeAccounts,
	}

	resp, err := zcs.SearchDirectoryRequest("", 1_000_000, 1, 0, "", true, true, "mail", types, true, zimbraCommon.StringList{}, true)

	if err != nil {
		t.Fatalf("%v", err)
	}

	if resp.Content.Count == 0 {
		t.Fatalf("SearchDirectoryRequest count is 0 !")
	}

	t.Logf("%v", resp.Content.Count)
}

func TestSetPasswordRequest(t *testing.T) {
	zcs := newTestAdmin(t)
	account := tempAccount(t, zcs)

	if err := zcs.SetPasswordRequest(account.ID, randString(12)); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestGetAllMailboxesRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetAllMailboxesRequest(env(t, "GOSOAP_SERVER_ID"))

	if err != nil {
		t.Fatalf("%v", err)
	}

	for _, mbox := range resp.Content.Mbox {
		t.Logf("%v", mbox)
	}
}

func TestCountObjectsRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.CountObjectsRequest(zimbraAdmin.CountObjectsDomain)
	if err != nil {
		t.Fatalf("%v", err)
	}

	if resp.Content.Num < 1 {
		t.Errorf("expected at least 1 domain, got %d", resp.Content.Num)
	}

	t.Logf("%d domains", resp.Content.Num)
}

func TestGetVersionInfoRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetVersionInfoRequest()
	if err != nil {
		t.Fatalf("%v", err)
	}

	info := only(t, resp.Content.Info, "info")

	if info.Version == "" || info.MajorVersion == "" {
		t.Errorf("incomplete version info: %+v", info)
	}

	t.Logf("%s (%s)", info.Version, info.Platform)
}

// testAccountID returns the zimbraId of GOSOAP_ACCOUNT_NAME.
func testAccountID(t *testing.T, zcs *zadmin.ZAdmin) string {
	t.Helper()

	resp, err := zcs.GetAccountRequest("", env(t, "GOSOAP_ACCOUNT_NAME"), zimbraCommon.StringList{"zimbraId"}, false)
	if err != nil {
		t.Fatalf("GetAccountRequest: %v", err)
	}

	return first(t, resp.Content.Account, "").ID
}

func TestGetMailboxRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetMailboxRequest(testAccountID(t, zcs))
	if err != nil {
		t.Fatalf("%v", err)
	}

	mbox := only(t, resp.Content.Mbox, "mbox")

	if mbox.MailboxID == 0 {
		t.Errorf("mailbox id is 0")
	}

	t.Logf("mailbox %d, %d bytes", mbox.MailboxID, mbox.Size)
}

func TestFlushCacheRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	entry := zimbraCommon.NewByNode(zimbraCommon.ID, testAccountID(t, zcs))

	if err := zcs.FlushCacheRequest(zimbraAdmin.CacheTypeList{zimbraAdmin.CacheTypeAccount}, false, entry); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestGetAccountMembershipRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetAccountMembershipRequest("", env(t, "GOSOAP_ACCOUNT_NAME"))
	if err != nil {
		t.Fatalf("%v", err)
	}

	for _, dl := range resp.Content.DistributionLists {
		if dl.ID == "" || dl.Name == "" {
			t.Errorf("distribution list without id or name: %+v", dl)
		}

		t.Logf("%s (via %q)", dl.Name, dl.Via)
	}
}

func TestGetDistributionListMembershipRequest(t *testing.T) {
	zcs := newTestAdmin(t)

	resp, err := zcs.GetDistributionListMembershipRequest("", env(t, "GOSOAP_DL_NAME"), 0, 0)
	if err != nil {
		t.Fatalf("%v", err)
	}

	for _, dl := range resp.Content.DistributionLists {
		if dl.ID == "" || dl.Name == "" {
			t.Errorf("distribution list without id or name: %+v", dl)
		}

		t.Logf("%s (via %q)", dl.Name, dl.Via)
	}
}

// only returns the single element of objs, failing the test otherwise.
func only[T any](t *testing.T, objs []T, what string) T {
	t.Helper()

	if len(objs) != 1 {
		t.Fatalf("expected 1 %s in response, got %d", what, len(objs))
	}

	return objs[0]
}
