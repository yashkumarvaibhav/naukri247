package jobtext

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Only compare adjacent, complete passages. Blank lines may separate the
// copies, but spelling, bullets, indentation and internal breaks must match.
// Treat unpunctuated labels and headings as barriers, even when repeated.
func duplicates(s string) string {
	lines := strings.Split(s, "\n")
	kept := lines[:0]
	start := 0
	for _, line := range lines {
		kept = append(kept, line)
		text := strings.TrimSpace(line)
		if text == "" {
			continue
		}
		if !passageLine(text) {
			start = len(kept)
			continue
		}
		// The prefix before the new line has already been checked. Look for
		// a second copy ending here, shortest first, within the same section.
		n := len(kept)
		chars := 0
		for width := 1; width <= min(128, (n-start)/2); width++ {
			b := n - width
			part := strings.TrimSpace(kept[b])
			if part == "" {
				continue
			}
			if chars < 70 {
				chars += utf8.RuneCountInString(part)
			}
			if chars < 70 {
				continue
			}
			end := previous(kept, b) + 1
			if end-width >= start && kept[end-1] == line && slices.Equal(kept[end-width:end], kept[b:]) {
				kept = kept[:end]
				break
			}
		}
	}
	if len(kept) == len(lines) {
		return s
	}
	return strings.Join(kept, "\n")
}

// Prefer leaving ambiguous plain-text headings intact. Lowercase prose, a bullet
// or a sentence ending is evidence of prose unless the line looks like a title.
func passageLine(s string) bool {
	if strings.HasPrefix(s, "#") || strings.HasSuffix(s, ":") {
		return false
	}
	first, _ := utf8.DecodeRuneInString(s)
	if !unicode.IsLower(first) && !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "!") && !strings.HasPrefix(s, "• ") {
		return false
	}
	// Title case and all-caps section labels can also carry punctuation.
	for _, word := range strings.Fields(s) {
		r, _ := utf8.DecodeRuneInString(word)
		if unicode.IsLower(r) && utf8.RuneCountInString(word) >= 4 || unicode.Is(unicode.Lo, r) {
			return true
		}
	}
	return false
}
