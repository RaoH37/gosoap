package zimbraCommon_test

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
)

// rawToken builds a token whose data is the given string.
func rawToken(data string) string {
	return "0_abcdef0123456789_" + hex.EncodeToString([]byte(data))
}

// entry returns a length-prefixed token entry.
func entry(key string, value string) string {
	return fmt.Sprintf("%s=%d:%s;", key, len(value), value)
}

func TestNewToken(t *testing.T) {
	exp := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	expMillis := strconv.FormatInt(exp.UnixMilli(), 10)

	data := entry("id", "3e425b68-ede5-49d0-b412-9f0cbc2e1821") +
		entry("exp", expMillis) +
		entry("admin", "1") +
		entry("type", "zimbra") +
		entry("version", "10.1.0_GA_4655")

	token := zimbraCommon.NewToken(rawToken(data))

	if token.ZimbraID() != "3e425b68-ede5-49d0-b412-9f0cbc2e1821" {
		t.Errorf("ZimbraID = %q", token.ZimbraID())
	}

	if !token.IsAdmin() {
		t.Error("IsAdmin = false, want true")
	}

	if token.ServerVersion() != "10.1.0_GA_4655" {
		t.Errorf("ServerVersion = %q", token.ServerVersion())
	}

	if !token.ExpireAt().Equal(exp) {
		t.Errorf("ExpireAt = %v, want %v", token.ExpireAt(), exp)
	}

	if token.IsExpired() {
		t.Error("IsExpired = true, want false")
	}
}

func TestNewTokenValuesWithSeparators(t *testing.T) {
	// A value holding ";", "=" and ":" must not be split: the length prefix
	// tells where it ends.
	data := entry("version", "a;b=1:c") + entry("id", "account-id") + "admin=1:1"

	token := zimbraCommon.NewToken(rawToken(data))

	if token.ServerVersion() != "a;b=1:c" {
		t.Errorf("ServerVersion = %q", token.ServerVersion())
	}

	if token.ZimbraID() != "account-id" || !token.IsAdmin() {
		t.Errorf("ZimbraID = %q, IsAdmin = %v", token.ZimbraID(), token.IsAdmin())
	}
}

func TestNewTokenExpired(t *testing.T) {
	exp := strconv.FormatInt(time.Now().Add(-time.Minute).UnixMilli(), 10)

	if token := zimbraCommon.NewToken(rawToken(entry("exp", exp))); !token.IsExpired() {
		t.Error("IsExpired = false, want true")
	}
}

func TestNewTokenMalformed(t *testing.T) {
	exp := strconv.FormatInt(time.Now().Add(time.Hour).UnixMilli(), 10)
	valid := entry("id", "account-id") + entry("exp", exp)

	tests := map[string]string{
		"not a token":         "garbage",
		"data not hex":        "0_abcdef_xyz",
		"length too large":    valid + "admin=5:1",
		"huge length":         valid + "admin=99999999999999999999:1",
		"negative length":     valid + "admin=-1:1",
		"length not a number": valid + "admin=x:1",
		"missing length":      valid + "admin=:1",
		"missing colon":       valid + "admin=1",
		"missing equal":       valid + "admin",
		"empty key":           valid + "=1:1",
		"missing separator":   "id=10:account-idexp=1:1",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if name != "not a token" && name != "data not hex" {
				raw = rawToken(raw)
			}

			token := zimbraCommon.NewToken(raw)

			if token.String() != raw {
				t.Errorf("String = %q, want %q", token.String(), raw)
			}

			if token.ZimbraID() != "" || !token.ExpireAt().IsZero() || !token.IsExpired() {
				t.Errorf("malformed token gave metadata: id=%q exp=%v expired=%v",
					token.ZimbraID(), token.ExpireAt(), token.IsExpired())
			}
		})
	}
}

func FuzzNewToken(f *testing.F) {
	f.Add(entry("id", "account-id") + entry("exp", "1700000000000") + "admin=1:1")
	f.Add("version=7:a;b=1:c;")
	f.Add("admin=5:1")
	f.Add("=:;")
	f.Add("")

	f.Fuzz(func(t *testing.T, data string) {
		token := zimbraCommon.NewToken(rawToken(data))

		// None of these may panic.
		_ = token.ZimbraID()
		_ = token.IsAdmin()
		_ = token.ServerVersion()
		_ = token.ExpireAt()
		_ = token.IsExpired()

		_ = zimbraCommon.NewToken(data)
	})
}
