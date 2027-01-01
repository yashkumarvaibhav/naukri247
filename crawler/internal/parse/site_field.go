package parse

import (
	"regexp"
	"strings"
)

// Compare the original units. The rounded year buckets for 18 months and
// two years touch even though the employer's actual amounts do not.
func strictlyBefore(a, b Experience) bool {
	floor, ok := b.MinimumMonths()
	if !ok || a.MaxNil || a.MonthsMinOnly {
		return false
	}
	if a.MonthsKnown {
		return a.MonthsMax < floor
	}
	return a.Max*12 < floor
}

var (
	jobHeader = regexp.MustCompile(`(?i)(?:^|[|:;,•·●–—-]\s*|\b(?:required|minimum|total|overall|professional|work|relevant|job|years of)\s+)(?:experience|exp\.?)\s*(?:required|range|level)?\s*[:–—-]?\s*$`)
	// A second bare header may have no unit, so the duration reader won't see it.
	bareHeader     = regexp.MustCompile(`(?im)\b(?:experience|exp\.?)\s*[:–—-]\s*\d+(?:\s*(?:[-–—]|to)\s*\d+)?\+?\s*(?:$|[;|.])`)
	specialtyTail  = regexp.MustCompile(`(?i)^\s*(?:of\s+)?(?:hands[- ]on\s+)?(?:experience\s+)?(?:with|using|on|working with|managing|leading)\b`)
	companySection = regexp.MustCompile(`(?i)^(?:about us|about (?:the |our )?company|our (?:story|history|milestones|global presence)|company (?:overview|profile|background))\b`)
	roleSection    = regexp.MustCompile(`(?i)^(?:about (?:you|the role)|requirements|qualifications|what you bring|job description|responsibilities|candidate profile|your role)\b`)
	// Prefer broad career or role wording. An arbitrary noun before
	// "experience" or after "experience in" can be a product or skill.
	jobScope = regexp.MustCompile(`(?i)^\s*(?:years?\s+)?(?:of\s+)?(?:(?:proven|relevant|progressive|hands[- ]on)\s+)*(?:` +
		`(?:overall|total)\b|(?:professional|work|IT|relevant|commercial|(?:\w+ )?industry) experience\b|` +
		`experience\s*(?:$|[,.(]|required\b|as (?:an? )?(?:[\w-]+ ){0,4}(?:developer|engineer|analyst|architect|designer|consultant|specialist|scientist)\b)|` +
		`(?:experience )?(?:in )?(?:software (?:engineering|development|testing|design|experience)|(?:backend|front[- ]?end|full[- ]?stack|firmware) development|` +
		`firmware verification|production support|enterprise networking|systems engineering|application support|technology consulting|(?:AI/ML|machine learning|data) engineering)\b|` +
		`building (?:backend|software)\b)`)
	unsafeScope       = regexp.MustCompile(`(?i)\b(?:suggested|suggests?|ideally|preferably|typically|usually|a plus|would be nice|recommended|desired|preferred|optional|nice[- ]to[- ]have|good[- ]to[- ]have|desirable|leading|managing (?:people|teams)|people management|leadership experience|notice period|contract duration|contract period|education|company|our team|we have|we bring|combined|collective|cumulative|other (?:openings?|jobs?|roles?)|another (?:role|job)|internship duration)\b`)
	multipleJobs      = regexp.MustCompile(`(?i)\b(?:other (?:openings?|jobs?|roles?)|related jobs|similar jobs|multiple (?:roles|levels)|another (?:job|position)|apply also)\b`)
	totalHeader       = regexp.MustCompile(`(?i)\b(?:total|overall) (?:professional |work )?experience\b`)
	scopedHeader      = regexp.MustCompile(`(?i)\brelevant experience\s*[:–-]?\s*$`)
	toolQualification = regexp.MustCompile(`(?i)\b(?:using|working with|hands[- ]on experience (?:in|with))\s+\S+`)
	preferenceLabel   = regexp.MustCompile(`(?i)^(?:suggested|preferably|ideally|recommended|preferred|optional)(?: experience| qualifications| skills)?\s*:?$`)
	unclearNumbers    = regexp.MustCompile(`(?i)\b\d+\s+\d+\s*\+?\s*(?:years?|yrs?|months?|mos?)\b`)
	flatHeader        = regexp.MustCompile(`(?i)\b(?:job title|location|position|role|designation|job description|employment type|key skills?)\b`)
	roleRequirement   = regexp.MustCompile(`(?i)\b(?:the (?:role|position|job) requires|(?:engineer|developer|architect|analyst|consultant|specialist|manager) with)\s*$`)
	discipline        = regexp.MustCompile(`(?i)^\s*(?:years?\s+)?(?:of\s+)?(?:hands[- ]on |relevant |proven )?(?:experience in |in )?(?:[\w/&-]+ ){0,4}(?:engineering|automation|architecture|integration|application support|firmware development|solution design)\b`)
	specialized       = regexp.MustCompile(`(?i)\b(?:hands[- ]on|using|speciali[sz]ing|working with|experience (?:in|with)|leading|managing|implementation)\b`)
	broad             = regexp.MustCompile(`(?i)\b(?:total|overall|professional|industry|work|IT)\s+(?:\w+\s+)?experience\b`)
	linked            = regexp.MustCompile(`(?i)\b(?:with|including|of which|and|plus)\s*(?:a(?: minimum of)?|at least)?\s*$`)
	ambiguousPlus     = regexp.MustCompile(`(?i)\d\s*(?:[-–—]|to)\s*\d+\s*\+`)
)

// PreferJobText gates an existing reading. Never synthesize bounds from
// keywords, an unselected excerpt, or the title.
func PreferJobText(title, text string, field, read Experience, evidence []ExperienceRequirement) bool {
	if !read.Known || read.Conflict || read.MaxOnly || read.MonthsMaxOnly ||
		!strictlyBefore(field, read) && !strictlyBefore(read, field) ||
		experienceNumber.MatchString(title) || multipleJobs.MatchString(text) || bareHeader.MatchString(text) ||
		unclearNumbers.MatchString(text) {
		return false
	}
	for _, r := range evidence {
		if r.Selected && r.Required && r.Kind != "leadership" && !ambiguousPlus.MatchString(r.Quote) {
			return confirmRole(text, read, r)
		}
	}
	return false
}

// Compare all amounts, even beyond the stored excerpt limit. Use the adjacent
// words for scope so a later leadership or tool requirement cannot qualify
// or disqualify the selected amount.
func confirmRole(text string, read Experience, selected ExperienceRequirement) bool {
	found, company, heading, optional := false, false, false, false
	for _, clause := range expClause.Split(text, -1) {
		clause = strings.TrimSpace(clause)
		if clause == "" {
			continue
		}
		if companySection.MatchString(clause) {
			company = true
		} else if roleSection.MatchString(clause) {
			company = false
		}
		if preferenceLabel.MatchString(clause) {
			optional = true
		} else if roleSection.MatchString(clause) || expBareRequired.MatchString(clause) {
			optional = false
		}
		underHeader := heading
		matches := experienceNumber.FindAllStringSubmatchIndex(clause, -1)
		// A complete statement ending in "overall experience" does not
		// supply a header for the next bullet.
		heading = len(matches) == 0 && jobHeader.MatchString(clause) && !unsafeScope.MatchString(clause)
		for i, m := range matches {
			left, right := 0, len(clause)
			if i > 0 {
				left = matches[i-1][1]
			}
			if i+1 < len(matches) {
				right = matches[i+1][0]
			}
			before, after := clause[left:m[0]], clause[m[1]:right]
			amount := numericExperience(clause, m)
			if !amount.Known {
				continue
			}
			s := classifyStatement(amount, experienceRank(before, after, i > 0), before, after, false)
			header := jobHeader.MatchString(before) || underHeader && strings.TrimSpace(before) == "" ||
				expBefore.MatchString(before) && flatHeader.MatchString(clause)
			if !sameDuration(s.exp, read) {
				if !header && (company || expOther.MatchString(after) || companyTenure.MatchString(before) || nonApplicant(before, after)) {
					continue
				}
				// A relevant-experience subheading under an explicit total
				// can label time with one tool rather than a second total.
				if header && scopedHeader.MatchString(before) && totalHeader.MatchString(selected.Quote) && toolQualification.MatchString(after) {
					header = false
				}
				if supportingAmount(read, s, before, after, header, i > 0) {
					continue
				}
				return false
			}
			if optional || company || unsafeScope.MatchString(clause[left:right]) || s.preferred {
				continue
			}
			// The reader separates inline headings before clipping its quote.
			if !strings.Contains(clause, selected.Quote) {
				continue
			}
			role := jobScope.MatchString(after) || discipline.MatchString(after) && !specialtyTail.MatchString(after)
			if selected.Kind != "overall" && !role {
				continue
			}
			if role || (header || roleRequirement.MatchString(before)) && !specialtyTail.MatchString(after) {
				found = true
			}
		}
	}
	return found
}

// Only an identifiable subrequirement can coexist with a different career
// band. A smaller number alone is not evidence of narrower scope.
func supportingAmount(read Experience, s statement, before, after string, header, following bool) bool {
	floor, _ := read.MinimumMonths()
	n, ok := s.exp.MinimumMonths()
	if header || !ok || n > floor || broad.MatchString(after) || expOverallAfter.MatchString(after) {
		return false
	}
	if following && linked.MatchString(before) {
		return s.specific || s.leadership || s.skill != "" || specialized.MatchString(after)
	}
	return n < floor && (s.skill != "" || toolQualification.MatchString(after) || specialized.MatchString(after) && !jobScope.MatchString(after) && !discipline.MatchString(after))
}

func sameDuration(a, b Experience) bool {
	if a.MonthsKnown || b.MonthsKnown {
		return a.MonthsKnown && b.MonthsKnown && a.MonthsMin == b.MonthsMin && a.MonthsMax == b.MonthsMax && a.MonthsMinOnly == b.MonthsMinOnly && a.MonthsMaxOnly == b.MonthsMaxOnly
	}
	return sameBounds(a, b)
}
