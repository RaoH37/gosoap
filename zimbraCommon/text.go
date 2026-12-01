package zimbraCommon

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// TextContent is the text of an element. Depending on the element and the
// Zimbra version, the JSON encoding is "value", {"_content":"value"} or
// [{"_content":"value"}]; all are accepted when decoding.
type TextContent string

func (c *TextContent) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	switch {
	case bytes.Equal(data, []byte("null")):
		*c = ""
		return nil
	case len(data) > 0 && data[0] == '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}

		*c = TextContent(s)

		return nil
	case len(data) > 0 && data[0] == '{':
		var node ContentString
		if err := json.Unmarshal(data, &node); err != nil {
			return err
		}

		*c = TextContent(node.Content)

		return nil
	case len(data) > 0 && data[0] == '[':
		var nodes []TextContent
		if err := json.Unmarshal(data, &nodes); err != nil {
			return err
		}

		*c = ""
		if len(nodes) > 0 {
			*c = nodes[0]
		}

		return nil
	}

	return fmt.Errorf("cannot decode %s as a text content", data)
}
