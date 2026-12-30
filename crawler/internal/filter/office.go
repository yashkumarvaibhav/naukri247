package filter

import (
	"regexp"
	"slices"
	"strings"
)

var residence = regexp.MustCompile(`\b(?:residents?|residency|residence|reside|residing)\b`)

// The delimiter separates a work mode from its scope. Require the whole
// label so that company names and country-qualified offers do not match.
var remoteOfficeLabel = regexp.MustCompile(`^remote\s*(?:[-–—]\s*(india|global|worldwide)|\(\s*(india|global|worldwide)\s*\))$`)

// RemoteOfficeLabel identifies a complete remote offer so the links reader
// can preserve its boundary with a postal address when saving raw places.
func RemoteOfficeLabel(text string) bool {
	return remoteOfficeLabel.MatchString(strings.ToLower(strings.TrimSpace(text)))
}

// Only a complete job location can add scope beside a foreign office. Keep
// the label separate so that a remote requirement in the address cannot
// turn a bare region into an offer to work anywhere in that region.
func labelBesideOffice(loc Loc, country string, s *signal) bool {
	if country == "IN" || (country == "" && loc.City == "" && loc.Region == "") {
		return false
	}
	label := strings.ToLower(strings.TrimSpace(loc.Label))
	if label == "" {
		label = strings.ToLower(strings.TrimSpace(loc.Text))
	}
	if label == "" {
		label = strings.ToLower(strings.TrimSpace(loc.City))
	}
	offer := RemoteOfficeLabel(label)
	if !offer && !asiaRegion.MatchString(label) && !containsTerm(label, "india") {
		return false
	}
	address := placeText(Loc{City: loc.City, Region: loc.Region})
	if country == "" && !hasForeignPlace(address) && len(findCountries(address)) == 0 {
		return false
	}
	text := placeText(loc)
	full := normalizePlace(text)
	if scopeLimit.MatchString(full) || excludesIndia.MatchString(full) || residence.MatchString(full) || clearance.MatchString(text) {
		return false
	}
	if offer {
		// A separate worker requirement is not a head-office address.
		if address != label && (hasRemoteWord(address) || countryLimit.MatchString(normalizePlace(address))) {
			return false
		}
		s.scope = 2
		if containsTerm(label, "india") {
			s.countries["IN"] = true
			s.scope = 4
		}
	} else if cities := indiaOffices(label); len(cities) > 0 {
		// The address confirms the very same town in a foreign country.
		if country != "" && slices.Contains(cities, IndiaCity(loc.City)) {
			return false
		}
		s.cities = cities
		s.countries["IN"] = true
		if s.remote {
			s.scope = 4
		}
	} else {
		remote := loc.Remote != nil && *loc.Remote || hasRemoteWord(workplaceRemote(label))
		if !remote || !regionFirst(label) || !regionalAddress(loc, country, label) {
			return false
		}
		s.scope = 3
		s.foreign = true
	}
	if country != "" {
		s.countries[country] = true
	}
	for _, code := range findCountries(text) {
		s.countries[code] = true
	}
	s.recognized = true
	return true
}

// Require a country and a whole known city, either alone or as one of
// several country - town entries. A street or market reference is insufficient.
var officePair = regexp.MustCompile(`^([\p{L} .]+?)\s*[-–—]\s*([\p{L} .’'-]+)$`)

func indiaOffices(label string) []string {
	if !containsTerm(label, "india") {
		return nil
	}
	if town, suffix, ok := strings.Cut(label, ","); ok && strings.TrimSpace(suffix) == "india" {
		if city := IndiaCity(town); city != "" {
			return []string{city}
		}
	}
	if name, ok := strings.CutPrefix(normalizePlace(label), "india "); ok && !strings.ContainsAny(label, "/;|") {
		if city := IndiaCity(name); city != "" {
			return []string{city}
		}
	}
	return listedIndiaCities(label)
}

// HasIndianOfficeList identifies a comma list of country - city pairs
// before a reader interprets the final office as a country suffix.
func HasIndianOfficeList(text string) bool {
	return strings.Contains(text, ",") && len(listedIndiaCities(strings.ToLower(text))) > 0
}

func listedIndiaCities(label string) []string {
	var cities []string
	for _, part := range strings.Split(label, ",") {
		pair := officePair.FindStringSubmatch(strings.TrimSpace(part))
		if pair == nil {
			return nil
		}
		switch CountryNameCode(pair[1]) {
		case "":
			return nil
		case "IN":
			city := IndiaCity(pair[2])
			if city == "" {
				return nil
			}
			cities = appendUniq(cities, city)
		}
	}
	return cities
}

// A structured country still wins over a single country qualifier, a
// reversed list, or a partial match. A region-led enumeration must name
// multiple APAC members, each in full.
var regionStart = regexp.MustCompile(`^` + indiaRegion + `\b`)
var memberSeparator = regexp.MustCompile(`[,;/|&]|\b(?:and|or)\b`)

func regionFirst(label string) bool {
	name := withoutRemoteLabel(label)
	if regionName.MatchString(name) {
		return true
	}
	if !regionStart.MatchString(name) {
		return false
	}
	parts := memberSeparator.Split(label, -1)
	if len(parts) < 2 {
		return false
	}
	members := map[string]bool{}
	for i, part := range parts {
		// Strip the mode only at the ends of the whole enumeration.
		// A member such as "Remote: Australia" is a country requirement.
		name := normalizePlace(part)
		if i == 0 {
			name = strings.TrimSpace(remotePrefix.ReplaceAllString(name, ""))
			name = strings.TrimSpace(regionStart.ReplaceAllString(name, ""))
			if name == "" {
				continue
			}
		}
		if i == len(parts)-1 {
			name = strings.TrimSpace(remoteSuffix.ReplaceAllString(name, ""))
		}
		code := canonicalCountry(name)
		if code != "IN" && !apacCountry(code) {
			return false
		}
		members[code] = true
	}
	return len(members) >= 2
}

func regionalAddress(loc Loc, country, label string) bool {
	if country != "" && !apacCountry(country) {
		return false
	}
	if loc.Label != "" {
		rest := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(loc.Text)), label)
		if hasRemoteWord(rest) || countryLimit.MatchString(normalizePlace(rest)) {
			return false
		}
	}
	known := country != ""
	for _, field := range []string{loc.City, loc.Region} {
		field = strings.ToLower(strings.TrimSpace(field))
		if field == "" || field == label {
			continue
		}
		if hasRemoteWord(field) || countryLimit.MatchString(normalizePlace(field)) {
			return false
		}
		for _, code := range findCountries(field) {
			if !apacCountry(code) {
				return false
			}
			known = true
		}
		if apacPlace.MatchString(normalizePlace(field)) {
			known = true
		} else if hasForeignPlace(field) {
			return false
		}
	}
	return known
}
