package cstorage_test

import (
	"errors"
	"math/rand"
	"os"
	"testing"

	"github.com/RaoH37/gosoap/v2/cstorage"
	"github.com/RaoH37/gosoap/v2/zadmin"
	"github.com/RaoH37/gosoap/v2/zimbraAdmin"
	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// Integration tests: they run against a real Carbonio server and are skipped
// when the environment variables are not set. GOSOAP_STORAGE_URL is the URL
// of the proxy; the admin token (GOSOAP_TOKEN, or GOSOAP_LOGIN and
// GOSOAP_PWD) must belong to a real admin account, not to the zimbra user.

const prefix = "unittest."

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
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"

	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

// newClients returns an authenticated admin SOAP client and a storage client
// sharing its token.
func newClients(t *testing.T) (*zadmin.ZAdmin, *cstorage.Client) {
	t.Helper()

	storageURL := env(t, "GOSOAP_STORAGE_URL")
	url := env(t, "GOSOAP_URL")
	env(t, "GOSOAP_DOMAIN_NAME")

	token := os.Getenv("GOSOAP_TOKEN")
	if token == "" {
		env(t, "GOSOAP_LOGIN")
		env(t, "GOSOAP_PWD")
	}

	admin := zadmin.NewZAdmin(url, os.Getenv("GOSOAP_LOGIN"), os.Getenv("GOSOAP_PWD"), zadmin.WithInsecureMode())

	if token == "" {
		resp, err := admin.AuthRequest()
		if err != nil {
			t.Fatalf("auth: %v", err)
		}

		if len(resp.Content.TOKEN) == 0 {
			t.Fatal("AuthResponse has no token")
		}

		token = resp.Content.TOKEN[0].Content
	}

	admin.SetToken(token)

	return admin, cstorage.New(storageURL, cstorage.WithToken(token), cstorage.WithInsecureMode())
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

func onlyID(t *testing.T, objs []zimbraAdmin.GenericResponse) string {
	t.Helper()

	if len(objs) != 1 || objs[0].ID == "" {
		t.Fatalf("expected 1 object with an id, got %+v", objs)
	}

	return objs[0].ID
}

func expectAccountLimit(t *testing.T, client *cstorage.Client, id string, want cstorage.ComputedLimit) {
	t.Helper()

	quota, err := client.GetAccountQuota(id)
	if err != nil {
		t.Fatalf("GetAccountQuota: %v", err)
	}

	if quota.Total.ComputedLimit != want {
		t.Errorf("account computed limit = %+v, want %+v", quota.Total.ComputedLimit, want)
	}
}

func expectCosLimit(t *testing.T, client *cstorage.Client, id string, want cstorage.ComputedLimit) {
	t.Helper()

	quota, err := client.GetCosQuota(id)
	if err != nil {
		t.Fatalf("GetCosQuota: %v", err)
	}

	if quota.ComputedLimit != want {
		t.Errorf("COS computed limit = %+v, want %+v", quota.ComputedLimit, want)
	}
}

func TestQuota(t *testing.T) {
	admin, client := newClients(t)

	cosResp, err := admin.CreateCosRequest(prefix+randString(10), nil)
	if err != nil {
		t.Fatalf("CreateCosRequest: %v", err)
	}

	cosID := onlyID(t, cosResp.Content.Cos)
	cleanup(t, "COS", func() error { return admin.DeleteCosRequest(cosID) })

	attrs := zimbraCommon.BuildAttrsNode(map[string]string{"zimbraCOSId": cosID})
	name := prefix + randString(10) + "@" + os.Getenv("GOSOAP_DOMAIN_NAME")

	accountResp, err := admin.CreateAccountRequest(name, randString(16), attrs)
	if err != nil {
		t.Fatalf("CreateAccountRequest: %v", err)
	}

	accountID := onlyID(t, accountResp.Content.Account)
	cleanup(t, "account", func() error { return admin.DeleteAccountRequest(accountID) })

	// Cleanups run last in, first out: the limits are removed before the
	// objects are deleted.
	cleanup(t, "account quota", func() error { return client.ResetAccountQuota(accountID) })
	cleanup(t, "COS quota", func() error { return client.ResetCosQuota(cosID) })

	const cosLimit, accountLimit = 10 << 30, 12345

	// COS: limited, then unlimited, then back to the global limit.
	if err := client.SetCosQuota(cosID, cstorage.Limited(cosLimit)); err != nil {
		t.Fatalf("SetCosQuota: %v", err)
	}
	expectCosLimit(t, client, cosID, cstorage.ComputedLimit{Source: cstorage.SourceCos, Type: cstorage.LimitLimited, Value: cosLimit})

	// The account inherits the limit of its COS.
	expectAccountLimit(t, client, accountID, cstorage.ComputedLimit{Source: cstorage.SourceCos, Type: cstorage.LimitLimited, Value: cosLimit})

	if err := client.SetCosQuota(cosID, cstorage.Unlimited()); err != nil {
		t.Fatalf("SetCosQuota: %v", err)
	}
	expectCosLimit(t, client, cosID, cstorage.ComputedLimit{Source: cstorage.SourceCos, Type: cstorage.LimitUnlimited})

	if err := client.ResetCosQuota(cosID); err != nil {
		t.Fatalf("ResetCosQuota: %v", err)
	}

	if quota, err := client.GetCosQuota(cosID); err != nil {
		t.Fatalf("GetCosQuota: %v", err)
	} else if quota.ComputedLimit.Source != cstorage.SourceGlobal {
		t.Errorf("COS limit source after reset = %q, want global", quota.ComputedLimit.Source)
	}

	// Account: limited, then unlimited, then back to the limit of its COS.
	if err := client.SetAccountQuota(accountID, cstorage.Limited(accountLimit)); err != nil {
		t.Fatalf("SetAccountQuota: %v", err)
	}
	expectAccountLimit(t, client, accountID, cstorage.ComputedLimit{Source: cstorage.SourceAccount, Type: cstorage.LimitLimited, Value: accountLimit})

	if err := client.SetAccountQuota(accountID, cstorage.Unlimited()); err != nil {
		t.Fatalf("SetAccountQuota: %v", err)
	}
	expectAccountLimit(t, client, accountID, cstorage.ComputedLimit{Source: cstorage.SourceAccount, Type: cstorage.LimitUnlimited})

	if err := client.ResetAccountQuota(accountID); err != nil {
		t.Fatalf("ResetAccountQuota: %v", err)
	}

	if quota, err := client.GetAccountQuota(accountID); err != nil {
		t.Fatalf("GetAccountQuota: %v", err)
	} else if quota.Total.ComputedLimit.Source == cstorage.SourceAccount {
		t.Errorf("account limit source after reset = %q, want an inherited one", quota.Total.ComputedLimit.Source)
	}
}

func TestQuotaInvalidToken(t *testing.T) {
	_, client := newClients(t)

	client.SetToken("invalid-token")

	_, err := client.GetCosQuota("00000000-0000-0000-0000-000000000000")

	var e *cstorage.Error
	if !errors.As(err, &e) || e.StatusCode != 401 {
		t.Fatalf("err = %v, want an *Error with status 401", err)
	}
}
