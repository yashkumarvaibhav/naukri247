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

// Version advances whenever the persisted experience or skill rules change.
const Version = 7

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
	skillYears          []skillYear
}

func ExtractCoverage(title, text, jobType string) Coverage {
	return extractCoverage(title, text, jobType, "")
}

// ExtractStoredCoverage refreshes JD-derived facts with the same employer
// experience field that the connector saw on the original crawl.
func ExtractStoredCoverage(title, text, jobType string, details []byte) (Coverage, error) {
	var previous struct {
		Structured *strFact `json:"structured_experience"`
	}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &previous); err != nil {
			return Coverage{}, err
		}
	}
	if previous.Structured != nil && previous.Structured.Source == "api" {
		return extractCoverage(title, text, jobType, previous.Structured.Value), nil
	}
	return ExtractCoverage(title, text, jobType), nil
}

func extractCoverage(title, text, jobType, structured string) Coverage {
	secs := jd.Split(text)
	r, cohort := extractExperience(title, text, jobType, structured, secs)
	r.Suggested = globalSuggestion(cohort)
	r.required, r.preferred, r.skillYears = skillSplit(secs)
	return r
}

func extractExperience(title, text, jobType, structured string, secs jd.Sections) (Coverage, string) {
	eligibility := strings.Join([]string{secs.Requirements, secs.Eligibility, secs.Other, secs.About}, "\n")
	r := Coverage{ExpSource: "rules"}
	r.Exp, r.requirements = parse.ReadExperience(title, text)
	if e, ok := parse.StructuredExperience(structured); ok {
		r.Exp, r.ExpSource, r.structuredExp = e, "api", strings.TrimSpace(structured)
		if months, known := e.MinimumMonths(); known {
			r.Exp.HasTwoYearMinimum = months >= 24
		}
		// A qualitative API field uses the same bucket as an explicit JD cue.
		r.EarlyCareerCue = parse.StructuredExperienceCue(r.structuredExp)
		r.requirements = parse.StructuredRequirements(r.structuredExp, e, r.requirements)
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
	qualification         = regexp.MustCompile(`(?i)\b(?:skills?\s*:|(?:experience|background|familiarity|proficiency|expertise|knowledge|fluency|competency|proficient|experienced|familiar|understanding|comfortable|command|hands-on)\s+(?:of|in|with|using|developing|building|working with)|(?:must|required)\s+(?:know|have)|(?:is|are) (?:required|mandatory)|\d+\+?\s*(?:years?|yrs?) (?:of|in|with|using))\b`)
	optionalSkill         = regexp.MustCompile(`(?i)\b(?:preferred|nice[- ]to[- ]have|good[- ]to[- ]have|bonus|desirable|a (?:big |strong )?plus|advantageous|optional|desired|advantage\s*[-:])\b`)
	explicitRequiredSkill = regexp.MustCompile(`(?i)\b(?:must know|must have|(?:is|are) (?:required|mandatory))\b`)
	excludedSkill         = regexp.MustCompile(`(?i)\b(?:not (?:needed|required|necessary|expected)|no (?:prior )?(?:[a-z+#.-]+ ){0,5}experience (?:needed|required|necessary)|will (?:teach|train)|training (?:will be |is )?provided)\b`)
)

func skillSplit(secs jd.Sections) (required, preferred []string, years []skillYear) {
	req, pref := map[string]bool{}, map[string]bool{}
	var requiredClauses []string
	for i, section := range []string{secs.Requirements, secs.Eligibility, secs.Preferred, secs.Other, secs.About} {
		for _, clause := range skillClauses.Split(section, -1) {
			if strings.TrimSpace(clause) == "" || excludedSkill.MatchString(clause) {
				continue
			}
			target := req
			switch {
			case optionalSkill.MatchString(clause) || i == 2 && !explicitRequiredSkill.MatchString(clause):
				target = pref
			case i > 1 && !qualification.MatchString(clause):
				continue
			}
			names := coverageSkills.Extract(clause)
			for _, name := range names {
				target[name] = true
			}
			if len(names) > 0 && !optionalSkill.MatchString(clause) && (i != 2 || explicitRequiredSkill.MatchString(clause)) {
				requiredClauses = append(requiredClauses, clause)
			}
		}
	}
	for name := range req {
		delete(pref, name)
		required = append(required, name)
	}
	for name := range pref {
		preferred = append(preferred, name)
	}
	sort.Strings(required)
	sort.Strings(preferred)
	return required, preferred, skillYears(coverageSkills, strings.Join(requiredClauses, "\n"))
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
		d.SkillsRequired = &strsFact{Value: req, Source: "rules", Confidence: "high"}
	}
	if len(pref) > 0 {
		d.SkillsPreferred = &strsFact{Value: pref, Source: "rules", Confidence: "high"}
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
	"employer_numeric_experience", "employer_early_career_cue", "experience_provenance", "experience_requirements", "suggested_experience", "fresher_friendly", "fresher_friendly_reason",
	"skills_required", "skills_preferred", "skill_years",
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
