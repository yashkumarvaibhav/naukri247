package careerpage

import (
	"regexp"
	"strings"
)

var (
	jobStatus     = regexp.MustCompile(`(?im)^[ \t]*(?:position closed|applications (?:are now )?closed|this (?:position|role|job) is closed|no longer accepting applications|this position has been filled)[.!]?[ \t]*$`)
	openStatus    = regexp.MustCompile(`(?i)\bopen\b`)
	shortStatus   = regexp.MustCompile(`(?im)\bclosed[ \t]*$`)
	metadataLabel = regexp.MustCompile(`(?i)^(?:location|job type):\s*`)
	cardType      = regexp.MustCompile(`(?i)^(?:full[ -]time|part[ -]time|internship|contract)$`)
)

// Stop before related vacancies even when the heading is just a paragraph.
func beforeRelatedJobs(text string) string {
	if i := relatedPanel.FindStringIndex(text); i != nil {
		return text[:i[0]]
	}
	return text
}

func ClosedStatus(text string) bool { return jobStatus.MatchString(beforeRelatedJobs(text)) }

// A short status belongs only to the uninterrupted metadata following
// the title. Inline sections already omit the heading.
func cardClosed(text, title string) bool {
	text = beforeRelatedJobs(text)
	if jobStatus.MatchString(text) {
		return true
	}
	if !shortStatus.MatchString(text) || openStatus.MatchString(text) {
		return false
	}
	metadata := false
	for _, field := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("\n·•|", r) }) {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		if !metadata && strings.EqualFold(field, title) {
			continue
		}
		if strings.EqualFold(field, "Closed") {
			return metadata
		}
		value := metadataLabel.ReplaceAllString(field, "")
		prefix, closed := strings.CutSuffix(strings.ToLower(value), " closed")
		if !cardType.MatchString(prefix) && !isPurePlace(prefix) {
			return false
		}
		if closed {
			return true
		}
		metadata = true
	}
	return false
}
