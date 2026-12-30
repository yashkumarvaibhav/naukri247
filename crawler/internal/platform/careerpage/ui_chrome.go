package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

var questionHeading = regexp.MustCompile(`(?i)^(?:what you['’]ll (?:actually )?(?:do|bring|need)|who you are|what we['’]re looking for)\s*\?$`)

// Keep standalone duty headings ending in "?" (e.g. "What You'll Do?") while
// stripping visitor questions before checking duties or prose evidence.
func dutyText(text string) string {
	if !strings.ContainsRune(text, '?') {
		return text
	}
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		trimmed := clean(line)
		if questionHeading.MatchString(trimmed) {
			lines = append(lines, trimmed)
			continue
		}
		if kept := filter.StripQuestions(line); strings.TrimSpace(kept) != "" {
			lines = append(lines, kept)
		}
	}
	return strings.Join(lines, "\n")
}
