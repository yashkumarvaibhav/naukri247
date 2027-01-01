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

type symbolGap struct {
	start, end  int
	replacement string
}

// Count gaps between entries, excluding runs at either edge and gaps
// already marked by punctuation. Preserve unrelated spaces and indentation.
func separators(line string) string {
	if strings.IndexFunc(line, symbolMarker) < 0 {
		return line
	}
	var gaps []symbolGap
	count := 0
	for i := 0; i < len(line); {
		r, size := utf8.DecodeRuneInString(line[i:])
		if !symbolMarker(r) || strings.HasPrefix(line[i+size:], "\ufe0f") {
			i += size
			continue
		}
		first := i
		i += size
		for i < len(line) {
			next, n := utf8.DecodeRuneInString(line[i:])
			if next == '\r' || !unicode.IsSpace(next) && (!symbolMarker(next) || strings.HasPrefix(line[i+n:], "\ufe0f")) {
				break
			}
			i += n
		}
		start := first
		for start > 0 {
			prev, n := utf8.DecodeLastRuneInString(line[:start])
			if !unicode.IsSpace(prev) || prev == '\r' {
				break
			}
			start -= n
		}
		left, _ := utf8.DecodeLastRuneInString(line[:start])
		right, _ := utf8.DecodeRuneInString(line[i:])
		const punctuationMarks = ",;:|-–—•·/()[]{}<>"
		g := symbolGap{start, i, ""}
		switch {
		case i == len(line) || right == '\r':
			return renderGaps(line[:start]+line[i:], gaps, count)
		case strings.ContainsRune(punctuationMarks, left) || strings.ContainsRune(punctuationMarks, right):
			g.replacement = " "
		case start == 0 || left == '\r':
			g.start = first
			g.replacement = "• "
		default:
			count++
		}
		gaps = append(gaps, g)
	}
	return renderGaps(line, gaps, count)
}

func renderGaps(line string, gaps []symbolGap, count int) string {
	if len(gaps) == 0 {
		return line
	}
	sep := " - "
	if count > 1 {
		sep = " · "
	}
	var b strings.Builder
	from := 0
	for _, g := range gaps {
		b.WriteString(line[from:g.start])
		if g.replacement == "" {
			b.WriteString(sep)
		} else {
			b.WriteString(g.replacement)
		}
		from = g.end
	}
	b.WriteString(line[from:])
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
