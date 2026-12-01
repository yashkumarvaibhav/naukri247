// Package extract reads the part-1 job facts from a posting (EX-F1, EX-F2,
// EX-F5, EX-F6 and the fields named in the 01g brief). Missing facts stay
// empty. A city, a foreign pay range, or an unstated policy is not a value.
package extract

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

// Input is one posting. LocationMode is the mode the location filter already
// accepted from the location text itself (never a city default).
type Input struct {
	Title        string
	Text         string
	HTML         string
	Employment   string
	Workplace    string
	Compensation string
	LocationMode string
	// Experience is the source's structured experience field. When it parses,
	// it wins over the description, like the API employment field.
	Experience string
}

// Result is the facts worth storing. DetailsJSON is canonical.
type Result struct {
	WorkMode            string
	WorkSource          string
	OfficeDays          *int16
	JobType             string
	DurationMonths      *int16
	Exp                 parse.Experience
	ExpSource           string
	Seniority           string
	SeniorityConfidence string
	Shift               string
	EducationLevel      string
	MinCGPA             *float64
	BatchYears          []int16
	NoticeDays          *int16
	Fresher             bool
	Pay                 parse.Pay
	BondMonths          *int16
	BondAmount          *int32
	ViaAgency           bool
	AgencyConfidence    string
	ApplyBy             *time.Time
	StartDate           *time.Time
	InternalOnly        bool
	DetailsJSON         []byte
}

// Run extracts part-1 fields. API workplace, employment, and compensation
// win over the description. The description wins over the title.
func Run(in Input) Result {
	text := in.Text
	var r Result
	r.InternalOnly = ExplicitInternalOnly(in.Title, text)
	r.JobType = parse.JobType(in.Employment, in.Title, text)
	if d, ok := durationMonths(in.Title + "\n" + text); ok && d > 0 && d <= 36 && (r.JobType == "internship" || r.JobType == "apprenticeship") {
		v := int16(d) // #nosec G115 -- durationMonths only returns 1..36.
		r.DurationMonths = &v
	}
	r.Exp, r.ExpSource = parse.ParseExperience(in.Title, text), "rules"
	if e, ok := parse.StructuredExperience(in.Experience); ok {
		r.Exp, r.ExpSource = e, "api"
	}
	r.WorkMode, r.OfficeDays, r.WorkSource = workMode(in)
	r.Seniority, r.SeniorityConfidence = seniority(in.Title, r.JobType, r.Exp)
	r.Shift = shiftOf(in.Title + "\n" + text)
	edu, fields, batches := eligibility(text)
	r.EducationLevel = edu.Level
	r.MinCGPA = edu.CGPA
	r.BatchYears = batches
	r.NoticeDays = noticeDays(text)
	r.Pay = parse.ParsePay(text, in.Compensation)
	r.BondMonths, r.BondAmount = bond(text)
	r.ViaAgency, r.AgencyConfidence = agency(text)
	r.ApplyBy, r.StartDate = dates(text)
	r.Fresher = fresher(in.Title, text, r)
	secs := jd.Split(text)
	reqSkills, prefSkills, years := skillSplit(in.Title, secs)
	certs := certifications(text)
	langs := spokenLanguages(text)
	jdLen := jdLength(text)
	jdLang := jdLanguage(text)
	hasFile, fileURL := jd.EmptyWithAttachment(text, in.HTML)
	r.DetailsJSON = buildDetails(r, edu, fields, reqSkills, prefSkills, years, certs, langs, jdLen, jdLang, hasFile, fileURL).marshal()
	return r
}

// ExplicitInternalOnly reports a posting that says it is closed to external
// applicants (EX-33). "Internal and external" is not a match.
func ExplicitInternalOnly(title, text string) bool {
	blob := title + "\n" + text
	if internalOpen.MatchString(blob) {
		return false
	}
	return internalOnly.MatchString(blob)
}

var (
	internalOnly = regexp.MustCompile(`(?i)\b(?:internal(?:\s+candidates?|\s+applicants?)?\s+only|employees only|existing employees only|internal position only)\b`)
	internalOpen = regexp.MustCompile(`(?i)\binternal and external\b`)
)

func workMode(in Input) (string, *int16, string) {
	var days *int16
	if n, ok := officeDays(in.Text); ok && n >= 0 && n <= 7 {
		v := int16(n) // #nosec G115 -- officeDays only returns 0..7.
		days = &v
	}
	if m, ok := normWorkplace(in.Workplace); ok {
		return m, days, "api"
	}
	switch in.LocationMode {
	case "onsite", "hybrid", "remote":
		return in.LocationMode, days, "api"
	}
	blob := in.Title + "\n" + in.Text
	if days != nil {
		switch {
		case *days >= 5:
			return "onsite", days, "rules"
		case *days == 0:
			return "remote", days, "rules"
		default:
			return "hybrid", days, "rules"
		}
	}
	hybrid := affirmed(hybridPolicy, blob)
	onsite := onsiteWord.MatchString(blob)
	remote := statedRemote(blob)
	switch {
	case hybrid || (remote && onsite):
		return "hybrid", days, "rules"
	case onsite:
		return "onsite", days, "rules"
	case remote:
		return "remote", days, "rules"
	default:
		return "unknown", days, ""
	}
}

// statedRemote is a work-policy sentence about this role. "Remote support",
// "not a remote role", and "remote work is not allowed" are not a workplace.
// A company-wide "remote-first approach" is not one either.
func statedRemote(blob string) bool {
	for _, loc := range remotePolicy.FindAllStringIndex(blob, -1) {
		if negatedBefore(blob, loc[0]) || negatedAfter(blob, loc[1]) {
			continue
		}
		if companyRemoteFirstTail(blob, loc[0], loc[1]) {
			continue
		}
		return true
	}
	return false
}

// affirmed is a policy phrase that is not cancelled just before or just after it.
func affirmed(re *regexp.Regexp, blob string) bool {
	for _, loc := range re.FindAllStringIndex(blob, -1) {
		if negatedBefore(blob, loc[0]) || negatedAfter(blob, loc[1]) {
			continue
		}
		return true
	}
	return false
}

func negatedBefore(blob string, start int) bool {
	from := start - 40
	if from < 0 {
		from = 0
	}
	return negBefore.MatchString(blob[from:start])
}

func negatedAfter(blob string, end int) bool {
	to := end + 48
	if to > len(blob) {
		to = len(blob)
	}
	return negAfter.MatchString(blob[end:to])
}

// companyRemoteFirstTail reports a hit that is only the company boilerplate
// "remote-first", including "100% remote-first approach". "This role is
// remote-first" and "remote-first role" stay role statements.
func companyRemoteFirstTail(blob string, start, end int) bool {
	rest := blob[end:]
	if !hasPrefixFold(rest, "-first") {
		return false
	}
	windowFrom := start - 24
	if windowFrom < 0 {
		windowFrom = 0
	}
	if roleScopedRemote.MatchString(blob[windowFrom:end]) {
		return false
	}
	return !roleAfterRemoteFirst.MatchString(rest[len("-first"):])
}

func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return strings.EqualFold(s[:len(prefix)], prefix)
}

func normWorkplace(s string) (string, bool) {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	switch {
	case strings.Contains(s, "hybrid"):
		return "hybrid", true
	case strings.Contains(s, "remote"):
		return "remote", true
	case strings.Contains(s, "onsite"):
		return "onsite", true
	default:
		return "", false
	}
}

var (
	officeDaysRe         = regexp.MustCompile(`(?i)\b(\d+)\s+days?\s+(?:(?:a|per)\s+week\s+)?(?:[“"']\s*)?(?:in|from)\s+(?:the\s+|an?\s+)?(?:[A-Za-z.]+\s+){0,3}office\b`)
	hybridPolicy         = regexp.MustCompile(`(?i)\bhybrid\s+(?:role|work|working|workplace|model|setup|schedule|arrangement|position|mode|policy)\b|\bwork(?:ing)?\s+hybrid\b|\bwork\s+mode\s*:\s*hybrid\b|\bdesigned as\s+['"“”]hybrid['"“”]`)
	onsiteWord           = regexp.MustCompile(`(?i)\b(?:on-?site|on site|work from (?:the )?office|in-office)\b`)
	remotePolicy         = regexp.MustCompile(`(?i)\b(?:fully remote|100%\s+remote|work from home|remote role|this role is remote|remote position|remote work|work remotely|working remotely)\b|\bremote-first\s+(?:role|position|job)\b|\b(?:role|position|job)\s+is\s+remote-first\b`)
	negBefore            = regexp.MustCompile(`(?i)(?:\bnot\b|\bno\b|\bnon-|\bisn'?t\b|\bis not\b|\bcannot\b|\bcan'?t\b|\bwithout\b)(?:\s+(?:a|an))?\s*$`)
	negAfter             = regexp.MustCompile(`(?i)^\s*(?:(?:is|are|was|were)\s+(?:not|no)|isn'?t|aren'?t|wasn'?t|weren'?t|cannot|can'?t|won'?t|will\s+not)\s+(?:be\s+)?(?:allowed|permitted|possible|available|offered|accepted|supported|acceptable|an\s+option)\b|^\s*(?:is|are|was|were)\s+(?:prohibited|forbidden|unavailable|disallowed)\b|^\s*not\s+(?:be\s+)?(?:allowed|permitted|possible|available|offered|accepted|supported|acceptable)\b`)
	roleScopedRemote     = regexp.MustCompile(`(?i)\b(?:role|position|job)\s+is\s+(?:fully\s+|100%\s+)?remote$`)
	roleAfterRemoteFirst = regexp.MustCompile(`(?i)^\s+(?:role|position|job)\b`)
)

func officeDays(text string) (int, bool) {
	m := officeDaysRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	n, _ := strconv.Atoi(m[1])
	if n < 0 || n > 7 {
		return 0, false
	}
	return n, true
}

func seniority(title, jobType string, exp parse.Experience) (string, string) {
	if s, ok := seniorityTitle(title, jobType); ok {
		return s, "high"
	}
	if !exp.Known || exp.MaxOnly {
		return "", ""
	}
	switch {
	case exp.Min >= 8:
		return "lead/staff", "medium"
	case exp.Min >= 5:
		return "senior", "medium"
	case exp.Min >= 2:
		return "mid", "medium"
	default:
		return "entry", "medium"
	}
}

func seniorityTitle(title, jobType string) (string, bool) {
	t := strings.ToLower(title)
	skipIntern := jobType == "full-time" || jobType == "contract" || jobType == "part-time"
	switch {
	case !skipIntern && internRe.MatchString(t):
		return "intern", true
	case directorRe.MatchString(t):
		return "director+", true
	case principalRe.MatchString(t):
		return "principal", true
	case managerRe.MatchString(t):
		return "manager", true
	case leadRe.MatchString(t):
		return "lead/staff", true
	case seniorRe.MatchString(t):
		return "senior", true
	case entryRe.MatchString(t):
		return "entry", true
	case midRe.MatchString(t):
		return "mid", true
	default:
		return "", false
	}
}

var (
	internRe    = regexp.MustCompile(`(?i)\b(intern(?:ship)?s?|trainee)\b`)
	directorRe  = regexp.MustCompile(`(?i)\b(director|vice president|\bvp\b|head of|chief)\b`)
	principalRe = regexp.MustCompile(`(?i)\bprincipal\b`)
	managerRe   = regexp.MustCompile(`(?i)\bmanager\b`)
	leadRe      = regexp.MustCompile(`(?i)\b(staff|tech lead|\blead\b)\b`)
	seniorRe    = regexp.MustCompile(`(?i)\b(senior|\bsr\.?\b)\b`)
	entryRe     = regexp.MustCompile(`(?i)\b(junior|fresher|new grad|entry[- ]level)\b`)
	midRe       = regexp.MustCompile(`(?i)\bmid[- ]level\b`)
)

func shiftOf(blob string) string {
	switch {
	case usShift.MatchString(blob):
		return "US shift"
	case ukShift.MatchString(blob):
		return "UK shift"
	case rotShift.MatchString(blob):
		return "rotational"
	case nightShift.MatchString(blob):
		return "night"
	case dayShift.MatchString(blob):
		return "day"
	case flexShift.MatchString(blob):
		return "flexible"
	default:
		return ""
	}
}

var (
	usShift    = regexp.MustCompile(`(?i)\bus\s+(?:shift|hours|timings|timezone)\b|\bunited states (?:shift|hours|timings)\b`)
	ukShift    = regexp.MustCompile(`(?i)\buk\s+(?:shift|hours|timings)\b|\bunited kingdom (?:shift|hours|timings)\b`)
	rotShift   = regexp.MustCompile(`(?i)\brotat(?:ional|ing)\s+shifts?\b`)
	nightShift = regexp.MustCompile(`(?i)\bnight shifts?\b|\bgraveyard shift\b`)
	dayShift   = regexp.MustCompile(`(?i)\bday shifts?\b`)
	flexShift  = regexp.MustCompile(`(?i)\bflexible (?:hours|shift|timings)\b`)
)

func durationMonths(blob string) (int, bool) {
	for _, re := range []*regexp.Regexp{dur1, dur2, dur3} {
		if m := re.FindStringSubmatch(blob); m != nil {
			n, _ := strconv.Atoi(m[1])
			if n > 0 && n <= 36 {
				return n, true
			}
		}
	}
	return 0, false
}

var (
	dur1 = regexp.MustCompile(`(?i)\b(\d+)\s*-?\s*months?\s+(?:internship|apprenticeship)\b`)
	dur2 = regexp.MustCompile(`(?i)\b(?:internship|apprenticeship)\s+(?:of\s+|for\s+)?(\d+)\s*-?\s*months?\b`)
	dur3 = regexp.MustCompile(`(?i)\b(\d+)\s*-?\s*month\s+(?:internship|apprenticeship)\b`)
)

func fresher(title, text string, r Result) bool {
	if r.JobType == "internship" || r.JobType == "apprenticeship" {
		return true
	}
	structured := r.JobType == "full-time" || r.JobType == "contract" || r.JobType == "part-time"
	if r.Seniority == "intern" && !structured {
		return true
	}
	if r.Seniority == "entry" && !(r.Exp.MonthsKnown && r.Exp.MonthsMin > 12) {
		return true
	}
	if len(r.BatchYears) > 0 {
		return true
	}
	return parse.FresherFriendlyRole(title, text, r.Exp, r.JobType)
}

func jdLength(text string) int {
	n := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

func jdLanguage(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	devanagari := 0
	for _, r := range text {
		if r >= 0x0900 && r <= 0x097F {
			devanagari++
		}
	}
	if devanagari >= 20 {
		return "hi"
	}
	low := strings.ToLower(text)
	hits := 0
	for _, w := range []string{" the ", " and ", " with ", " experience "} {
		if strings.Contains(low, w) {
			hits++
		}
	}
	if hits >= 2 {
		return "en"
	}
	return ""
}

func buildDetails(r Result, edu eduFacts, fields, req, pref []string, years []skillYear, certs, langs []string, jdLen int, jdLang string, hasFile bool, fileURL string) Details {
	var d Details
	conf := "high"
	if r.Seniority != "" {
		c := r.SeniorityConfidence
		if c == "" {
			c = conf
		}
		d.Seniority = &strFact{Value: r.Seniority, Source: "rules", Confidence: c}
	}
	if r.JobType != "" && r.JobType != "unknown" {
		d.JobType = &strFact{Value: r.JobType, Source: "rules", Confidence: "high"}
	}
	if r.DurationMonths != nil {
		d.DurationMonths = &intFact{Value: int(*r.DurationMonths), Source: "rules", Confidence: "high"}
	}
	if r.WorkMode != "" && r.WorkMode != "unknown" {
		src := r.WorkSource
		if src == "" {
			src = "rules"
		}
		d.WorkMode = &strFact{Value: r.WorkMode, Source: src, Confidence: "high"}
	}
	if r.OfficeDays != nil {
		d.OfficeDays = &intFact{Value: int(*r.OfficeDays), Source: "rules", Confidence: "high"}
	}
	if r.Shift != "" {
		d.Shift = &strFact{Value: r.Shift, Source: "rules", Confidence: "high"}
	}
	expSource := r.ExpSource
	if expSource == "" {
		expSource = "rules"
	}
	if r.Exp.Known {
		if !r.Exp.MaxOnly {
			d.ExpMin = &intFact{Value: r.Exp.Min, Source: expSource, Confidence: "high"}
		}
		if !r.Exp.MaxNil {
			d.ExpMax = &intFact{Value: r.Exp.Max, Source: expSource, Confidence: "high"}
		}
	}
	if r.Exp.MonthsKnown {
		d.ExpMonthsMin = &intFact{Value: r.Exp.MonthsMin, Source: expSource, Confidence: "high"}
		d.ExpMonthsMax = &intFact{Value: r.Exp.MonthsMax, Source: expSource, Confidence: "high"}
	}
	if edu.Level != "" {
		d.EducationLevel = &strFact{Value: edu.Level, Source: "rules", Confidence: "high"}
	}
	if edu.Equivalent {
		v := true
		d.EquivalentExperience = &boolFact{Value: v, Source: "rules", Confidence: "high"}
	}
	if len(fields) > 0 {
		d.EducationFields = &strsFact{Value: fields, Source: "rules", Confidence: "high"}
	}
	if edu.CGPA != nil {
		d.MinCGPA = &strFact{Value: trimFloat(*edu.CGPA), Source: "rules", Confidence: "high"}
	}
	if edu.Percent != nil {
		d.MinPercent = &strFact{Value: trimFloat(*edu.Percent), Source: "rules", Confidence: "high"}
	}
	if edu.Backlogs != nil {
		d.BacklogsAllowed = &boolFact{Value: *edu.Backlogs, Source: "rules", Confidence: "high"}
	}
	if len(r.BatchYears) > 0 {
		d.BatchYears = &strsFact{Value: yearsAsStrings(r.BatchYears), Source: "rules", Confidence: "high"}
	}
	if len(req) > 0 {
		d.SkillsRequired = &strsFact{Value: req, Source: "rules", Confidence: "high"}
	}
	if len(pref) > 0 {
		d.SkillsPreferred = &strsFact{Value: pref, Source: "rules", Confidence: "high"}
	}
	if len(years) > 0 {
		d.SkillYears = &yearsFact{Value: years, Source: "rules", Confidence: "high"}
	}
	if len(certs) > 0 {
		d.Certifications = &strsFact{Value: certs, Source: "rules", Confidence: "high"}
	}
	if len(langs) > 0 {
		d.Languages = &strsFact{Value: langs, Source: "rules", Confidence: "high"}
	}
	if r.NoticeDays != nil {
		d.NoticePeriodMaxDays = &intFact{Value: int(*r.NoticeDays), Source: "rules", Confidence: "high"}
	}
	if r.Pay.SalaryKnown {
		src := r.Pay.SalarySource
		if src == "" {
			src = "rules"
		}
		d.SalaryMin = &intFact{Value: r.Pay.SalaryMin, Source: src, Confidence: "high"}
		d.SalaryMax = &intFact{Value: r.Pay.SalaryMax, Source: src, Confidence: "high"}
		if r.Pay.Basis != "" {
			d.PayBasis = &strFact{Value: r.Pay.Basis, Source: src, Confidence: "high"}
		}
	}
	if r.Pay.StipendKnown {
		src := r.Pay.StipendSource
		if src == "" {
			src = "rules"
		}
		d.StipendMin = &intFact{Value: r.Pay.StipendMin, Source: src, Confidence: "high"}
		d.StipendMax = &intFact{Value: r.Pay.StipendMax, Source: src, Confidence: "high"}
	}
	if r.Pay.Foreign != "" {
		d.ForeignPayRange = &strFact{Value: r.Pay.Foreign, Source: "rules", Confidence: "high"}
	}
	if r.BondMonths != nil {
		d.BondMonths = &intFact{Value: int(*r.BondMonths), Source: "rules", Confidence: "high"}
	}
	if r.BondAmount != nil {
		d.BondAmount = &intFact{Value: int(*r.BondAmount), Source: "rules", Confidence: "high"}
	}
	if r.Fresher {
		d.FresherFriendly = &boolFact{Value: true, Source: "rules", Confidence: "high"}
	}
	if r.ViaAgency {
		c := r.AgencyConfidence
		if c == "" {
			c = "high"
		}
		d.ViaAgency = &boolFact{Value: true, Source: "rules", Confidence: c}
	}
	if r.ApplyBy != nil {
		d.ApplyBy = &strFact{Value: r.ApplyBy.Format("2006-01-02"), Source: "rules", Confidence: "high"}
	}
	if r.StartDate != nil {
		d.StartDate = &strFact{Value: r.StartDate.Format("2006-01-02"), Source: "rules", Confidence: "high"}
	}
	if jdLen > 0 {
		d.JDLength = &intFact{Value: jdLen, Source: "rules", Confidence: "high"}
	}
	if jdLang != "" {
		d.JDLanguage = &strFact{Value: jdLang, Source: "rules", Confidence: "medium"}
	}
	if hasFile {
		d.HasAttachment = &boolFact{Value: true, Source: "rules", Confidence: "high"}
		if fileURL != "" {
			d.AttachmentURL = &strFact{Value: fileURL, Source: "rules", Confidence: "high"}
		}
	}
	return d
}

func trimFloat(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	return s
}

func yearsAsStrings(v []int16) []string {
	out := make([]string, len(v))
	for i, n := range v {
		out[i] = strconv.Itoa(int(n))
	}
	return out
}

func skillSplit(title string, secs jd.Sections) (req, pref []string, years []skillYear) {
	dict := skills.LoadExtraction()
	if strings.TrimSpace(secs.Requirements) != "" {
		req = dict.Extract(secs.Requirements)
	}
	if strings.TrimSpace(secs.Preferred) != "" {
		pref = dict.Extract(secs.Preferred)
	}
	years = skillYears(dict, secs.Requirements+"\n"+title)
	sort.Strings(req)
	sort.Strings(pref)
	return req, pref, years
}
