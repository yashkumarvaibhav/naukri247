// Package jobtext cleans descriptions for display after all crawl decisions.
package jobtext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stored applies only rules supported by evidence in plain text.
func Stored(source, text string) string {
	s := characters(text)
	if source == "successfactors" {
		s = emptyFields(s)
	}
	s = duplicates(s)
	if strings.TrimSpace(s) == "" {
		return text
	}
	return s
}

// Only complete Latin-1 or Windows-1252 renderings. Never infer the
// original code page of an isolated control byte.
var punctuation = strings.NewReplacer(
	"â\u0080\u0093", "–", "â\u0080\u0094", "—",
	"â\u0080\u0098", "‘", "â\u0080\u0099", "’",
	"â\u0080\u009c", "“", "â\u0080\u009d", "”",
	"â\u0080¢", "•", "â\u0080¦", "…", "â\u0082¹", "₹",
	"â€“", "–", "â€”", "—", "â€˜", "‘", "â€™", "’", "â€œ", "“", "â€\u009d", "”",
	"â€¢", "•", "â€¦", "…", "â‚¹", "₹",
)

func characters(s string) string {
	if !strings.ContainsAny(s, "â`\u034f\u00ad\u200b\ufeff\u2060") && strings.IndexFunc(s, symbolMarker) < 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	fenced := false
	for i, line := range lines {
		if strings.Contains(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced || strings.Contains(line, "`") {
			continue
		}
		if strings.Contains(line, "â") && !strings.Contains(line, "\"") && !strings.Contains(line, "'\\") {
			line = punctuation.Replace(line)
		}
		lines[i] = separators(marks(line))
	}
	return strings.Join(lines, "\n")
}

func marks(s string) string {
	if !strings.ContainsAny(s, "\u034f\u00ad\u200b\ufeff\u2060") {
		return s
	}
	var b strings.Builder
	var prev rune
	for i, r := range s {
		switch r {
		case '\u034f':
			// A grapheme joiner between combining marks controls their ordering.
			next, _ := utf8.DecodeRuneInString(s[i+len("\u034f"):])
			if !unicode.IsMark(prev) && !unicode.IsMark(next) {
				continue
			}
		case '\u00ad':
			next, _ := utf8.DecodeRuneInString(s[i+len("\u00ad"):])
			if !(unicode.IsLetter(prev) || unicode.IsDigit(prev)) || !(unicode.IsLetter(next) || unicode.IsDigit(next)) {
				continue
			}
		case '\u200b', '\ufeff', '\u2060':
			continue
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// Private-use characters and decorative arrow bullets survive text
// extraction without their symbol font. Ordinary arrows retain their meaning.
func symbolMarker(r rune) bool {
	return unicode.Is(unicode.Co, r) || r == '►' || r == '▶' || r == '➔' ||
		r >= '➘' && r <= '➯' || r >= '➱' && r <= '➾'
}

// Count inline markers on this line only. Keep indentation and unrelated
// whitespace intact. A run of markers between entries needs just one gap.
func separators(line string) string {
	if strings.IndexFunc(line, symbolMarker) < 0 {
		return line
	}
	// Remove the leading bullet from consideration before counting.
	content := strings.TrimLeftFunc(line, unicode.IsSpace)
	first, size := utf8.DecodeRuneInString(content)
	if symbolMarker(first) && !strings.HasPrefix(content[size:], "\ufe0f") {
		line = line[:len(line)-len(content)] + "•" + content[size:]
	}
	var parts []string
	start, count := 0, 0
	last := len(strings.TrimRightFunc(line, unicode.IsSpace))
	for i, r := range line {
		if !symbolMarker(r) {
			continue
		}
		end := i + utf8.RuneLen(r)
		if strings.HasPrefix(line[end:], "\ufe0f") {
			continue
		}
		if end == last {
			// A trailing control is not between entries.
			if unicode.Is(unicode.Co, r) {
				line = line[:i] + line[end:]
			}
			break
		}
		before := strings.TrimRightFunc(line[start:i], unicode.IsSpace)
		if start > 0 {
			before = strings.TrimLeftFunc(before, unicode.IsSpace)
		}
		if before != "" {
			parts = append(parts, before)
		}
		count++
		start = end
	}
	if count == 0 {
		return line
	}
	parts = append(parts, strings.TrimLeftFunc(line[start:], unicode.IsSpace))
	if count == 1 {
		return strings.Join(parts, " - ")
	}
	return strings.Join(parts, " · ")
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
