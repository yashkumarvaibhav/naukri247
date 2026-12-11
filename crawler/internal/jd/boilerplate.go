package jd

import (
	"crypto/sha256"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
)

// Boilerplate finds prose paragraphs shared by at least three distinct jobs
// at one employer. Short lines and bullets can be genuine shared requirements.
type Boilerplate map[[sha256.Size]byte]uint8

const repeatedParagraph = 3

// Observe counts each paragraph at most once per posting.
func (b Boilerplate) Observe(text string) {
	seen := map[[sha256.Size]byte]bool{}
	for _, paragraph := range descriptionParagraphs(text) {
		key, ok := paragraphKey(paragraph)
		if ok && !seen[key] && b[key] < repeatedParagraph {
			b[key]++
			seen[key] = true
		}
	}
}

// Remove returns the description with repeated employer paragraphs removed.
func (b Boilerplate) Remove(text string) string {
	if len(b) == 0 {
		return text
	}
	return strings.Join(filterLines(descriptionParagraphs(text), func(paragraph string) bool {
		key, ok := paragraphKey(paragraph)
		return !ok || b[key] < repeatedParagraph
	}), "\n\n")
}

func descriptionParagraphs(text string) []string {
	text = strings.ReplaceAll(htmltext.Normalize(text), "\r\n", "\n")
	// ATS plain text may put one paragraph on each line without blank lines.
	return strings.Split(text, "\n")
}

func paragraphKey(text string) ([sha256.Size]byte, bool) {
	text = strings.TrimSpace(text)
	if len(text) < 100 || strings.HasPrefix(text, "•") || strings.HasPrefix(text, "-") ||
		len(strings.Fields(text)) < 16 || headingLine(text) {
		return [sha256.Size]byte{}, false
	}
	text = strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
	return sha256.Sum256([]byte(text)), true
}

func headingLine(text string) bool {
	_, _, ok := headingKind(text)
	return ok
}
