// Temporary CI witness. Verbatim functions from b040d921 with renamed references.
// Shared types and lookup helpers are unchanged from that revision.
package filter

import (
	"strings"
	"testing"
)

func baseline_Decide(locs []Loc, companyIndia bool) Place {
	if len(locs) == 0 {
		locs = []Loc{{}}
	}
	var cities []string
	countries := map[string]bool{}
	remote, hybrid, onsite := false, false, false
	scopeRank := 0 // 0 none, 1 unspecified, 2 worldwide, 3 apac, 4 india, -1 blocked foreign remote
	recognized := false
	anyIndia := false

	for _, loc := range locs {
		sig := baseline_readLoc(loc, companyIndia)
		if sig.recognized {
			recognized = true
		}
		for _, c := range sig.cities {
			cities = appendUniq(cities, c)
		}
		for code := range sig.countries {
			countries[code] = true
			if code == "IN" {
				anyIndia = true
			}
		}
		if len(sig.cities) > 0 {
			anyIndia = true
			countries["IN"] = true
		}
		if sig.hybrid {
			hybrid = true
		}
		if sig.onsite {
			onsite = true
		}
		if sig.remote {
			remote = true
			if sig.scope > scopeRank || (sig.scope < 0 && scopeRank <= 1) {
				// a blocked remote does not erase an India/APAC/worldwide signal
				if sig.scope > 0 && sig.scope > scopeRank {
					scopeRank = sig.scope
				} else if sig.scope < 0 && scopeRank == 0 {
					scopeRank = -1
				} else if sig.scope == 1 && scopeRank == 0 {
					scopeRank = 1
				}
			}
		}
	}

	scope := ""
	switch scopeRank {
	case 4:
		scope = "india"
	case 3:
		scope = "apac"
	case 2:
		scope = "worldwide"
	}

	keep := false
	reason := "drop_location"
	unknown := false
	if baseline_ExplicitOverseasOnsite(joinedLocText(locs)) && !indiaNamed(locs, cities) {
		return Place{Keep: false, Reason: "overseas_onsite", WorkMode: "unknown"}
	}
	switch {
	case anyIndia:
		keep = true
		reason = "india"
		if scope == "" && remote {
			scope = "india"
		}
	case scope == "india" || scope == "apac" || scope == "worldwide":
		keep = true
		reason = "remote_" + scope
	case remote && scopeRank == 1 && (companyIndia || countries["IN"]):
		keep = true
		reason = "remote_india_company"
		scope = "india"
	case !recognized && companyIndia:
		keep = true
		reason = "location_unknown"
		unknown = true
	}

	// A city is not a work-mode statement (EX-F1). Onsite, hybrid, and remote
	// are set only when the location text or a structured remote flag says so.
	work := "unknown"
	switch {
	case !keep:
		work = "unknown"
	case hybrid || (remote && len(cities) > 0) || (onsite && remote):
		work = "hybrid"
	case onsite && !remote:
		work = "onsite"
	case remote || scope != "":
		work = "remote"
	default:
		work = "unknown"
	}
	if unknown {
		work = "unknown"
		scope = ""
	}

	codes := make([]string, 0, len(countries))
	for c := range countries {
		if keep || c == "IN" {
			codes = append(codes, c)
		}
	}
	if keep && anyIndia && !containsStr(codes, "IN") {
		codes = append(codes, "IN")
	}
	sortStrings(codes)
	sortStrings(cities)

	if !keep {
		return Place{Keep: false, Reason: reason, WorkMode: "unknown"}
	}
	return Place{
		Keep: true, Reason: reason, Cities: cities, CountryCodes: codes,
		WorkMode: work, RemoteScope: scope, LocationUnknown: unknown,
	}
}

func baseline_readLoc(loc Loc, companyIndia bool) signal {
	var s signal
	s.countries = map[string]bool{}
	text := strings.TrimSpace(baseline_joinNonEmpty(loc.Text, loc.City, loc.Region))
	low := strings.ToLower(text)
	structured := canonicalCountry(loc.Country)

	if loc.Remote != nil && *loc.Remote {
		s.remote = true
		s.recognized = true
	}
	if hybridIsWorkplace(low) {
		s.hybrid = true
		s.remote = true
		s.recognized = true
	}
	if strings.Contains(low, "on-site") || strings.Contains(low, "onsite") || strings.Contains(low, "on site") || strings.Contains(low, "work from office") {
		s.onsite = true
		s.recognized = true
	}
	if baseline_hasRemoteWord(workplaceRemote(low)) {
		s.remote = true
		s.recognized = true
	}

	if structured != "" {
		s.countries[structured] = true
		s.recognized = true
		if structured == "IN" {
			s.cities = append(s.cities, findCities(low)...)
			if c := IndiaCity(loc.City); c != "" {
				s.cities = appendUniq(s.cities, c)
			}
		}
	} else {
		s.cities = findCities(low)
		if c := IndiaCity(loc.City); c != "" {
			s.cities = appendUniq(s.cities, c)
		}
		if len(s.cities) > 0 || stateIndia(low) || containsTerm(low, "india") || containsTerm(low, "bharat") {
			s.countries["IN"] = true
			s.recognized = true
		}
		if !s.countries["IN"] && (usState.MatchString(low) || strings.Contains(low, "ts/sci")) {
			s.countries["US"] = true
			s.recognized = true
		}
		for _, c := range baseline_findCountries(low) {
			s.countries[c] = true
			s.recognized = true
		}
		if len(s.countries) == 0 {
			bare := len(low) == 2 && indianStates[low]
			if (bare && companyIndia) || safeTownState.MatchString(low) {
				s.countries["IN"] = true
				s.recognized = true
			} else if bare || townState.MatchString(low) {
				// An ambiguous place is not a missing location.
				s.recognized = true
			}
		}
	}
	if len(s.cities) > 0 {
		s.recognized = true
		s.countries["IN"] = true
	}

	if s.remote {
		s.scope = baseline_remoteScope(low, structured, s.countries)
	}
	return s
}

func baseline_ExplicitOverseasOnsite(text string) bool {
	low := strings.ToLower(text)
	if strings.TrimSpace(low) == "" || !onsiteWord.MatchString(low) {
		return false
	}
	if containsTerm(low, "india") || containsTerm(low, "bharat") || len(findCities(low)) > 0 {
		return false
	}
	countries := baseline_findCountries(low)
	if structured := canonicalCountry(text); structured != "" && structured != "IN" {
		countries = append(countries, structured)
	}
	if len(countries) == 0 {
		return false
	}
	for _, c := range countries {
		if c == "IN" {
			return false
		}
	}
	if baseline_hasRemoteWord(workplaceRemote(low)) && baseline_remoteScope(low, "", map[string]bool{}) >= 2 {
		return false
	}
	return true
}

func baseline_remoteScope(low, structured string, countries map[string]bool) int {
	// 4 india, 3 apac, 2 worldwide, 1 unspecified, -1 foreign-only
	if structured == "IN" || countries["IN"] || containsTerm(low, "india") || containsTerm(low, "bharat") {
		return 4
	}
	if baseline_usRemote(low) || structured == "US" {
		return -1
	}
	if containsTerm(low, "apac") || containsTerm(low, "asia pacific") || containsTerm(low, "asia-pacific") || containsTerm(low, "asia") {
		return 3
	}
	if strings.Contains(low, "worldwide") || strings.Contains(low, "anywhere") || containsTerm(low, "global") || strings.Contains(low, "world") {
		return 2
	}
	if containsTerm(low, "europe") || containsTerm(low, "emea") || containsTerm(low, "latam") || containsTerm(low, "north america") || containsTerm(low, "africa") {
		return -1
	}
	// explicit other country and no India
	for code := range countries {
		if code != "IN" {
			return -1
		}
	}
	if baseline_foreignOnly(low) {
		return -1
	}
	return 1
}

func baseline_usRemote(low string) bool {
	if strings.Contains(low, "us-remote") || strings.Contains(low, "u.s.-remote") {
		return true
	}
	if strings.Contains(low, "united states") || strings.Contains(low, "u.s.a") || strings.Contains(low, "u.s.") || containsTerm(low, "usa") || containsTerm(low, "us") {
		return true
	}
	return false
}

func baseline_foreignOnly(low string) bool {
	for _, c := range countryNames {
		if containsTerm(low, c.name) {
			return true
		}
	}
	return false
}

func baseline_findCountries(low string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range countryNames {
		if containsTerm(low, c.name) && !seen[c.code] {
			seen[c.code] = true
			out = append(out, c.code)
		}
	}
	// bare "US" already handled as a country name "usa" / word us via baseline_usRemote, not as a kept country unless present
	if containsTerm(low, "us") || strings.Contains(low, "united states") || containsTerm(low, "usa") {
		if !seen["US"] {
			out = append(out, "US")
		}
	}
	if containsTerm(low, "uk") && !seen["GB"] {
		out = append(out, "GB")
	}
	return out
}

func baseline_hasRemoteWord(low string) bool {
	return strings.Contains(low, "remote") || strings.Contains(low, "work from home") || containsTerm(low, "wfh") ||
		strings.Contains(low, "worldwide") || strings.Contains(low, "anywhere")
}

func baseline_joinNonEmpty(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(p)
	}
	return b.String()
}

func TestPinnedMain(t *testing.T) {
	for _, local := range []bool{false, true} {
		for _, tc := range scopeCases(local) {
			p := baseline_Decide([]Loc{tc.loc}, local)
			if scopeOutcome(p) != tc.main {
				t.Errorf("baseline mismatch %+v local=%t main=%s got %+v", tc.loc, local, tc.main, p)
			}
		}
	}
}
