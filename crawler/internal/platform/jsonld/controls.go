package jsonld

import "strings"

// EscapeStringControls escapes raw JSON control bytes only inside quoted
// strings. Leave existing escapes and structural errors for encoding/json.
func EscapeStringControls(script string) string {
	const hex = "0123456789abcdef"
	var out strings.Builder
	quoted := false
	start := 0
	for i := 0; i < len(script); i++ {
		c := script[i]
		switch {
		case c == '"':
			quoted = !quoted
		case quoted && c == '\\':
			i++ // Skip the escape pair, including escaped quotes and backslashes.
		case quoted && c < 0x20:
			out.WriteString(script[start:i])
			out.WriteString("\\u00")
			out.WriteByte(hex[c>>4])
			out.WriteByte(hex[c&15])
			start = i + 1
		}
	}
	if start == 0 {
		return script
	}
	out.WriteString(script[start:])
	return out.String()
}
