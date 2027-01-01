package careerpage

import "regexp"

var (
	jobStatus   = regexp.MustCompile(`(?im)^[ \t]*(?:position closed|applications (?:are now )?closed|this (?:position|role|job) is closed|no longer accepting applications|this position has been filled)[.!]?[ \t]*$`)
	shortStatus = regexp.MustCompile(`(?im)(?:^|[·•|])[ \t]*(?:(?:location|job type):[ \t]*)?([^\n·•|]+?)[ \t\n]+closed[ \t]*$`)
	cardType    = regexp.MustCompile(`(?i)^(?:full[ -]time|part[ -]time|internship|contract)$`)
)

// Stop before related vacancies even when the heading is just a paragraph.
func beforeRelatedJobs(text string) string {
	if i := relatedPanel.FindStringIndex(text); i != nil {
		return text[:i[0]]
	}
	return text
}

func ClosedStatus(text string) bool { return jobStatus.MatchString(beforeRelatedJobs(text)) }

// Only card metadata can use the short status.
func cardClosed(text string) bool {
	text = beforeRelatedJobs(text)
	for _, m := range shortStatus.FindAllStringSubmatch(text, -1) {
		if cardType.MatchString(m[1]) || isPurePlace(m[1]) {
			return true
		}
	}
	return jobStatus.MatchString(text)
}
