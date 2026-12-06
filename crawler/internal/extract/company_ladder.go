package extract

import (
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

const (
	minCompanyPosts = 5
	maxYears        = 60
	companyMethod   = "company ladder nearest-rank middle half"
)

type companyCohort struct {
	companyID int64
	cohort    string
}

type minimumYears struct {
	counts [maxYears + 1]int
	posts  int
}

// CompanyLadder retains only counts of stored numeric minima by canonical
// company and title cohort. Observe is called while loading the run snapshot.
type CompanyLadder struct {
	groups map[companyCohort]*minimumYears
	date   string
}

func NewCompanyLadder(started time.Time) *CompanyLadder {
	return &CompanyLadder{groups: make(map[companyCohort]*minimumYears), date: started.UTC().Format(time.DateOnly)}
}

func (l *CompanyLadder) Observe(companyID int64, title, jobType string, years int) {
	cohort, ok := estimateCohort(title, jobType)
	if !ok || conflictingTitle(title) || years < 0 || years > maxYears {
		return
	}
	key := companyCohort{companyID, cohort}
	group := l.groups[key]
	if group == nil {
		group = &minimumYears{}
		l.groups[key] = group
	}
	group.counts[years]++
	group.posts++
}

// band returns the nearest-rank central half. A nonnegative heldOut removes
// one observation at that minimum before applying the sample-size threshold.
func (g *minimumYears) band(heldOut int) (yearBand, bool) {
	if g == nil {
		return yearBand{}, false
	}
	n := g.posts
	if heldOut >= 0 {
		n--
	}
	if n < minCompanyPosts {
		return yearBand{}, false
	}
	lowRank, highRank := (n+3)/4, (3*n+3)/4
	band := yearBand{min: -1, employers: 1, posts: n}
	total := 0
	for years, count := range g.counts {
		if heldOut == years {
			count--
		}
		total += count
		if band.min < 0 && total >= lowRank {
			band.min = years
		}
		if total >= highRank {
			band.max = years
			break
		}
	}
	return band, true
}

func (l *CompanyLadder) suggestion(companyID int64, cohort string) *SuggestedExperience {
	if band, ok := l.groups[companyCohort{companyID, cohort}].band(-1); ok {
		return newSuggestion(cohort, band, companyMethod, l.date)
	}
	return globalSuggestion(cohort)
}

// PredictionMetrics counts only bands actually produced by a method.
type PredictionMetrics struct {
	Predicted, Covered, TotalWidth int
}

func (m *PredictionMetrics) add(band yearBand, years, count int) {
	m.Predicted += count
	m.TotalWidth += count * (band.max - band.min)
	if band.min <= years && years <= band.max {
		m.Covered += count
	}
}

type CohortCalibration struct {
	Cohort          string
	Stated          int
	Company, Global PredictionMetrics
	GlobalOnCompany PredictionMetrics
}

// LeaveOneOut scores the two bands independently, with a paired global
// comparison on rows where both methods produce a band.
func (l *CompanyLadder) LeaveOneOut() []CohortCalibration {
	cohorts := make(map[string]CohortCalibration)
	for key, group := range l.groups {
		m := cohorts[key.cohort]
		m.Cohort = key.cohort
		m.Stated += group.posts
		global, hasGlobal := bandFor(key.cohort)
		for years, count := range group.counts {
			if count == 0 {
				continue
			}
			if hasGlobal {
				m.Global.add(global, years, count)
			}
			if company, ok := group.band(years); ok {
				m.Company.add(company, years, count)
				if hasGlobal {
					m.GlobalOnCompany.add(global, years, count)
				}
			}
		}
		cohorts[key.cohort] = m
	}
	var report []CohortCalibration
	for _, cohort := range slices.Sorted(maps.Keys(cohorts)) {
		report = append(report, cohorts[cohort])
	}
	return report
}

// StoredSuggestion is the known receipt shape in the existing details JSON.
func StoredSuggestion(details []byte) *SuggestedExperience {
	var previous struct {
		Suggestion *SuggestedExperience `json:"suggested_experience"`
	}
	if json.Unmarshal(details, &previous) != nil {
		return nil
	}
	return previous.Suggestion
}

func EqualSuggestions(a, b *SuggestedExperience) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// RefreshSuggestion replaces only the suggestion key. The caller supplies the
// source description lazily so rows with employer evidence or no candidate can
// skip decoding it. A matching company receipt retains its original run date.
func (l *CompanyLadder) RefreshSuggestion(companyID int64, title, jobType string, details []byte,
	hasYears bool, previous *SuggestedExperience, readText func() (string, error)) ([]byte, bool, error) {
	var stored struct {
		Numeric    bool                 `json:"employer_numeric_experience"`
		EarlyCue   *strFact             `json:"employer_early_career_cue"`
		Structured *strFact             `json:"structured_experience"`
		Suggestion *SuggestedExperience `json:"suggested_experience"`
	}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &stored); err != nil {
			return nil, false, err
		}
	}
	var candidate *SuggestedExperience
	if !hasYears && !stored.Numeric && stored.EarlyCue == nil {
		cohort, ok := estimateCohort(title, jobType)
		if !ok || conflictingTitle(title) {
			cohort = ""
		}
		if offered := l.suggestion(companyID, cohort); cohort != "" && offered != nil {
			text, err := readText()
			if err != nil {
				return nil, false, err
			}
			var structured string
			if stored.Structured != nil && stored.Structured.Source == "api" {
				structured = stored.Structured.Value
			}
			if _, eligible := extractExperience(title, text, jobType, structured, jd.Split(text)); eligible == cohort {
				candidate = offered
			}
		}
	}
	if previous == nil {
		previous = stored.Suggestion
	}
	if candidate != nil && candidate.Method == companyMethod && previous != nil && previous.EvidenceDate != "" {
		sameEvidence := *candidate
		sameEvidence.EvidenceDate = previous.EvidenceDate
		if sameEvidence == *previous {
			candidate = &sameEvidence
		}
	}
	if EqualSuggestions(candidate, stored.Suggestion) {
		return details, false, nil
	}
	var facts map[string]json.RawMessage
	if len(details) > 0 {
		if err := json.Unmarshal(details, &facts); err != nil {
			return nil, false, err
		}
	}
	if candidate == nil {
		delete(facts, "suggested_experience")
	} else {
		if facts == nil {
			facts = make(map[string]json.RawMessage)
		}
		encoded, err := json.Marshal(candidate)
		if err != nil {
			return nil, false, err
		}
		facts["suggested_experience"] = encoded
	}
	updated, err := json.Marshal(facts)
	return updated, err == nil, err
}
