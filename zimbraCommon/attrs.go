package zimbraCommon

// AttrValues returns the values of name in a JSON "_attrs" map, whose values
// are a string or, for a multi-valued attribute, an array of strings. It
// returns nil when name is absent.
func AttrValues(attrs map[string]any, name string) []string {
	switch v := attrs[name].(type) {
	case string:
		return []string{v}
	case []any:
		values := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				values = append(values, s)
			}
		}

		return values
	}

	return nil
}
