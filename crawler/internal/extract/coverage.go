package extract

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

// Version advances whenever the persisted closing date, experience or skill rules change.
const Version = 10

// Coverage contains the facts that can be refreshed from the stored JD.
// API-only facts such as compensation and workplace are outside this set.
type Coverage struct {
	Exp                 parse.Experience
	ExpSource           string
	structuredExp       string
	requirements        []parse.ExperienceRequirement
	EarlyCareerCue      string
	Seniority           string
	SeniorityConfidence string
	Fresher             bool
	fresherReason       *strFact
	Suggested           *SuggestedExperience
	required, preferred []string
	duties              []string
	requiredSource      string
	skillYears          []skillYear
}

func ExtractCoverage(title, text, jobType string) Coverage {
	return extractCoverage(title, text, jobType, "", "")
}

// ExtractStoredCoverage refreshes JD-derived facts with the same employer
// experience field that the connector saw on the original crawl.
func ExtractStoredCoverage(title, text, jobType string, details []byte) (Coverage, error) {
	var previous struct {
		Structured *strFact `json:"structured_experience"`
		Role       struct {
			Primary []struct{ ID string } `json:"primary"`
		} `json:"role_evidence"`
	}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &previous); err != nil {
			return Coverage{}, err
		}
	}
	var structured, primary string
	if previous.Structured != nil && previous.Structured.Source == "api" {
		structured = previous.Structured.Value
	}
	if len(previous.Role.Primary) > 0 {
		primary = previous.Role.Primary[0].ID
	}
	return extractCoverage(title, text, jobType, structured, primary), nil
}

func extractCoverage(title, text, jobType, structured, primary string) Coverage {
	secs := jd.Split(text)
	r, cohort := extractExperience(title, text, jobType, structured, secs)
	r.Suggested = globalSuggestion(cohort)
	r.required, r.preferred, r.duties, r.requiredSource, r.skillYears = splitRoleSkills(text, primary)
	return r
}

func extractExperience(title, text, jobType, structured string, secs jd.Sections) (Coverage, string) {
	eligibility := strings.Join([]string{secs.Requirements, secs.Eligibility, secs.Other, secs.About}, "\n")
	r := Coverage{ExpSource: "rules"}
	r.Exp, r.requirements = parse.ReadExperience(title, text)
	if e, ok := parse.StructuredExperience(structured); ok {
		r.structuredExp = strings.TrimSpace(structured)
		if !parse.PreferJobText(title, text, e, r.Exp, r.requirements) {
			r.Exp, r.ExpSource = e, "api"
			if months, known := e.MinimumMonths(); known {
				r.Exp.HasTwoYearMinimum = months >= 24
			}
			// A qualitative API field uses the same bucket as an explicit JD cue.
			r.EarlyCareerCue = parse.StructuredExperienceCue(r.structuredExp)
			r.requirements = parse.StructuredRequirements(r.structuredExp, e, r.requirements)
		}
	} else if r.Exp.Selected == "title" && !r.Exp.DescBound.Present {
		r.ExpSource = "title"
	}
	r.Seniority, r.SeniorityConfidence = seniority(title, jobType, r.Exp)
	// Derive eligibility from the employer statement before creating any
	// qualitative experience bucket. Suggestions never enter this decision.
	r.fresherReason = fresherEvidence(title, eligibility, r.Exp)
	if r.ExpSource == "api" && r.fresherReason != nil && r.fresherReason.Value == "low_experience_minimum" {
		r.fresherReason.Source = "api"
	}
	r.Fresher = r.fresherReason != nil
	cue, contradicts := earlyCareer(eligibility)
	advanced := r.Seniority == "mid" || r.Seniority == "senior" || r.Seniority == "lead/staff" ||
		r.Seniority == "principal" || r.Seniority == "manager" || r.Seniority == "director+"
	if !r.Exp.Known && !r.Exp.Conflict && cue != "" && !contradicts && !advanced {
		r.EarlyCareerCue = cue
		r.Exp = parse.Experience{Min: 0, Max: 1, Known: true}
		r.Seniority, r.SeniorityConfidence = seniority(title, jobType, r.Exp)
	}
	if !r.Exp.Known && !r.Exp.Conflict && cue == "" && !contradicts && !conflictingTitle(title) {
		if cohort, ok := estimateCohort(title, jobType); ok {
			return r, cohort
		}
	}
	return r, ""
}

var (
	earlyWords  = regexp.MustCompile(`(?i)\b(?:freshers?|new grads?|new graduates?|entry[- ]level|no (?:prior |work |professional )?experience (?:is )?(?:required|needed|necessary))\b`)
	internRole  = regexp.MustCompile(`(?i)\b(?:(?:this|the) (?:role|position) is an? internship|(?:this|the|an) internship (?:role|position|is|will|offers)|(?:we are|we're) (?:hiring|seeking|looking for) (?:an? )?(?:[a-z-]+ ){0,4}interns?|[1-9][0-9]?[- ]months? internship)\b`)
	earlyReject = regexp.MustCompile(`(?i)\b(?:no (?:freshers?|interns?|new grads?)|(?:freshers?|interns?|new grads?|entry[- ]level(?: candidates)?)\s+(?:are |need )?not (?:eligible|considered|apply|accepted)|not (?:an? )?(?:entry[- ]level|internship)|(?:mentor|train|manage|support|hiring of|experience with) (?:the |our |junior )?(?:freshers?|interns?|new grads?)|internship experience|entry[- ]level (?:support|tasks|tickets)|experienced candidates only|(?:freshers?|interns?|new grads?) (?:cannot|can.t|should not|must not) apply)\b`)
)

func earlyCareer(text string) (cue string, blocked bool) {
	for _, clause := range skillClauses.Split(text, -1) {
		if earlyReject.MatchString(clause) {
			blocked = true
			continue
		}
		if m := earlyWords.FindString(clause); m != "" {
			if cue == "" {
				cue = strings.ToLower(m)
			}
			continue
		}
		if cue == "" && internRole.MatchString(clause) {
			cue = "internship"
		}
	}
	return cue, blocked
}

var coverageSkills = skills.LoadExtraction()

var (
	skillClauses          = regexp.MustCompile(`[;•\n]|[.!?]\s+`)
	qualification         = regexp.MustCompile(`(?i)\b(?:skills?\s*:|(?:experience|background|familiarity|proficiency|expertise|knowledge|fluency|competency|proficient|experienced|familiar|understanding|comfortable|command|hands-on|expert|skilled|well[- ]versed|adept)\s+(?:of|in|with|at|on|over|using|developing|building|working with|managing|operating|designing|implementing|maintaining|running|deploying|scaling|administering)|experience\s+(?:building|developing|designing|implementing|maintaining|operating|deploying|running|scaling|managing|administering)|(?:this|the)\s+role\s+requires|(?:must|required)\s+(?:know|have)|(?:is|are) (?:required|mandatory|expected)|\d+\+?\s*(?:years?|yrs?) (?:of|in|with|using))\b`)
	optionalSkill         = regexp.MustCompile(`(?i)\b(?:preferred|nice[- ]to[- ]haves?|good[- ]to[- ]haves?|bonus|desirable|a (?:big |strong |definite )?plus|is a plus|would be a plus|advantageous|an? (?:added )?advantage|optional|desired|advantage\s*[-:]|ideally|would be a (?:good|great|nice) addition)\b`)
	explicitRequiredSkill = regexp.MustCompile(`(?i)\b(?:must know|must have|(?:is|are) (?:required|mandatory))\b`)
	excludedSkill         = regexp.MustCompile(`(?i)\b(?:not (?:needed|required|necessary|expected)|no (?:prior )?(?:[a-z+#.-]+ ){0,5}experience (?:needed|required|necessary)|will (?:teach|train)|training (?:will be |is )?provided)\b`)
)

func skillSplit(text string) ([]string, []string, []string, string, []skillYear) {
	return splitRoleSkills(text, "")
}

func splitRoleSkills(text, primary string) (required, preferred, duties []string, requiredSource string, years []skillYear) {
	req, pref := map[string]bool{}, map[string]bool{}
	var dutiesList []string
	dutySeen := map[string]bool{}
	var requiredClauses []string
	for _, sec := range skillSections(text) {
		for _, clause := range skillClauses.Split(sec.text, -1) {
			trimmed := strings.TrimSpace(clause)
			if trimmed == "" || excludedSkill.MatchString(trimmed) || isIgnoredSkillClause(trimmed) {
				continue
			}
			cleanClause := stripOtherTeamSkills(trimmed)
			if strings.TrimSpace(cleanClause) == "" {
				continue
			}
			isOpt := optionalSkill.MatchString(cleanClause)
			isExpReq := explicitRequiredSkill.MatchString(cleanClause)
			isQual := qualification.MatchString(cleanClause) || skillListCue.MatchString(cleanClause)
			var targetKind int
			switch {
			case isOpt || (sec.kind == skillSecPref && !isExpReq):
				targetKind = skillSecPref
			case sec.kind == skillSecReq || isExpReq || ((sec.kind == skillSecResp || sec.kind == skillSecOther) && isQual):
				targetKind = skillSecReq
			case sec.kind == skillSecResp || sec.kind == skillSecOther:
				targetKind = skillSecResp
			default:
				continue
			}
			names := coverageSkills.Extract(cleanClause)
			if len(names) == 0 {
				continue
			}
			switch targetKind {
			case skillSecReq:
				for _, name := range names {
					req[name] = true
				}
				requiredClauses = append(requiredClauses, cleanClause)
			case skillSecPref:
				for _, name := range names {
					pref[name] = true
				}
			case skillSecResp:
				for _, name := range names {
					if !dutySeen[name] && len(dutiesList) < maxDutySkills {
						dutySeen[name] = true
						dutiesList = append(dutiesList, name)
					}
				}
			}
		}
	}
	if len(dutiesList) > 0 {
		duties = append([]string(nil), dutiesList...)
		sort.Strings(duties)
	}
	// Apply the role policy before checking whether any direct requirement
	// remains. A name in both direct lists counts only once.
	for name := range req {
		if coverageSkills.PreferredOnly(name, primary) {
			delete(req, name)
			pref[name] = true
		} else {
			delete(pref, name)
		}
	}
	if len(req) > 0 {
		requiredSource = "rules"
	}
	// Required names already passed the role policy. Count ordinary
	// preferences too, but not names forced into preferred for this job.
	direct := len(req)
	for name := range pref {
		if direct >= 3 {
			break
		}
		if !coverageSkills.PreferredOnly(name, primary) {
			direct++
		}
	}
	thin := direct < 3
	if len(req) == 0 || thin {
		for _, name := range duties {
			// When filling an empty required list with three or more
			// preferences, leave explicitly preferred names in place.
			if req[name] || (!thin && pref[name]) {
				continue
			}
			if coverageSkills.PreferredOnly(name, primary) {
				pref[name] = true
				continue
			}
			requiredSource = "duties"
			req[name] = true
			delete(pref, name)
		}
	}
	for name := range req {
		required = append(required, name)
	}
	sort.Strings(required)
	for name := range pref {
		preferred = append(preferred, name)
	}
	sort.Strings(preferred)
	return required, preferred, duties, requiredSource, skillYears(coverageSkills, strings.Join(requiredClauses, "\n"))
}

// YearBounds returns only the filter buckets, excluding title suggestions.
func (r Coverage) YearBounds() (minYears, maxYears *int16) {
	if r.Exp.Known && !r.Exp.MaxOnly {
		n := int16(min(60, max(0, r.Exp.Min))) // #nosec G115 -- clamped to 0..60.
		minYears = &n
	}
	if r.Exp.Known && !r.Exp.MaxNil {
		n := int16(min(60, max(0, r.Exp.Max))) // #nosec G115 -- clamped to 0..60.
		maxYears = &n
	}
	return minYears, maxYears
}

func (r Coverage) details() Details {
	d := Details{SuggestedExperience: r.Suggested, ExperienceRequirements: r.requirements}
	req, pref, years := r.required, r.preferred, r.skillYears
	conf := "high"
	if r.Seniority != "" {
		c := r.SeniorityConfidence
		if c == "" {
			c = conf
		}
		d.Seniority = &strFact{Value: r.Seniority, Source: "rules", Confidence: c}
	}
	if r.Exp.Known {
		d.EmployerNumericExperience = r.EarlyCareerCue == ""
		if !r.Exp.MaxOnly {
			d.ExpMin = &intFact{Value: r.Exp.Min, Source: r.ExpSource, Confidence: "high"}
		}
		if !r.Exp.MaxNil {
			d.ExpMax = &intFact{Value: r.Exp.Max, Source: r.ExpSource, Confidence: "high"}
		}
	}
	if r.Exp.MonthsKnown {
		if !r.Exp.MonthsMaxOnly {
			d.ExpMonthsMin = &intFact{Value: r.Exp.MonthsMin, Source: r.ExpSource, Confidence: "high"}
		}
		if !r.Exp.MonthsMinOnly {
			d.ExpMonthsMax = &intFact{Value: r.Exp.MonthsMax, Source: r.ExpSource, Confidence: "high"}
		}
	}
	if len(req) > 0 {
		src, reqConf := "rules", "high"
		if r.requiredSource == "duties" {
			src, reqConf = "duties", "medium"
		}
		d.SkillsRequired = &strsFact{Value: req, Source: src, Confidence: reqConf}
	}
	if len(pref) > 0 {
		d.SkillsPreferred = &strsFact{Value: pref, Source: "rules", Confidence: "high"}
	}
	if len(r.duties) > 0 {
		d.SkillsDuties = &strsFact{Value: r.duties, Source: "rules", Confidence: "high"}
	}
	if len(years) > 0 {
		d.SkillYears = &yearsFact{Value: years, Source: "rules", Confidence: "high"}
	}
	if r.Fresher {
		d.FresherFriendly = &boolFact{Value: true, Source: "rules", Confidence: "high"}
		d.FresherFriendlyReason = r.fresherReason
	}
	if r.EarlyCareerCue != "" {
		d.EmployerEarlyCareerCue = &strFact{Value: r.EarlyCareerCue, Source: r.ExpSource, Confidence: "high"}
	}
	if r.structuredExp != "" {
		if r.ExpSource == "rules" {
			d.ExperienceOverride = &strFact{Value: "text over site field", Source: "rules", Confidence: "high"}
		}
		d.StructuredExperience = &strFact{Value: r.structuredExp, Source: "api", Confidence: "high"}
	}
	if r.Exp.TitleBound.Present {
		d.ExperienceProvenance = &experienceProvenance{
			Selected:    r.Exp.Selected,
			Title:       provenanceBound(r.Exp.TitleBound),
			Description: provenanceBound(r.Exp.DescBound),
		}
	}
	return d
}

func provenanceBound(bound parse.YearBound) *provenanceSpan {
	if !bound.Present {
		return nil
	}
	span := &provenanceSpan{MinYears: bound.Min}
	if !bound.Open {
		maxYears := bound.Max
		span.MaxYears = &maxYears
	}
	return span
}

// CoverageDetails replaces only versioned facts and retains other archived
// keys, including facts written by a newer version of the crawler.
func (r Coverage) CoverageDetails(previous []byte) ([]byte, error) {
	var details map[string]json.RawMessage
	if len(previous) != 0 {
		if err := json.Unmarshal(previous, &details); err != nil {
			return nil, err
		}
	}
	for _, key := range coverageKeys {
		delete(details, key)
	}
	var refreshed map[string]json.RawMessage
	if err := json.Unmarshal(r.details().marshal(), &refreshed); err != nil {
		return nil, err
	}
	if details == nil {
		details = make(map[string]json.RawMessage)
	}
	for key, value := range refreshed {
		details[key] = value
	}
	return json.Marshal(details)
}

var coverageKeys = []string{
	"seniority", "exp_min", "exp_max", "exp_months_min", "exp_months_max",
	"employer_numeric_experience", "employer_early_career_cue", "experience_override", "experience_provenance", "experience_requirements", "suggested_experience", "fresher_friendly", "fresher_friendly_reason",
	"skills_required", "skills_preferred", "skills_duties", "skill_years",
}

// CoverageSkills returns the union of the two stored qualification lists.
func CoverageSkills(details []byte) []string {
	var d Details
	if err := json.Unmarshal(details, &d); err != nil {
		return nil
	}
	var names []string
	for _, fact := range []*strsFact{d.SkillsRequired, d.SkillsPreferred} {
		if fact != nil {
			names = append(names, fact.Value...)
		}
	}
	return names
}
