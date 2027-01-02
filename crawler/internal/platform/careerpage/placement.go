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

var (
	jobMetadata  = regexp.MustCompile(`(?i)(?:^|[ _-])job[-_](?:meta|badges)(?:$|[ _-])`)
	onlyCity     = regexp.MustCompile(`(?i)^([a-z ]{2,32}) location only$`)
	officeCity   = regexp.MustCompile(`(?i)^work location\s*:\s*on-?site at our ([a-z ]{2,32}) office$`)
	withOpenings = regexp.MustCompile(`(?i)^([a-z ]{2,32}(?:\s*/\s*[a-z ]{2,32})?)\s+\d+(?:\s*[-–]\s*\d+)?\+? years?\s+openings?\s*[-–:]\s*\d+$`)
	hiringCity   = regexp.MustCompile(`(?i)^we are hiring for (.{3,110}?) (?:\([0-9+ –-]+years?\) )?in ([a-z ]{2,32})[.!]`)
)

// A metadata row often has no separators between the map pin, education,
// salary and experience. Read each badge independently of the other fields.
func metadataPlace(n *html.Node) string {
	if n.Data != "span" || n.Parent == nil || !jobMetadata.MatchString(attr(n.Parent, "class")) || filterHeading(n) {
		return ""
	}
	for a := range n.Ancestors() {
		if a.Data == "form" || a.Data == "header" || a.Data == "label" {
			return ""
		}
	}
	value := visible(n)
	city, state, qualified := strings.Cut(value, ",")
	if filter.IndiaCity(city) == "" {
		return ""
	}
	state = strings.TrimSpace(state)
	if qualified && !filter.IndiaStateName(state) && !strings.EqualFold(state, "India") && !strings.EqualFold(state, "UP") {
		return ""
	}
	return value
}

// Match complete fields, or a hiring sentence that repeats this exact role.
// Keep all cities in a compound field and reject a partly understood pair.
func vacancyPlaces(text, title string) []string {
	for line := range strings.SplitSeq(text, "\n") {
		line = clean(line)
		for _, re := range []*regexp.Regexp{onlyCity, officeCity, withOpenings} {
			if m := re.FindStringSubmatch(line); m != nil {
				var places []string
				for city := range strings.SplitSeq(m[1], "/") {
					if filter.IndiaCity(city) == "" {
						return nil
					}
					places = append(places, strings.TrimSpace(city))
				}
				return places
			}
		}
		if m := hiringCity.FindStringSubmatch(line); m != nil && strings.EqualFold(m[1], title) && filter.IndiaCity(m[2]) != "" {
			return []string{m[2]}
		}
	}
	return nil
}

var (
	modeLine         = regexp.MustCompile(`(?i)^([a-z ]{2,32}) · (?:full[ -]time · in office|in office · full[ -]time)$`)
	fieldBeforeProse = regexp.MustCompile(`^:\s*([A-Za-z ]{2,32}?)\s+At\s+\S+(?:\s+\S+){0,3}\s+we are\b`)
	officeRoles      = regexp.MustCompile(`(?i)^open (?:roles|positions|jobs) at our ([a-z ]{2,32}) office$`)
)

// An explicit location next to the work mode outranks unlabelled fragments
// such as country switchers. Never infer a place from the mode alone.
func modePlace(text string) string {
	for line := range strings.SplitSeq(text, "\n") {
		if m := modeLine.FindStringSubmatch(clean(line)); m != nil && filter.IndiaCity(m[1]) != "" {
			return m[1]
		}
	}
	return ""
}

// Some templates put the next paragraph in the same text node as the
// labelled city. Require a separate label and an unambiguous prose boundary.
func labelledCity(n *html.Node) string {
	if (n.Data != "b" && n.Data != "strong") || n.NextSibling == nil || n.NextSibling.Type != html.TextNode || !strings.EqualFold(visible(n), "Location") {
		return ""
	}
	if m := fieldBeforeProse.FindStringSubmatch(clean(n.NextSibling.Data)); m != nil && filter.IndiaCity(m[1]) != "" {
		return m[1]
	}
	return ""
}

// The heading scopes the location to one group of vacancies. A second
// heading of equal rank makes the scope ambiguous.
func officeGroups(root *html.Node) map[*html.Node]string {
	groups := map[*html.Node]string{}
	walk(root, func(n *html.Node) bool {
		if ignored(n) || n.Data == "form" || n.Data == "header" || disabledLayout(n) {
			return false
		}
		if n.Data == "h2" {
			for a := range n.Ancestors() {
				if a.Data != "section" {
					continue
				}
				_, seen := groups[a]
				groups[a] = ""
				if m := officeRoles.FindStringSubmatch(visible(n)); !seen && m != nil && filter.IndiaCity(m[1]) != "" {
					groups[a] = m[1]
				}
				break
			}
		}
		return true
	})
	return groups
}
