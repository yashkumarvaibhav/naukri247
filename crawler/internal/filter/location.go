// Package filter decides which postings are tech jobs in India or remote jobs open to India.
package filter

import (
	"regexp"
	"strings"
	"unicode"
)

// Loc is one structured or free-text location from a source.
type Loc struct {
	Label   string // original label when Text also contains an address
	Text    string
	City    string
	Region  string
	Country string // name or ISO code; structured values win over free text
	Remote  *bool
}

// Place is the normalised decision for one posting.
type Place struct {
	Keep            bool
	Reason          string
	Cities          []string
	displayOnly     bool // no city evidence for GateOverseas before enrichment
	CountryCodes    []string
	WorkMode        string // onsite, hybrid, remote, unknown
	RemoteScope     string // india, apac, worldwide, or empty
	LocationUnknown bool
}

type alias struct {
	from  string
	canon string
}

// cityAliases is longest-first so "new delhi" wins over "delhi" and "navi mumbai" over "mumbai".
var cityAliases []alias

func init() {
	pairs := []alias{
		{"new delhi", "Delhi NCR"},
		{"delhi ncr", "Delhi NCR"},
		{"greater noida", "Noida"},
		{"navi mumbai", "Navi Mumbai"},
		{"thiruvananthapuram", "Thiruvananthapuram"},
		{"trivandrum", "Thiruvananthapuram"},
		{"visakhapatnam", "Visakhapatnam"},
		{"secunderabad", "Hyderabad"},
		{"gandhinagar", "Gandhinagar"},
		{"bhubaneswar", "Bhubaneswar"},
		{"coimbatore", "Coimbatore"},
		{"thiruvananthapuram", "Thiruvananthapuram"},
		{"puducherry", "Puducherry"},
		{"pondicherry", "Puducherry"},
		{"vijayawada", "Vijayawada"},
		{"mangaluru", "Mangaluru"},
		{"mangalore", "Mangaluru"},
		{"kozhikode", "Kozhikode"},
		{"bangalore", "Bengaluru"},
		{"bengaluru", "Bengaluru"},
		{"bengalore", "Bengaluru"},
		{"hyderabad", "Hyderabad"},
		{"gurugram", "Gurugram"},
		{"gurgaon", "Gurugram"},
		{"mumbai", "Mumbai"},
		{"bombay", "Mumbai"},
		{"chennai", "Chennai"},
		{"madras", "Chennai"},
		{"kolkata", "Kolkata"},
		{"calcutta", "Kolkata"},
		{"ahmedabad", "Ahmedabad"},
		{"vadodara", "Vadodara"},
		{"baroda", "Vadodara"},
		{"chandigarh", "Chandigarh"},
		{"coimbatore", "Coimbatore"},
		{"indore", "Indore"},
		{"jaipur", "Jaipur"},
		{"lucknow", "Lucknow"},
		{"nagpur", "Nagpur"},
		{"mysuru", "Mysuru"},
		{"mysore", "Mysuru"},
		{"noida", "Noida"},
		{"faridabad", "Faridabad"},
		{"ghaziabad", "Ghaziabad"},
		{"pune", "Pune"},
		{"poona", "Pune"},
		{"surat", "Surat"},
		{"kochi", "Kochi"},
		{"cochin", "Kochi"},
		{"calicut", "Kozhikode"},
		{"vizag", "Visakhapatnam"},
		{"panaji", "Panaji"},
		{"guwahati", "Guwahati"},
		{"bhopal", "Bhopal"},
		{"patna", "Patna"},
		{"ranchi", "Ranchi"},
		{"dehradun", "Dehradun"},
		{"mohali", "Mohali"},
		{"madurai", "Madurai"},
		{"nashik", "Nashik"},
		{"rajkot", "Rajkot"},
		{"agra", "Agra"},
		{"varanasi", "Varanasi"},
		{"prayagraj", "Prayagraj"},
		{"allahabad", "Prayagraj"},
		{"amritsar", "Amritsar"},
		{"ludhiana", "Ludhiana"},
		{"kanpur", "Kanpur"},
		{"jamshedpur", "Jamshedpur"},
		{"raipur", "Raipur"},
		{"cuttack", "Cuttack"},
		{"shimla", "Shimla"},
		{"srinagar", "Srinagar"},
		{"siliguri", "Siliguri"},
		{"thane", "Thane"},
		{"goa", "Goa"},
		{"delhi", "Delhi NCR"},
		{"hosur", "Hosur"},
		{"sriperumbudur", "Sriperumbudur"},
		{"oragadam", "Oragadam"},
		{"manesar", "Manesar"},
		{"sanand", "Sanand"},
		{"chakan", "Chakan"},
		{"ranjangaon", "Ranjangaon"},
		{"bawal", "Bawal"},
		{"neemrana", "Neemrana"},
		{"dharwad", "Dharwad"},
		{"hubballi", "Hubballi"},
		{"hubli", "Hubballi"},
		{"belagavi", "Belagavi"},
		{"belgaum", "Belagavi"},
		{"vellore", "Vellore"},
		{"tiruchirappalli", "Tiruchirappalli"},
		{"trichy", "Tiruchirappalli"},
		{"tirupati", "Tirupati"},
		{"sri city", "Sri City"},
		{"dahej", "Dahej"},
		{"halol", "Halol"},
		{"pithampur", "Pithampur"},
		{"aurangabad", "Aurangabad"},
		{"kakkanad", "Kakkanad"},
		{"bommasandra", "Bommasandra"},
		{"attibele", "Attibele"},
		{"siruseri", "Siruseri"},
		{"sholinganallur", "Sholinganallur"},
		{"thoraipakkam", "Thoraipakkam"},
		{"ncr", "Delhi NCR"},
	}
	// longest first
	for i := 1; i < len(pairs); i++ {
		j := i
		for j > 0 && len(pairs[j].from) > len(pairs[j-1].from) {
			pairs[j], pairs[j-1] = pairs[j-1], pairs[j]
			j--
		}
	}
	cityAliases = pairs
}

var indianStates = map[string]bool{
	"andhra pradesh": true, "arunachal pradesh": true, "assam": true, "bihar": true,
	"chhattisgarh": true, "goa": true, "gujarat": true, "haryana": true,
	"himachal pradesh": true, "jharkhand": true, "karnataka": true, "kerala": true,
	"madhya pradesh": true, "maharashtra": true, "manipur": true, "meghalaya": true,
	"mizoram": true, "nagaland": true, "odisha": true, "orissa": true, "punjab": true,
	"rajasthan": true, "sikkim": true, "tamil nadu": true, "telangana": true,
	"tripura": true, "uttar pradesh": true, "uttarakhand": true, "west bengal": true,
	"delhi": true, "jammu and kashmir": true, "ladakh": true, "puducherry": true,
	"mh": true, "ka": true, "tn": true, "ts": true, "tg": true, "dl": true, "hr": true,
	"up": true, "wb": true, "gj": true, "rj": true, "kl": true, "mp": true, "pb": true,
	"or": true, "od": true, "br": true, "jh": true, "cg": true, "ct": true, "as": true,
	"uk": true, "ut": true, "hp": true, "ap": true, "ga": true,
}

var countryNames = []struct {
	name string
	code string
}{
	{"united states", "US"}, {"united states of america", "US"}, {"u.s.a.", "US"}, {"u.s.", "US"}, {"usa", "US"},
	{"united kingdom", "GB"}, {"great britain", "GB"}, {"england", "GB"}, {"scotland", "GB"},
	{"singapore", "SG"}, {"germany", "DE"}, {"canada", "CA"}, {"australia", "AU"},
	{"france", "FR"}, {"ireland", "IE"}, {"netherlands", "NL"}, {"japan", "JP"},
	{"china", "CN"}, {"united arab emirates", "AE"}, {"uae", "AE"}, {"poland", "PL"},
	{"brazil", "BR"}, {"mexico", "MX"}, {"spain", "ES"}, {"sweden", "SE"},
	{"switzerland", "CH"}, {"israel", "IL"}, {"south korea", "KR"}, {"indonesia", "ID"},
	{"malaysia", "MY"}, {"philippines", "PH"}, {"vietnam", "VN"}, {"thailand", "TH"},
	{"taiwan", "TW"}, {"hong kong", "HK"}, {"pakistan", "PK"}, {"bangladesh", "BD"},
	{"sri lanka", "LK"}, {"nepal", "NP"}, {"new zealand", "NZ"}, {"south africa", "ZA"},
	{"nigeria", "NG"}, {"kenya", "KE"}, {"egypt", "EG"}, {"saudi arabia", "SA"},
	{"qatar", "QA"}, {"romania", "RO"}, {"ukraine", "UA"}, {"portugal", "PT"},
	{"italy", "IT"}, {"belgium", "BE"}, {"austria", "AT"}, {"denmark", "DK"},
	{"norway", "NO"}, {"finland", "FI"}, {"czech republic", "CZ"}, {"czechia", "CZ"},
	{"hungary", "HU"}, {"greece", "GR"}, {"turkey", "TR"}, {"argentina", "AR"},
	{"chile", "CL"}, {"colombia", "CO"},
}

// Decide keeps a posting that is in India or remote and open to India.
// companyIndia is true when the company is based in India (seed flag).
func Decide(locs []Loc, companyIndia bool) Place {
	if len(locs) == 0 {
		locs = []Loc{{}}
	}
	original := locs
	locs = splitPlaceAlternatives(locs)
	var cities []string
	countries := map[string]bool{}
	remote, hybrid, onsite := false, false, false
	scopeRank := 0 // 0 none, 1 unspecified, 2 worldwide, 3 apac, 4 india, -1 blocked foreign remote
	recognized := false
	anyIndia := false
	foreignOffice := false

	for _, loc := range locs {
		sig := readLoc(loc, companyIndia)
		if sig.recognized {
			recognized = true
		}
		if sig.foreign {
			foreignOffice = true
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
	if scopeRank < 2 && ExplicitOverseasOnsite(joinedLocText(original)) && !indiaNamed(original, cities) {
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
	case remote && scopeRank == 1 && !foreignOffice && (companyIndia || countries["IN"]):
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

	if !keep {
		return Place{Keep: false, Reason: reason, WorkMode: "unknown"}
	}
	hadCity := len(cities) != 0
	for _, loc := range locs {
		cities = addDisplayCities(cities, loc)
	}
	sortStrings(cities)
	return Place{
		Keep: true, Reason: reason, Cities: cities, CountryCodes: codes,
		displayOnly: !hadCity && len(cities) > 0,
		WorkMode:    work, RemoteScope: scope, LocationUnknown: unknown,
	}
}

type signal struct {
	cities     []string
	countries  map[string]bool
	remote     bool
	hybrid     bool
	onsite     bool
	scope      int
	recognized bool
	foreign    bool
}

// splitPlaceAlternatives turns "Bengaluru / London" into independent places so one
// eligible alternative can keep the posting beside a foreign office.
func splitPlaceAlternatives(locs []Loc) []Loc {
	var out []Loc
	start := 0
	for i, loc := range locs {
		parts := placeAlternatives(loc)
		if parts == nil {
			continue
		}
		out = append(out, locs[start:i]...)
		for _, part := range parts {
			loc.Text = strings.TrimSpace(part)
			out = append(out, loc)
		}
		start = i + 1
	}
	if start == 0 {
		return locs
	}
	out = append(out, locs[start:]...)
	return out
}

// IndiaRegionCode is for a subdivision field, never a country field.
func IndiaRegionCode(value string) bool {
	code := strings.ToLower(strings.TrimSpace(value))
	switch code {
	case "an", "ar", "ch", "dd", "dh", "dn", "jk", "la", "ld", "ml", "mn", "mz", "nl", "py", "sk", "tr", "ua":
		return true
	}
	return len(code) == 2 && indianStates[code]
}

// Workday office labels start with a country and subdivision before
// the building name. Preserve case so the preposition "in" cannot match.
var officeCode = regexp.MustCompile(`^IN ([A-Z]{2}) - .+`)

func readLoc(loc Loc, companyIndia bool) signal {
	var s signal
	s.countries = map[string]bool{}
	low := placeText(loc)
	structured := canonicalCountry(loc.Country)
	if loc.Country == "" && loc.City == "" && loc.Region == "" && strings.HasPrefix(strings.TrimSpace(loc.Text), "IN ") {
		if match := officeCode.FindStringSubmatch(strings.TrimSpace(loc.Text)); match != nil && IndiaRegionCode(match[1]) && !hasRemoteWord(low) && !hasForeignPlace(low) && len(findCountries(low)) == 0 && !excludesIndia.MatchString(normalizePlace(low)) {
			structured = "IN"
		}
	}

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
	if hasRemoteWord(workplaceRemote(low)) || (scopeMarker.MatchString(low) && worldwide(low)) {
		s.remote = true
		s.recognized = true
	}

	if labelBesideOffice(loc, structured, &s) {
		return s
	}

	if structured == "" && hasForeignPlace(strings.ToLower(loc.Country)) {
		// A known foreign name may have no entry in the country-code table.
		s.recognized = true
		s.foreign = true
		s.scope = -1
		return s
	}
	if structured != "" {
		s.countries[structured] = true
		s.recognized = true
		if structured == "IN" {
			s.cities = append(s.cities, findCities(low)...)
			if c := IndiaCity(loc.City); c != "" {
				s.cities = appendUniq(s.cities, c)
			}
		} else {
			s.foreign = true
		}
	} else {
		if excludesIndia.MatchString(normalizePlace(low)) {
			s.recognized = true
			s.foreign = true
			s.scope = -1
			return s
		}
		// Keep weak town/state evidence in the context of the whole label.
		// A recognised structured place outranks conflicting display text.
		structuredIndia := false
		if loc.City != "" || loc.Region != "" {
			fields := placeText(Loc{City: loc.City, Region: loc.Region})
			structuredIndia = stateIndia(fields) || len(findCities(fields)) > 0 || containsTerm(fields, "india") || containsTerm(fields, "bharat")
			foreign := findCountries(fields)
			if !structuredIndia && (hasForeignPlace(fields) || len(foreign) > 0) {
				// A foreign structured place rules out both a text-only Indian
				// alternative and a remote fallback. Keep the office country for
				// postings which also carry a separate eligible location.
				for _, code := range foreign {
					s.countries[code] = true
				}
				s.recognized = true
				s.foreign = true
				s.scope = -1
				return s
			}
		}
		for _, code := range findCountries(low) {
			s.countries[code] = true
			s.recognized = true
			s.foreign = true
		}
		// A duplicated locality field cannot override its own country.
		if s.foreign && !containsTerm(low, "india") && !containsTerm(low, "bharat") && len(localCities(low, s.countries)) == 0 {
			structuredIndia = false
		}
		if structuredIndia || containsTerm(low, "india") || containsTerm(low, "bharat") || (!s.foreign && stateIndia(low)) {
			s.countries["IN"] = true
		}
		s.cities = localCities(low, s.countries)
		if len(s.cities) > 0 {
			s.countries["IN"] = true
		}
		if hasForeignPlace(low) {
			s.recognized = true
			if !s.countries["IN"] && len(s.cities) == 0 {
				s.foreign = true
			}
		}
		// A named region without remote work is not a missing location.
		s.recognized = s.recognized || s.countries["IN"] || regionName.MatchString(low)
		if !s.countries["IN"] && (usState.MatchString(low) || clearance.MatchString(low)) {
			s.countries["US"] = true
			s.recognized = true
			s.foreign = true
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
		s.foreign = false
	}

	if s.remote {
		s.scope = remoteScope(low, structured, s.countries)
	}
	return s
}

func explicitIndiaState(low string) bool {
	for name := range indianStates {
		if len(name) <= 2 {
			continue
		}
		if containsTerm(low, name) {
			return true
		}
	}
	return false
}

func joinedLocText(locs []Loc) string {
	var b strings.Builder
	for _, loc := range locs {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(loc.Text)
		b.WriteByte(' ')
		b.WriteString(loc.City)
		b.WriteByte(' ')
		b.WriteString(loc.Region)
		b.WriteByte(' ')
		b.WriteString(loc.Country)
	}
	return b.String()
}

func indiaNamed(locs []Loc, cities []string) bool {
	if len(cities) > 0 {
		return true
	}
	for _, loc := range locs {
		if canonicalCountry(loc.Country) == "IN" {
			return true
		}
		low := strings.ToLower(loc.Text + " " + loc.City + " " + loc.Region)
		if stateIndia(low) || containsTerm(low, "india") || containsTerm(low, "bharat") || len(findCities(low)) > 0 {
			return true
		}
	}
	return false
}

// ExplicitOverseasOnsite reports an on-site place that names a non-India
// country and does not name India. It is checked before a missing location is
// treated as India-eligible.
func ExplicitOverseasOnsite(text string) bool {
	low := strings.ToLower(text)
	if strings.TrimSpace(low) == "" || !onsiteWord.MatchString(low) {
		return false
	}
	if containsTerm(low, "india") || containsTerm(low, "bharat") || len(findCities(low)) > 0 {
		return false
	}
	countries := findCountries(low)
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
	if hasRemoteWord(workplaceRemote(low)) && remoteScope(low, "", map[string]bool{}) >= 2 {
		return false
	}
	return true
}

// GateOverseas drops a keep when the description says the work is on-site in
// another country. A bare India label, an unknown location, or a company-India
// guess does not outrank that sentence. A structured India city still stays.
func GateOverseas(p Place, text string) Place {
	if !p.Keep || !ExplicitOverseasOnsite(text) {
		return p
	}
	if p.Reason == "india" && len(p.Cities) > 0 && !p.displayOnly {
		return p
	}
	return Place{Keep: false, Reason: "overseas_onsite", WorkMode: "unknown"}
}

var onsiteWord = regexp.MustCompile(`(?i)\b(on[- ]?site|onsite|in[- ]office|work from (?:the |our )?office)\b`)

func remoteScope(low, structured string, countries map[string]bool) int {
	// 4 india, 3 apac, 2 worldwide, 1 unspecified, -1 foreign-only
	if structured == "IN" || countries["IN"] {
		return 4
	}
	if structured != "" || narrowerAsia.MatchString(low) || clearance.MatchString(low) {
		return -1
	}
	if scope := regionalTimeScope(low); scope != 0 {
		return scope
	}
	if apacOffice(low, countries) {
		return 3
	}
	if len(countries) > 0 || len(findCountries(low)) > 0 || hasForeignPlace(low) {
		return -1
	}
	if asiaRegion.MatchString(low) {
		return 3
	}
	if worldwide(low) {
		return 2
	}
	if scopeMarker.MatchString(low) || addressWord.MatchString(low) {
		return -1
	}
	return 1
}

func findCountries(low string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range countryNames {
		if containsTerm(low, c.name) && !seen[c.code] {
			seen[c.code] = true
			out = append(out, c.code)
		}
	}
	// bare "US" already handled as a country name "usa" / word us via usRemote, not as a kept country unless present
	if containsTerm(low, "us") || strings.Contains(low, "united states") || containsTerm(low, "usa") {
		if !seen["US"] {
			out = append(out, "US")
		}
	}
	if containsTerm(strings.ReplaceAll(low, "in-uk", ""), "uk") && !seen["GB"] {
		out = append(out, "GB")
	}
	return out
}

// Postal abbreviations overlap Indian subdivisions. Recognize US city/state
// pairs before the missing-location and employer-based remote fallbacks.
var usState = regexp.MustCompile(`,\s*(al|ak|az|ar|ca|co|ct|de|dc|fl|ga|hi|id|il|in|ia|ks|ky|la|me|md|ma|mi|mn|ms|mo|mt|ne|nv|nh|nj|nm|ny|nc|nd|oh|ok|or|pa|ri|sc|sd|tn|tx|ut|vt|va|wa|wv|wi|wy)\b`)

// Only a complete town and subdivision segment can supply this weaker
// evidence. Do not infer a city name for an unlisted town.
const townPrefix = `(?:^|[;|/])\s*\p{L}[\p{L}\p{M} .’'-]*,\s*`
const segmentEnd = `\s*(?:$|[;|/])`

var safeTownState = regexp.MustCompile(townPrefix + `(?:ka|dl|wb|gj|jh|od|hp|mh)` + segmentEnd)
var townState = regexp.MustCompile(townPrefix + `[a-z]{2}` + segmentEnd)

func stateIndia(low string) bool {
	if explicitIndiaState(low) {
		return true
	}
	for _, p := range splitPlace(low) {
		if len(p) == 5 && strings.HasPrefix(p, "in-") && indianStates[p[3:]] {
			return true
		}
	}
	return false
}

func findCities(low string) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range cityAliases {
		if containsTerm(low, a.from) && !seen[a.canon] {
			// "ncr" alone is Delhi NCR; avoid matching inside other tokens via containsTerm
			seen[a.canon] = true
			out = append(out, a.canon)
		}
	}
	return out
}

// IndiaCity returns the canonical name for an exact city alias.
func IndiaCity(city string) string {
	c := strings.ToLower(strings.TrimSpace(city))
	if c == "" {
		return ""
	}
	for _, a := range cityAliases {
		if c == a.from {
			return a.canon
		}
	}
	return ""
}

func canonicalCountry(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	up := strings.ToUpper(v)
	switch up {
	case "IN", "IND":
		return "IN"
	case "US", "USA":
		return "US"
	case "GB", "UK":
		return "GB"
	case "SG", "DE", "CA", "AU", "FR", "IE", "NL", "JP", "CN", "AE", "BR", "PH", "ID", "MY", "VN", "TH", "HK", "TW", "PK", "BD", "LK", "NP", "NZ", "ZA":
		return up
	}
	low := strings.ToLower(v)
	if low == "india" || low == "bharat" || low == "republic of india" {
		return "IN"
	}
	for _, c := range countryNames {
		if low == c.name {
			return c.code
		}
	}
	if len(up) == 2 {
		return up
	}
	return ""
}

func hybridIsWorkplace(low string) bool {
	if !strings.Contains(low, "hybrid") {
		return false
	}
	return strings.Contains(hybridTech.ReplaceAllString(low, " "), "hybrid")
}

func workplaceRemote(low string) string {
	low = incidentalRemote.ReplaceAllString(low, " ")
	return negatedRemote.ReplaceAllString(low, " ")
}

var (
	hybridTech       = regexp.MustCompile(`(?i)\bhybrid\s+(?:cloud|infrastructure|infra|environment|architecture|application|applications|app|mobile|multi-cloud|kubernetes|network|deployment|solution|platform|system|systems|storage|identity|workload|workloads|connectivity|integration|integrations)\b`)
	incidentalRemote = regexp.MustCompile(`(?i)\bremote\s+(?:support|sensing|access|desktop)\b`)
	negatedRemote    = regexp.MustCompile(`(?i)\b(?:not|no|non-?|isn'?t|is not|cannot|can't)\s*(?:a\s+|an\s+)?remote\b`)
)

func hasRemoteWord(low string) bool {
	return strings.Contains(low, "remote") || strings.Contains(low, "work from home") ||
		strings.Contains(low, "home-based") || strings.Contains(low, "home based") || containsTerm(low, "wfh") ||
		strings.Contains(low, "worldwide") || strings.Contains(low, "anywhere")
}

func containsTerm(text, term string) bool {
	if term == "" || text == "" {
		return false
	}
	start := 0
	for {
		i := strings.Index(text[start:], term)
		if i < 0 {
			return false
		}
		i += start
		before := i == 0 || !isToken(rune(text[i-1]))
		end := i + len(term)
		after := end >= len(text) || !isToken(rune(text[end]))
		// hyphen is a boundary so "us-remote" can match "us" and "remote" separately when needed
		if i > 0 && (text[i-1] == '-' || text[i-1] == '/' || text[i-1] == '(' || text[i-1] == ',') {
			before = true
		}
		if end < len(text) && (text[end] == '-' || text[end] == '/' || text[end] == ')' || text[end] == ',') {
			after = true
		}
		if before && after {
			return true
		}
		start = i + len(term)
		if start >= len(text) {
			return false
		}
	}
}

func isToken(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func splitPlace(low string) []string {
	return strings.FieldsFunc(low, func(r rune) bool {
		return r == ',' || r == '/' || r == '|' || r == ';' || r == '(' || r == ')' || unicode.IsSpace(r)
	})
}

// Some feeds repeat the same label in display text and structured fields.
// Count identical fields once, retaining every distinct qualifier.
func placeText(loc Loc) string {
	var parts []string
	for _, field := range []string{loc.Text, loc.City, loc.Region} {
		if value := strings.ToLower(strings.TrimSpace(field)); value != "" {
			parts = appendUniq(parts, value)
		}
	}
	return strings.Join(parts, " ")
}

func appendUniq(xs []string, v string) []string {
	for _, x := range xs {
		if x == v {
			return xs
		}
	}
	return append(xs, v)
}

func containsStr(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func sortStrings(xs []string) {
	for i := 1; i < len(xs); i++ {
		j := i
		for j > 0 && xs[j] < xs[j-1] {
			xs[j], xs[j-1] = xs[j-1], xs[j]
			j--
		}
	}
}

// DecidePosting checks explicit worksite qualifiers before employer fallbacks.
// A market, customer region or language mentioned in prose isn't a worksite.
func DecidePosting(title string, locs []Loc, companyIndia bool) Place {
	p := Decide(locs, companyIndia)
	if p.Keep && p.Reason != "india" && ForeignWorksite(title) && !indiaNamed(locs, nil) {
		return Place{Reason: "foreign_worksite", WorkMode: "unknown"}
	}
	return p
}

var worksiteQualifier = rx(`\(([^()]+)\)|[-–—]\s*([^-–—()]+)$`)

// ForeignWorksite requires a place on its own in a title qualifier.
func ForeignWorksite(title string) bool {
	return len(titleWorksites(title)) > 0
}

func titleWorksites(title string) []string {
	low := strings.ToLower(title)
	var sites []string
	for _, match := range worksiteQualifier.FindAllStringSubmatch(low, -1) {
		place := strings.TrimSpace(match[1] + match[2])
		if worksiteCountry(place) != "" {
			sites = appendUniq(sites, place)
		}
	}
	if len(sites) > 0 && indiaNamed([]Loc{{Text: low}}, nil) {
		return nil
	}
	return sites
}

func worksiteCountry(place string) string {
	if place == "abu dhabi" || place == "dubai" {
		return "AE"
	}
	for _, country := range countryNames {
		if place == country.name {
			return country.code
		}
	}
	return ""
}

// HasIndiaCity reports whether text names an Indian city from the place list.
func HasIndiaCity(text string) bool {
	return len(findCities(strings.ToLower(text))) > 0
}

// HasIndiaStateName reports whether text names an Indian state or union territory.
func HasIndiaStateName(text string) bool {
	return explicitIndiaState(strings.ToLower(text))
}

// CountryNameCode matches a whole country name, excluding bare two-letter codes.
func CountryNameCode(name string) string {
	name = strings.TrimSpace(name)
	if len(name) <= 2 {
		return ""
	}
	return canonicalCountry(name)
}

// IndiaStateName matches a whole state or territory name, excluding abbreviations.
func IndiaStateName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return len(name) > 2 && indianStates[name]
}
