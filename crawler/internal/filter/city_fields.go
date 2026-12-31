package filter

import (
	"slices"
	"strings"
)

const locationLabel = `(?:(?:(?:job|work|base|primary|posting|role|(?:joining (?:&|and) )?project) )?location(?:s|\(s\))?(?: for this role| of work)?|place of (?:posting|work)|worksite|city|positions in)`

var (
	cityField       = rx(`\b(?:` + locationLabel + `|(?:(?:this|the) (?:role|position|job)|you) (?:is|will be|are) based (?:in|out of)|(?:role|job|position),? (?:is |will be )?based (?:in|out of)|(?:^|[.!?] )(?:office-)?based (?:in|out of))(?: *[:=–—-] *| (?:is|will be) | +|$)`)
	sentenceEnd     = rx(`[!?]|\. +`)
	unrelatedPrefix = rx(`\b(?:interview|preferred|current|previous|client|customer|company|office|headquarters|travel|test|exam|training|campus|college|university|other|secondary|alternate|home|candidate|event|venue|relocation|desired|based|geo)\b(?:[ -]+[a-z]+)?[ :-]*$`)
	companyFact     = rx(`^(?:company (?:facts|profile|details|information|info|name|size|website)|(?:client|customer|employer) (?:details|profile|information|facts)|our (?:locations|offices|clients?)|office locations?|headquarters?|head office|founded|industry|employees|size|website|interview(?: details| venue)?|education details|contact us|application form) *(?:[:=–—-]|$)`)
	fieldCaution    = rx(`^(?:preferred|preference|interview|work from home|wfh)\b`)
	companyIntro    = rx(`^(?:about (?:us|the company|the client|our company|the employer)|who we are|company) *:?$`)
	jobStart        = rx(`^(?:job|role) (?:details|description|summary|title)\b`)
	otherJobs       = rx(`\b(?:(?:similar jobs|related jobs|related openings|(?:other|another|more|additional) (?:locations?|openings?|jobs?|positions?|vacanc(?:y|ies)|roles?))|also hiring|also looking for)\b`)
	cityRemote      = rx(`\b(?:remote(?:ly)?|work(?:ing)?[ -]*from[ -]*home|w[. -]*f[. -]*h|home[- ]based|virtual)\b`)
	remoteOption    = rx(`^(?:fully |partially )?(?:remote|wfh|virtual|work from home)(?:$| *[(,/–-]| +(?:work|option|only|within|in|from)\b)`)
	workArrangement = rx(`(?:^|[|· ])(?:work(?:ing)? mode|work arrangement|workplace|location type) *[:–=-] *[^|·]*$`)
	officePrefix    = rx(`^on[ -]?site (?:from|at) [a-z0-9 .-]*office *: *`)
	placeholder     = rx(`^(?:offshore|education|experience|[0-9]+ *(?:[-–] *[0-9]+)? *\+? *(?:years?|yrs?)) *:?$`)
)

// Discard prose mentions before splitting fields. Otherwise a phrase
// like "client location" can hide a conflicting city later in the clause.
func fieldStarts(s string) [][]int {
	matches := cityField.FindAllStringIndex(s, -1)
	fields := matches[:0]
	for _, m := range matches {
		prefix := s[max(0, m[0]-64):m[0]]
		if unrelatedPrefix.MatchString(prefix) || strings.HasSuffix(prefix, "sri ") && strings.HasPrefix(s[m[0]:], "city") {
			continue
		}
		if m[0] > 0 && !strings.ContainsAny(s[m[0]:m[1]], ":=–—-") {
			value := s[m[1]:]
			if _, rest := placePrefix(value); rest == value && !remoteOption.MatchString(value) && !hasForeignPlace(value[:min(len(value), 64)]) {
				continue
			}
		}
		fields = append(fields, m)
	}
	return fields
}

func fieldCities(value string) ([]string, string) {
	value = strings.Trim(value, " :;,.")
	if end := sentenceEnd.FindStringIndex(value); end != nil {
		value = value[:end[0]]
	}
	if value == "" {
		return nil, "unclear"
	}
	if placeholder.MatchString(value) || strings.HasPrefix(value, "& ") {
		return nil, ""
	}
	if cityRemote.MatchString(value) {
		return nil, "unclear"
	}
	if hasForeignPlace(value) || len(findCountries(value)) > 0 {
		return nil, "foreign"
	}
	if prefix := officePrefix.FindString(value); prefix != "" && !strings.Contains(prefix, "client") && !strings.Contains(prefix, "customer") && len(findCities(prefix)) == 0 {
		value = strings.TrimPrefix(value, prefix)
	}
	return workplaceCities(value)
}

// CityText runs after acceptance. Context is local to each field, so an
// introductory paragraph cannot hide job metadata later in the posting.
func CityText(title, text string) ([]string, string) {
	if len(text) > 200000 || len(title) > 512 {
		return nil, "unclear"
	}
	title = strings.Join(strings.Fields(strings.ToLower(title)), " ")
	lines := strings.Split(strings.ToLower(text), "\n")
	n := 0
	for _, raw := range lines {
		line := strings.TrimLeft(strings.TrimSpace(raw), " \t*•●▪◦–—-📍")
		if line != "" {
			lines[n] = line
			n++
		}
	}
	lines = lines[:n]
	var names []string
	descriptions := 0
	for i, line := range lines {
		if strings.HasPrefix(line, "job description:") {
			descriptions++
		}
		if len(names) > 0 && (strings.HasPrefix(line, "/") || strings.HasPrefix(line, "or ") || strings.HasPrefix(line, "and/or ")) {
			return nil, "unclear"
		}
		if (strings.Contains(line, "other") || strings.Contains(line, "similar") || strings.Contains(line, "related") || strings.Contains(line, "more ") || strings.Contains(line, "additional") || strings.Contains(line, "also ")) && otherJobs.MatchString(line) {
			return nil, "unclear"
		}
		if !strings.Contains(line, "location") && !strings.Contains(line, "based") && !strings.Contains(line, "city") && !strings.Contains(line, "place of") && !strings.Contains(line, "worksite") && !strings.Contains(line, "positions in") {
			continue
		}
		prev, next := "", ""
		if i > 0 {
			prev = lines[i-1]
		}
		if i+1 < n {
			next = lines[i+1]
		}
		parts := strings.FieldsFunc(line, func(r rune) bool { return r == '|' || r == '·' })
		for j, segment := range parts {
			segment = strings.Join(strings.Fields(segment), " ")
			matches := fieldStarts(segment)
			for k, m := range matches {
				end := len(segment)
				if k+1 < len(matches) {
					end = matches[k+1][0]
				}
				value := strings.TrimSpace(segment[m[1]:end])
				if companyFact.MatchString(prev) || companyIntro.MatchString(prev) && (jobStart.MatchString(next) && strings.HasPrefix(segment, "location") || strings.HasPrefix(segment, "based ")) {
					continue
				}
				if value == "" {
					if next == "" {
						return nil, "unclear"
					}
					value = strings.Join(strings.Fields(next), " ")
				}
				if companyFact.MatchString(next) || conflictingField(parts, j) || remoteMode(next) || remoteMode(prev) {
					return nil, "unclear"
				}
				cities, reason := fieldCities(value)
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
		}
	}
	if descriptions > 1 && len(names) > 0 {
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

// Check the neighbouring metadata, not arbitrary mentions of remote
// access, customers or international teams in the rest of the description.
func conflictingField(parts []string, index int) bool {
	for _, j := range []int{index - 1, index + 1} {
		if j < 0 || j >= len(parts) {
			continue
		}
		part := strings.TrimSpace(parts[j])
		if companyFact.MatchString(part) || fieldCaution.MatchString(part) || remoteMode(part) {
			return true
		}
		if len(part) < 80 && !strings.Contains(part, ":") && (hasForeignPlace(part) || len(findCountries(part)) > 0) {
			return true
		}
	}
	return false
}

func remoteMode(part string) bool {
	return cityRemote.MatchString(part) && (workArrangement.MatchString(part) || remoteOption.MatchString(part))
}
