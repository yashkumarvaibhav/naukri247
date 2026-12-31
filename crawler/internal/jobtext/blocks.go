package jobtext

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Decode only repeated line separators with paragraph or list evidence.
// Refuse mixed escapes, paths, quoted examples and standalone backslashes.
var escapedLine = regexp.MustCompile(`(?:\\{1,4}r)?\\{1,4}n`)

func escapedBreaks(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	sep := escapedLine.FindString(s)
	if sep == "" {
		return s
	}
	if before, after, ok := strings.Cut(sep, "r"); ok && before != strings.TrimSuffix(after, "n") {
		return s
	}
	parts := strings.Split(s, sep)
	if len(parts) < 3 {
		return s
	}
	for _, part := range parts {
		if strings.Contains(part, `\`) {
			return s
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(parts[0]), ":") && !strings.HasSuffix(strings.TrimSpace(parts[0]), ".") {
		return s
	}
	if parts[1] != "" && !strings.HasPrefix(strings.TrimSpace(parts[1]), "• ") {
		return s
	}
	return strings.Join(parts, "\n")
}

// Collapse adjacent copies only. A different intervening heading can
// change the meaning of identical prose. Include headings and separators
// in the block, and require at least one substantial line in each copy.
func duplicates(s string) string {
	lines := strings.Split(s, "\n")
	type entry struct {
		key   string
		index int
		prose bool
	}
	var stack []entry
	for i, line := range lines {
		key := strings.TrimSpace(line)
		if key == "" {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "•"))
		prose := utf8.RuneCountInString(key) >= 65 && len(strings.Fields(key)) >= 5
		stack = append(stack, entry{key, i, prose})
		// After removing a copy the remaining prefix was already checked.
		n := len(stack)
		substantial := false
		for width := 1; width <= min(128, n/2); width++ {
			substantial = substantial || stack[n-width].prose
			if !substantial || stack[n-width-1].key != key {
				continue
			}
			a, b := n-2*width, n-width
			for b < n && stack[a].key == stack[b].key {
				a++
				b++
			}
			if b == n {
				stack = stack[:n-width]
				break
			}
		}
	}
	if len(stack) == 0 {
		return s
	}
	var kept []string
	start := 0
	for i, e := range stack {
		if i > 0 && previous(lines, e.index) != stack[i-1].index {
			// Use only the separator following the discarded copy.
			start = previous(lines, e.index) + 1
		}
		kept = append(kept, lines[start:e.index+1]...)
		start = e.index + 1
	}
	kept = append(kept, lines[previous(lines, len(lines))+1:]...)
	return strings.Join(kept, "\n")
}
