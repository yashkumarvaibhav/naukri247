package normalize

import (
	"html"
	"regexp"
	"strings"
)

// Match complete references only. UnescapeString also accepts prefixes of
// literal words such as "&notable". Never re-scan a decoded ampersand.
var titleEntity = regexp.MustCompile(`&(?:#[0-9]+|#[xX][0-9a-fA-F]+|[a-zA-Z][a-zA-Z0-9]+);`)

func Title(raw string) string {
	if !strings.Contains(raw, "&") {
		return raw
	}
	return titleEntity.ReplaceAllStringFunc(raw, html.UnescapeString)
}

// StoredTitle is for canonical titles reused without a fresh detail response.
// Version 8 is the first writer to decode on intake.
func StoredTitle(title string, version int) string {
	if version < 8 {
		return Title(title)
	}
	return title
}
