package careerpage

import (
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"golang.org/x/net/html"
)

var (
	allRoles       = regexp.MustCompile(`(?i)(?:^|[.!?]\s+)all (?:our |open |current )?(?:positions|roles|openings|jobs|vacancies|paid internships and full-time roles) are (?:based |on-site (?:at our [a-z ]{1,40} office )?)?in ([a-z ]{2,32})(?:[.!?]|$|,\s*(?:for |([a-z ]{2,28})[.!?]))`)
	cityField      = regexp.MustCompile(`(?i)\blocation country\s*:\s*india\s+location city\s*:\s*([a-z ]{2,32})$`)
	vacancyCount   = regexp.MustCompile(`(?i)^([a-z ]{2,32})\s+(\d{1,4})\s+positions? openings?$`)
	onlyApplicants = regexp.MustCompile(`(?i)(?:^|[.!?]\s+)only ([a-z ]{2,32}) candidates (?:should|may|can) apply[.!]?$`)
	badgeCity      = regexp.MustCompile(`(?i)^(?:(?:full[ -]time|part[ -]time|\d+(?:[-–]\d+)? years?)\s+)?(?:📍\s*)?(?:[il]nfopark koratty, )?(nellore|rishikesh|fatehpur|thrissur|mannivakkam)(?:, (?:up|uttarakhand|andhra pradesh|kerala))?(?: / remote| \(remote possible\))?$`)
)

// Read only explicit universal statements outside forms and site chrome.
// Conflicting statements cannot supply a default.
func sharedPlace(root *html.Node) (string, bool) {
	paidOnly := false
	place := ""
	conflict := false
	walk(root, func(n *html.Node) bool {
		if ignored(n) || n.Data == "form" || n.Data == "header" || disabledLayout(n) {
			return false
		}
		if n.Data != "p" && n.Data != "li" && n.Data != "div" {
			return true
		}
		if n.Data == "div" && !simple(n) {
			return true
		}
		for _, m := range allRoles.FindAllStringSubmatch(visible(n), -1) {
			paidOnly = paidOnly || strings.Contains(strings.ToLower(m[0]), "paid internships")
			city := strings.TrimSpace(m[1])
			if m[2] != "" && !filter.HasIndiaStateName(m[2]) && !strings.EqualFold(m[2], "India") || filter.IndiaCity(city) == "" || place != "" && !strings.EqualFold(city, place) {
				conflict = true
			}
			place = city
		}
		return false
	})
	if conflict {
		return "", false
	}
	return place, paidOnly
}

func compactPlace(text string) string {
	for line := range strings.SplitSeq(text, "\n") {
		line = clean(line)
		for _, re := range []*regexp.Regexp{cityField, vacancyCount, onlyApplicants} {
			if m := re.FindStringSubmatch(line); m != nil && filter.IndiaCity(m[1]) != "" {
				return strings.TrimSpace(m[1])
			}
		}
		if m := detailPlace.FindStringSubmatch(line); m != nil {
			line = clean(m[1])
		}
		if m := badgeCity.FindStringSubmatch(line); m != nil {
			return m[1] + ", India"
		}
	}
	return ""
}
