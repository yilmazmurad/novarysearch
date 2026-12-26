package novarysearch

import "strings"

// Format returns the canonical RFC 9651 serialization of c.
// [Default] formats as the empty string, matching the conventional omission
// of the header field.
func (c Config) Format() string {
	n := c.normalized()
	if n.IsDefault() {
		return ""
	}
	var parts []string
	if !n.VaryOnKeyOrder {
		parts = append(parts, "key-order")
	}
	switch {
	case n.NoVaryParams.IsList() && len(n.NoVaryParams.names) > 0:
		parts = append(parts, "params="+serializeStringInnerList(n.NoVaryParams.names))
	case n.VaryParams.IsList():
		parts = append(parts, "except="+serializeStringInnerList(n.VaryParams.names))
	}
	return strings.Join(parts, ", ")
}

// String implements fmt.Stringer and returns [Config.Format].
func (c Config) String() string {
	return c.Format()
}

func serializeStringInnerList(names []string) string {
	var b strings.Builder
	b.WriteByte('(')
	for i, name := range names {
		if i > 0 {
			b.WriteByte(' ')
		}
		encoded := encodeNoVaryKey(name)
		quoted, err := serializeSFVString(encoded)
		if err != nil {
			// encodeNoVaryKey always produces an ASCII string.
			quoted = `""`
		}
		b.WriteString(quoted)
	}
	b.WriteByte(')')
	return b.String()
}
