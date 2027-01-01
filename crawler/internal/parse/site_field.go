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
	jobHeader        = regexp.MustCompile(`(?i)(?:^|[|:;,•·●–—-]\s*|\b(?:required|minimum|total|overall|professional|work|relevant|job|years of)\s+)(?:experience|exp\.?)\s*(?:required|range|level)?\s*[:–—-]?\s*$`)
	explicitHeader   = regexp.MustCompile(`(?i)\b(?:experience|exp\.?)\s*(?:required|range|level)?\s*[:–—-]\s*$`)
	jobScope         = regexp.MustCompile(`(?i)^\s*(?:years?\s+)?(?:of\s+)?(?:(?:proven|relevant|progressive|hands[- ]on)\s+)*(?:(?:overall|total)\b|(?:professional|work|industry|IT|relevant|commercial|(?:\w+ )?industry) experience\b|experience\s*(?:$|[,.(]|required\b|as (?:an? )?(?:[\w-]+ ){0,4}(?:developer|engineer|analyst|architect|designer|consultant|specialist|scientist)\b)|(?:experience )?(?:in )?(?:software\b|backend development|front[- ]?end development|full[- ]?stack development|embedded (?:networking )?firmware development|firmware verification|production support|enterprise networking|systems engineering|application support|technology consulting|(?:AI/ML|machine learning|data) engineering)|building (?:backend|software)\b)`)
	unsafeScope      = regexp.MustCompile(`(?i)\b(?:typically|usually|preferred|preferably|ideally|optional|nice[- ]to[- ]have|good[- ]to[- ]have|desirable|leading|managing (?:people|teams)|people management|leadership experience|notice period|contract duration|education|company|our team|we have|we bring|combined|collective|cumulative|other (?:openings?|jobs?|roles?)|another (?:role|job)|internship duration)\b`)
	multipleJobs     = regexp.MustCompile(`(?i)\b(?:other (?:openings?|jobs?|roles?)|related jobs|similar jobs|multiple (?:roles|levels)|another (?:job|position)|apply also)\b`)
	subordinateYears = regexp.MustCompile(`(?i)\b(?:including|of which|with|and at least|including at least|with at least|with a minimum of)\s*$`)
	ambiguousPlus    = regexp.MustCompile(`(?i)\d\s*(?:[-–—]|to)\s*\d+\s*\+`)
)

// PreferJobText gates an existing reading. Never synthesize bounds from
// keywords, an unselected excerpt, or the title.
func PreferJobText(title, text string, field, read Experience, evidence []ExperienceRequirement) bool {
	if !read.Known || read.Conflict || read.MaxOnly || read.MonthsMaxOnly ||
		!strictlyBefore(field, read) && !strictlyBefore(read, field) ||
		experienceNumber.MatchString(title) || multipleJobs.MatchString(text) {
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
	found := false
	for _, clause := range expClause.Split(text, -1) {
		clause = strings.TrimSpace(clause)
		for _, m := range experienceNumber.FindAllStringSubmatchIndex(clause, -1) {
			before, after := clause[:m[0]], clause[m[1]:]
			amount := numericExperience(clause, m)
			if !amount.Known {
				continue
			}
			s := classifyStatement(amount, experienceRank(before, after, false), before, after, false)
			if !sameDuration(s.exp, read) {
				if subordinateYears.MatchString(before) && !jobScope.MatchString(after) && !expOverallAfter.MatchString(after) {
					continue
				}
				return false
			}
			if quoteAround(clause, m[0], m[1]) != selected || unsafeScope.MatchString(clause) {
				continue
			}
			if jobHeader.MatchString(before) || explicitHeader.MatchString(before) || jobScope.MatchString(after) {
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
