// Package receiptreview reconciles saved qualifying board receipts with roster
// keys, employer aliases, and the audited 02c-23 free-text location rule.
// It does not read live sources or change seed data.
package receiptreview

import (
	"net/url"
	"strings"
	"unicode"
)

const (
	StatusLive     = "already_live"
	StatusStaged   = "staged"
	StatusEligible = "eligible_for_review"
	StatusHeld     = "held"

	LocationUnresolved = "unresolved_counts"
	LocationAmbiguous  = "ambiguous_witness"
	LocationClear      = "clear"
	LocationNotIndia   = "not_india"

	IdentityVerified = "verified"
	IdentityHeld     = "held"
	IdentityPending  = "pending"
	IdentityAbsent   = "absent"
)

// CanonicalKey is the registry identity for one seed row.
// Workday uses tenant|site|cluster. Zoho appends the portal. Recruitee and
// Teamtailor use the board label, not the full feed URL.
func CanonicalKey(platform, token, tenant, site, wd string) string {
	platform = strings.ToLower(strings.TrimSpace(platform))
	token = strings.TrimSpace(token)
	tenant = strings.ToLower(strings.TrimSpace(tenant))
	site = strings.ToLower(strings.TrimSpace(site))
	wd = strings.ToLower(strings.TrimSpace(wd))
	switch platform {
	case "workday":
		if tenant == "" || site == "" || wd == "" {
			return ""
		}
		return platform + ":" + tenant + "|" + site + "|" + wd
	case "zohorecruit":
		if token == "" {
			return ""
		}
		portal := site
		if portal == "" {
			portal = "careers"
		}
		return platform + ":" + strings.ToLower(token) + "/" + portal
	case "recruitee":
		label := boardHost(token)
		label = strings.TrimSuffix(label, ".recruitee.com")
		if label == "" {
			return ""
		}
		return platform + ":" + label
	case "teamtailor":
		label := teamtailorLabel(token)
		if label == "" {
			return ""
		}
		return platform + ":" + label
	case "phenom", "eightfold":
		label := token
		if strings.Contains(token, "://") {
			label = boardHost(token)
		}
		label = strings.ToLower(strings.TrimSpace(label))
		if label == "" {
			return ""
		}
		return platform + ":" + label
	default:
		if platform == "" || token == "" {
			return ""
		}
		return platform + ":" + strings.ToLower(token)
	}
}

func boardHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err == nil && parsed.Hostname() != "" {
			return strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
		}
	}
	return strings.ToLower(strings.TrimSuffix(raw, "."))
}

func teamtailorLabel(token string) string {
	host := boardHost(token)
	const suffix = ".teamtailor.com"
	if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
		return strings.TrimSuffix(host, suffix)
	}
	return host
}

// LocationResult is the 02c-23 reading of saved listing text.
type LocationResult struct {
	Review    string
	India     int
	Ambiguous int
	Examples  []string
}

// ClassifyLocations applies the audited free-text rule. TN, CT, and UT are
// US postal abbreviations when that same text has no Indian city, spelled-out
// Indian state, India, or Bharat. A receipt with no listing text stays
// unresolved. One ambiguous listing flags the receipt even when another
// listing is India.
func ClassifyLocations(texts []string) LocationResult {
	var out LocationResult
	seen := map[string]bool{}
	for _, text := range texts {
		text = strings.TrimSpace(text)
		if text == "" || seen[text] {
			continue
		}
		seen[text] = true
		ambiguous, india := classifyText(text)
		if india {
			out.India++
		}
		if ambiguous {
			out.Ambiguous++
			if len(out.Examples) < 3 {
				out.Examples = append(out.Examples, text)
			}
		}
	}
	switch {
	case out.India == 0 && out.Ambiguous == 0 && len(seen) == 0:
		out.Review = LocationUnresolved
	case out.Ambiguous > 0:
		out.Review = LocationAmbiguous
	case out.India > 0:
		out.Review = LocationClear
	default:
		out.Review = LocationNotIndia
	}
	return out
}

func classifyText(text string) (ambiguous, india bool) {
	low := foldPlace(text)
	india = indiaSignal(low)
	if !india && usPostal(low) {
		ambiguous = true
	}
	return ambiguous, india
}

func indiaSignal(low string) bool {
	if containsTerm(low, "india") || containsTerm(low, "bharat") {
		return true
	}
	for _, city := range cityNames {
		if containsTerm(low, city) {
			return true
		}
	}
	for _, name := range spelledStates {
		if strings.Contains(name, " ") && containsTerm(low, name) {
			return true
		}
	}
	for _, token := range splitPlace(low) {
		if ambiguousShort[token] {
			continue
		}
		if shortStates[token] {
			return true
		}
	}
	return false
}

func usPostal(low string) bool {
	for _, token := range splitPlace(low) {
		switch token {
		case "ct", "tn", "ut":
			return true
		}
	}
	return false
}

func foldPlace(text string) string {
	text = strings.ToLower(text)
	replacer := strings.NewReplacer(
		"ā", "a", "ī", "i", "ū", "u", "ē", "e", "ō", "o",
		"ṇ", "n", "ṭ", "t", "ḍ", "d", "ś", "s", "ḥ", "h", "ṃ", "m",
	)
	return replacer.Replace(text)
}

func splitPlace(low string) []string {
	parts := strings.FieldsFunc(low, func(r rune) bool {
		return r == ',' || r == '/' || r == '|' || r == ';' || r == '(' || r == ')' || unicode.IsSpace(r)
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Trim(part, ".")
		if part != "" {
			out = append(out, part)
		}
	}
	return out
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
		if i > 0 && isBoundary(text[i-1]) {
			before = true
		}
		if end < len(text) && isBoundary(text[end]) {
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

func isBoundary(b byte) bool {
	return b == '-' || b == '/' || b == '(' || b == ')' || b == ','
}

func isToken(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// Input is one deduplicated qualifying receipt plus saved roster and identity facts.
type Input struct {
	OnLive         bool
	LiveInactive   bool
	OnStaged       bool
	AliasKey       string
	AliasWhere     string
	Identity       string
	IdentityReason string
	Location       string
}

// Decision is the shortlist row. LocationReview stays separate from Status.
type Decision struct {
	Status         string
	LocationReview string
	Reason         string
}

// Classify assigns already live, staged, eligible for review, or held.
// A live or staged canonical key keeps that roster status. Every other
// receipt is held unless the identity is verified, no other board owns the
// employer alias, and listing text is a clear India witness.
func Classify(in Input) Decision {
	location := in.Location
	if location == "" {
		location = LocationUnresolved
	}
	var parts []string
	switch {
	case in.OnLive && in.LiveInactive:
		parts = append(parts, "Canonical key is on the installed roster and marked inactive.")
	case in.OnLive:
		parts = append(parts, "Canonical key is on the installed roster.")
	case in.OnStaged:
		parts = append(parts, "Canonical key is a staged seed candidate and is not on the installed roster.")
	}
	if in.AliasKey != "" {
		where := in.AliasWhere
		if where == "" {
			where = "saved roster"
		}
		parts = append(parts, "Employer alias matches "+in.AliasKey+" on the "+where+".")
	}
	identity := in.Identity
	if identity == "" {
		identity = IdentityAbsent
	}
	if !in.OnLive && !in.OnStaged {
		switch identity {
		case IdentityHeld:
			reason := strings.TrimSpace(in.IdentityReason)
			if reason == "" {
				reason = "saved identity review held this board"
			}
			parts = append(parts, "Employer identity is held: "+reason+".")
		case IdentityPending:
			parts = append(parts, "Employer identity is still pending review.")
		case IdentityAbsent:
			parts = append(parts, "No saved employer identity.")
		}
	}
	switch location {
	case LocationUnresolved:
		parts = append(parts, "Unresolved for location review: the receipt has only counts.")
	case LocationAmbiguous:
		parts = append(parts, "Ambiguous location witness under the 02c-23 rule.")
	case LocationNotIndia:
		parts = append(parts, "Listing evidence does not show an India location under the 02c-23 rule.")
	}
	status := StatusHeld
	switch {
	case in.OnLive:
		status = StatusLive
	case in.OnStaged:
		status = StatusStaged
	case in.AliasKey == "" && identity == IdentityVerified && location == LocationClear:
		status = StatusEligible
		parts = append(parts, "Verified employer identity and listing evidence are clear for review.")
	}
	if len(parts) == 0 {
		parts = append(parts, "Saved receipt could not be classified.")
	}
	return Decision{Status: status, LocationReview: location, Reason: strings.Join(parts, " ")}
}

// NormName folds an employer label for exact alias comparison.
func NormName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "&", " and ")
	var b strings.Builder
	space := true
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
			continue
		}
		if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// NormDomain folds a hostname. Platform hosts are not employer aliases.
func NormDomain(domain string) string {
	domain = strings.ToLower(strings.TrimSpace(domain))
	domain = strings.TrimPrefix(domain, "www.")
	return strings.TrimSuffix(domain, ".")
}

// PlatformHost reports an ATS hostname rather than an employer domain.
func PlatformHost(domain string) bool {
	domain = NormDomain(domain)
	if domain == "" {
		return false
	}
	for _, host := range platformHosts {
		if domain == host || strings.HasSuffix(domain, "."+host) {
			return true
		}
	}
	return false
}

// UsableEmployer ignores a ledger label that is only the board token.
func UsableEmployer(employer, key string) string {
	employer = strings.TrimSpace(employer)
	if employer == "" {
		return ""
	}
	_, id, ok := strings.Cut(key, ":")
	if !ok {
		return employer
	}
	if strings.EqualFold(employer, id) {
		return ""
	}
	if i := strings.LastIndex(id, "|"); i >= 0 && strings.EqualFold(employer, id[:i]) {
		return ""
	}
	if i := strings.Index(id, "|"); i >= 0 && strings.EqualFold(employer, id[:i]) {
		return ""
	}
	return employer
}

var platformHosts = []string{
	"greenhouse.io", "lever.co", "ashbyhq.com", "workable.com", "myworkdayjobs.com",
	"keka.com", "freshteam.com", "zohorecruit.com", "zohorecruit.in", "recruitee.com",
	"teamtailor.com", "eightfold.ai", "phenom.com", "smartrecruiters.com",
}

var ambiguousShort = map[string]bool{
	"ct": true, "ga": true, "id": true, "in": true, "me": true,
	"or": true, "tn": true, "uk": true, "ut": true,
}

var spelledStates = []string{
	"andhra pradesh", "arunachal pradesh", "assam", "bihar", "chhattisgarh", "goa",
	"gujarat", "haryana", "himachal pradesh", "jharkhand", "karnataka", "kerala",
	"madhya pradesh", "maharashtra", "manipur", "meghalaya", "mizoram", "nagaland",
	"odisha", "orissa", "punjab", "rajasthan", "sikkim", "tamil nadu", "telangana",
	"tripura", "uttar pradesh", "uttarakhand", "west bengal", "jammu and kashmir",
	"ladakh", "puducherry", "delhi",
}

var shortStates = map[string]bool{
	"mh": true, "ka": true, "ts": true, "tg": true, "dl": true, "hr": true,
	"up": true, "wb": true, "gj": true, "rj": true, "kl": true, "mp": true,
	"pb": true, "od": true, "br": true, "jh": true, "cg": true, "as": true,
	"hp": true, "ap": true,
}

var cityNames = []string{
	"new delhi", "delhi ncr", "greater noida", "navi mumbai", "thiruvananthapuram",
	"trivandrum", "visakhapatnam", "secunderabad", "gandhinagar", "bhubaneswar",
	"bhubaneshwar", "coimbatore", "puducherry", "pondicherry", "vijayawada",
	"mangaluru", "mangalore", "kozhikode", "bangalore", "bengaluru", "hyderabad",
	"gurugram", "gurgaon", "mumbai", "bombay", "chennai", "madras", "kolkata",
	"calcutta", "ahmedabad", "vadodara", "baroda", "chandigarh", "indore",
	"jaipur", "lucknow", "nagpur", "mysuru", "mysore", "noida", "faridabad",
	"ghaziabad", "pune", "poona", "surat", "kochi", "cochin", "calicut", "vizag",
	"panaji", "guwahati", "bhopal", "patna", "ranchi", "dehradun", "mohali",
	"madurai", "nashik", "rajkot", "agra", "varanasi", "prayagraj", "allahabad",
	"amritsar", "ludhiana", "kanpur", "jamshedpur", "raipur", "cuttack", "shimla",
	"srinagar", "siliguri", "thane", "goa", "delhi", "ncr",
}

// NamedBoard is one roster or receipt identity used for alias comparison.
type NamedBoard struct {
	Key, Name, Domain, Where string
}

// AliasHit is a different board that already uses this employer name or domain.
type AliasHit struct {
	Key, Where string
}

// FindAlias returns the first other board with the same employer name or domain.
// Boards should be ordered live, then staged, then other receipts.
func FindAlias(self, employer, domain string, boards []NamedBoard) (AliasHit, bool) {
	name := NormName(employer)
	if GenericName(name) {
		name = ""
	}
	host := NormDomain(domain)
	if PlatformHost(host) {
		host = ""
	}
	if name == "" && host == "" {
		return AliasHit{}, false
	}
	for _, board := range boards {
		if board.Key == "" || board.Key == self {
			continue
		}
		if host != "" && !PlatformHost(board.Domain) && NormDomain(board.Domain) == host {
			return AliasHit{Key: board.Key, Where: board.Where}, true
		}
		boardName := NormName(board.Name)
		if name != "" && !GenericName(boardName) && boardName == name {
			return AliasHit{Key: board.Key, Where: board.Where}, true
		}
	}
	return AliasHit{}, false
}

// Generic employer labels are not aliases.
func GenericName(name string) bool {
	switch NormName(name) {
	case "", "india", "careers", "jobs", "job", "external", "career":
		return true
	default:
		return false
	}
}
