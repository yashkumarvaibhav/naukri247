package filter

import (
	"regexp"
	"sort"
	"strings"
)

var (
	wideField  = regexp.MustCompile(`(?im)^[ \t•*-]*(?:(?:(?:job|work) +)?location(?: of work)?|place of work)[ \t]*[:–-][ \t]*([^\r\n]{1,160})\r?$`)
	wideMode   = regexp.MustCompile(`(?im)^[ \t]*work mode[ \t]*[:–-][ \t]*(remote|fully remote|work from home|wfh)[ \t]*\r?$`)
	siteCode   = regexp.MustCompile(`^([a-z]+)\s+-\s+[0-9]{2,5}[a-z]?\s+-\s+[a-z /]+,\s*india$`)
	officeDay  = regexp.MustCompile(`(?i)\b(?:hybrid|(?:visit|attend|come to) (?:the )?office|office days?|days? (?:a week |per week )?(?:at|in|from) (?:the )?office|work from office|wfo|on-?site)\b`)
	wideSep    = regexp.MustCompile(`[^\pL\pN]+`)
	wideNoise  = regexp.MustCompile(`\b(?:office|interview|headquarters|address|road|street|ltd|limited|pvt|technologies|software|solutions|services|bus|labs|abroad|willing|ready|relocate|except|excluding|not|outside)\b`)
	wideStates = strings.Split("Andhra Pradesh|Arunachal Pradesh|Assam|Bihar|Chhattisgarh|Goa|Gujarat|Haryana|Himachal Pradesh|Jharkhand|Karnataka|Kerala|Madhya Pradesh|Maharashtra|Manipur|Meghalaya|Mizoram|Nagaland|Odisha|Punjab|Rajasthan|Sikkim|Tamil Nadu|Telangana|Tripura|Uttar Pradesh|Uttarakhand|West Bengal|Jammu and Kashmir|Ladakh", "|")
)

// Reject explicit state conflicts even for otherwise distinctive aliases.
var townStates = map[string]string{
	"sanand": "gujarat", "mundra": "gujarat", "ernakulam": "kerala", "thrissur": "kerala",
	"ratnagiri": "maharashtra", "margao": "goa", "chhatrapati sambhajinagar": "maharashtra",
	"amaravathi": "andhra pradesh", "jodhpur": "rajasthan",
}

type area struct {
	india, remote, global, apac, across, mixed bool
	states, cities                             []string
}

func (a *area) read(field string) {
	s := strings.TrimSpace(wideSep.ReplaceAllString(strings.ToLower(strings.ReplaceAll(field, "ā", "a")), " "))
	if s == "" || wideNoise.MatchString(s) {
		return
	}
	has := func(term string) bool { return containsTerm(s, term) }
	if has("hybrid") || has("onsite") {
		a.mixed = true
	}
	// A trailing IN must not override a named foreign place or country.
	if !has("india") && (s == "in" || strings.HasSuffix(s, " in") || strings.HasPrefix(s, "in ")) && (hasForeignPlace(s) || len(findCountries(s)) > 0 || has("california")) {
		return
	}
	india := has("india") || s == "in" || strings.HasSuffix(s, " in") || strings.HasPrefix(s, "in ")
	if has("pan india") || has("across india") || has("anywhere in india") {
		a.across = true
	}
	if has("worldwide") || s == "anywhere" || has("global") {
		a.global = true
	}
	if has("apac") && (s == "apac" || strings.HasSuffix(s, "remote apac") || s == "remote apac oceania") {
		a.apac = true
	}
	generic := s == "remote" || s == "remote remote" || s == "fully remote" || s == "100 remote" || s == "wfh" || s == "work from home" || s == "work from home online" || s == "remote emea apac timezones"
	if generic || (india || a.global || a.apac) && (has("remote") || has("work from home") || has("wfh")) && !has("service") {
		a.remote = true
	}
	a.india = a.india || india
	// Remove only complete geographic components. A leftover word may be a
	// company, another country, or an address, and must never create a city.
	rest := " " + s + " "
	var states []string
	for _, state := range wideStates {
		key := " " + strings.ToLower(state) + " "
		for strings.Contains(rest, key) {
			states = append(states, state)
			rest = strings.ReplaceAll(rest, key, " ")
		}
	}
	for _, word := range []string{"india", "in", "remote", "hybrid", "onsite", "and"} {
		for strings.Contains(rest, " "+word+" ") {
			rest = strings.ReplaceAll(rest, " "+word+" ", " ")
		}
	}
	rest = strings.TrimSpace(rest)
	if rest == "" || exactCity(rest) != "" || len(states) > 0 && strings.HasPrefix(strings.ToLower(field), rest+",") {
		for _, state := range states {
			a.states = appendUniq(a.states, state)
		}
	}
	if rest == "" || len(states) > 1 {
		return
	}
	rest = strings.TrimSuffix(rest, " wfh")
	// Some feeds concatenate identical display and structured fields.
	parts := strings.Fields(rest)
	if n := len(parts); n > 0 && n%2 == 0 && strings.Join(parts[:n/2], " ") == strings.Join(parts[n/2:], " ") {
		rest = strings.Join(parts[:n/2], " ")
	}
	if site := siteCode.FindStringSubmatch(strings.ToLower(strings.TrimSpace(field))); site != nil && townStates[site[1]] != "" {
		rest = site[1]
	}
	// Accept state codes only alongside the exact town and country.
	if name, code, ok := strings.Cut(rest, " "); ok && india && townStates[name] != "" && stateCodes[townStates[name]] == code {
		rest = name
	}

	if rest == "fatorda margao" {
		rest = "margao"
	}
	if rest == "infopark thrissur" {
		rest = "thrissur"
	}
	city := exactCity(rest)
	if rest == "ernakulam" && india {
		city = "Ernakulam"
	}
	for _, alias := range displayCities {
		if rest == alias.name && alias.state != "" && has(alias.state) {
			city = alias.city
		}
	}
	if state := townStates[rest]; state != "" && len(states) > 0 && !has(state) {
		return
	}
	if city != "" {
		a.cities = appendUniq(a.cities, city)
	}
}

// WidePlace accepts employer labels, never an inferred country or a company default.
// The second return is a normal city. The first is display-only for cityless jobs.
func WidePlace(raw []string, body, mode string) (string, string) {
	var a area
	for _, field := range raw {
		for _, part := range strings.Split(field, "|") {
			a.read(part)
		}
	}
	if !a.india && !a.global && !a.apac && len(a.states)+len(a.cities) == 0 && !a.remote && strings.TrimSpace(strings.Join(raw, "")) != "" {
		return "", ""
	}
	// End at another vacancy and discard company and interview metadata.
	if cut := otherJobs.FindStringIndex(strings.ToLower(body)); cut != nil {
		body = body[:cut[0]]
	}
	if modeLine := wideMode.FindStringSubmatch(body); modeLine != nil {
		a.read(modeLine[1])
	}
	fields := wideField.FindAllStringSubmatch(body, 3)
	if len(fields) > 0 {
		prefix, _, _ := strings.Cut(body, fields[0][0])
		lines := strings.Split(strings.ToLower(strings.TrimSpace(prefix)), "\n")
		prev := strings.TrimSpace(lines[len(lines)-1])
		if companyFact.MatchString(prev) || companyIntro.MatchString(prev) || strings.HasPrefix(prev, "interview") || strings.HasPrefix(prev, "office address") {
			fields = nil
		}
	}
	// Repeated headings must agree. A second field can qualify the same
	// district (for example, a port followed by the district).
	if len(fields) == 2 {
		first := strings.TrimSpace(fields[0][1])
		second := strings.Trim(strings.TrimSpace(fields[1][1]), ".")
		if strings.EqualFold(first, second) || strings.HasSuffix(strings.ToLower(second), ", "+strings.ToLower(first)) && exactCity(strings.ToLower(first)) != "" {
			fields = fields[:1]
		}
	}
	if len(fields) == 1 {
		a.read(fields[0][1])
	}
	remote := a.remote && !a.mixed && mode != "hybrid" && mode != "onsite" && !officeDay.MatchString(body)
	if len(a.cities) == 1 && !a.remote && !a.across && mode != "remote" {
		return "", a.cities[0]
	}
	switch {
	case a.across:
		if remote {
			return "Remote, India", ""
		}
		return "Across India", ""
	case len(a.states) > 0:
		sort.Strings(a.states)
		if len(a.states) > 3 {
			return "Multiple states, India", ""
		}
		return strings.Join(a.states, ", ") + ", India", ""
	case a.india:
		if remote {
			return "Remote, India", ""
		}
		return "India", ""
	case a.global:
		if remote {
			return "Remote, worldwide", ""
		}
		return "Worldwide", ""
	case a.apac:
		if remote {
			return "Remote, APAC", ""
		}
		return "APAC", ""
	case remote:
		return "Remote", ""
	}
	return "", ""
}
