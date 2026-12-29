package filter

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// StripQuestions removes only clearly bounded visitor or section questions
// ending in a question mark. When text has no full stops (only spaces or line
// breaks) and the question's start is unclear, the text is kept intact.
// Embedded questions inside a statement (such as building a Q&A bot) and URL
// query strings stay intact.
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

var (
	questionLabel = rx(`(?i)(?:^|[•●|;\n]\s*)(?:(?:suggested|recommended|sample|quick|starter|example) )?questions?\s*:\s*$`)
	shortFAQEnd   = rx(`(?i)\b(?:who (?:can|should) apply|who (?:are you|you are|we are)|why join(?: [a-z0-9.&'’-]+){0,3}|why this role|why work (?:here|with us|at [a-z0-9.&'’-]+)|what (?:you['’]?ll|you will|will you) (?:actually )?(?:do|bring|need|build|work on|be doing)|what we(?:['’]?re| are) looking for|what (?:do )?we offer|what['’]?s in it for you|what makes (?:you )?a (?:great|good) fit|what do you need|what to expect|how (?:we hire|to apply|it works)|where (?:is it|are we located)|when can (?:i|you) start|ready to (?:apply|join|get started)|interested(?: in applying)?|still have questions|have (?:a )?questions?|any questions|questions)[)"'’”\]\s]*\?$`)
	inlineDelim   = rx(`[;|•●]|\s+[–—-]\s+`)
)

var questionStarters = map[string]bool{
	"how": true, "what": true, "why": true, "where": true, "when": true,
	"who": true, "whom": true, "whose": true, "which": true,
	"can": true, "could": true, "do": true, "does": true, "did": true,
	"is": true, "are": true, "was": true, "were": true,
	"will": true, "would": true, "should": true, "shall": true,
	"may": true, "might": true, "have": true, "has": true,
	"want": true, "need": true, "looking": true, "ready": true,
	"interested": true, "curious": true, "wondering": true,
	"got": true, "still": true,
}

var notQuestionBefore = map[string]bool{
	"and": true, "or": true, "but": true, "about": true, "know": true,
	"learn": true, "ask": true, "see": true, "decide": true, "understand": true,
	"explain": true, "in": true, "of": true, "on": true, "for": true,
	"to": true, "from": true, "with": true, "by": true, "at": true,
	"the": true, "a": true, "an": true, "that": true, "which": true,
	"who": true, "if": true, "when": true, "whether": true,
}

type wordSpan struct {
	start int
	raw   string
}

func wordSpans(s string) []wordSpan {
	var out []wordSpan
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) {
			i += size
			continue
		}
		start := i
		for i < len(s) {
			r2, sz2 := utf8.DecodeRuneInString(s[i:])
			if unicode.IsSpace(r2) {
				break
			}
			i += sz2
		}
		out = append(out, wordSpan{start: start, raw: s[start:i]})
	}
	return out
}

func normalizeStarter(raw string) string {
	s := strings.TrimLeftFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	s = strings.ToLower(s)
	for _, suf := range []string{"n't", "n’t", "'s", "’s", "'ll", "’ll", "'re", "’re", "'ve", "’ve", "'d", "’d"} {
		if idx := strings.Index(s, suf); idx > 0 {
			s = s[:idx]
			break
		}
	}
	var b strings.Builder
	for _, r := range s {
		if !unicode.IsLetter(r) {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}

func startsUpper(raw string) bool {
	trimmed := strings.TrimLeftFunc(raw, func(r rune) bool {
		return r == '"' || r == '“' || r == '\'' || r == '‘' || r == '(' || r == '['
	})
	if trimmed == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(trimmed)
	return unicode.IsUpper(r)
}

func withQuestionLabel(seg string, qStart int) int {
	if qStart <= 0 {
		return 0
	}
	prefix := seg[:qStart]
	if loc := questionLabel.FindStringIndex(prefix); loc != nil {
		// Keep a leading delimiter (e.g. "• " or "| ") before the label.
		lead := loc[0]
		for lead < loc[1] {
			r, sz := utf8.DecodeRuneInString(prefix[lead:])
			if r == '•' || r == '●' || r == '|' || r == ';' || unicode.IsSpace(r) {
				lead += sz
				continue
			}
			break
		}
		return lead
	}
	return qStart
}

// questionStart returns the byte offset where a clearly bounded question begins
// inside seg (which ends with "?"). Returns false when the start is unclear.
func questionStart(seg string) (int, bool) {
	base := 0
	tail := seg
	if locs := inlineDelim.FindAllStringIndex(seg, -1); len(locs) > 0 {
		last := locs[len(locs)-1]
		base = last[1]
		tail = seg[base:]
	}
	if idx := shortFAQEnd.FindStringIndex(tail); idx != nil {
		q := base + idx[0]
		return withQuestionLabel(seg, q), true
	}
	words := wordSpans(tail)
	if len(words) < 2 {
		return 0, false
	}
	limit := max(0, len(words)-40)
	for k := len(words) - 2; k >= limit; k-- {
		starter := normalizeStarter(words[k].raw)
		if !questionStarters[starter] {
			continue
		}
		if k > 0 && !startsUpper(words[k].raw) {
			continue
		}
		if k > 0 && notQuestionBefore[normalizeStarter(words[k-1].raw)] {
			continue
		}
		q := base + words[k].start
		return withQuestionLabel(seg, q), true
	}
	return 0, false
}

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
			wsEnd := end
			for wsEnd < len(runes) && unicode.IsSpace(runes[wsEnd]) {
				wsEnd++
			}
			if r != '?' {
				out.WriteString(string(runes[start:wsEnd]))
			} else {
				seg := string(runes[start:end])
				if qStart, ok := questionStart(seg); ok {
					out.WriteString(seg[:qStart])
				} else {
					out.WriteString(string(runes[start:wsEnd]))
				}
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
