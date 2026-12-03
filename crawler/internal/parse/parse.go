// Package parse reads experience, job type, salary and fresher flags from text.
package parse

import (
	"regexp"
	"strconv"
	"strings"
)

// Experience is a years range. MaxNil means "N+".
// MonthsMin and MonthsMax are set when the posting stated months.
type Experience struct {
	Min         int
	Max         int
	MaxNil      bool
	Known       bool
	MonthsMin   int
	MonthsMax   int
	MonthsKnown bool
	// One-sided month statements retain their bounds for display. The year
	// bucket above keeps its existing filter and eligibility semantics.
	MonthsMinOnly bool
	MonthsMaxOnly bool
	MaxOnly       bool
	// FromTitle recorded the old synthetic 0–1 year guess for an intern,
	// junior, or trainee title. ParseExperience no longer sets it. Explicit
	// employer years stay in Min/Max/Known. Title suggestions live outside
	// this struct.
	FromTitle bool
	// Conflicting role-level ranges suppress both employer years and title suggestions.
	Conflict bool
}

var (
	experienceNumber = regexp.MustCompile(`(?i)\b(?:(at least|minimum(?: of)?|min\.?|up to|maximum(?: of)?|max\.?)\s+)?(\d{1,3})(?:\s*(?:[-–—]|to)\s*(\d{1,3}))?\s*(\+)?\s*(years?|yrs?|months?|mos?)\b`)
	expBefore        = regexp.MustCompile(`(?i)\b(?:experience|exp\.?)\s*(?::|[-–—])?\s*$`)
	expAfter         = regexp.MustCompile(`(?i)^\s*(?:\+\s*)?(?:of\s+)?(?:[a-z0-9+#./-]+\s+){0,12}(?:experience|exp)\b`)
	skillExpAfter    = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:hands-on\s+)?(?:experience\s+)?(?:with|using|in)\b`)
	expOptional      = regexp.MustCompile(`(?i)\b(?:preferred|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|a plus|not (?:required|necessary)|no minimum)\b`)
	expOther         = regexp.MustCompile(`(?i)^\s*(?:old|ago|of (?:age|service|history)|contract|internship|apprenticeship|degree|bond|service agreement|notice period|warranty|paid leave|of (?:the )?(?:company|business))\b`)
	expOverall       = regexp.MustCompile(`(?i)\b(?:overall|relevant|total|professional|industry|work) experience\b`)
	expActivity      = regexp.MustCompile(`(?i)^\s+(?:developing|building|designing|implementing|working with|working in|leading|managing|programming|coding|testing)\s+\S`)
	companyTenure    = regexp.MustCompile(`(?i)\b(?:our company|our team has|company has|founded|established|serving customers for|we have (?:over )?)\b`)
	yearWords        = regexp.MustCompile(`(?i)\b(?:zero|one|two|three|four|five|six|seven|eight|nine|ten) (?:years?|months?)\b`)
	expClause        = regexp.MustCompile(`[;•\n]|[.!?]\s+`)
	titleYears       = regexp.MustCompile(`(?i)\(\s*\d{1,2}[^()]{0,24}\b(?:years?|yrs?)\s*\)`)
	fresherRe        = regexp.MustCompile(`(?i)\b(freshers?|new grads?|new graduates?|entry[\s-]?level)\b`)
	internRe         = regexp.MustCompile(`(?i)\bintern(?:ship)?s?\b`)
	juniorRe         = regexp.MustCompile(`(?i)(?:\bjunior\b|\bgraduate engineers?\b|\brecent graduates?\b|(?:^|[^0-9A-Za-z])jr\.?(?:[^0-9A-Za-z]|$))`)
	traineeRe        = regexp.MustCompile(`(?i)\btrainees?\b`)
	notExp           = regexp.MustCompile(`(?i)\b(bond|service agreement|notice period|cgpa)\b`)
)

// ParseExperience reads numeric employer evidence. Overall experience outranks
// skill-specific minima. Different readings at the same priority are withheld.
func ParseExperience(title, text string) Experience {
	var best Experience
	bestRank := 0
	clauses := expClause.Split(text, -1)
	for _, m := range titleYears.FindAllString(title, -1) {
		clauses = append(clauses, strings.Trim(m, "()"))
	}
	for _, clause := range clauses {
		clause = yearWords.ReplaceAllStringFunc(clause, func(s string) string {
			word, unit, _ := strings.Cut(strings.ToLower(s), " ")
			return strconv.Itoa(smallNumbers[word]) + " " + unit
		})
		for _, m := range experienceNumber.FindAllStringSubmatchIndex(clause, -1) {
			before, after := clause[:m[0]], clause[m[1]:]
			if notExp.MatchString(before) || expOther.MatchString(after) || expOptional.MatchString(clause) ||
				m[0] >= 2 && isDigit(before[m[0]-2]) && (strings.HasSuffix(before, ".") || strings.HasSuffix(before, ",")) {
				continue
			}
			rank := 2
			switch {
			case companyTenure.MatchString(before):
				continue
			case expOverall.MatchString(after) && expAfter.MatchString(after):
			case skillExpAfter.MatchString(after):
				rank = 1
			case expBefore.MatchString(before), expAfter.MatchString(after), expActivity.MatchString(after),
				strings.Trim(before+after, " \t:-–—.()[]") == "":
			default:
				continue
			}
			e := numericExperience(clause, m)
			if !e.Known || rank < bestRank {
				continue
			}
			if rank > bestRank {
				best, bestRank = e, rank
			} else if best != e {
				best.Conflict = true
			}
		}
	}
	if best.Conflict {
		return Experience{Conflict: true}
	}
	return best
}

var smallNumbers = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func numericExperience(clause string, m []int) Experience {
	part := func(n int) string {
		if m[2*n] < 0 {
			return ""
		}
		return strings.ToLower(clause[m[2*n]:m[2*n+1]])
	}
	a, _ := strconv.Atoi(part(2))
	b := a
	if end := part(3); end != "" {
		b, _ = strconv.Atoi(end)
	}
	unit, bound := part(5), part(1)
	months := strings.HasPrefix(unit, "m")
	minOnly := part(3) == "" && (part(4) == "+" || strings.HasPrefix(bound, "min") || bound == "at least")
	maxOnly := strings.HasPrefix(bound, "max") || bound == "up to"
	if a > b || (!months && b > 60) || (months && b > 720) || (maxOnly && (a != b || part(4) == "+")) {
		return Experience{}
	}
	if months {
		e := monthsToYears(a, b, part(4) == "+" && part(3) == "")
		e.MonthsMinOnly, e.MonthsMaxOnly = minOnly, maxOnly
		if maxOnly {
			e.MonthsMin = 0
		}
		return e
	}
	e := Experience{Min: a, Max: b, Known: true, MaxNil: minOnly, MaxOnly: maxOnly}
	if minOnly {
		e.Max = 0
	}
	if maxOnly {
		e.Min = 0
	}
	return e
}

func monthsToYears(minM, maxM int, plus bool) Experience {
	e := Experience{MonthsMin: minM, MonthsMax: maxM, MonthsKnown: true, Known: true}
	if plus {
		e.Min = minM / 12
		e.MaxNil = true
		return e
	}
	if maxM <= 12 {
		e.Min = 0
		e.Max = 1
		return e
	}
	e.Min = minM / 12
	e.Max = maxM / 12
	if maxM%12 != 0 {
		e.Max++
	}
	if e.Max < e.Min {
		e.Max = e.Min
	}
	return e
}

var (
	internWord  = regexp.MustCompile(`(?i)\bintern(?:ship|s)?\b`)
	regularWord = regexp.MustCompile(`(?i)\bregular\b`)
	payWord     = regexp.MustCompile(`(?i)\bpay\b`)
)

// JobType is one of full-time, internship, contract, part-time, unknown.
// Employment values from the boards are not consistent: "Full time",
// "Full-time", "FullTime", "Regular", "Intern (Fixed Term)", "Temporary".
// A structured employment value wins over the title, so a full-time
// "Internship Program Manager" stays full-time.
func JobType(employment, title, text string) string {
	if t := classifyType(employment); t != "" {
		return t
	}
	if t := classifyType(title); t != "" {
		return t
	}
	low := strings.ToLower(text)
	switch {
	case internRe.MatchString(title):
		return "internship"
	case strings.Contains(low, "this is an internship") || strings.Contains(low, "internship role"):
		return "internship"
	default:
		return "unknown"
	}
}

func classifyType(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	blob := strings.ToLower(s)
	compact := strings.NewReplacer("-", "", " ", "", "_", "").Replace(blob)
	switch {
	case strings.Contains(blob, "apprentice"):
		return "apprenticeship"
	case internWord.MatchString(blob):
		return "internship"
	case strings.Contains(compact, "parttime"):
		return "part-time"
	case strings.Contains(blob, "contract") || strings.Contains(blob, "contractor") || strings.Contains(blob, "temporary") || strings.Contains(blob, "contingent") || strings.Contains(compact, "fixedterm"):
		return "contract"
	case strings.Contains(compact, "fulltime") || strings.Contains(blob, "permanent") || regularWord.MatchString(blob):
		return "full-time"
	default:
		return ""
	}
}

// FresherFriendly follows MA-5: minimum ≤ 1 year, or intern/fresher/junior wording, or "0-1 years".
func FresherFriendly(title, text string, exp Experience) bool {
	return fresherFriendly(title, text, exp, true)
}

// FresherFriendlyRole is FresherFriendly for a role whose structured job type
// is already known. A full-time title that merely contains "Internship" is
// not a fresher signal.
func FresherFriendlyRole(title, text string, exp Experience, jobType string) bool {
	allowIntern := jobType == "" || jobType == "unknown" || jobType == "internship" || jobType == "apprenticeship"
	return fresherFriendly(title, text, exp, allowIntern)
}

func fresherFriendly(title, text string, exp Experience, allowIntern bool) bool {
	if exp.Known && !exp.MaxOnly {
		if exp.MonthsKnown {
			if exp.MonthsMin <= 12 {
				return true
			}
		} else if exp.Min <= 1 && (allowIntern || !exp.FromTitle) {
			return true
		}
	}
	blob := title + "\n" + text
	if fresherRe.MatchString(blob) || juniorRe.MatchString(blob) || traineeRe.MatchString(blob) || (allowIntern && internRe.MatchString(blob)) {
		return true
	}
	return false
}

// Salary is a stated India pay range in rupees per year.
type Salary struct {
	Min, Max int
	Currency string
	Period   string
	Known    bool
}

// Pay separates India salary, internship stipend, and a foreign range that
// must not be shown as the salary (EX-F2).
type Pay struct {
	SalaryMin     int
	SalaryMax     int
	SalaryKnown   bool
	SalarySource  string
	Basis         string
	StipendMin    int
	StipendMax    int
	StipendKnown  bool
	StipendSource string
	Foreign       string
}

var (
	lpaRange  = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*[-–—to]+\s*(\d+(?:\.\d+)?)\s*(?:lpa|lakhs?(?:\s+per\s+annum)?)\b`)
	lpaOne    = regexp.MustCompile(`(?i)(?:₹|rs\.?|inr)?\s*(\d+(?:\.\d+)?)\s*(?:lpa|lakhs?(?:\s+per\s+annum)?)\b`)
	inrYear   = regexp.MustCompile(`(?i)(?:₹|rs\.?|inr)\s*([\d,]{5,})\s*(?:[-–—to]+\s*(?:₹|rs\.?|inr)?\s*([\d,]{5,}))?\s*(?:per annum|p\.a\.|a year|/year|yearly)\b`)
	inrMonth  = regexp.MustCompile(`(?i)(?:₹|rs\.?|inr)\s*([\d,]+)\s*(?:[-–—to]+\s*(?:₹|rs\.?|inr)?\s*([\d,]+))?\s*(?:per month|/month|a month|pm)\b`)
	usdRange  = regexp.MustCompile(`(?i)(?:usd\s*)?\$\s*([\d,]+)\s*(k)?\s*(?:[-–—to]+\s*(?:usd\s*)?\$?\s*([\d,]+)\s*(k)?)?`)
	eurRange  = regexp.MustCompile(`(?i)(?:eur\s*)?€\s*([\d,]+)\s*(k)?\s*(?:[-–—to]+\s*(?:eur\s*)?€?\s*([\d,]+)\s*(k)?)?`)
	gbpRange  = regexp.MustCompile(`(?i)(?:gbp\s*)?£\s*([\d,]+)\s*(k)?\s*(?:[-–—to]+\s*(?:gbp\s*)?£?\s*([\d,]+)\s*(k)?)?`)
	codeRange = regexp.MustCompile(`(?i)\b(SGD|CAD|AUD|AED|EUR|GBP|USD)\s*([\d,]+)\s*(k)?\s*(?:[-–—to]+\s*(?:[A-Z]{3}\s*)?([\d,]+)\s*(k)?)?`)
)

// ParseSalary returns India yearly pay only. Foreign ranges are not a salary.
func ParseSalary(text, structured string) Salary {
	p := ParsePay(text, structured)
	if !p.SalaryKnown {
		return Salary{}
	}
	return Salary{Min: p.SalaryMin, Max: p.SalaryMax, Currency: "INR", Period: "year", Known: true}
}

// ParsePay reads India salary, stipend, and a foreign disclosure separately.
func ParsePay(text, structured string) Pay {
	var p Pay
	if ok := fillIndia(structured, &p, "api"); !ok {
		fillIndia(text, &p, "rules")
	}
	if !fillStipend(structured, &p, "api") {
		fillStipend(text, &p, "rules")
	}
	p.Foreign = foreignPay(structured + "\n" + text)
	return p
}

func fillIndia(blob string, p *Pay, source string) bool {
	if strings.TrimSpace(blob) == "" {
		return false
	}
	if min, max, start, end, ok := firstLakh(blob); ok {
		p.SalaryMin, p.SalaryMax = min, max
		p.SalaryKnown = true
		p.SalarySource = source
		p.Basis = basisNear(blob, start, end)
		return true
	}
	if m := inrYear.FindStringSubmatchIndex(blob); m != nil {
		sub := inrYear.FindStringSubmatch(blob)
		p.SalaryMin = money(sub[1])
		p.SalaryMax = p.SalaryMin
		if sub[2] != "" {
			p.SalaryMax = money(sub[2])
		}
		if p.SalaryMin > p.SalaryMax {
			p.SalaryMin, p.SalaryMax = p.SalaryMax, p.SalaryMin
		}
		p.SalaryKnown = true
		p.SalarySource = source
		p.Basis = basisNear(blob, m[0], m[1])
		return true
	}
	if m := inrMonth.FindStringSubmatchIndex(blob); m != nil {
		window := strings.ToLower(windowAround(blob, m[0], m[1]))
		if strings.Contains(window, "stipend") || strings.Contains(window, "intern") {
			return false
		}
		if !strings.Contains(window, "salary") && !strings.Contains(window, "ctc") && !strings.Contains(window, "package") {
			return false
		}
		sub := inrMonth.FindStringSubmatch(blob)
		a := money(sub[1]) * 12
		b := a
		if sub[2] != "" {
			b = money(sub[2]) * 12
		}
		if a > b {
			a, b = b, a
		}
		p.SalaryMin, p.SalaryMax = a, b
		p.SalaryKnown = true
		p.SalarySource = source
		p.Basis = basisNear(blob, m[0], m[1])
		return true
	}
	return false
}

func fillStipend(blob string, p *Pay, source string) bool {
	if strings.TrimSpace(blob) == "" || p.StipendKnown {
		return p.StipendKnown
	}
	m := inrMonth.FindStringSubmatchIndex(blob)
	if m == nil {
		return false
	}
	window := strings.ToLower(windowAround(blob, m[0], m[1]))
	if !strings.Contains(window, "stipend") && !strings.Contains(window, "intern") {
		return false
	}
	sub := inrMonth.FindStringSubmatch(blob)
	a := money(sub[1])
	b := a
	if sub[2] != "" {
		b = money(sub[2])
	}
	if a > b {
		a, b = b, a
	}
	p.StipendMin, p.StipendMax = a, b
	p.StipendKnown = true
	p.StipendSource = source
	return true
}

func firstLakh(blob string) (min, max, start, end int, ok bool) {
	for _, m := range lpaRange.FindAllStringSubmatchIndex(blob, -1) {
		matched := blob[m[0]:m[1]]
		if !lakhIsPay(blob, m[0], m[1], matched) {
			continue
		}
		sub := lpaRange.FindStringSubmatch(matched)
		a, b := lakh(sub[1]), lakh(sub[2])
		if a > b {
			a, b = b, a
		}
		return a, b, m[0], m[1], true
	}
	for _, m := range lpaOne.FindAllStringSubmatchIndex(blob, -1) {
		matched := blob[m[0]:m[1]]
		if !lakhIsPay(blob, m[0], m[1], matched) {
			continue
		}
		sub := lpaOne.FindStringSubmatch(matched)
		v := lakh(sub[1])
		return v, v, m[0], m[1], true
	}
	return 0, 0, 0, 0, false
}

func lakhIsPay(blob string, start, end int, matched string) bool {
	low := strings.ToLower(matched)
	if strings.Contains(low, "lpa") || strings.Contains(low, "per annum") {
		return true
	}
	return payCue(windowAround(blob, start, end))
}

func payCue(window string) bool {
	w := strings.ToLower(window)
	w = strings.ReplaceAll(w, "pay-later", " ")
	w = strings.ReplaceAll(w, "pay later", " ")
	if strings.Contains(w, "salary") || strings.Contains(w, "ctc") || strings.Contains(w, "package") || strings.Contains(w, "compensation") || strings.Contains(w, "stipend") || strings.Contains(w, "gross") || strings.Contains(w, "lpa") || strings.Contains(w, "per annum") {
		return true
	}
	return payWord.MatchString(w)
}

func foreignPay(blob string) string {
	if s := firstForeign(blob, usdRange, func(m []string) string {
		if !(strings.Contains(m[0], "$") || strings.Contains(strings.ToLower(m[0]), "usd")) {
			return ""
		}
		return formatForeign("USD", m[1], m[2], m[3], m[4])
	}); s != "" {
		return s
	}
	if s := firstForeign(blob, eurRange, func(m []string) string {
		return formatForeign("EUR", m[1], m[2], m[3], m[4])
	}); s != "" {
		return s
	}
	if s := firstForeign(blob, gbpRange, func(m []string) string {
		return formatForeign("GBP", m[1], m[2], m[3], m[4])
	}); s != "" {
		return s
	}
	return firstForeign(blob, codeRange, func(m []string) string {
		return formatForeign(strings.ToUpper(m[1]), m[2], m[3], m[4], m[5])
	})
}

func firstForeign(blob string, re *regexp.Regexp, fn func([]string) string) string {
	for _, m := range re.FindAllStringSubmatch(blob, -1) {
		if s := fn(m); s != "" {
			return s
		}
	}
	return ""
}

func formatForeign(code, a, ak, b, bk string) string {
	av := foreignAmount(a, ak, false)
	if b == "" {
		if av < 10000 && !strings.EqualFold(ak, "k") {
			return ""
		}
		return code + " " + strconv.Itoa(av)
	}
	inherit := strings.EqualFold(ak, "k") && strings.TrimSpace(bk) == ""
	bv := foreignAmount(b, bk, inherit)
	if av > bv {
		av, bv = bv, av
	}
	return code + " " + strconv.Itoa(av) + "-" + strconv.Itoa(bv)
}

func foreignAmount(num, suffix string, inheritK bool) int {
	v := money(num)
	if strings.EqualFold(suffix, "k") || (inheritK && suffix == "" && v > 0 && v < 1000) {
		return v * 1000
	}
	return v
}

func basisNear(blob string, start, end int) string {
	w := strings.ToLower(windowAround(blob, start, end))
	switch {
	case strings.Contains(w, "ctc"):
		return "ctc"
	case strings.Contains(w, "fixed"):
		return "fixed"
	default:
		return ""
	}
}

func windowAround(blob string, start, end int) string {
	s := start - 30
	if s < 0 {
		s = 0
	}
	e := end + 30
	if e > len(blob) {
		e = len(blob)
	}
	return blob[s:e]
}

func lakh(s string) int {
	f, _ := strconv.ParseFloat(s, 64)
	return int(f * 100000)
}

func money(s string) int {
	s = strings.ReplaceAll(s, ",", "")
	f, _ := strconv.ParseFloat(s, 64)
	return int(f)
}
