// Package jobtext decodes public job responses before parsing.
package jobtext

import (
	"bytes"
	"mime"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/unicode"
)

// Repair preserves UTF-8 runs even when a reader splices in a stray legacy byte.
func Repair(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var out strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			r = charmap.Windows1252.DecodeByte(s[0])
		}
		out.WriteRune(r)
		s = s[n:]
	}
	return out.String()
}

func declared(contentType string) string {
	_, params, _ := mime.ParseMediaType(contentType)
	return params["charset"]
}

func meta(body []byte) string {
	z := html.NewTokenizer(bytes.NewReader(body[:min(len(body), 1024)]))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return ""
		case html.StartTagToken, html.SelfClosingTagToken:
			name, more := z.TagName()
			if !bytes.Equal(name, []byte("meta")) {
				continue
			}
			var content string
			var pragma bool
			for more {
				k, v, next := z.TagAttr()
				more = next
				switch string(k) {
				case "charset":
					if enc, _ := charset.Lookup(string(v)); enc != nil {
						return string(v)
					}
				case "http-equiv":
					pragma = strings.EqualFold(string(v), "content-type")
				case "content":
					content = string(v)
				}
			}
			if pragma {
				if label := declared(content); label != "" {
					return label
				}
			}
		}
	}
}

// A server default or a stale meta tag can label UTF-8 as single-byte.
// Use the underlying WHATWG encoding because charset.Lookup wraps it.
func singleByte(name string) bool {
	enc, _ := htmlindex.Get(name)
	_, ok := enc.(*charmap.Charmap)
	return ok || name == "x-user-defined"
}

// Decode converts a wire response or an offline page to UTF-8 before parsing.
func Decode(body []byte, contentType string) []byte {
	if bytes.HasPrefix(body, []byte{0xff, 0xfe}) || bytes.HasPrefix(body, []byte{0xfe, 0xff}) {
		if decoded, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder().Bytes(body); err == nil {
			return decoded
		}
	}
	enc, name := charset.Lookup(declared(contentType))
	prefix := bytes.TrimSpace(body[:min(1024, len(body))])
	jsonBody := strings.Contains(strings.ToLower(contentType), "json") || len(prefix) > 0 && (prefix[0] == '{' || prefix[0] == '[')
	if enc == nil && !jsonBody && bytes.Contains(bytes.ToLower(prefix), []byte("<meta")) {
		enc, name = charset.Lookup(meta(body))
	}
	// ASCII is unchanged by ordinary single-byte decoders. Explicit
	// multibyte encodings can contain byte sequences valid as UTF-8.
	if enc != nil && name != "utf-8" {
		if singleByte(name) && utf8.Valid(body) {
			return body
		}
		if decoded, err := enc.NewDecoder().Bytes(body); err == nil && utf8.Valid(decoded) {
			return decoded
		}
	}
	if utf8.Valid(body) {
		return body
	}
	if jsonBody {
		return []byte(Repair(string(body)))
	}
	decoded, _ := charmap.Windows1252.NewDecoder().Bytes(body)
	return decoded
}
