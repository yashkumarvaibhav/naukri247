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
	unsafeScope      = regexp.MustCompile(`(?i)\b(?:typically|usually|desired|preferred|preferably|ideally|optional|nice[- ]to[- ]have|good[- ]to[- ]have|desirable|leading|managing (?:people|teams)|people management|leadership experience|notice period|contract duration|contract period|education|company|our team|we have|we bring|combined|collective|cumulative|other (?:openings?|jobs?|roles?)|another (?:role|job)|internship duration)\b`)
	multipleJobs     = regexp.MustCompile(`(?i)\b(?:other (?:openings?|jobs?|roles?)|related jobs|similar jobs|multiple (?:roles|levels)|another (?:job|position)|apply also)\b`)
	subordinateYears = regexp.MustCompile(`(?i)\b(?:including|of which|with|and at least|including at least|with at least|with a minimum of)\s*$`)
	ambiguousPlus    = regexp.MustCompile(`(?i)\d\s*(?:[-–—]|to)\s*\d+\s*\+`)
)

// PreferJobText gates an existing reading. Never synthesize bounds from
// keywords, an unselected excerpt, or the title.
func PreferJobText(title, text string, field, read Experience, evidence []ExperienceRequirement) bool {
	if !read.Known || read.Conflict || read.MaxOnly || read.MonthsMaxOnly ||
		!strictlyBefore(field, read) && !strictlyBefore(read, field) ||
		experienceNumber.MatchString(title) || multipleJobs.MatchString(text) || bareHeader.MatchString(text) {
		return false
	}
	var selected string
	for _, r := range evidence {
		if r.Selected && r.Required && r.Kind == "overall" {
			selected = r.Quote
		}
	}
	if selected == "" || unsafeScope.MatchString(selected) || ambiguousPlus.MatchString(selected) {
		return false
	}

	// Check the entire description, including durations beyond the evidence
	// limit and location or level labels the reader may have skipped.
	found, company, heading := false, false, false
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
		underHeader := heading
		heading = jobHeader.MatchString(clause) && !unsafeScope.MatchString(clause)
		for _, m := range experienceNumber.FindAllStringSubmatchIndex(clause, -1) {
			before, after := clause[:m[0]], clause[m[1]:]
			amount := numericExperience(clause, m)
			if !amount.Known {
				continue
			}
			s := classifyStatement(amount, experienceRank(before, after, false), before, after, false)
			if !sameDuration(s.exp, read) {
				if !underHeader && subordinateYears.MatchString(before) && !jobScope.MatchString(after) &&
					(s.skill != "" || s.leadership || s.specific) {
					continue
				}
				return false
			}
			if company || quoteAround(clause, m[0], m[1]) != selected || unsafeScope.MatchString(clause) {
				continue
			}
			header := jobHeader.MatchString(before) || underHeader && strings.TrimSpace(before) == ""
			if (header && !specialtyTail.MatchString(after)) || jobScope.MatchString(after) {
				found = true
			}
		}
	}
	return found
}

func sameDuration(a, b Experience) bool {
	if a.MonthsKnown || b.MonthsKnown {
		return a.MonthsKnown && b.MonthsKnown && a.MonthsMin == b.MonthsMin && a.MonthsMax == b.MonthsMax && a.MonthsMinOnly == b.MonthsMinOnly && a.MonthsMaxOnly == b.MonthsMaxOnly
	}
	return sameBounds(a, b)
}
