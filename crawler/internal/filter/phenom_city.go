package filter

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Restrict this display-only template to observed cities. A canonical
// metro alias alone cannot establish a state (notably Delhi NCR).
var invitationRegions = map[string]struct{ state, code string }{
	"bangalore": {"karnataka", "ka"}, "bengaluru": {"karnataka", "ka"},
	"pune": {"maharashtra", "mh"}, "mumbai": {"maharashtra", "mh"},
	"chennai": {"tamil nadu", "tn"}, "coimbatore": {"tamil nadu", "tn"},
	"hyderabad": {"telangana", "ts"}, "noida": {"uttar pradesh", "up"},
	"gurgaon": {"haryana", "hr"}, "delhi": {"delhi", "dl"},
}

var (
	invitation      = rx(`\bjoin our team in\b`)
	invitationPlace = rx(`^ ([a-z]+), ([\p{L}\p{M}?\x{FFFD} ]+)(?: \(in-([a-z]{2})\))?, india( \(in\))?(?:$|\.(?: |$))`)
	invitationList  = rx(`\b(?:and|or)\b`)
	nonRecruiting   = rx(`\b(?:client|customer|partner|office|offices|visitors?|interview|event|training|volunteer|other team|another team|do not|cannot|never)\b`)
	remoteRole      = rx(`\b(?:(?:remote|virtual|home-based) (?:role|position|job|worksite)|(?:role|position|job) (?:is |will be )?(?:fully )?remote)\b`)
)

// A single subdivision code identifies the state even when its label is
// damaged. Without a code, remove only diacritics and require the full name.
func invitationState(city, label, code string, countryCode bool) bool {
	region, ok := invitationRegions[city]
	if !ok || invitationList.MatchString(label) || cityRemote.MatchString(label) ||
		hasForeignPlace(label) || len(findCountries(label)) > 0 {
		return false
	}
	if code != "" {
		return countryCode && (code == region.code || city == "hyderabad" && code == "tg")
	}
	folded := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(label))
	return folded == region.state
}

// PhenomCityText requires agreement with normal labelled fields and titles.
// Unrecognized invitations cannot supply a city or undo a normal field.
func PhenomCityText(title, text string) ([]string, string) {
	names, reason := CityText(title, text)
	if reason != "none" && reason != "title" && reason != "text" {
		return nil, reason
	}
	low := strings.ToLower(text)
	if !strings.Contains(low, "join") {
		return names, reason
	}
	fallback := func() ([]string, string) {
		if len(names) != 0 {
			return names, reason
		}
		return nil, "unclear"
	}
	lines := strings.Split(low, "\n")
	city := ""
	for i, raw := range lines {
		line := strings.Join(strings.Fields(raw), " ")
		matches := invitation.FindAllStringIndex(line, 2)
		if len(matches) == 0 {
			continue
		}
		if city != "" || len(matches) != 1 {
			return fallback()
		}
		m := matches[0]
		prefix := line[:m[0]]
		if end := strings.LastIndexAny(prefix, ".!?"); end >= 0 {
			prefix = strings.TrimLeft(prefix[end+1:], " ")
		}
		if prefix != "" && !strings.HasSuffix(prefix, "to ") || nonRecruiting.MatchString(prefix) || cityRemote.MatchString(prefix) || hasForeignPlace(prefix) || i > 0 && companyFact.MatchString(strings.TrimSpace(lines[i-1])) {
			return fallback()
		}
		fields := invitationPlace.FindStringSubmatch(line[m[1]:])
		if fields == nil {
			return fallback()
		}
		if !invitationState(fields[1], fields[2], fields[3], fields[4] != "") {
			return fallback()
		}
		city = exactCity(fields[1])
		if city == "" {
			return fallback()
		}
	}
	if city == "" {
		return names, reason
	}
	want := []string{city}
	title = strings.ToLower(title)
	if cityRemote.MatchString(title) || hasForeignPlace(title) || remoteRole.MatchString(low) || strings.Count(low, "job description:") > 1 {
		return nil, "unclear"
	}
	if len(names) > 0 && !slices.Equal(names, want) || otherCity(title, want) || otherCity(low, want) {
		return nil, "conflict"
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if remoteMode(line) || strings.HasPrefix(line, "or ") || strings.HasPrefix(line, "/") || strings.HasPrefix(line, "and/or ") {
			return nil, "unclear"
		}
	}
	if len(names) != 0 {
		return names, reason
	}
	return want, "text"
}

// PhenomPlaceReview is a screen, never a source of new cities. A title
// area may warrant review even if it has no standalone city alias.
func PhenomPlaceReview(title, text string, cities []string) bool {
	title = strings.ToLower(title)
	return len(title) > 512 || len(text) > 200000 || strings.Contains(title, "chembur") || otherCity(title, cities) || otherCity(strings.ToLower(text), cities)
}
