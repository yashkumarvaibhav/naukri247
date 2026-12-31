// Package jobtext cleans descriptions for display after all crawl decisions.
package jobtext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stored applies only rules supported by evidence in plain text.
func Stored(source, text string) string {
	s := duplicates(text)
	switch source {
	case "careerpage":
		s = edges(s)
	case "successfactors":
		s = emptyFields(s)
	}
	s = characters(s)
	if strings.TrimSpace(s) == "" {
		return text
	}
	return s
}

// Compare original lines, including case, punctuation and internal spacing.
func duplicates(s string) string {
	seen := make(map[string]bool)
	lines := strings.Split(s, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if len(line) >= 70 && utf8.RuneCountInString(strings.TrimSpace(line)) >= 70 && len(strings.Fields(line)) >= 10 {
			if seen[line] {
				continue
			}
			seen[line] = true
		}
		kept = append(kept, line)
	}
	if len(kept) == len(lines) {
		return s
	}
	return strings.Join(kept, "\n")
}

// Only complete Latin-1 renderings of UTF-8 punctuation with C1 evidence.
// An isolated C1 byte could be a fragment, so never infer its code page.
var punctuation = strings.NewReplacer(
	"â\u0080\u0093", "–", "â\u0080\u0094", "—",
	"â\u0080\u0098", "‘", "â\u0080\u0099", "’",
	"â\u0080\u009c", "“", "â\u0080\u009d", "”",
	"â\u0080¢", "•", "â\u0080¦", "…", "â\u0082¹", "₹",
)

func characters(s string) string {
	if strings.Contains(s, "â") {
		s = punctuation.Replace(s)
	}
	if !strings.ContainsAny(s, "\u034f\u00ad\u200b\ufeff\u2060") && strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Co, r) }) < 0 {
		return s
	}
	var b strings.Builder
	start := true
	space := false
	var prev rune
	for i, r := range s {
		switch r {
		case '\u034f':
			// A grapheme joiner between combining marks controls their ordering.
			next, _ := utf8.DecodeRuneInString(s[i+len("\u034f"):])
			if !unicode.IsMark(prev) && !unicode.IsMark(next) {
				continue
			}
		case '\u00ad', '\u200b', '\ufeff', '\u2060':
			continue
		}
		if unicode.Is(unicode.Co, r) {
			if start {
				r = '•'
			} else {
				if !space && !unicode.IsSpace(prev) {
					b.WriteByte(' ')
				}
				space = true
				continue
			}
		}
		if space && r == ' ' {
			continue
		}
		space = false
		b.WriteRune(r)
		prev = r
		if r == '\n' || r == '\r' {
			start = true
		} else if !unicode.IsSpace(r) {
			start = false
		}
	}
	return b.String()
}

// Only the trailing SuccessFactors requirements template. A value, even
// on the following line, stops the scan unless it is a literal placeholder.
func emptyFields(s string) string {
	lines := strings.Split(s, "\n")
	end := len(lines)
	for end > 0 {
		i := previous(lines, end)
		if i >= 0 {
			switch strings.TrimSpace(lines[i]) {
			case "null", "NA":
				i = previous(lines, i)
			}
		}
		if i < 0 {
			break
		}
		label := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lines[i]), ":"))
		if label != "Skill Requirements" && label != "Other Requirements" {
			break
		}
		end = i
	}
	if end == len(lines) || previous(lines, end) < 0 {
		return s
	}
	return strings.Join(lines[:previous(lines, end)+1], "\n")
}

func previous(lines []string, end int) int {
	for end > 0 {
		end--
		if strings.TrimSpace(lines[end]) != "" {
			return end
		}
	}
	return -1
}
