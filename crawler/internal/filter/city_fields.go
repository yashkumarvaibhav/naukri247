package filter

import (
	"slices"
	"strings"
)

const locationLabel = `(?:(?:(?:job|work|base|primary|posting|role|(?:joining (?:&|and) )?project) )?location(?:s|\(s\))?(?: for this role| of work)?|place of (?:posting|work)|worksite|city|positions in)`

var (
	cityField       = rx(`^` + locationLabel + `(?: *[:=–—-] *| (?:is|will be) | +|$)(.*)$`)
	inlineField     = rx(`\b` + locationLabel + ` *[:=] *`)
	unrelatedPrefix = rx(`\b(?:interview|preferred|current|previous|client|customer|company|office|headquarters|travel|test|exam|training|campus|college|university|other|secondary|alternate|home|candidate|event|venue|relocation|desired)\b`)
	nextField       = rx(`(?:^|[,; ]+)(?:experience(?: required)?|qualifications?|education|employment(?: type)?|(?:job )?type|shift(?: timings?)?|work(?:ing)? mode|notice period|openings?|(?:number|no\.?) of (?:openings?|positions?)|department|role level|salary|joining(?: date)?)(?: *[:=–—-]| [0-9])`)
	basedField      = rx(`(?:^|[.!?] +)(?:(?:(?:this|the) (?:role|position|job)|you) (?:is|will be|are) |this is an? (?:hybrid|on[- ]?site) (?:role|position|job),? |office-)?based (?:in|out of)\b *:? *([^.!?]+)`)
	companyFact     = rx(`^(?:company (?:facts|profile|details|information|info|name|size|website)|(?:client|customer|employer) (?:details|profile|information|facts)|our (?:locations|offices|clients?)|office locations?|headquarters?|head office|founded|industry|employees|size|website|interview(?: details| venue)?|education details|contact us|application form) *(?:[:=–—-]|$)`)
	companyIntro    = rx(`^(?:about (?:us|the company|the client|our company|the employer)|who we are|company) *:?$`)
	jobStart        = rx(`^(?:job|role) (?:details|description|summary|title)\b`)
	otherJobs       = rx(`\b(?:(?:similar jobs|related jobs|related openings|(?:other|another|more|additional) (?:locations?|openings?|jobs?|positions?|vacanc(?:y|ies)|roles?))|also hiring|also looking for)\b`)
	cityRemote      = rx(`\b(?:remote(?:ly)?|work(?:ing)?[ -]*from[ -]*home|w[. -]*f[. -]*h|home[- ]based|virtual)\b`)
	remoteOption    = rx(`^(?:fully |partially )?(?:remote|wfh|virtual|work from home)(?:$| *[(,/–-]| +(?:work|option|only|within|in|from)\b)`)
	workArrangement = rx(`(?:^|[|· ])(?:work(?:ing)? mode|work arrangement|workplace|location type) *[:–=-] *[^|·]*$`)
	officePrefix    = rx(`^on[ -]?site (?:from|at) [a-z0-9 .-]*office *: *`)
	roleClause      = rx(`, (?:this|the) (?:role|position|job)\b`)
	placeholder     = rx(`^(?:offshore|education|experience|[0-9]+ *(?:[-–] *[0-9]+)? *\+? *(?:years?|yrs?)) *:?$`)
)

// A flattened job header may follow the title. Do not reinterpret an
// interview, preference, company or customer field as a job field.
func locationValue(line string) (string, bool) {
	if m := cityField.FindStringSubmatch(line); m != nil {
		return m[1], true
	}
	if m := basedField.FindStringSubmatch(line); m != nil {
		place := m[1]
		if i := roleClause.FindStringIndex(place); i != nil {
			place = place[:i[0]]
		}
		return place, true
	}
	if loc := inlineField.FindStringIndex(line); loc != nil {
		prefix := line[:loc[0]]
		if !unrelatedPrefix.MatchString(prefix) && (nextField.MatchString(line[loc[1]:]) || strings.HasSuffix(prefix, ". ")) {
			return line[loc[1]:], true
		}
	}
	return "", false
}

func fieldCities(value string) ([]string, string) {
	if end := strings.Index(value, ". "); end > 0 && !strings.HasSuffix(value[:end], "no") && !strings.Contains(value[:end], "(") {
		value = value[:end]
	}
	if i := nextField.FindStringIndex(value); i != nil && strings.Count(value[:i[0]], "(") == strings.Count(value[:i[0]], ")") {
		value = value[:i[0]]
	}
	value = strings.Trim(value, " ,;.")
	if len(value) > 256 {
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
		for _, segment := range strings.FieldsFunc(line, func(r rune) bool { return r == '|' || r == '·' }) {
			segment = strings.Join(strings.Fields(segment), " ")
			value, ok := locationValue(segment)
			if !ok {
				continue
			}
			if companyFact.MatchString(prev) || companyIntro.MatchString(prev) && (jobStart.MatchString(next) || strings.HasPrefix(segment, "based ")) {
				continue
			}
			if value == "" {
				if next == "" {
					return nil, "unclear"
				}
				value = strings.Join(strings.Fields(next), " ")
			}
			if companyFact.MatchString(next) || cityRemote.MatchString(value) || remoteField(line) {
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

// A remote work-mode field vetoes the location. Technical terms such as
// remote access elsewhere in a description are not workplace evidence.
func remoteField(line string) bool {
	if !cityRemote.MatchString(line) {
		return false
	}
	for _, part := range strings.FieldsFunc(line, func(r rune) bool { return r == '|' || r == '·' }) {
		part = strings.TrimSpace(part)
		if cityRemote.MatchString(part) && (workArrangement.MatchString(part) || remoteOption.MatchString(part)) {
			return true
		}
	}
	return false
}
