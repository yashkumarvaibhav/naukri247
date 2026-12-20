package filter

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

// Match complete statements about the applicant's workplace. Do not search
// arbitrary text between a work verb and a place (clients, trips, markets).
var (
	worksiteStatements  = rx(`[.!?;•\n]\s*`)
	worksiteRequirement = rx(`^(?:` +
		`(?:if selected,? )?(?:the )?(?:work location|work site|job location) (?:(?:would|will) be|is) ` +
		`|(?:the |this )?(?:role|position|job) (?:is|will be) based ` +
		`|(?:the |this )?(?:role|position|job) requires (?:working|being based) ` +
		`|(?:(?:you|(?:the )?(?:selected |successful )?candidates?) )?(?:must|will|are required to|is required to) (?:be willing to )?(?:work|be based) ` +
		`|willingness to work )(?:on[- ]?site )?(?:at|in) (.+)$`)
	adaptationClause = rx(` and (?:adapt|adjust) to (?:the )?local (?:work|working|living) conditions$`)
	worksiteLabel    = rx(`^(?:work location|worksite|job location|place of work)\s*:\s*(.+)$`)
)

// ConfirmedWorksite is the narrow exception to the India feed guard.
// Keep the list-only decision until the same posting supplies its description.
func ConfirmedWorksite(p Place, title, text string) bool {
	if text == "" || p.RemoteScope != "" || p.WorkMode == "remote" || p.WorkMode == "hybrid" {
		return false
	}
	sites := titleWorksites(title)
	if len(sites) != 1 {
		return false
	}
	lowTitle := strings.ToLower(title)
	if hasRemoteWord(lowTitle) || hybridIsWorkplace(lowTitle) {
		return false
	}
	low := strings.ToLower(text)
	if hasRemoteWord(low) || hybridIsWorkplace(low) || indiaNamed([]Loc{{Text: low}}, nil) {
		return false
	}
	// Alternatives anywhere protect the posting. Only job content can
	// establish the requirement, never About, Preferred or Benefits.
	role := strings.ToLower(jd.Split(text).RoleText())
	confirmed := false
	for _, sentence := range worksiteStatements.Split(role, -1) {
		line := strings.Join(strings.Fields(strings.TrimLeft(sentence, " \t-*–")), " ")
		match := worksiteRequirement.FindStringSubmatch(line)
		if match == nil {
			match = worksiteLabel.FindStringSubmatch(line)
		}
		if match == nil {
			continue
		}
		place := adaptationClause.ReplaceAllString(match[1], "")
		if !sameWorksite(sites[0], place) {
			return false // a different required site or unresolved alternative
		}
		confirmed = true
	}
	return confirmed
}

func sameWorksite(site, place string) bool {
	// A city title requires that city. A country title also accepts its
	// established aliases and a known city within the country.
	if site == "abu dhabi" || site == "dubai" {
		return place == site || place == site+", uae" || place == site+", united arab emirates"
	}
	code := worksiteCountry(site)
	city, country, qualified := strings.Cut(place, ", ")
	if qualified && worksiteCountry(country) != code {
		return false
	}
	switch city {
	case "al khobar", "al-khobar":
		return code == "SA"
	case "abu dhabi", "dubai":
		return code == "AE"
	}
	return !qualified && worksiteCountry(place) == code
}
