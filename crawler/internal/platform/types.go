// Package platform is the shared shape of a job board and a posting.
package platform

import (
	"context"
	"errors"
	"net"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

// ErrInvalidPortal marks a careers response that cannot be trusted for expiry.
var ErrInvalidPortal = errors.New("invalid careers portal")

// ErrDetailRead identifies a detail fetched inside Source.Fetch. Replaying
// the list is not a transport recovery strategy for an individual job.
var ErrDetailRead = errors.New("job detail read")

// ValidCareerURL restricts seeded career pages to public HTTPS company hosts.
// Discovered URLs are additionally confined to this exact origin by the connector.
func ValidCareerURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".localhost") {
		return false
	}
	for _, banned := range []string{"linkedin.com", "indeed.com", "naukri.com"} {
		if host == banned || strings.HasSuffix(host, "."+banned) {
			return false
		}
	}
	return true
}

// ValidOwnPageURL rejects third-party job aggregators for careerpage only.
// Older discovery files have different source contracts.
func ValidOwnPageURL(raw string) bool {
	if !ValidCareerURL(raw) {
		return false
	}
	u, _ := url.Parse(raw)
	host := strings.ToLower(u.Hostname())
	if strings.HasSuffix(host, ".") || strings.HasSuffix(u.Host, ":") {
		return false
	}
	for _, domain := range []string{"ycombinator.com", "workatastartup.com", "wellfound.com", "foundit.in", "freshersworld.com", "internshala.com", "shine.com", "timesjobs.com", "apna.co", "myworkdayjobs.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return false
		}
	}
	for _, label := range strings.Split(host, ".") {
		switch label {
		case "", "glassdoor", "hirist", "instahyre", "cutshort":
			return false
		}
	}
	return true
}

// Names of the supported sources.
const (
	Greenhouse      = "greenhouse"
	Lever           = "lever"
	Ashby           = "ashby"
	SmartRecruiters = "smartrecruiters"
	Workday         = "workday"
	Workable        = "workable"
	JSONLD          = "jsonld"
	Keka            = "keka"
	ZohoRecruit     = "zohorecruit"
	Eightfold       = "eightfold"
	Oracle          = "oracle"
	SuccessFactors  = "successfactors"
	RippleHire      = "ripplehire"
	BambooHR        = "bamboohr"
	Breezy          = "breezy"
	Kula            = "kula"
	Radancy         = "radancy"
	Phenom          = "phenom"
	Freshteam       = "freshteam"
	Recruitee       = "recruitee"
	CareerPage      = "careerpage"
	Teamtailor      = "teamtailor"
)

// These signed-out portals use custom domains. Keep them exact, without
// extending the vendor suffix rules to other hosts.
const (
	SmartXHost  = "jobs.smartxtech.co"
	ColruytHost = "careers.in.colruytgroup.com"
)

// Explicit site keys select paginated India readers within the JSON-LD source.
const (
	RadancySite = "radancy"
	ParadoxSite = "paradox"
)

var (
	safeToken      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,120}$`)
	safeWD         = regexp.MustCompile(`^wd[0-9]{1,3}$`)
	phenomListPath = regexp.MustCompile(`^/(?:[a-zA-Z0-9-]+/){0,2}(?:[a-z]{2}|global)/[a-z]{2}/[a-zA-Z0-9-]+/?$`)
	// Keka boards are the company's subdomain of keka.com. The label is
	// lower-case so the URL host cannot change by case.
	kekaTenant = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	// Zoho Recruit boards are the company's full careers host. This lite pass
	// reads only the .com and .in data centres named in D-067.
	zohoHost      = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.zohorecruit\.(?:com|in)$`)
	zohoPortal    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
	freshteamHost = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.freshteam\.com$`)
	// Recruitee boards are the company's own careers host. The label is
	// lower-case so the XML request host cannot change by case.
	recruiteeHost = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.recruitee\.com$`)
	// Teamtailor boards are the public careers feed. The locale stays in the
	// path so a later page cannot move from /en/jobs.rss to /jobs.rss.
	teamtailorFeedPath = regexp.MustCompile(`^/(?:[a-z]{2}(?:-[a-z]{2})?/)?jobs\.rss$`)
)

// kekaReserved labels are Keka's own sites, not a customer careers tenant.
// www is the marketing site. api, app, developers and help are the product,
// the OAuth docs and the help centre. careers.keka.com disallows its root,
// cdn.keka.com is the script host, and keka.keka.com answers "Invalid Tenant".
func kekaReserved(label string) bool {
	switch label {
	case "www", "cdn", "careers", "keka", "api", "app", "developers", "help":
		return true
	default:
		return false
	}
}

// recruiteeReserved labels are Recruitee's own hosts, not an employer board.
func recruiteeReserved(label string) bool {
	switch label {
	case "www", "api", "app", "help", "support", "status", "docs", "blog", "cdn", "static", "assets", "mail", "careers", "jobs", "offers":
		return true
	default:
		return false
	}
}

// Board is one company's board on one platform.
type Board struct {
	Token      string
	Tenant     string
	Site       string
	WD         string
	ETag       string
	PageCap    int
	ShouldStop func([]Posting) bool
	// AdmissionIssue is set only during full verification. Some readers
	// coalesce source rows before returning the list to the verifier.
	AdmissionIssue func(string)
	AllowDetail    func() bool
	// PrevSitemapCount is the last complete sitemap address count for >50% drop detection.
	PrevSitemapCount int
}

// CheckDuplicate preserves the normal source merge while rejecting conflicting
// evidence for promotion. Some feeds intentionally split locations by row.
func (b Board) CheckDuplicate(first, next Posting, splitLocations bool) {
	if b.AdmissionIssue == nil {
		return
	}
	if splitLocations {
		first.Locations, next.Locations = nil, nil
	}
	if !reflect.DeepEqual(first, next) {
		b.AdmissionIssue("conflicting_id")
	}
}

// JoinFields concatenates the department and team values a board sent.
func JoinFields(parts ...string) string {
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

// Valid reports whether the board identifiers are safe to put in a URL.
func (b Board) Valid(platform string) bool {
	switch platform {
	case CareerPage:
		if b.Site == Avature {
			_, ok := ReviewedAvature(b.Token)
			return ok && b.Tenant == "" && b.WD == ""
		}
		return b.WD == "" && ValidOwnPageURL(b.Token) &&
			(((b.Site == "links" || b.Site == "page") && b.Tenant == "") ||
				(b.Site == "json" && ValidOwnPageURL(b.Tenant)))
	case JSONLD:
		return ValidCareerURL(b.Token)
	case Phenom:
		return b.Tenant == "" && b.Site == "" && b.WD == "" && validPhenomList(b.Token)
	case Radancy:
		return b.Tenant == "" && b.WD == "" && enterpriseHost(b.Token) && radancySite.MatchString(b.Site)
	case RippleHire, BambooHR, Breezy, Kula:
		if b.Tenant != "" || b.WD != "" || !enterpriseHost(b.Token) || strings.Count(b.Token, ".") != 2 {
			return false
		}
		switch platform {
		case RippleHire:
			return strings.HasSuffix(b.Token, ".ripplehire.com") && smallSite.MatchString(b.Site)
		case BambooHR:
			return strings.HasSuffix(b.Token, ".bamboohr.com") && b.Site == ""
		case Breezy:
			return strings.HasSuffix(b.Token, ".breezy.hr") && b.Site == ""
		default:
			return b.Token == "careers.kula.ai" && smallSite.MatchString(b.Site) && !strings.EqualFold(b.Site, "api")
		}
	case Oracle, SuccessFactors:
		if b.Tenant != "" || b.WD != "" || !enterpriseHost(b.Token) {
			return false
		}
		if platform == Oracle {
			return strings.HasSuffix(b.Token, ".oraclecloud.com") && safeToken.MatchString(b.Site)
		}
		return b.Site == ""
	case Eightfold:
		return validCareerOrigin(b.Token) && validCareerOrigin("https://"+b.Site) && b.Tenant == "" && b.WD == ""
	case Freshteam:
		return (freshteamHost.MatchString(b.Token) || b.Token == SmartXHost) && b.Tenant == "" && b.Site == "" && b.WD == ""
	case Recruitee:
		label := strings.TrimSuffix(b.Token, ".recruitee.com")
		return recruiteeHost.MatchString(b.Token) && !recruiteeReserved(label) && b.Tenant == "" && b.Site == "" && b.WD == ""
	case Teamtailor:
		return b.Tenant == "" && b.Site == "" && b.WD == "" && validTeamtailorFeed(b.Token)
	case Workday:
		return safeToken.MatchString(b.Tenant) && safeToken.MatchString(b.Site) && safeWD.MatchString(b.WD)
	case Keka:
		return kekaTenant.MatchString(b.Token) && !kekaReserved(b.Token) && b.Tenant == "" && b.Site == "" && b.WD == ""
	case ZohoRecruit:
		if b.Token == ColruytHost {
			return b.Tenant == "" && b.WD == "" && (b.Site == "" || b.Site == "Careers")
		}
		return zohoHost.MatchString(b.Token) && b.Tenant == "" && b.WD == "" && (b.Site == "" || zohoPortal.MatchString(b.Site))
	default:
		return safeToken.MatchString(b.Token)
	}
}

func validPhenomList(raw string) bool {
	if !ValidCareerURL(raw) {
		return false
	}
	u, _ := url.Parse(raw)
	if !phenomListPath.MatchString(u.Path) || u.RawPath != "" || u.ForceQuery || strings.Contains(raw, "#") {
		return false
	}
	query, err := url.ParseQuery(u.RawQuery)
	return err == nil && (len(query) == 0 ||
		(len(query) == 1 && len(query["qcountry"]) == 1 && query.Get("qcountry") == "India"))
}

func validTeamtailorFeed(raw string) bool {
	if !ValidCareerURL(raw) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery != "" || u.ForceQuery {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "api.teamtailor.com", "api.na.teamtailor.com", "api.au.teamtailor.com":
		return false
	}
	return u.EscapedPath() == u.Path && teamtailorFeedPath.MatchString(u.Path)
}

func validCareerOrigin(raw string) bool {
	if !ValidCareerURL(raw) {
		return false
	}
	u, _ := url.Parse(raw)
	return raw == u.Scheme+"://"+u.Host
}

// Location is a structured location when the API provides one.
type Location struct {
	// Label preserves the display name when Text also includes address fields.
	Label   string `json:"-"`
	Text    string
	City    string
	Region  string
	Country string
	Remote  *bool
}

// SitemapPriority sorts before saved waiting order on SuccessFactors boards.
type SitemapPriority uint8

const (
	SitemapTechnical SitemapPriority = iota
	SitemapIndiaUnclear
	SitemapPlacelessUnclear
)

// DetailEvidence is review-only. Never use it for source identity or filtering.
type DetailEvidence struct {
	HiringOrganization string
	CompanyName        string
	Localities         []string
}

// Posting is one job as listed by a source, before India/tech filters.
type Posting struct {
	Evidence         DetailEvidence `json:"-"`
	SourceJobID      string
	RequisitionID    string
	Title            string
	Department       string
	Team             string
	Locations        []Location
	ApplyURL         string
	ApplyBy          *time.Time
	InlineComplete   bool   `json:"-"` // Full list body without an optional probe.
	Closed           bool   `json:"-"`
	ClosingText      string `json:"-"` // Job-local evidence independent of the application URL.
	IgnoreClosing    bool   `json:"-"`
	SharedApply      bool   // A public list or common form is not a CR-8 job identity.
	PostedAt         *time.Time
	LegacyDate       *time.Time `json:"-"` // audit only, never emitted as publication
	DateEvidence     string     `json:"-"`
	DateConflict     bool       `json:"-"`
	ScopedDates      bool       `json:"-"` // Reader already scoped facts within HTML.
	datePrecision    string
	age              postingAge
	ageConflict      bool
	period           *DateFact
	periodConflict   bool
	DescriptionHTML  string
	DescriptionPlain string

	DescriptionDisplay string `json:"-"` // Optional structural spacing for composed fragments.

	Employment   string
	Workplace    string
	Compensation string
	// Experience is the source's own structured experience field, e.g. "3 - 5 Years" or "5+".
	Experience      string
	NeedsDetail     bool
	ListSignature   string          // Stable source list metadata used to decide when a detail needs refreshing.
	SFListURL       string          `json:"-"` // pre-redirect URL used for deduplication
	SitemapPosition int             `json:"-"`
	SitemapPriority SitemapPriority `json:"-"`
}

// Result is one board fetch.
type Result struct {
	// DetailStop explains why optional job pages stopped after a successful list.
	DetailStop     error  `json:"-"`
	SFListIssue    string `json:"-"` // incomplete SuccessFactors page, safe for the board line
	Postings       []Posting
	ETag           string
	NotModified    bool
	Truncated      bool
	ListedTotal    *int     // publisher's first-page count, when available
	DiscoveryLinks []string // public links observed on career pages; never fetched implicitly
	BoardName      string   // the board's own public title, when it states one (seed curation only)
	SitemapCount   int      // total job addresses seen in a sitemap feed
	PresentIDs     []string // all source IDs observed in a sitemap feed
}

// Source fetches a board and, when needed, one posting's description.
type Source interface {
	Fetch(ctx context.Context, c *httpclient.Client, b Board) (Result, error)
	Detail(ctx context.Context, c *httpclient.Client, b Board, p *Posting) error
}

var radancySite = regexp.MustCompile(`^([a-z]{2}/)?[0-9]{1,20}$`)
var smallSite = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`)
var publicDNS = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

func enterpriseHost(host string) bool {
	if len(host) > 253 || !publicDNS.MatchString(host) || !ValidCareerURL("https://"+host) {
		return false
	}
	for _, suffix := range []string{".internal", ".lan", ".home", ".arpa", ".myworkdayjobs.com"} {
		if strings.HasSuffix(host, suffix) {
			return false
		}
	}
	return true
}
