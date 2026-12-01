package zimbraMail

import "github.com/RaoH37/gosoap/v2/zimbraCommon"

// Values returns the values of the contact field name: none when it is not
// set, one for a single-valued field.
func (c ContactInfo) Values(name string) []string {
	return zimbraCommon.AttrValues(c.Attrs, name)
}

// Value returns the first value of the contact field name, or "".
func (c ContactInfo) Value(name string) string {
	if values := c.Values(name); len(values) > 0 {
		return values[0]
	}

	return ""
}

// IsGroup reports whether the contact is a contact group.
func (c ContactInfo) IsGroup() bool {
	return c.Value("type") == "group"
}
