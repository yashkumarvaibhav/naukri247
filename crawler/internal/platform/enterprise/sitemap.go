package enterprise

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const (
	sfMaxSitemapBytes      = 20 << 20
	sfMaxSitemapURLs       = 50000
	sfMaxSitemapIndexFiles = 10
)

var (
	digitsOnly   = regexp.MustCompile(`^[0-9]+$`)
	indianPIN    = regexp.MustCompile(`^[1-8][0-9]{5}$`)
	anyFiveSix   = regexp.MustCompile(`^[0-9]{5,6}$`)
	caUKPostal   = regexp.MustCompile(`^(?:[A-Z][0-9][A-Z]|[0-9][A-Z][0-9]|[A-Z]{1,2}[0-9][A-Z0-9]?)$`)
	inSubdivCode = regexp.MustCompile(`^IN-([A-Z]{2})$`)
)

// indianStateZone maps 2-letter Indian state/UT codes to their 1st PIN digit(s).
var indianStateZone = map[string]string{
	"DL": "1", "HR": "1", "PB": "1", "CH": "1", "HP": "1", "JK": "1", "LA": "1",
	"UP": "2", "UK": "2", "UT": "2",
	"RJ": "3", "GJ": "3", "DD": "3", "DN": "3",
	"MH": "4", "GA": "4", "MP": "4", "CG": "4", "CT": "4",
	"AP": "5", "TG": "5", "TS": "5", "KA": "5",
	"TN": "6", "PY": "56", "KL": "6", "LD": "6",
	"WB": "7", "SK": "7", "AN": "7", "OD": "7", "OR": "7", "AS": "7", "AR": "7",
	"ML": "7", "MN": "7", "MZ": "7", "NL": "7", "TR": "7",
	"BR": "8", "JH": "8",
}

// foreignPlaceCodes are unambiguous non-India trailing region/country codes
// (plus common US states excluding words like IN, OR, ME, HI, OH, ID, OK).
var foreignPlaceCodes = map[string]bool{
	"US": true, "UK": true, "GB": true, "DE": true, "FR": true, "NL": true, "SG": true,
	"CA": true, "AU": true, "CN": true, "JP": true, "MY": true, "PH": true, "VN": true,
	"TH": true, "AE": true, "PL": true, "RO": true, "ES": true, "BE": true, "AT": true,
	"DK": true, "NO": true, "FI": true, "IE": true, "CZ": true, "HU": true, "GR": true,
	"NZ": true, "ZA": true, "KR": true, "TW": true, "HK": true, "BR": true, "MX": true,
	"UT": true, "SH": true, "VIC": true, "BRU": true, "LND": true, "WLX": true,
	"MZ": true, "NW": true, "ZH": true, "AB": true,
	"AL": true, "AK": true, "AZ": true, "CO": true, "CT": true, "FL": true,
	"IA": true, "IL": true, "KS": true, "KY": true, "MA": true, "MD": true, "MI": true,
	"MN": true, "MO": true, "MS": true, "MT": true, "NC": true, "ND": true, "NE": true,
	"NH": true, "NJ": true, "NM": true, "NV": true, "NY": true, "PA": true, "RI": true,
	"SC": true, "SD": true, "TX": true, "VA": true, "VT": true, "WA": true, "WI": true,
	"WV": true, "WY": true,
}

var foreignCities = []string{
	"shanghai", "beijing", "shenzhen", "guangzhou", "suzhou", "chengdu", "hangzhou", "nanjing", "wuhan", "tianjin",
	"fengxianqu", "jinshanqu", "london", "manchester", "edinburgh", "birmingham", "berlin", "munich", "frankfurt",
	"hamburg", "stuttgart", "cologne", "dusseldorf", "ludwigshafen", "paris", "lyon", "toulouse", "marseille", "nice",
	"amsterdam", "utrecht", "rotterdam", "eindhoven", "brussels", "antwerp", "madrid", "barcelona", "milan", "rome",
	"zurich", "basel", "geneva", "vienna", "dublin", "warsaw", "krakow", "bucharest", "bucuresti", "prague",
	"budapest", "stockholm", "copenhagen", "oslo", "helsinki", "athens", "thessaloniki", "istanbul", "toronto",
	"vancouver", "montreal", "calgary", "ottawa", "sydney", "melbourne", "brisbane", "perth", "tokyo", "osaka",
	"seoul", "taipei", "kuala lumpur", "manila", "jakarta", "bangkok", "hanoi", "ho chi minh", "dubai", "abu dhabi",
	"riyadh", "tel aviv", "new york", "san francisco", "seattle", "austin", "boston", "chicago", "los angeles",
	"san jose", "dallas", "houston", "atlanta", "denver", "raleigh", "charlotte", "cincinnati", "detroit",
	"philadelphia", "phoenix", "portland", "san diego", "minneapolis", "pittsburgh", "salt lake city", "baltimore",
	"washington", "sao paulo", "mexico city", "buenos aires", "bogota", "santiago", "cairo", "johannesburg",
	"cape town", "nairobi", "lagos", "auckland", "wellington", "vilnius", "kaunas", "riga", "tallinn", "sofia",
}

var usStateNames = []string{
	"california", "texas", "new jersey", "massachusetts", "maryland", "connecticut", "illinois", "florida",
	"virginia", "north carolina", "pennsylvania", "michigan", "arizona", "colorado", "minnesota", "wisconsin",
}

var foreignPlaceNames = slices.Concat(foreignCities, usStateNames)

var sfLocalizedNumber = regexp.MustCompile(`^([0-9]+)-([a-z]{2}_[A-Z]{2})$`)

func sfNumberLocale(segment string) (string, string) {
	if m := sfLocalizedNumber.FindStringSubmatch(segment); m != nil {
		return m[1], m[2]
	}
	return segment, ""
}

// sfJobPathParts parses /job/<slug>/<id>/ or /<brand>/job/<slug>/<id>/.
func sfJobPathParts(p string) (id, slug string, ok bool) {
	if strings.Contains(p, "..") || strings.Contains(p, "\\") {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	switch {
	case len(parts) == 3 && parts[0] == "job":
		slug, id = parts[1], parts[2]
	case len(parts) == 4 && parts[1] == "job" && parts[0] != "":
		slug, id = parts[2], parts[3]
	default:
		return "", "", false
	}
	id, _ = sfNumberLocale(id)
	if slug == "" || id == "" || !validID.MatchString(id) {
		return "", "", false
	}
	return id, slug, true
}

func successFactorsSitemap(b platform.Board, read request) (platform.Result, error) {
	return sfReadDocument(b, read, func(raw string, consume func(io.Reader) error) error {
		data, err := read(raw, nil)
		if err != nil {
			return err
		}
		return consume(bytes.NewReader(data))
	})
}

// Decode the root once. Address lists keep their original, smaller byte limit.
type sfDocument struct {
	root string
	locs []string
	feed platform.Result
}

func (doc *sfDocument) decode(r io.Reader, b platform.Board) error {
	limited := &io.LimitedReader{R: r, N: sfFeedLimit + 1}
	dec := xml.NewDecoder(limited)
	root, err := sfXMLRoot(dec)
	if err != nil {
		return err
	}
	doc.root = root.Name.Local
	if doc.root == "rss" {
		doc.feed, err = readSFFeed(dec, b)
		if limited.N == 0 {
			doc.feed = platform.Result{Truncated: true, SFListIssue: "too_large"}
			return nil
		}
		if err != nil {
			if _, ok := err.(*xml.SyntaxError); !ok && err != errInvalid && err != io.EOF {
				return err
			}
			doc.feed = platform.Result{Truncated: true, SFListIssue: "invalid_page"}
		}
		return nil
	}
	limited.N -= sfFeedLimit - sfMaxSitemapBytes
	_, doc.locs, err = decodeSitemapXML(dec, root)
	if limited.N <= 0 {
		return httpclient.ErrResponseTooLarge
	}
	return err
}

type sfOpen func(string, func(io.Reader) error) error

func sfReadDocument(b platform.Board, read request, open sfOpen) (platform.Result, error) {
	origin := "https://" + b.Token
	var doc sfDocument
	err := open(origin+"/sitemap.xml", func(r io.Reader) error { return doc.decode(r, b) })
	if err != nil {
		return platform.Result{}, err
	}
	if doc.root == "rss" {
		return doc.feed, nil
	}
	var issue string
	locs, err := collectSitemapURLs(doc.root, doc.locs, origin, b.Token, read, &issue)
	if err != nil {
		return platform.Result{}, err
	}
	type entry struct {
		id, url string
		group   sfGroup
	}
	var entries []entry
	located := 0
	seen := map[string]bool{}
	for _, raw := range locs {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, b.Token) || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			continue
		}
		id, slug, ok := sfJobPathParts(u.Path)
		if !ok || !jobNumber.MatchString(id) || seen[id] {
			continue
		}
		seen[id] = true
		group, hasPlace := triageSitemapSlug(slug)
		if hasPlace {
			located++
		}
		entries = append(entries, entry{id: id, group: group, url: origin + u.EscapedPath()})
	}
	if len(entries) == 0 {
		return platform.Result{Truncated: true, SFListIssue: issue}, nil
	}
	res := platform.Result{
		SFListIssue:  issue,
		SitemapCount: len(entries),
		PresentIDs:   make([]string, 0, len(entries)),
		Truncated:    issue != "" || b.PrevSitemapCount > 0 && len(entries)*2 < b.PrevSitemapCount,
	}
	// Count place cues even on rejected jobs. A few incidental matches in
	// large title-only feeds should not suppress the last priority group.
	titleOnly := len(entries) >= 200 && located*100 < len(entries)
	// Preserve geographic list order. The queue uses priority and publisher position.
	var india, placeless, fallback []platform.Posting
	for position, e := range entries {
		res.PresentIDs = append(res.PresentIDs, e.id)
		if e.group == sfSkip || e.group == sfFallback && !titleOnly {
			continue
		}
		p := platform.Posting{
			SourceJobID:     e.id,
			ApplyURL:        e.url,
			NeedsDetail:     true,
			ListSignature:   sfSitemapSignature(e.url),
			SitemapPosition: position,
		}
		switch e.group {
		case sfFallback:
			p.SitemapPriority = platform.SitemapPlacelessUnclear
			fallback = append(fallback, p)
		case sfPlaceless:
			placeless = append(placeless, p)
		default:
			if e.group == sfUnclear {
				p.SitemapPriority = platform.SitemapIndiaUnclear
			}
			india = append(india, p)
		}
	}
	res.Postings = slices.Concat(india, placeless, fallback)
	total := len(res.Postings)
	res.ListedTotal = &total
	return res, nil
}

func sfSitemapSignature(rawURL string) string {
	sum := sha256.Sum256([]byte(rawURL))
	return fmt.Sprintf("sf1:%x", sum)
}

func collectSitemapURLs(root string, locs []string, origin, host string, read request, issue *string) ([]string, error) {
	if root == "urlset" {
		if len(locs) > sfMaxSitemapURLs {
			return nil, errInvalid
		}
		return locs, nil
	}
	if len(locs) > sfMaxSitemapIndexFiles {
		return nil, errInvalid
	}
	if len(locs) == 0 {
		return nil, nil
	}
	var all []string
	for _, sub := range locs {
		u, err := url.Parse(strings.TrimSpace(sub))
		if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, host) || u.User != nil || u.Fragment != "" {
			return nil, errInvalid
		}
		subURL := origin + u.RequestURI()
		subData, err := read(subURL, nil)
		if reason := SFPageIssue(err); reason != "" {
			*issue = reason
			continue
		}
		if err != nil {
			return nil, err
		}
		if len(subData) > sfMaxSitemapBytes {
			*issue = "too_large"
			continue
		}
		subRoot, subLocs, err := parseSitemapXML(subData)
		if err != nil || subRoot != "urlset" {
			*issue = "invalid_page"
			continue
		}
		if len(all)+len(subLocs) > sfMaxSitemapURLs {
			return nil, errInvalid
		}
		all = append(all, subLocs...)
	}
	return all, nil
}

func parseSitemapXML(data []byte) (string, []string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	root, err := sfXMLRoot(dec)
	if err != nil {
		return "", nil, err
	}
	return decodeSitemapXML(dec, root)
}

func sfXMLRoot(dec *xml.Decoder) (xml.StartElement, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return xml.StartElement{}, errInvalid
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, nil
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return xml.StartElement{}, errInvalid
			}
		case xml.ProcInst, xml.Comment, xml.Directive:
		default:
			return xml.StartElement{}, errInvalid
		}
	}
}

func decodeSitemapXML(dec *xml.Decoder, root xml.StartElement) (string, []string, error) {
	switch root.Name.Local {
	case "urlset":
		var doc struct {
			URLs []struct {
				Loc string `xml:"loc"`
			} `xml:"url"`
		}
		if dec.DecodeElement(&doc, &root) != nil {
			return "", nil, errInvalid
		}
		if !xmlTrailingOK(dec) {
			return "", nil, errInvalid
		}
		if len(doc.URLs) > sfMaxSitemapURLs {
			return "", nil, errInvalid
		}
		out := make([]string, 0, len(doc.URLs))
		for _, u := range doc.URLs {
			out = append(out, u.Loc)
		}
		return "urlset", out, nil
	case "sitemapindex":
		var doc struct {
			Sitemaps []struct {
				Loc string `xml:"loc"`
			} `xml:"sitemap"`
		}
		if dec.DecodeElement(&doc, &root) != nil {
			return "", nil, errInvalid
		}
		if !xmlTrailingOK(dec) {
			return "", nil, errInvalid
		}
		out := make([]string, 0, len(doc.Sitemaps))
		for _, s := range doc.Sitemaps {
			out = append(out, s.Loc)
		}
		return "sitemapindex", out, nil
	default:
		return "", nil, errInvalid
	}
}

func xmlTrailingOK(dec *xml.Decoder) bool {
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return true
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return false
			}
		case xml.Comment:
		default:
			return false
		}
	}
}

type sfGroup int

const (
	sfSkip sfGroup = iota
	sfSure
	sfUnclear
	sfPlaceless // sure tech without an India cue
	sfFallback  // unclear without a place
)

// The shared classifier defers some business roles for JD evidence.
// Don't expand the placeless queue to sales hunters or recruiting roles.
var sfBusinessTitle = regexp.MustCompile(`(?i)^hunter(?: leader)?$|\b(?:talent acquisition|recruiters?|recruitment)\b`)

// The second result reports a place cue independently of title eligibility.
func triageSitemapSlug(slug string) (sfGroup, bool) {
	unescaped, err := url.PathUnescape(slug)
	if err != nil {
		unescaped = slug
	}
	rawTokens := strings.Split(unescaped, "-")
	var words []string
	for _, raw := range rawTokens {
		w := strings.Trim(raw, " \t\r\n,.;:()[]{}")
		if w != "" {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return sfSkip, false
	}
	slugText := strings.Join(words, " ")

	if speaksForIndia(rawTokens, words, slugText) {
		titleText := stripTrailingPlaceTokens(words)
		d := filter.ClassifyListing(titleText, "")
		if d.NeedsJD {
			return sfUnclear, true
		}
		if d.Keep {
			return sfSure, true
		}
		return sfSkip, true
	}
	if hasForeignPlace(rawTokens, words, slugText) {
		return sfSkip, true
	}
	d := filter.ClassifyListing(slugText, "")
	if d.Keep && !d.NeedsJD {
		return sfPlaceless, false
	}
	if d.NeedsJD && !sfBusinessTitle.MatchString(slugText) {
		return sfFallback, false
	}
	return sfSkip, false
}

func speaksForIndia(rawTokens, words []string, slugText string) bool {
	if filter.HasIndiaCity(slugText) || filter.HasIndiaStateName(slugText) {
		return true
	}
	for _, w := range words {
		if strings.EqualFold(w, "ind") || strings.EqualFold(w, "india") || strings.EqualFold(w, "bharat") {
			return true
		}
	}
	for i := 0; i+1 < len(words); i++ {
		if strings.EqualFold(words[i], "in") {
			if _, ok := indianStateZone[strings.ToUpper(words[i+1])]; ok && words[i] == "IN" {
				return true
			}
		}
	}
	// An Indian state code together with a 6-digit postcode that fits India.
	if hasForeignPlaceNameOrCountry(slugText) {
		return false
	}
	var pins []string
	for _, raw := range rawTokens {
		trimmed := strings.TrimSpace(raw)
		if indianPIN.MatchString(trimmed) {
			pins = append(pins, trimmed)
		}
	}
	if len(pins) == 0 {
		return false
	}
	for _, raw := range rawTokens {
		tok := strings.TrimSpace(raw)
		if len(tok) != 2 {
			continue
		}
		zones, ok := indianStateZone[strings.ToUpper(tok)]
		if !ok {
			continue
		}
		for _, pin := range pins {
			if strings.ContainsRune(zones, rune(pin[0])) {
				return true
			}
		}
	}
	return false
}

func hasForeignPlaceNameOrCountry(slugText string) bool {
	low := " " + strings.ToLower(slugText) + " "
	for _, name := range foreignPlaceNames {
		if strings.Contains(low, " "+name+" ") {
			return true
		}
	}
	for _, line := range []string{"united states", "united kingdom", "great britain", "germany", "france", "china", "netherlands", "singapore", "canada", "australia", "japan", "ireland", "poland", "romania", "switzerland", "sweden", "spain", "italy", "belgium", "austria", "denmark", "norway", "finland", "brazil", "mexico", "malaysia", "philippines", "indonesia", "vietnam", "thailand", "taiwan", "hong kong", "south korea", "united arab emirates", "saudi arabia", "israel", "czech", "hungary", "greece", "turkey", "portugal", "new zealand", "south africa"} {
		if strings.Contains(low, " "+line+" ") {
			return true
		}
	}
	return false
}

func hasForeignPlace(rawTokens, words []string, slugText string) bool {
	if hasForeignPlaceNameOrCountry(slugText) {
		return true
	}
	for _, raw := range rawTokens {
		tok := strings.TrimSpace(raw)
		if anyFiveSix.MatchString(tok) {
			return true
		}
	}
	if len(words) > 0 {
		last := words[len(words)-1]
		if foreignPlaceCodes[last] || digitsOnly.MatchString(last) || caUKPostal.MatchString(last) {
			return true
		}
		if len(words) >= 2 && caUKPostal.MatchString(words[len(words)-2]) && caUKPostal.MatchString(last) {
			return true
		}
	}
	for _, w := range words {
		if w == "USA" || w == "UAE" || inSubdivCode.MatchString(w) {
			return true
		}
	}
	return false
}

// stripTrailingPlaceTokens removes trailing postcodes, IND/India, and 2-letter
// Indian state codes (such as HR) so state abbreviations do not collide with
// title exclusion rules like Human Resources ("HR").
func stripTrailingPlaceTokens(words []string) string {
	end := len(words)
	for end > 1 {
		w := words[end-1]
		upper := strings.ToUpper(w)
		_, isState := indianStateZone[upper]
		if indianPIN.MatchString(w) || upper == "IND" || upper == "INDIA" || (isState && len(w) == 2 && w == upper) {
			end--
			continue
		}
		break
	}
	return strings.Join(words[:end], " ")
}
