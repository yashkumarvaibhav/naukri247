package parse

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
)

// Experience keeps the year filter buckets and the original month bounds.
type Experience struct {
	Min, Max                     int
	MaxNil, MaxOnly, Known       bool
	MonthsMin, MonthsMax         int
	MonthsKnown                  bool
	MonthsMinOnly, MonthsMaxOnly bool
	// FromTitle is retained for the old synthetic title-based 0–1 bucket.
	// Numeric title statements never set it.
	FromTitle bool
	// Conflicting role-level ranges suppress a title suggestion as well.
	Conflict bool
	// HasTwoYearMinimum also covers qualifying durations narrower than
	// the selected role range. It is a veto for early-career eligibility.
	HasTwoYearMinimum bool
}

// MinimumMonths uses the employer's original unit and excludes max-only statements.
func (e Experience) MinimumMonths() (int, bool) {
	switch {
	case !e.Known || e.MaxOnly || e.MonthsMaxOnly:
		return 0, false
	case e.MonthsKnown:
		return e.MonthsMin, true
	default:
		return e.Min * 12, true
	}
}

var (
	experienceNumber  = regexp.MustCompile(`(?i)(?:(at least|minimum(?: of)?|min\.?|up to|maximum(?: of)?|max\.?|over|more than|[>≥])\s*)?\b(\d{1,3})(?:\s*\+?\s*(?:[-–—]|to)\s*(\d{1,3}))?\s*(\+|or more)?\s*(years?|yrs?|months?|mos?)\b(\s*\+)?`)
	expBefore         = regexp.MustCompile(`(?i)\b(?:experience|exp\.?|career span)(?:\s+(?:of|is|between))?\s*(?::|[-–—])?\s*$`)
	expAfter          = regexp.MustCompile(`(?i)^\s*(?:['’]\s*)?(?:of\s+)?(?:[\pL\d+#./&-]+\s+){0,12}(?:experience|exp|expertise|proficiency|demonstrated ability)\b`)
	expDomain         = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:hands[- ]on\s+)?(?:experience\s+)?(?:with|using|in|on)\b`)
	expActivity       = regexp.MustCompile(`(?i)^\s+(?:developing|building|designing|implementing|working with|working in|leading|managing|programming|coding|testing|reviewing|assessing)\s+\S`)
	expSpecialty      = regexp.MustCompile(`(?i)^\s*(?:of )?(?:experience\s+)?(?:with\b|using\b|specifically\b|as (?:a |an )?(?:lead|manager)\b|(?:people |team |personnel |technical people )?manag(?:ing|erial)\b|leading\b|testing\b|reviewing\b|assessing\b)`)
	expOverallBefore  = regexp.MustCompile(`(?i)\b(?:overall|total|career span)(?:\s+(?:career|span|experience|of|is)){0,4}\s*:?\s*$`)
	expOverallAfter   = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:overall|total)\b`)
	expSubordinate    = regexp.MustCompile(`(?i)\b(?:with|including|of which|and|plus|specifically)\s*(?:at least\s+)?$`)
	expOptional       = regexp.MustCompile(`(?i)^[^,;:]{0,110}\b(?:preferred|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|a plus|not (?:required|necessary))\b`)
	expOptionalBefore = regexp.MustCompile(`(?i)\b(?:preferred|desirable|bonus|optional)\s*(?:experience\s*)?(?::|[-–—])?\s*$`)
	optParenthetical  = regexp.MustCompile(`(?i)\([^()\n]*(?:preferred|desirable|optional)[^()\n]*\)`)
	expOther          = regexp.MustCompile(`(?i)^\s*(?:old|ago|of (?:age|service|history|innovation)|in business|contract|internship|apprenticeship|degree|bond|service agreement|notice period|warranty|paid leave|of (?:paid|unpaid|annual|parental|sick) (?:leave|vacation)|of (?:the )?(?:company|business))\b`)
	companyTenure     = regexp.MustCompile(`(?i)\b(?:our (?:company|team|legacy)|the company (?:has|was)|company has|founded|established|serving customers for|we (?:have|spent|bring)|(?:has|have) been|(?:has|have) over)\b`)
	notExp            = regexp.MustCompile(`(?i)\b(?:bond|service agreement|notice period|cgpa|tenure|vesting|warranty|vacation|sabbatical|paid leave|retirement)\b`)
	// Flattened ATS descriptions can put a section label between two bullets.
	expHeading           = regexp.MustCompile(`(?i)\b(?:preferred (?:education and experience|qualifications|skills|requirements|experience)|desired (?:qualifications|skills|characteristics)|nice[- ]to[- ]have|good[- ]to[- ]have|the preferred\s*[-–—]\s*you might also have|(?:required|minimum|basic|mandatory|essential) (?:qualifications|requirements|experience|skills)(?:\s*(?:and|&)\s*(?:experience|skills|qualifications))?|must[- ]have (?:skills|qualifications)|benefits and perks|employee benefits)\b\s*:?`)
	expAbbreviation      = regexp.MustCompile(`(?i)\b(min|max)\.([ \t]+)`)
	expClause            = regexp.MustCompile(`[;•·▪\n]|[.!?]\s+|\s+\*\s+`)
	expBarePreferred     = regexp.MustCompile(`(?i)^(?:preferred|optional|benefits|perks|what we offer)\s*(?::|$)`)
	expBareRequired      = regexp.MustCompile(`(?i)^(?:qualifications|requirements|responsibilities|your (?:role|responsibilities))\s*(?::|$)`)
	expStandalone        = regexp.MustCompile(`^\s*(?:\d+[.)]\s*)?[-*–—(:]*\s*$`)
	titleYears           = regexp.MustCompile(`(?i)\(\s*\d{1,2}[^()]{0,24}\b(?:years?|yrs?)\s*\)`)
	expDegree            = regexp.MustCompile(`(?i)\b(?:doctorate|ph\.?d\.?|master(?:['’]?s| of (?:science|engineering|technology))|bachelor(?:['’]?s| of (?:science|engineering|technology))|diploma|advanced degree|associate['’]?s|be/btech|me/ms/mtech)\b`)
	expAlternate         = regexp.MustCompile(`(?i)\bor\b`)
	expTrailingAlternate = regexp.MustCompile(`(?i)\bor\s*[,./-]*\s*$`)
	expRequirement       = regexp.MustCompile(`(?i)\b(?:candidate should have|must have|requires?|seeking|minimum(?: of)?|at least|looking for)\b`)
	expOfField           = regexp.MustCompile(`(?i)^\s+of\s+[\pL][\pL /-]{2,60}`)
)

const (
	specialtyExperience = 1
	implicitExperience  = 2
	roleExperience      = 3
	overallExperience   = 4
)

var smallNumbers = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

var spelledDuration = regexp.MustCompile(`(?i)\b(zero|one|two|three|four|five|six|seven|eight|nine|ten)(\s+(?:(?:or more)\s+)?(?:years?|months?))\b`)

type experienceChoice struct {
	exp  Experience
	rank int
}

func (c *experienceChoice) consider(exp Experience, rank int) {
	if rank > c.rank {
		c.exp, c.rank = exp, rank
		return
	}
	if rank < c.rank || c.exp == exp || c.exp.Conflict {
		return
	}
	// A required minimum and a bounded role band with the same floor are
	// compatible. Preserve the stated band. Different floors stay unresolved.
	if !c.exp.MonthsKnown && !exp.MonthsKnown && !c.exp.MaxOnly && !exp.MaxOnly &&
		c.exp.Min == exp.Min && c.exp.MaxNil != exp.MaxNil {
		if c.exp.MaxNil {
			c.exp = exp
		}
		return
	}
	c.exp = Experience{Conflict: true}
}

// ParseExperience looks for numeric employer evidence across the job
// description. An explicit job-level range outranks a narrower skill or
// leadership minimum. Separate degree-dependent eligibility paths have no
// common range unless the employer also gives an independent role range.
func ParseExperience(title, text string) Experience {
	text = htmltext.Normalize(text)
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n':
			return '\n'
		case unicode.IsSpace(r):
			return ' '
		case r == '‑' || r == '−':
			return '-'
		default:
			return r
		}
	}, text)
	text = optParenthetical.ReplaceAllString(text, " ")
	text = expAbbreviation.ReplaceAllString(text, "$1$2")
	text = expHeading.ReplaceAllString(text, "\n$0\n")
	var best, degreeRequirement experienceChoice
	optional, alternative, twoYearMinimum := false, false, false
	for _, clause := range expClause.Split(text, -1) {
		clause = strings.TrimSpace(clause)
		switch {
		case optionalExperienceHeading(clause):
			optional = true
			continue
		case requiredExperienceHeading(clause):
			optional = false
			// Flattened headings may leave their first requirement on the same line.
			if prefix := expBareRequired.FindString(clause); prefix != "" {
				clause = strings.TrimSpace(clause[len(prefix):])
			} else {
				continue
			}
		}
		if optional || clause == "" {
			continue
		}
		clause = spelledDuration.ReplaceAllStringFunc(clause, func(s string) string {
			m := spelledDuration.FindStringSubmatch(s)
			return strconv.Itoa(smallNumbers[strings.ToLower(m[1])]) + m[2]
		})
		matches := experienceNumber.FindAllStringSubmatchIndex(clause, -1)
		degrees := len(expDegree.FindAllStringIndex(clause, -1))
		// A clause that ends in "or" often has its other degree arm in the
		// next bullet. The other arm can also be in the same sentence.
		degreeAlternatives := degrees > 0 && expTrailingAlternate.MatchString(clause) ||
			degrees > 1 && len(matches) > 1 && expAlternate.MatchString(clause)
		alternative = alternative || degreeAlternatives
		haveRoleYears := false
		for _, m := range matches {
			before, after := clause[:m[0]], clause[m[1]:]
			rank := experienceRank(before, clause[m[0]:m[1]], after, haveRoleYears)
			if rank == 0 || invalidNumericPrefix(before) {
				continue
			}
			e := numericExperience(clause, m)
			if !e.Known {
				continue
			}
			if months, stated := e.MinimumMonths(); stated && months >= 24 {
				twoYearMinimum = true
			}
			if degreeAlternatives {
				continue
			}
			if expDegree.MatchString(before) {
				degreeRequirement.consider(e, rank)
			} else {
				best.consider(e, rank)
			}
			haveRoleYears = haveRoleYears || rank >= implicitExperience
		}
	}
	alternative = alternative || degreeRequirement.exp.Conflict
	switch {
	case alternative && best.rank < roleExperience:
		return Experience{Conflict: true, HasTwoYearMinimum: twoYearMinimum}
	case !alternative && degreeRequirement.rank > 0:
		best.consider(degreeRequirement.exp, degreeRequirement.rank)
	}
	var titleChoice experienceChoice
	for _, statement := range titleYears.FindAllString(title, -1) {
		statement = strings.Trim(statement, "()")
		if m := experienceNumber.FindStringSubmatchIndex(statement); m != nil {
			if e := numericExperience(statement, m); e.Known {
				titleChoice.consider(e, roleExperience)
				if months, stated := e.MinimumMonths(); stated && months >= 24 {
					twoYearMinimum = true
				}
			}
		}
	}
	if best.rank == 0 {
		best = titleChoice
	}
	best.exp.HasTwoYearMinimum = twoYearMinimum || titleRequiresTwoYears(title)
	return best.exp
}

// Also recognize an explicit requirement in an unparenthesized title.
// A plain exact tenure without the word experience can be a contract term.
func titleRequiresTwoYears(title string) bool {
	for _, m := range experienceNumber.FindAllStringSubmatchIndex(title, -1) {
		before, after := title[:m[0]], title[m[1]:]
		e := numericExperience(title, m)
		if months, stated := e.MinimumMonths(); stated && months >= 24 &&
			!invalidNumericPrefix(before) && !expOther.MatchString(after) &&
			(e.MaxNil || expBefore.MatchString(before) || expAfter.MatchString(after)) {
			return true
		}
	}
	return false
}

func optionalExperienceHeading(clause string) bool {
	if expBarePreferred.MatchString(clause) {
		return true
	}
	if match := expHeading.FindString(clause); strings.TrimSpace(match) != clause || clause == "" {
		return false
	}
	first := strings.ToLower(strings.Fields(clause)[0])
	return first == "preferred" || first == "desired" || first == "nice" || first == "nice-to-have" ||
		first == "good" || first == "good-to-have" || first == "the" || first == "benefits" || first == "employee"
}

func requiredExperienceHeading(clause string) bool {
	return expBareRequired.MatchString(clause) || clause != "" && expHeading.FindString(clause) == clause
}

func experienceRank(before, duration, after string, haveRoleYears bool) int {
	if notExp.MatchString(before) || companyTenure.MatchString(before) ||
		expOther.MatchString(after) || expOptional.MatchString(after) || expOptionalBefore.MatchString(before) {
		return 0
	}
	statedExperience := expBefore.MatchString(before) || expAfter.MatchString(after)
	plainDuration := (expStandalone.MatchString(before) || expRequirement.MatchString(before)) &&
		strings.Trim(after, " \t:-–—.()[]") == ""
	if !statedExperience && !plainDuration && !expActivity.MatchString(after) &&
		!expDomain.MatchString(after) && !(expOfField.MatchString(after) && expRequirement.MatchString(before+duration)) {
		return 0
	}
	if haveRoleYears && expSubordinate.MatchString(before) {
		return specialtyExperience
	}
	if expOverallBefore.MatchString(before) || expOverallAfter.MatchString(after) {
		return overallExperience
	}
	if expSpecialty.MatchString(after) {
		return specialtyExperience
	}
	if statedExperience || plainDuration {
		return roleExperience
	}
	return implicitExperience
}

func invalidNumericPrefix(before string) bool {
	// Reject partial matches on decimal values, quantities with separators,
	// and the tail of a number longer than the duration pattern accepts.
	if len(before) < 2 {
		return false
	}
	end, prior := before[len(before)-1], before[len(before)-2]
	return (end == '.' || end == ',') && prior >= '0' && prior <= '9'
}

func numericExperience(clause string, m []int) Experience {
	part := func(n int) string {
		if m[2*n] < 0 {
			return ""
		}
		return strings.ToLower(clause[m[2*n]:m[2*n+1]])
	}
	a, _ := strconv.Atoi(part(2))
	b := a
	end := part(3)
	if end != "" {
		b, _ = strconv.Atoi(end)
	}
	unit, bound := part(5), part(1)
	months := strings.HasPrefix(unit, "m")
	plus := part(4) != "" || part(6) != ""
	minOnly := end == "" && (plus || strings.HasPrefix(bound, "min") ||
		bound == "at least" || bound == "over" || bound == "more than" || bound == ">" || bound == "≥")
	maxOnly := strings.HasPrefix(bound, "max") || bound == "up to"
	if a > b || (!months && b > 60) || (months && b > 720) || (maxOnly && (a != b || plus)) {
		return Experience{}
	}
	if months {
		e := monthsToYears(a, b, plus && end == "")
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
		e.Max = 1
		return e
	}
	e.Min = minM / 12
	e.Max = (maxM + 11) / 12
	return e
}
