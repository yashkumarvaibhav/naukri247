package filter

import (
	"slices"
	"strings"
)

// These patterns consume whole fields. A substring match would also pick up
// e.g. a university, a client address or the first half of a mixed list.
var (
	cityField     = rx(`^(?:(?:(?:job|work|base|primary|posting|role) )?locations?(?: for this role)?|place of (?:posting|work)|worksite|city)(?: *[:=–—-] *| (?:is|will be) | +|$)(.*)$`)
	basedField    = rx(`^(?:(?:(?:this|the) (?:role|position|job)|you) (?:is|will be|are) )?based (?:in|out of)\b *:? *(.*)$`)
	cityExclude   = rx(`^(?:about (?:us|the company|the client|our company)|company (?:facts|overview|profile|details|information|info)|our (?:locations|offices|company|client|customers)|(?:client|customer|employer) (?:details|profile|information|facts)|about (?:our clients?|the employer)|office locations?|company name|headquarters?|head office|who we are|benefits|education|travel|contact us|application form|founded|industry|employees|company size|website)\b`)
	cityResume    = rx(`^(?:job (?:details|description|summary)|role (?:details|summary)|about (?:the|this) (?:job|role|position)|responsibilities|requirements)\b`)
	otherJobs     = rx(`\b(?:(?:similar jobs|(?:other|another|related|more|additional) (?:locations?|openings?|jobs?|positions?|vacanc(?:y|ies)|roles?))|also hiring|also looking for)\b`)
	citySeparator = rx(` *(?:[,/;&|]|\band\b|\bor\b| [–—-] ) *`)
	cityMode      = rx(`(?: *,? *\((?:hybrid|on-?site|work from office|wfo|hybrid/onsite)\)|[, ]+ *(?:hybrid|on-?site|wfo))$`)
	titleContext  = rx(`\b(?:teams?|projects?|clients?|customers?|university|college|campus|language|territory|travel|market|region|office|remote|wfh|time zone|preferred|preference|product name|code name|codename)\b`)
)

func cityList(value string, title bool) ([]string, string) {
	value = strings.TrimSpace(strings.TrimSuffix(value, "."))
	if !title && (hasForeignPlace(value) || len(findCountries(value)) > 0) {
		return nil, "foreign"
	}
	value = cityMode.ReplaceAllString(value, "")
	if head, state, ok := strings.Cut(value, " ("); ok && strings.HasSuffix(state, ")") && IndiaStateName(strings.TrimSuffix(state, ")")) && exactCity(strings.TrimSuffix(state, ")")) == "" {
		value = head
	}
	var names []string
	for _, part := range citySeparator.Split(value, -1) {
		part = strings.TrimSpace(strings.TrimSuffix(part, " india"))
		switch part {
		case "india", "in", "ind", "pan india", "pan-india":
			continue
		case "thane", "goa":
			return nil, "unclear"
		}
		name := exactCity(part)
		if name == "" {
			if IndiaStateName(part) && (!title || len(names) > 0) {
				continue
			}
			return nil, "unclear"
		}
		names = appendUniq(names, name)
	}
	if len(names) > 20 {
		return nil, "unclear"
	}
	sortStrings(names)
	return names, ""
}

func exactCity(part string) string {
	switch part {
	case "blr", "blore", "bglr":
		return "Bengaluru"
	case "hyd":
		return "Hyderabad"
	case "chn":
		return "Chennai"
	case "pnq":
		return "Pune"
	case "ggn":
		return "Gurugram"
	case "mum":
		return "Mumbai"
	case "delhi-ncr":
		return "Delhi NCR"
	}
	for _, a := range cityAliases {
		if part == a.from {
			return a.canon
		}
	}
	for _, a := range displayCities {
		if part == a.name && a.state == "" {
			return a.city
		}
	}
	return ""
}

func cityTitle(title string) []string {
	if titleContext.MatchString(title) || strings.Contains(title, "product -") || hasForeignPlace(title) || ForeignWorksite(title) {
		return nil
	}
	// A whole trailing qualifier, including a parenthesized list. Never
	// salvage the last city from an unknown slash-separated alternative.
	if before, after, ok := strings.Cut(title, "] "); ok && strings.HasPrefix(before, "[") && after != "" && !strings.ContainsAny(after, "-|(") {
		names, _ := cityList(before[1:], true)
		return names
	}
	if prefix, rest, ok := strings.Cut(title, " | "); ok && !strings.ContainsAny(rest, "-|(") && rest != "" {
		if names, _ := cityList(prefix, true); len(names) > 0 {
			return names
		}
	}
	title = strings.TrimSuffix(strings.TrimSuffix(title, ")"), "]")
	for i, r := range title {
		if i == 0 || !strings.ContainsRune("-–—|(@,_[", r) {
			continue
		}
		if r == ',' && strings.ContainsAny(title[:i], "/|") {
			continue
		}
		if names, _ := cityList(strings.TrimSpace(title[i+len(string(r)):]), true); len(names) > 0 {
			return names
		}
	}
	return nil
}

// CityText is display-only. The caller has already accepted the canonical
// posting and checked source locations, country and work mode.
func CityText(title, text string) ([]string, string) {
	if len(text) > 200000 || len(title) > 512 {
		return nil, "unclear"
	}
	title = strings.Join(strings.Fields(strings.ToLower(title)), " ")
	var names []string
	excluded, pending := false, false
	for raw := range strings.SplitSeq(strings.ToLower(text), "\n") {
		line := strings.TrimLeft(strings.TrimSpace(raw), " \t*•–—-")
		if line == "" {
			continue
		}
		if len(names) > 0 && (strings.HasPrefix(line, "/") || strings.HasPrefix(line, "or ") || strings.HasPrefix(line, "and/or ")) {
			return nil, "unclear"
		}
		if len(names) > 0 && (strings.HasPrefix(line, "founded:") || strings.HasPrefix(line, "company size:")) {
			return nil, "unclear"
		}
		if (strings.Contains(line, "other") || strings.Contains(line, "similar") || strings.Contains(line, "related") || strings.Contains(line, "more ") || strings.Contains(line, "additional") || strings.Contains(line, "also ")) && otherJobs.MatchString(line) {
			return nil, "unclear"
		}
		if !pending {
			if cityExclude.MatchString(line) {
				excluded = true
				continue
			}
			if excluded && cityResume.MatchString(line) {
				excluded = false
			}
			if excluded || !strings.Contains(line, "locat") && !strings.Contains(line, "based") && !strings.HasPrefix(line, "city") && !strings.HasPrefix(line, "place of") && !strings.HasPrefix(line, "worksite") {
				continue
			}
			line = strings.Join(strings.Fields(line), " ")
			match := cityField.FindStringSubmatch(line)
			if match == nil {
				match = basedField.FindStringSubmatch(line)
			}
			if match == nil {
				continue
			}
			line = match[1]
			if line == "" {
				pending = true
				continue
			}
		}
		pending = false
		if len(line) > 256 {
			return nil, "unclear"
		}
		cities, reason := cityList(strings.Join(strings.Fields(line), " "), false)
		if reason != "" {
			return nil, reason
		}
		if len(cities) == 0 {
			continue
		}
		if len(names) > 0 && !slices.Equal(names, cities) {
			return nil, "conflict"
		}
		names = cities
	}
	if pending {
		return nil, "unclear"
	}
	suffix := cityTitle(title)
	if len(names) > 0 {
		if len(suffix) > 0 && !slices.Equal(suffix, names) {
			return nil, "conflict"
		}
		return names, "text"
	}
	if len(suffix) > 0 {
		return suffix, "title"
	}
	return nil, "none"
}
