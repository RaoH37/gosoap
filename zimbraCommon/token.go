package zimbraCommon

import (
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

type Token struct {
	raw      string
	keyID    string
	hmac     string
	encoded  string
	metadata map[string]string
}

func NewToken(str string) *Token {
	parts := strings.Split(str, "_")
	if len(parts) < 3 {
		return &Token{raw: str} // Retourne un token potentiellement invalide si format incorrect
	}

	t := &Token{
		raw:     str,
		keyID:   parts[0],
		hmac:    parts[1],
		encoded: parts[2],
	}

	t.parseMetadata()
	return t
}

func (t *Token) String() string {
	return t.raw
}

func (t *Token) parseMetadata() {
	t.metadata = make(map[string]string)

	decodedBytes, err := hex.DecodeString(t.encoded)
	if err != nil {
		return
	}

	if metadata, ok := parseTokenMetadata(string(decodedBytes)); ok {
		t.metadata = metadata
	}
}

// parseTokenMetadata decodes the token data, a sequence of length-prefixed
// entries "key=length:value;" in which the value may itself hold ";", "=" or
// ":". It reports false, with no metadata, when data is malformed.
func parseTokenMetadata(data string) (map[string]string, bool) {
	metadata := make(map[string]string)

	for data != "" {
		eq := strings.IndexByte(data, '=')
		if eq <= 0 {
			return nil, false
		}

		key := data[:eq]
		data = data[eq+1:]

		colon := strings.IndexByte(data, ':')
		if colon <= 0 || !isDigits(data[:colon]) {
			return nil, false
		}

		length, err := strconv.Atoi(data[:colon])
		if err != nil || length > len(data)-colon-1 {
			return nil, false
		}

		data = data[colon+1:]
		metadata[key] = data[:length]
		data = data[length:]

		if data == "" {
			break
		}

		if data[0] != ';' {
			return nil, false
		}

		data = data[1:]
	}

	return metadata, true
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

func (t *Token) ZimbraID() string {
	return t.metadata["id"]
}

func (t *Token) IsAdmin() bool {
	return t.metadata["admin"] == "1"
}

func (t *Token) ServerVersion() string {
	return t.metadata["version"]
}

func (t *Token) ExpireAt() time.Time {
	expStr, ok := t.metadata["exp"]
	if !ok {
		return time.Time{}
	}

	ms, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		return time.Time{}
	}

	return time.UnixMilli(ms)
}

func (t *Token) IsExpired() bool {
	if len(t.metadata) == 0 {
		return true
	}
	return t.ExpireAt().Before(time.Now())
}
