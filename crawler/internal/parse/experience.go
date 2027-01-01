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
	// the title range. Alternatives are resolved before this veto.
	HasTwoYearMinimum bool
	// Selected records how a title statement and a description statement were
	// combined. Empty means the description was the only source.
	Selected string
	// TitleBound and DescBound keep the original employer statements when the
	// title contributed a range. Open is a minimum with no stated maximum.
	TitleBound, DescBound YearBound
}

// YearBound is one employer statement before the conservative overlap.
type YearBound struct {
	Present bool
	Min     int
	Max     int
	Open    bool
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
	experienceNumber = regexp.MustCompile(`(?i)(?:(at least|minimum(?: of)?|min\.?|up to|maximum(?: of)?|max\.?|over|more than|[>≥])\s*)?\b(` + durationValue + `)(?:\s*(?:years?|yrs?\.?|\+\s*(?:years?|yrs?))?\s*\+?\s*(?:[-–—~]|to)\s*(` + durationValue + `))?\s*(\+|or more)?\s*(years?|yrs?|months?|mos?|yoe)\b(\s*\+|\s+(?:and|or|&)\s+above\b)?`)
	expBefore        = regexp.MustCompile(`(?i)\b(?:experiences?(?: level| range| required)?|exp\.?|career span|industry tenure)(?:\s+(?:of|is|between))?\s*(?::|[-–—])?\s*$`)
	expAfter         = regexp.MustCompile(`(?i)^\s*(?:['’]\s*)?(?:of\s+)?(?:(?:[\pL\d+#./&-]+|\([\pL\d+#./&-]+\))\s+){0,12}(?:experience|exp|expertise|proficiency|demonstrated ability)\b`)
	expDomain        = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:hands[- ]on\s+)?(?:experience\s+)?(?:with|using|in|on)\b`)
	expActivity      = regexp.MustCompile(`(?i)^\s*['’]?\s+(?:configuring|developing|building|designing|implementing|working on|working with|working in|leading|managing|programming|coding|testing|reviewing|assessing)(?:,\s*|\s+)\S`)
	expSpecialty     = regexp.MustCompile(`(?i)^\s*(?:of )?(?:experience\s+)?(?:with\b|using\b|specifically\b|as (?:a |an )?(?:lead|manager)\b|(?:people |team |personnel |technical people )?manag(?:ing|erial)\b|leading\b|testing\b|reviewing\b|assessing\b)`)
	expOverallBefore = regexp.MustCompile(`(?i)(?:\b(?:overall|total|work|industry|career span)(?:\s+(?:career|span|experience|of|is)){0,4}\s*:?\s*$|\b(?:total|overall)\s+experience(?:\s+\pL+){0,3}\s*:?\s*$)`)
	expOverallAfter  = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:proven\s+)?(?:overall|total|work|(?:IT )?industry)\b`)
	expLeadership    = regexp.MustCompile(`(?i)^[^,.;\n]{0,120}\b(?:leadership|managerial|leading|managing (?:people|teams)|(?:hands-on )?lead engineer|(?:people|team|personnel)\s+management)\b`)
	expInObject      = regexp.MustCompile(`(?i)\bexperience\s+in\s+([^,.;\n]{1,80})`)
	// c++ and c# end on a symbol, so a trailing word boundary never matches them.
	techObject  = regexp.MustCompile(`(?i)^\s*(?:c\+\+|c#|(?:dbt|ms sql|salesforce|javascript|typescript|golang|python|java|kotlin|embedded|scala|ruby|agile|scrum|react|angular|kafka|hadoop|pyspark|databricks|spark|unix|sql|aws|go)\b)`)
	parenBefore = regexp.MustCompile(`(?i)\b([\pL+#.]{2,})(?:\s+[\pL+#.]{2,}){0,5}\s*\(\s*$`)

	expSubordinate    = regexp.MustCompile(`(?i)\b(?:with|including|of which|plus|specifically)\s*(?:at least\s+)?$`)
	expOptional       = regexp.MustCompile(`(?i)^[^,;:]{0,110}\b(?:preferred|desired|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|a plus|not (?:required|necessary))\b`)
	expOptionalBefore = regexp.MustCompile(`(?i)\b(?:preferred|desired|desirable|bonus|optional)\s*(?:experience\s*)?(?::|[-–—])?\s*$`)

	expOther      = regexp.MustCompile(`(?i)^\s*(?:old|ago|of (?:contract|bond|notice period|service agreement|age|service|history|innovation|growth|excellence|success|operation|operations|employment|existence)|in business|contract|internship|apprenticeship|degree|bond|service agreement|notice period|warranty|paid leave|of (?:paid|unpaid|annual|parental|sick) (?:leave|vacation)|of (?:the )?(?:company|business))\b`)
	companyTenure = regexp.MustCompile(`(?i)\b(?:building on|founders?|founding team|our (?:company|team|legacy|leadership|partners|executives)|the team has|the company (?:has|was)|company has|founded|established|serving customers for|we (?:have|spent|bring)|(?:has|have) been|(?:has|have) over)\b`)
	notExp        = regexp.MustCompile(`(?i)\b(?:bond|service agreement|notice period|cgpa|vesting|warranty|vacation|sabbatical|paid leave|retirement)\b`)
	// Flattened ATS descriptions can put a section label between two bullets.
	expHeading = regexp.MustCompile(`(?i)\b(?:requirements (?:and|&) preferred experience|preferred (?:education and experience|qualifications?|skills|requirements|experience|knowledge)|(?:desired|desirable) (?:(?:qualifications|skills)(?: (?:and|&) experience)?|candidate profile|characteristics|experience)|nice[- ]to[- ]haves?|good[- ]to[- ]haves?|the preferred\s*[-–—]\s*you might also have|(?:required|minimum|basic|mandatory|essential) (?:qualifications?|requirements|skills|knowledge)(?:\s*(?:and|&)\s*(?:experience|skills|qualifications))?|(?:required|mandatory|essential) experience|must[- ]haves?(?: (?:skills|qualifications))?|benefits and perks|employee benefits|education and professional certifications|education (?:and|&) experience(?: requirements)?|educational qualifications|your background|(?:an? |the )?ideal candidate also|what (?:you(?:['’]ll)? bring|do you need to bring|we['’]re looking for)|key responsibilities)\b[ \t]*:?`)

	expClause           = regexp.MustCompile(`[;•·▪●\n]|[.!?]\s+|\s+\*\s+`)
	expBarePreferred    = regexp.MustCompile(`(?i)^(?:preferred|desired|optional|benefits|perks|what we offer|bonus(?: points)?)\s*:?$`)
	titleOptionalBefore = regexp.MustCompile(`(?i)\b(?:preferred|desired|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|optional|a plus)\s*(?:experience\s*)?(?::|[-–—])?\s*$`)
	titleOptionalAfter  = regexp.MustCompile(`(?i)^[\s,;:()/-]{0,12}(?:preferred|desired|desirable|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|optional|a plus|not (?:required|necessary))\b`)
	titleUnrelated      = regexp.MustCompile(`(?i)\b(?:celebrating|anniversary)\b`)
	expBareRequired     = regexp.MustCompile(`(?i)^(?:(?:qualifications?|requirements|responsibilities|your (?:role|responsibilities))\s*(?::|$)|(?:relevant |total )?(?:work )?experience(?: level)?\s*(?:[:–—-]|$)|(?:minimum|maximum) experience\s*:)`)
	expStandalone       = regexp.MustCompile(`^\s*(?:\d+[.)]\s*)?[-*–—(:]*\s*$`)

	expRequirement = regexp.MustCompile(`(?i)\b(?:candidate should have|must have|requires?|seeking|minimum(?: of)?|at least|looking for)\b`)
	expOfField     = regexp.MustCompile(`(?i)^\s*(?:\((?:senior|junior|lead)\)\s*)?(?:(?:of|as)\s+[\pL+#]|hands[- ]on\s+\pL)`)
)

const (
	specialtyExperience = 1
	implicitExperience  = 2
	roleExperience      = 3
	overallExperience   = 4
)

const durationValue = `(?:\d{1,3}(?:\.0+)?|` + numberWord + `)`

var smallNumbers = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11,
	"twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20,
}

const numberWord = `(?:zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty)`

var (
	pairedBand          = regexp.MustCompile(`(?i)\b(\d{1,2}\s*(?:[-–—~]|to)\s*\d{1,2})\s+(and|or)\s*$`)
	conjunction         = regexp.MustCompile(`(?i)^\s*[(\[]?\s*(?:and|or)\s*$`)
	trailingPreference  = regexp.MustCompile(`(?i)\b(?:is|are|would be)\s*$`)
	expAbbreviation     = regexp.MustCompile(`(?i)\b(min|max)\.([ \t]+)`)
	wrappedDegree       = regexp.MustCompile(`(?i)(degree)\s*\n\s*(in\b)`)
	wrappedExperience   = regexp.MustCompile(`(?i)(years?['’])\s*\n\s*(experience)\b`)
	expLimit            = regexp.MustCompile(`(?i)\b(minimum|maximum) experience\s*[:–-]?\s*$`)
	usually             = regexp.MustCompile(`(?i)\busually\s*$`)
	unrelatedDuration   = regexp.MustCompile(`(?i)\b(?:within(?: the last)?|contract(?: length| duration)?|age|for the last|in the last|over the past|celebrating)\s*(?:of|for|is|:|-)?\s*$`)
	optionalHeading     = regexp.MustCompile(`(?i)^(?:preferred|desired|desirable|nice|good|the preferred|benefits|employee benefits|(?:an? |the )?ideal candidate also)\b`)
	optionalLabel       = regexp.MustCompile(`(?i)^(?:preferred|desired|desirable)\b[^:\d]{0,70}:\s*$`)
	explicitRequirement = regexp.MustCompile(`(?i)\b(?:required|mandatory)\s*[:–-]?\s*$`)
	requiredSuffix      = regexp.MustCompile(`(?i)^[^,;]{0,80}\brequired\b`)
	typicalCandidate    = regexp.MustCompile(`(?i)\btypically candidates? (?:would )?have\s*$`)
	expDegreeLink       = regexp.MustCompile(`(?i)\b(?:degree|field|` + degreePattern + `)\b.{0,140}(?:\bwith|\band|\bplus|\+|:)\s*$`)
	alternateLink       = regexp.MustCompile(`(?i)\bor\s*[,./-]*\s*(?:alternatively\s+)?$`)
	alternateStart      = regexp.MustCompile(`(?i)^or\b`)
	skillObject         = regexp.MustCompile(`(?i)^\s*['’]?\s*(?:of\s+)?(?:(?:direct|recent|production|hands-on|proven|working|practical|strong|relevant|professional)[, ]+)*(?:experience\s+)?(?:(?:with|using|in|on)\s+)?([^,;:()]{1,64})`)
	skillEnd            = regexp.MustCompile(`(?i)\s+(?:experience|expertise|or|with|and|including|required|preferred|desired|is|development)\b`)
)

func skillLabel(before string) string {
	label, ok := strings.CutSuffix(strings.TrimSpace(before), ":")
	if ok && techObject.MatchString(label) && len(label) <= 48 {
		return strings.TrimSpace(label)
	}
	return ""
}

func skillOf(before, after string, rank int) string {
	if label := skillLabel(before); label != "" {
		return label
	}
	if m := skillObject.FindStringSubmatch(after); m != nil {
		object := strings.Trim(skillEnd.Split(m[1], 2)[0], " .-")
		if techObject.MatchString(object) || rank == specialtyExperience && !strings.EqualFold(object, "experience") {
			return object
		}
	}
	if m := parenBefore.FindStringSubmatch(before); m != nil && rank == specialtyExperience {
		return m[1]
	}
	return ""
}

// ParseExperience exposes the filter decision without the supporting excerpts.
func ParseExperience(title, text string) Experience {
	exp, _ := ReadExperience(title, text)
	return exp
}

// ReadExperience resolves alternatives before applying the two-year veto.
// Title years keep their existing scope: only role-wide evidence narrows them.
func ReadExperience(title, text string) (Experience, []ExperienceRequirement) {
	all := descriptionStatements(text)
	desc, rank, winner := resolve(all)
	var titles []statement
	for _, m := range experienceNumber.FindAllStringSubmatchIndex(title, -1) {
		if titleYearsRejected(title[:m[0]], title[m[1]:]) {
			continue
		}
		if e := numericExperience(title, m); e.Known && !e.MonthsKnown {
			titles = append(titles, statement{exp: e, rank: roleExperience, quote: quoteAround(title, m[0], m[1])})
		}
	}
	t, _, ti := resolve(titles)
	// A higher specialty floor still participates in the veto, but
	// cannot hide independent role evidence when a title supplies years.
	dm, _ := desc.MinimumMonths()
	if t.Known && rank < roleExperience && desc.Known {
		var roles []int
		for _, i := range applicable(all) {
			if all[i].rank >= roleExperience {
				roles = append(roles, i)
			}
		}
		desc, rank, winner = resolveActive(all, roles)
	}
	out := combineExperience(desc, rank, t)
	if out.Conflict {
		winner = -1
	} else if out.Selected == "title" || out.Selected == "intersection" && t.Min > desc.Min {
		winner = len(all) + ti
	}
	tm, _ := t.MinimumMonths()
	out.HasTwoYearMinimum = max(dm, tm) >= 24
	return out, evidence(append(all, titles...), winner)
}

func descriptionStatements(text string) []statement {
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n':
			return '\n'
		case unicode.IsSpace(r):
			return ' '
		case r == '‑' || r == '−':
			return '-'
		}
		return r
	}, htmltext.Normalize(text))
	// A new field after a full stop starts a separate quote.
	text = nextExperienceLabel.ReplaceAllString(text, "$1.\n$2")
	text = unitAbbreviation.ReplaceAllString(text, "$1$2$3")
	text = expAbbreviation.ReplaceAllString(text, "$1$2")
	text = wrappedDegree.ReplaceAllString(text, "$1 $2")
	text = wrappedExperience.ReplaceAllString(text, "$1 $2")
	text = wrappedBand.ReplaceAllString(text, "$1 $2")
	text = separateHeadings(text)
	hasRequiredList := requiredList.MatchString(text)
	var all []statement
	optional, alternative := false, false
	inTeam, experienceHeading := false, false
	skillList := false
	// A standalone years-labelled value is fallback evidence only. Multiple
	// fields or a separate reading may belong to different openings.
	var field *statement
	nextYears, fields := false, 0
	clauseNumber := 0
	for _, clause := range expClause.Split(text, -1) {
		clause = strings.TrimSpace(clause)
		if clause == "" {
			continue
		}
		clauseNumber++
		value := clause
		yearsValue := nextYears
		nextYears = false
		if loc := yearsField.FindStringIndex(clause); loc != nil {
			fields++
			yearsValue = true
			value = clause[loc[1]:]
			nextYears = value == ""
		}
		if yearsValue && !inTeam && fieldValue.MatchString(value) {
			raw := value
			if bareYears.MatchString(value) {
				raw += " years"
			}
			if e := numericExperience(raw, experienceNumber.FindStringSubmatchIndex(raw)); e.Known {
				field = &statement{exp: e, rank: roleExperience, quote: quoteAround(clause, 0, len(clause)), preferred: optional}
			}
		}
		if listedExperience.MatchString(clause) {
			skillList = true
		} else if listEnd.MatchString(clause) || expHeading.FindString(clause) == clause || expBareRequired.MatchString(clause) {
			skillList = false
		}
		switch {
		case teamHeading.MatchString(clause):
			inTeam, alternative, experienceHeading = true, false, false
			continue
		case desiredList.MatchString(clause) && expHeading.FindString(clause) == clause:
			optional, alternative, inTeam, experienceHeading = hasRequiredList, false, false, true
			continue
		case expBarePreferred.MatchString(clause) || optionalLabel.MatchString(clause) && !localPreference.MatchString(clause):
			optional, alternative, experienceHeading = true, false, false
			continue
		case expHeading.FindString(clause) == clause:
			optional, alternative = optionalHeading.MatchString(clause), false
			inTeam, experienceHeading = false, experienceLabel.MatchString(clause)
			continue
		case independentHeading.MatchString(clause):
			optional, alternative, inTeam, experienceHeading = false, false, false, true
			continue
		case levelBand.MatchString(clause) || expBareRequired.MatchString(clause) || teamEnd.MatchString(clause):
			optional, alternative, inTeam, experienceHeading = false, false, false, experienceLabel.MatchString(clause)
		}
		if inTeam {
			continue
		}
		matches := durationMatches(clause)
		previous := 0
		for j := 0; j < len(matches); j++ {
			m := matches[j]
			var mixed Experience
			if j+1 < len(matches) {
				// Consume both amounts as one statement, retaining the original
				// quote and the context checks on either side of the range.
				end := matches[j+1][1]
				if e, ok := monthYearRange(clause[m[0]:end]); ok {
					mixed = e
					m[1] = end
					j++
				}
			}
			first := previous == 0
			next := len(clause)
			if j+1 < len(matches) {
				next = matches[j+1][0]
			}
			before, after := clause[previous:m[0]], clause[m[1]:next]
			previous = m[1]
			// Limit left-side degree recognition to the current alternative.
			// "with a BS or 6 years" attaches BS to the previous amount.
			linked := !first && alternateLink.MatchString(before)
			if linked {
				before = ""
			} else if !first {
				if arm := alternativeDegree.FindStringIndex(before); arm != nil {
					before = before[arm[0]:]
				}
			}
			yoe := m[10] >= 0 && strings.EqualFold(clause[m[10]:m[11]], "yoe")
			labelled := yoe || experienceHeading && first && expStandalone.MatchString(before) && graduateDiscount.MatchString(after)
			rank := experienceRank(before, after, !first, labelled)
			var label string
			if skillList && strings.Trim(after, " ).]") == "" && !nonApplicant(before, after) && !notExp.MatchString(before) {
				if m := listedAmount.FindStringSubmatch(before); m != nil {
					label = strings.TrimSpace(m[1])
					rank = specialtyExperience
				}
			}
			if rank == 0 || invalidNumericPrefix(before) {
				continue
			}
			e := mixed
			if !e.Known {
				e = numericExperience(clause, m)
			}
			if !e.Known || e.MonthsKnown && !mixed.Known && !experienceHeading && !expBefore.MatchString(before) && !monthContext.MatchString(after) {
				continue
			}
			// An "or" in a new bullet ("degree or 5 years") cannot
			// reach back and replace an independent previous minimum.
			if !e.MonthsKnown && graduateStart.MatchString(before) {
				// The lower endpoint is explicit entry eligibility. Keep the
				// stated upper amount, or an open end for "to N+ years".
				e.Min = 0
			}
			s := classifyStatement(e, rank, before, after, optional)
			if shortLimit.MatchString(before) {
				s.limitClause = clauseNumber
			}
			if label != "" {
				s.skill = label
			}
			s.quote = quoteAround(clause, m[0], m[1])
			s.alternative = alternative || linked || alternateStart.MatchString(before)
			s.equivalent = equivalentAfter.MatchString(after)
			all = appendBands(all, s, before)
			alternative = false
		}
		// A standalone experience heading can label the next amount.
		// It must not turn a later onboarding timeline into experience.
		experienceHeading = experienceLabel.MatchString(clause)
		alternative = alternateLink.MatchString(clause)
	}
	if len(all) == 0 && fields == 1 && field != nil {
		return []statement{*field}
	}
	return all
}

// Flattened headings can occur in the middle of a sentence. A suffix
// such as "is nice to have" belongs to the preceding duration.
func separateHeadings(text string) string {
	var b strings.Builder
	start := 0
	for _, span := range expHeading.FindAllStringIndex(text, -1) {
		heading := text[span[0]:span[1]]
		if optionalHeading.MatchString(heading) && (trailingPreference.MatchString(text[max(0, span[0]-32):span[0]]) ||
			strings.EqualFold(strings.TrimSpace(heading), "preferred skills") && preferenceObject.MatchString(text[span[1]:])) {
			continue
		}
		b.WriteString(text[start:span[0]])
		b.WriteByte('\n')
		b.WriteString(heading)
		b.WriteByte('\n')
		start = span[1]
	}
	if start == 0 {
		return text
	}
	b.WriteString(text[start:])
	return b.String()
}

func classifyStatement(e Experience, rank int, before, after string, optional bool) statement {
	degree := degreeOf(before, after)
	required := explicitRequirement.MatchString(before)
	// An explicitly required amount is a floor, not a one-point range.
	if !e.MonthsKnown && !e.MaxOnly && e.Min == e.Max && (required || requiredSuffix.MatchString(after) ||
		degree != "" && (strings.HasSuffix(strings.TrimSpace(before), "plus") || expAfter.MatchString(after))) {
		e.Max, e.MaxNil = 0, true
	}
	s := statement{exp: e, rank: rank, degree: degree}
	s.preferred = optional && !required || expOptionalBefore.MatchString(before) ||
		optionalAmount(before, after, e) || typicalCandidate.MatchString(before)
	switch {
	case degree != "":
		s.rank = roleExperience
	case expLeadership.MatchString(after) && rank != overallExperience:
		s.leadership = true
		s.rank = specialtyExperience
	case rank != overallExperience:
		s.skill = skillOf(before, after, rank)
		if s.skill != "" {
			s.rank = specialtyExperience
		}
	}
	s.specific = s.rank < roleExperience || s.rank != overallExperience && degree == "" && fieldDuration.MatchString(after)
	s.relative = relativeBefore.MatchString(before) || relativeAfter.MatchString(after)
	return s
}

// "2–5 and 6–9 years" shares the unit between two bands. Use the same
// bounds validation for both and retain the original quote on each.
func appendBands(all []statement, s statement, before string) []statement {
	pair := pairedBand.FindStringSubmatch(before)
	if pair != nil && !s.exp.MonthsKnown {
		raw := pair[1] + " years"
		prior := s
		prior.exp = numericExperience(raw, experienceNumber.FindStringSubmatchIndex(raw))
		if prior.exp.Known {
			all = append(all, prior)
			s.alternative = strings.EqualFold(pair[2], "or")
		}
	}
	return append(all, s)
}

func titleYearsRejected(before, after string) bool {
	nearBefore, nearAfter := before, after
	if runes := []rune(before); len(runes) > 48 {
		nearBefore = string(runes[len(runes)-48:])
	}
	if runes := []rune(after); len(runes) > 48 {
		nearAfter = string(runes[:48])
	}
	return nonApplicant(nearBefore, nearAfter) || invalidNumericPrefix(before) || unrelatedDuration.MatchString(nearBefore) || notExp.MatchString(nearBefore) || expOther.MatchString(nearAfter) ||
		companyTenure.MatchString(nearBefore) || titleUnrelated.MatchString(nearBefore) ||
		titleOptionalBefore.MatchString(nearBefore) || expOptional.MatchString(nearAfter) ||
		titleOptionalAfter.MatchString(nearAfter)
}

// combineExperience overlaps a title range only with a description statement
// that already won at role or overall rank. A skill, leadership, or other
// narrower description keeps the title intact. An empty overlap, or an
// unresolved role-level description conflict, stays unstated.
func combineExperience(desc Experience, descRank int, title Experience) Experience {
	switch {
	case !title.Known:
		return desc
	case desc.Conflict && descRank >= roleExperience:
		return desc
	case !desc.Known || descRank < roleExperience:
		title.Selected = "title"
		title.TitleBound = boundOf(title)
		return title
	}
	crossed, ok := intersectYears(desc, title)
	if !ok {
		return Experience{Conflict: true, TitleBound: boundOf(title), DescBound: boundOf(desc), Selected: "conflict"}
	}
	crossed.TitleBound = boundOf(title)
	crossed.DescBound = boundOf(desc)
	switch {
	case sameBounds(crossed, desc):
		crossed.Selected = "description"
	case sameBounds(crossed, title):
		crossed.Selected = "title"
	default:
		crossed.Selected = "intersection"
	}
	return crossed
}

func boundOf(e Experience) YearBound {
	if !e.Known || e.Conflict {
		return YearBound{}
	}
	return YearBound{Present: true, Min: e.Min, Max: e.Max, Open: e.MaxNil}
}

func sameBounds(a, b Experience) bool {
	return a.Known && b.Known && !a.Conflict && !b.Conflict &&
		a.Min == b.Min && a.Max == b.Max && a.MaxNil == b.MaxNil && a.MaxOnly == b.MaxOnly
}

func intersectYears(a, b Experience) (Experience, bool) {
	if !a.Known || !b.Known || a.Conflict || b.Conflict || a.MonthsKnown || b.MonthsKnown || a.MaxOnly || b.MaxOnly {
		return Experience{}, false
	}
	low := a.Min
	if b.Min > low {
		low = b.Min
	}
	open := a.MaxNil && b.MaxNil
	high := 0
	switch {
	case open:
	case a.MaxNil:
		high = b.Max
	case b.MaxNil:
		high = a.Max
	default:
		high = a.Max
		if b.Max < high {
			high = b.Max
		}
	}
	if !open && low > high {
		return Experience{}, false
	}
	return Experience{Min: low, Max: high, MaxNil: open, Known: true}, true
}

func experienceRank(before, after string, haveRoleYears, labelled bool) int {
	subject := before
	if loc := applicantSubject.FindStringIndex(before); loc != nil {
		subject = before[loc[0]:]
	}
	if nonApplicant(subject, after) || notExp.MatchString(before) || companyTenure.MatchString(subject) && !applicantSubject.MatchString(subject) ||
		expOther.MatchString(after) || unrelatedDuration.MatchString(before) {
		return 0
	}
	if degreeAfter.MatchString(after) || graduateStart.MatchString(before) || postEducation.MatchString(after) ||
		expRequirement.MatchString(before) && rolePurpose.MatchString(after) {
		return roleExperience
	}
	if skillLabel(before) != "" {
		return specialtyExperience
	}
	statedExperience := labelled || expBefore.MatchString(before) || expAfter.MatchString(after)
	plainDuration := (expStandalone.MatchString(before) || expRequirement.MatchString(before) ||
		haveRoleYears && conjunction.MatchString(before) || pairedBand.MatchString(before)) &&
		(strings.Trim(after, " \t:-–—.()[]") == "" || conjunction.MatchString(after) || levelArm.MatchString(after))
	labeledOverall := expOverallBefore.MatchString(before) || expOverallAfter.MatchString(after)
	if expStandalone.MatchString(before) && amountPreferred.MatchString(after) {
		return roleExperience
	}
	if !statedExperience && !relativeAfter.MatchString(after) && !usually.MatchString(before) && !plainDuration && !labeledOverall && !expActivity.MatchString(after) &&
		!expDomain.MatchString(after) && !expOfField.MatchString(after) && !expDegreeLink.MatchString(before) {
		return 0
	}
	if labeledOverall {
		return overallExperience
	}
	if haveRoleYears && expSubordinate.MatchString(before) {
		return specialtyExperience
	}
	if narrowExperience(before, after) {
		return specialtyExperience
	}
	if statedExperience || plainDuration || expOfField.MatchString(after) || relativeAfter.MatchString(after) {
		return roleExperience
	}
	return implicitExperience
}

// A skill or leadership duration can raise the required minimum, but its
// upper end does not cap overall experience or narrow a title band.
func narrowExperience(before, after string) bool {
	if priorRole.MatchString(after) || expSpecialty.MatchString(after) || expActivity.MatchString(after) || expLeadership.MatchString(after) {
		return true
	}
	if m := parenBefore.FindStringSubmatch(before); m != nil {
		switch strings.ToLower(m[1]) {
		case "experience", "required", "minimum", "min", "total", "overall", "qualifications", "qualification":
		default:
			return true
		}
	}
	if object := expInObject.FindStringSubmatch(after); object != nil && techObject.MatchString(object[1]) {
		return true
	}
	return false
}

func invalidNumericPrefix(before string) bool {
	// Reject partial matches on decimal values, quantities with separators,
	// and the tail of a number longer than the duration pattern accepts.
	if experienceCodeRange.MatchString(before) {
		return true
	}
	if len(before) < 2 {
		return false
	}
	end, prior := before[len(before)-1], before[len(before)-2]
	return (end == '.' || end == ',') && prior >= '0' && prior <= '9'
}

func numericExperience(clause string, m []int) Experience {
	if m == nil {
		return Experience{}
	}
	part := func(n int) string {
		if m[2*n] < 0 {
			return ""
		}
		return strings.ToLower(clause[m[2*n]:m[2*n+1]])
	}
	number := func(value string) int {
		if n, ok := smallNumbers[value]; ok {
			return n
		}
		whole, _, _ := strings.Cut(value, ".")
		n, _ := strconv.Atoi(whole)
		return n
	}
	a := number(part(2))
	b := a
	end := part(3)
	if end != "" {
		b = number(end)
	}
	unit, bound := part(5), part(1)
	prefix := clause[:m[0]]
	if label := shortLimit.FindStringSubmatch(prefix); label != nil && end == "" {
		bound = strings.ToLower(label[1])
	} else if label := expLimit.FindStringSubmatch(prefix); label != nil && !rangeLabel.MatchString(prefix) {
		bound = strings.ToLower(label[1])
	}
	months := strings.HasPrefix(unit, "m")
	plus := part(4) != "" || part(6) != ""
	minOnly := end == "" && (plus || strings.HasPrefix(bound, "min") ||
		bound == "at least" || bound == "over" || bound == "more than" || bound == ">" || bound == "≥")
	if unit == "years" && plus && usually.MatchString(clause[:m[0]]) {
		minOnly = true
	}
	maxOnly := strings.HasPrefix(bound, "max") || bound == "up to"
	if !maxOnly && ((!months && a >= excludedMinimumYears) || (months && a >= 12*excludedMinimumYears)) {
		return Experience{}
	}
	if a > b || (!months && b > 60) || (months && b > 720) || (maxOnly && (a != b || plus)) {
		return Experience{}
	}
	if months {
		e := monthsToYears(a, b, plus && end == "")
		e.MonthsMinOnly, e.MonthsMaxOnly = minOnly, maxOnly
		if maxOnly {
			e.Min = 0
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
