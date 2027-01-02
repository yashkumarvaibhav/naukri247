package extract

import (
	"encoding/json"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
)

// Fact strings, ints, and lists keep a stable JSON shape after a database
// round trip. PostgreSQL jsonb does not preserve key order; remarshalling
// through these structs does.
type strFact struct {
	Value      string `json:"value"`
	Source     string `json:"source"`
	Confidence string `json:"confidence"`
}

type intFact struct {
	Value      int    `json:"value"`
	Source     string `json:"source"`
	Confidence string `json:"confidence"`
}

type strsFact struct {
	Value      []string `json:"value"`
	Source     string   `json:"source"`
	Confidence string   `json:"confidence"`
}

type boolFact struct {
	Value      bool   `json:"value"`
	Source     string `json:"source"`
	Confidence string `json:"confidence"`
}

type skillYear struct {
	Skill string `json:"skill"`
	Years int    `json:"years"`
}

// experienceProvenance keeps the employer title and description ranges when
// the title stated years. Selected is title, description, intersection, or
// conflict. An open bound omits max_years.
type experienceProvenance struct {
	Selected    string          `json:"selected"`
	Title       *provenanceSpan `json:"title,omitempty"`
	Description *provenanceSpan `json:"description,omitempty"`
}

type provenanceSpan struct {
	MinYears int  `json:"min_years"`
	MaxYears *int `json:"max_years,omitempty"`
}

type yearsFact struct {
	Value      []skillYear `json:"value"`
	Source     string      `json:"source"`
	Confidence string      `json:"confidence"`
}

// Details is every extracted fact that has a value. Filter columns repeat the
// subset used for search. Empty means the posting did not state it.
type Details struct {
	CitySource                string                `json:"city_source,omitempty"`
	Seniority                 *strFact              `json:"seniority,omitempty"`
	JobType                   *strFact              `json:"job_type,omitempty"`
	DurationMonths            *intFact              `json:"duration_months,omitempty"`
	WorkMode                  *strFact              `json:"work_mode,omitempty"`
	OfficeDays                *intFact              `json:"office_days,omitempty"`
	Shift                     *strFact              `json:"shift,omitempty"`
	ExpMin                    *intFact              `json:"exp_min,omitempty"`
	ExpMax                    *intFact              `json:"exp_max,omitempty"`
	EmployerNumericExperience bool                  `json:"employer_numeric_experience,omitempty"`
	EmployerEarlyCareerCue    *strFact              `json:"employer_early_career_cue,omitempty"`
	ExpMonthsMin              *intFact              `json:"exp_months_min,omitempty"`
	ExpMonthsMax              *intFact              `json:"exp_months_max,omitempty"`
	StructuredExperience      *strFact              `json:"structured_experience,omitempty"`
	ExperienceOverride        *strFact              `json:"experience_override,omitempty"`
	ExperienceProvenance      *experienceProvenance `json:"experience_provenance,omitempty"`
	SuggestedExperience       *SuggestedExperience  `json:"suggested_experience,omitempty"`
	EducationLevel            *strFact              `json:"education_level,omitempty"`
	EquivalentExperience      *boolFact             `json:"equivalent_experience,omitempty"`
	EducationFields           *strsFact             `json:"education_fields,omitempty"`
	MinCGPA                   *strFact              `json:"min_cgpa,omitempty"`
	MinPercent                *strFact              `json:"min_percent,omitempty"`
	BacklogsAllowed           *boolFact             `json:"backlogs_allowed,omitempty"`
	BatchYears                *strsFact             `json:"batch_years,omitempty"`
	SkillsRequired            *strsFact             `json:"skills_required,omitempty"`
	SkillsPreferred           *strsFact             `json:"skills_preferred,omitempty"`
	SkillsDuties              *strsFact             `json:"skills_duties,omitempty"`
	SkillYears                *yearsFact            `json:"skill_years,omitempty"`
	Certifications            *strsFact             `json:"certifications,omitempty"`
	Languages                 *strsFact             `json:"languages,omitempty"`
	NoticePeriodMaxDays       *intFact              `json:"notice_period_max_days,omitempty"`
	SalaryMin                 *intFact              `json:"salary_min,omitempty"`
	SalaryMax                 *intFact              `json:"salary_max,omitempty"`
	PayBasis                  *strFact              `json:"pay_basis,omitempty"`
	StipendMin                *intFact              `json:"stipend_min,omitempty"`
	StipendMax                *intFact              `json:"stipend_max,omitempty"`
	ForeignPayRange           *strFact              `json:"foreign_pay_range,omitempty"`
	BondMonths                *intFact              `json:"bond_months,omitempty"`
	BondAmount                *intFact              `json:"bond_amount,omitempty"`
	FresherFriendly           *boolFact             `json:"fresher_friendly,omitempty"`
	FresherFriendlyReason     *strFact              `json:"fresher_friendly_reason,omitempty"`
	ViaAgency                 *boolFact             `json:"via_agency,omitempty"`
	ApplyBy                   *strFact              `json:"apply_by,omitempty"`
	StartDate                 *strFact              `json:"start_date,omitempty"`
	JDLength                  *intFact              `json:"jd_length,omitempty"`
	JDLanguage                *strFact              `json:"jd_language,omitempty"`
	HasAttachment             *boolFact             `json:"has_attachment,omitempty"`
	AttachmentURL             *strFact              `json:"attachment_url,omitempty"`

	ExperienceRequirements []parse.ExperienceRequirement `json:"experience_requirements,omitempty"`

	// RoleEvidence is the Stage 2 contract. Nil on rows written before it existed.
	RoleEvidence json.RawMessage `json:"role_evidence,omitempty"`
}

// WithRoleEvidence attaches the typed role contract without dropping other facts.
func WithRoleEvidence(details, evidence []byte) []byte {
	var d Details
	if len(details) > 0 {
		_ = json.Unmarshal(details, &d)
	}
	if len(evidence) == 0 {
		return CanonicalDetails(details)
	}
	d.RoleEvidence = evidence
	return d.marshal()
}

func (d Details) marshal() []byte {
	d.RoleEvidence = canonicalJSON(d.RoleEvidence)
	b, err := json.Marshal(d)
	if err != nil || len(b) == 0 {
		return []byte("{}")
	}
	return b
}

// canonicalJSON gives role evidence a stable key order. PostgreSQL jsonb does
// not keep the order we wrote, and the posting hash must survive that round trip.
func canonicalJSON(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	out, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return out
}

// CanonicalDetails rewrites jsonb into the struct key order.
func CanonicalDetails(b []byte) []byte {
	if len(b) == 0 {
		return []byte("{}")
	}
	var d Details
	if err := json.Unmarshal(b, &d); err != nil {
		return []byte("{}")
	}
	return d.marshal()
}

// WithClosing copies just the deadline provenance, leaving the reused
// description's unrelated facts intact.
func WithClosing(details, source []byte) ([]byte, error) {
	var d Details
	var from struct {
		ApplyBy *strFact `json:"apply_by"`
	}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &d); err != nil {
			return nil, err
		}
	}
	if len(source) > 0 {
		if err := json.Unmarshal(source, &from); err != nil {
			return nil, err
		}
	}
	d.ApplyBy = from.ApplyBy
	return d.marshal(), nil
}

// CityDetails sets display provenance or removes it for source hashing.
func CityDetails(raw []byte, origin string) []byte {
	var d Details
	if len(raw) > 0 && json.Unmarshal(raw, &d) != nil {
		return CanonicalDetails(raw)
	}
	d.CitySource = origin
	return d.marshal()
}
