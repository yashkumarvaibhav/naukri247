package store

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
)

type applicantLines []string

// Count before deduplication. A long run of instructions isn't a form.
// Commit the lines only once the complete proposed cut passes the limit.
func (kept *applicantLines) collect(block string) bool {
	var found []string
	for raw := range strings.SplitSeq(block, "\n") {
		s := strings.TrimSpace(raw)
		if s == "" || introduction.MatchString(s) || navLabel.MatchString(s) || endControl.MatchString(s) {
			continue
		}
		if jobtext.ApplicantInstruction(s) || documentChoice.MatchString(s) ||
			contactDetail.MatchString(s) && !strings.HasPrefix(s, "ISO ") {
			found = append(found, s)
			if len(found) > 12 {
				return false
			}
		}
	}
	*kept = append(*kept, found...)
	return true
}

func (kept applicantLines) below(body string) string {
	if len(kept) == 0 {
		return body
	}
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(body, "\n") {
		seen[strings.TrimSpace(line)] = true
	}
	for _, line := range kept {
		if !seen[line] {
			body += "\n" + line
			seen[line] = true
		}
	}
	return body
}
