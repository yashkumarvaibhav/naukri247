package filter

import (
	"slices"
	"strings"
)

const ownYears = `[0-9]{1,2}(?: *[-–—] *[0-9]{1,2})? *\+? *(?:years?|yrs?)\b`

var (
	ownContinuation = rx(`(?i)(?:\n *(?:[/|,&;]|(?:or|and)\b)|[.!?] +or\b)`)
	ownStop         = rx(`(?i)\b(?:apply(?: now| here| for this (?:role|position|job))?|application form|your details|personal details|full name|first name|upload (?:your )?(?:resume|cv)|contact(?: us)?|address|headquarters?|hq|head office|corporate office|registered office|office locations?|company (?:details|profile|locations?)|our (?:locations|offices)|office (?:directory|locations?)|branch offices?|(?:related|similar|other|more|next) (?:roles?|positions?|openings?|jobs?)|other vacancies|current openings|more opportunities|about us|about the company)\b`)
	ownRisk         = rx(`(?i)\b(?:clients?|customers?|travel|business trips?|interviews?|offices|office directory|venue|preferences?|preferred|preferably|candidate|relocation|training|campus|current (?:location|city)|previous (?:location|city)|home (?:location|city)|office address|anywhere|work from anywhere|wfa|tbd|unknown|unspecified|overseas|abroad)\b`)
	ownLabel        = rx(`(?i)\b(?:location (?:&|and) engagement|` + locationLabel + `|(?:this|the) (?:position|job|role) (?:is|will be) (?:located (?:in|at)|based (?:in|out of|at)|stationed in|in|at)|you will be based (?:in|out of)|(?:this|the) (?:role|position|job) requires you to work (?:in|from)|(?:role|job|position) based (?:in|out of))\b(?: *[:=–—-] *| (?:is|will be) |[ \n]+|$)`)
	ownEnd          = rx(`(?i)[.!?\n]|\b(?:experience|requirements|responsibilities|skills|salary|job description|employment type|job type|full[ -]time|part[ -]time|apply|\d+ *years?)\b`)
	ownType         = rx(`(?i)\b(?:full|part)[ -]time +(.{1,140}?) +\| *india +apply\b`)
	ownTail         = rx(`(?i)\b` + ownYears + ` *, *(?:full|part)[ -]time *, *([^.!?\n]{1,140}?)(?:[.!?\n]| +apply\b|$)`)
	ownBefore       = rx(`(?i)\b(?:experience *: *` + ownYears + `|` + ownYears + ` +apply\b)`)
	ownSite         = rx(`^([a-zA-Z ]+?) (?:[A-Z]{2,6}|[-–—] [A-Za-z]{2,20}(?: [A-Za-z]{2,20})?)$`)
	ownArea         = rx(`^[a-z]{2,24}(?: [a-z]{2,24})?(?:yard|view| park| nagar| road| layout| sector)$`)
	ownMode         = rx(`(?i) *(?:\((?:offshore|on-site|onsite|hybrid|in office)\)|, *(?:in office|onsite|hybrid))$`)
)

// OwnPageCities uses only the selected job and its transient listing, never
// a URL. Keep the inputs separate so neither can complete the other's field.
func OwnPageCities(title, body, card string) ([]string, string) {
	if card == body {
		card = ""
	}
	if len(title) > 512 || len(body)+len(card) > 200000 {
		return nil, "unclear"
	}
	title = strings.Join(strings.Fields(strings.ToLower(title)), " ")
	names := cityTitle(title)
	origin := "title"
	for _, text := range []string{body, card} {
		if text == "" {
			continue
		}
		cities, reason := ownBlock(title, text)
		if reason != "" {
			return nil, reason
		}
		if len(cities) == 0 {
			continue
		}
		if len(names) > 0 && !slices.Equal(names, cities) {
			return nil, "conflict"
		}
		names, origin = cities, "text"
	}
	if len(names) == 0 {
		return nil, "none"
	}
	return names, origin
}

func ownBlock(title, text string) ([]string, string) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	text = strings.TrimSpace(strings.Join(lines, "\n"))
	flat := strings.Join(strings.Fields(text), " ")
	low := strings.ToLower(flat)
	if ownContinuation.MatchString(flat) || ownContinuation.MatchString(text) || otherJobs.MatchString(low) || cityRemote.MatchString(low) || strings.Count(low, "job description:") > 1 {
		return nil, "unclear"
	}
	// Retain the first Apply as a closing delimiter, never the next card.
	if stop := ownStop.FindStringIndex(flat); stop != nil {
		if strings.HasPrefix(strings.ToLower(flat[stop[0]:stop[1]]), "apply") && ownStop.MatchString(flat[stop[1]:]) && strings.Contains(strings.ToLower(flat[stop[1]:]), "apply") {
			return nil, "unclear"
		}
		flat = flat[:stop[1]]
		text = flat
	}
	if ownRisk.MatchString(flat) {
		return nil, "unclear"
	}
	var names []string
	add := func(value string, area, sites bool) string {
		cities, why := ownList(value, area, sites)
		if why != "" {
			return why
		}
		if len(cities) == 0 {
			return ""
		}
		if len(names) > 0 && !slices.Equal(names, cities) {
			return "conflict"
		}
		names = cities
		return ""
	}
	labels := ownLabel.FindAllStringIndex(text, 25)
	if len(labels) > 24 {
		return nil, "unclear"
	}
	for i, m := range labels {
		end := len(text)
		if i+1 < len(labels) {
			end = labels[i+1][0]
		}
		value := strings.TrimSpace(text[m[1]:end])
		if at := ownEnd.FindStringIndex(value); at != nil {
			if value[at[0]] == '\n' {
				next, _, _ := strings.Cut(strings.TrimSpace(value[at[1]:]), "\n")
				next = strings.ToLower(next)
				if city, _ := placePrefix(next); city != "" || hasForeignPlace(next) || len(findCountries(next)) > 0 {
					return nil, "unclear"
				}
			}
			value = value[:at[0]]
		}
		if why := add(strings.TrimSpace(value), false, false); why != "" {
			return nil, why
		}
	}
	for _, m := range ownType.FindAllStringSubmatch(flat, -1) {
		if why := add(m[1], true, false); why != "" {
			return nil, why
		}
	}
	for _, m := range ownTail.FindAllStringSubmatch(flat, -1) {
		if why := add(m[1], false, false); why != "" {
			return nil, why
		}
	}
	// A bare place must start the card (possibly after its exact title)
	// immediately before experience, with no intervening prose.
	if m := ownBefore.FindStringIndex(flat); m != nil {
		head := strings.TrimSpace(flat[:m[0]])
		if title != "" && len(head) > len(title) && strings.EqualFold(head[:len(title)+1], title+" ") {
			head = strings.TrimSpace(head[len(title):])
		}
		if !ownLabel.MatchString(head) && strings.Contains(head, ",") && len(head) <= 240 {
			sites := !strings.HasPrefix(strings.ToLower(flat[m[0]:]), "experience")
			if !sites && !IndiaStateName(head[strings.LastIndex(head, ",")+1:]) {
				return nil, "unclear"
			}
			if why := add(head, false, sites); why != "" {
				return nil, why
			}
		}
	}
	return names, ""
}

func ownList(value string, area, sites bool) ([]string, string) {
	low := strings.ToLower(value)
	if len(value) > 240 || cityRemote.MatchString(low) || ownRisk.MatchString(low) {
		return nil, "unclear"
	}
	if hasForeignPlace(low) || len(findCountries(low)) > 0 {
		return nil, "foreign"
	}
	value = ownMode.ReplaceAllString(value, "")
	// State and country suffixes may qualify a city after a comma.
	// Across a slash or "or" they are unresolved worksite alternatives.
	parts := strings.Split(value, ",")
	var separators [][]int
	if !sites {
		value = strings.ToLower(value)
		parts = citySeparator.Split(value, -1)
		separators = citySeparator.FindAllStringIndex(value, -1)
	}
	if len(parts) > 24 {
		return nil, "unclear"
	}
	var names []string
	var uncertain, anchored []string
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if sites {
			if m := ownSite.FindStringSubmatch(part); m != nil {
				tail := strings.ToLower(part[len(m[1]):])
				if otherCity(tail, nil) || notArea.MatchString(tail) {
					return nil, "unclear"
				}
				// An unfamiliar dash suffix alone could be another city.
				// Require a second site in that city with an area marker.
				base := exactCity(strings.ToLower(m[1]))
				if strings.ContainsAny(tail, "-–—") {
					if ownArea.MatchString(strings.TrimLeft(tail, " -–—")) {
						anchored = appendUniq(anchored, base)
					} else {
						uncertain = appendUniq(uncertain, base)
					}
				}
				part = m[1]
			}
		}
		key := strings.ToLower(part)
		if key == "india" || IndiaStateName(key) && exactCity(key) == "" {
			if sites || len(parts) > 1 && (i == 0 || strings.TrimSpace(value[separators[i-1][0]:separators[i-1][1]]) != ",") {
				return nil, "unclear"
			}
			continue
		}
		city := exactCity(key)
		if city == "" && i+1 < len(parts) {
			state := strings.ToLower(strings.TrimSpace(parts[i+1]))
			for _, alias := range displayCities {
				if alias.name == key && alias.state != "" && alias.state == state {
					city = alias.city
					break
				}
			}
		}
		if city == "" && area && i == 0 && len(parts) == 2 && ownArea.MatchString(key) && !notArea.MatchString(key) {
			continue
		}
		if city == "" || city == "Thane" || city == "Goa" {
			return nil, "unclear"
		}
		names = appendUniq(names, city)
	}
	for _, city := range uncertain {
		if !slices.Contains(anchored, city) {
			return nil, "unclear"
		}
	}
	if len(names) > 20 {
		return nil, "unclear"
	}
	sortStrings(names)
	return names, ""
}
