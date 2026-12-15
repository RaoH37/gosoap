package zimbraConnector

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// maxTraceSize bounds the size of a SOAP body written in a debug trace.
const maxTraceSize = 64 << 10

// redacted replaces secret values in debug traces.
const redacted = "***"

// sensitiveKeys are JSON keys whose value is always a secret, whatever its
// shape (string, {"_content": ...} node or list of nodes). They are compared
// in lower case.
var sensitiveKeys = map[string]bool{
	"password":    true, // AuthRequest, SetPasswordRequest, ChangePasswordRequest
	"newpassword": true,
	"oldpassword": true,
	"authtoken":   true, // SOAP header, AuthRequest, AuthResponse
	"preauth":     true, // preauth AuthRequest
	"pw":          true, // grant password
	"key":         true, // grant access key
}

// sensitiveAttrParts flags attributes ({"n": name, "_content": value}) whose
// value is a secret, such as userPassword or zimbraPreAuthKey. They are
// matched in lower case against the attribute name.
var sensitiveAttrParts = []string{"password", "passwd", "secret", "preauthkey", "tokenkey", "privatekey"}

// redactBody returns body ready for a debug trace: secrets are masked, the
// result is bounded to maxTraceSize bytes and holds a single line. A body
// that is not JSON is only bounded and flattened.
func redactBody(body []byte) string {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return truncateTrace(strings.Join(strings.Fields(string(body)), " "))
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(redactValue(value)); err != nil {
		return fmt.Sprintf("<unprintable body: %v>", err)
	}

	return truncateTrace(strings.TrimSuffix(buf.String(), "\n"))
}

func redactValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if sensitiveKeys[strings.ToLower(key)] {
				v[key] = redacted
				continue
			}

			v[key] = redactValue(child)
		}

		if isSensitiveAttr(v) {
			v["_content"] = redacted
		}

		return v
	case []any:
		for i, child := range v {
			v[i] = redactValue(child)
		}

		return v
	default:
		return v
	}
}

// isSensitiveAttr reports whether node is an attribute holding a secret,
// either {"n": name, "_content": value} or {"name": name, "_content": value}.
func isSensitiveAttr(node map[string]any) bool {
	if _, ok := node["_content"]; !ok {
		return false
	}

	name, ok := node["n"].(string)
	if !ok {
		name, ok = node["name"].(string)
	}

	if !ok {
		return false
	}

	name = strings.ToLower(name)
	for _, part := range sensitiveAttrParts {
		if strings.Contains(name, part) {
			return true
		}
	}

	return false
}

func truncateTrace(s string) string {
	if len(s) <= maxTraceSize {
		return s
	}

	return strings.ToValidUTF8(s[:maxTraceSize], "") + fmt.Sprintf("... (truncated, %d bytes)", len(s))
}
