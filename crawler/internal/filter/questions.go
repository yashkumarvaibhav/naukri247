package filter

import (
	"strings"
	"unicode"
)

// StripQuestions removes standalone sentences ending in a question mark so a
// prompt or suggested question addressed to the visitor cannot act as a duty.
// Embedded questions inside a statement (such as a role building a Q&A bot)
// and query strings inside URLs stay intact.
func StripQuestions(text string) string {
	if !strings.ContainsRune(text, '?') {
		return text
	}
	var out strings.Builder
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		if !strings.ContainsRune(line, '?') {
			out.WriteString(line)
			continue
		}
		out.WriteString(stripLineQuestions(line))
	}
	return out.String()
}

var questionLabel = rx(`(?i)^[\s•*-]*(?:(?:suggested|recommended|sample|quick|starter|example) )?questions?\s*:\s*$`)

func stripLineQuestions(line string) string {
	runes := []rune(line)
	var out strings.Builder
	start := 0
	var quote rune
	quoteStart := -1
	inWord := func(idx int) bool {
		if idx < 0 || idx >= len(runes) {
			return false
		}
		r := runes[idx]
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	}
	isOpeningQuote := func(idx int) bool {
		if idx == 0 {
			return true
		}
		prev := runes[idx-1]
		return unicode.IsSpace(prev) || prev == '(' || prev == '[' || prev == ':' || prev == ',' || prev == ';' || prev == '•' || prev == '●' || prev == '-' || prev == '–' || prev == '—'
	}
	isClosingQuote := func(idx int) bool {
		r := runes[idx]
		switch quote {
		case '"':
			return r == '"'
		case '“':
			return r == '”'
		case '\'':
			return r == '\'' && !inWord(idx+1)
		case '‘':
			return r == '’' && !inWord(idx+1)
		}
		return false
	}
	onlyBulletOrSpace := func(s string) bool {
		for _, r := range s {
			if !unicode.IsSpace(r) && r != '•' && r != '●' && r != '-' && r != '*' {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if quote != 0 {
			if isClosingQuote(i) {
				quote = 0
				prev := i - 1
				for prev > quoteStart && unicode.IsSpace(runes[prev]) {
					prev--
				}
				end := i + 1
				if end < len(runes) && (runes[end] == ')' || runes[end] == ']') {
					end++
				}
				prefix := string(runes[start:quoteStart])
				if prev > quoteStart && runes[prev] == '?' &&
					(end == len(runes) || unicode.IsSpace(runes[end])) &&
					(onlyBulletOrSpace(prefix) || questionLabel.MatchString(prefix)) {
					wsEnd := end
					for wsEnd < len(runes) && unicode.IsSpace(runes[wsEnd]) {
						wsEnd++
					}
					start = wsEnd
					i = wsEnd - 1
				}
			}
			continue
		}
		switch r {
		case '"', '“', '\'', '‘':
			if isOpeningQuote(i) {
				quote = r
				quoteStart = i
			}
		case '.', '!', '?':
			end := i + 1
			for end < len(runes) && (runes[end] == '"' || runes[end] == '”' || runes[end] == '\'' || runes[end] == '’' || runes[end] == ')' || runes[end] == ']') {
				end++
			}
			// Keep URLs (https://example.com?id=1) and dotted tokens (Node.js) intact.
			if end < len(runes) && !unicode.IsSpace(runes[end]) {
				continue
			}
			if r != '?' {
				out.WriteString(string(runes[start:end]))
			}
			wsEnd := end
			for wsEnd < len(runes) && unicode.IsSpace(runes[wsEnd]) {
				wsEnd++
			}
			if r != '?' {
				out.WriteString(string(runes[end:wsEnd]))
			}
			start = wsEnd
			i = wsEnd - 1
		}
	}
	if start < len(runes) {
		out.WriteString(string(runes[start:]))
	}
	return strings.TrimRightFunc(out.String(), unicode.IsSpace)
}
