package filter

import (
	"strings"
)

// These patterns consume whole fields. A substring match would also pick up
// e.g. a university, a client address or the first half of a mixed list.
var (
	citySeparator = rx(` *(?:[,/;&|]|\band\b|\bor\b| [–—-] ) *`)
	cityMode      = rx(`(?: *,? *\((?:hybrid|on-?site|work from office|wfo|hybrid/onsite)\)|[, ]+ *(?:hybrid|on-?site|wfo))$`)
	titleContext  = rx(`\b(?:teams?|projects?|interviews?|venue|clients?|customers?|university|college|campus|language|territory|travel|market|region|office|remote|wfh|time zone|preferred|preference|product name|code name|codename)\b`)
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
	case "banglore", "blr", "blore", "bglr":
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
	context := strings.NewReplacer("project manager", "manager", "project management", "management").Replace(title)
	if titleContext.MatchString(context) || cityRemote.MatchString(title) || strings.Contains(title, "product -") || hasForeignPlace(title) || ForeignWorksite(title) {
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
	title = cityMode.ReplaceAllString(title, "")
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
	// A city can also be a complete middle component. Keep comma lists
	// together, including when the title starts with a skills list.
	parts := strings.FieldsFunc(title, func(r rune) bool { return strings.ContainsRune("-–—|", r) })
	for i := 1; i+1 < len(parts); i++ {
		if names, _ := cityList(strings.TrimSpace(parts[i]), true); len(names) > 0 {
			return names
		}
	}
	// A slash is also a city-list separator. Only use the inside of a
	// delimited component if the complete inside is a place list.
	if _, tail, ok := strings.Cut(title, "/"); ok {
		if j := strings.LastIndexByte(tail, '/'); j > 0 {
			if names, _ := cityList(strings.TrimSpace(tail[:j]), true); len(names) > 0 {
				return names
			}
		}
	}
	return nil
}
