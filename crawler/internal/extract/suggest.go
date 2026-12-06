package extract

import "math"

// SuggestedExperienceLabel is the exact text later screens show for a
// title-derived range. D-077. It is not an employer statement.
const SuggestedExperienceLabel = "Naukri24x7 suggested"

const (
	suggestedSource     = "title"
	suggestedConfidence = "medium"
	suggestedMethod     = "employer-median nearest-rank middle half"
	suggestedEvidence   = "2026-12-02"
	minCohortEmployers  = 8
	minCohortPosts      = 20
)

// SuggestedExperience is a calibrated year band for one title cohort.
// It is stored only as details provenance. Callers must not copy it into
// experience_min, experience_max, or a hard years filter.
type SuggestedExperience struct {
	MinYears          int    `json:"min_years"`
	MaxYears          int    `json:"max_years"`
	Cohort            string `json:"cohort"`
	Label             string `json:"label"`
	Source            string `json:"source"`
	Confidence        string `json:"confidence"`
	Method            string `json:"method"`
	EvidenceDate      string `json:"evidence_date"`
	EvidenceEmployers int    `json:"evidence_employers"`
	EvidencePosts     int    `json:"evidence_posts"`
}

// cohortReceipt is the 2026-12-02 review of
// research/job-details/2026-12-02-title-experience/comparable-postings.csv.
// Each median is one employer's stated minimum years (half-up average of the
// two central values when the employer has an even count). Rows whose title
// classifies to a higher rank, or to no supported signal, are not in these
// slices. Entry, intern, mid, manager, and director+ are absent: that review
// had no usable distinct-employer sample for them. VP, AVP, director, and
// head/chief also have no global receipt. A company ladder can suggest one
// of those only after five comparable posts at that company.
var cohortReceipts = map[string]cohortReceipt{
	"senior": {
		posts: 100,
		medians: []int{
			2, 2, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5,
			6, 6, 6, 6, 7, 7, 7, 7, 7, 8, 8, 8, 8, 8, 9, 10, 10, 13,
		},
	},
	"lead/staff": {
		posts: 101,
		medians: []int{
			5, 5, 5, 5, 5, 5, 5, 6, 6, 6, 6, 7, 7, 8, 8, 8, 8, 8, 8, 8, 8,
			8, 8, 8, 9, 10, 10, 10, 10, 10, 10, 12, 12,
		},
	},
	"principal": {
		posts: 97,
		medians: []int{
			5, 6, 7, 8, 9, 10, 10, 10, 10, 11, 12, 12, 12, 12, 12, 12, 12, 12, 12,
			13, 13, 14, 14, 15, 15, 15, 15, 15, 17,
		},
	},
}

type cohortReceipt struct {
	posts   int
	medians []int
}

func globalSuggestion(cohort string) *SuggestedExperience {
	band, ok := bandFor(cohort)
	if !ok {
		return nil
	}
	return newSuggestion(cohort, band, suggestedMethod, suggestedEvidence)
}

func newSuggestion(cohort string, band yearBand, method, date string) *SuggestedExperience {
	return &SuggestedExperience{
		MinYears: band.min, MaxYears: band.max, Cohort: cohort,
		Label: SuggestedExperienceLabel, Source: suggestedSource, Confidence: suggestedConfidence,
		Method: method, EvidenceDate: date,
		EvidenceEmployers: band.employers, EvidencePosts: band.posts,
	}
}

type yearBand struct {
	min, max, employers, posts int
}

func bandFor(cohort string) (yearBand, bool) {
	receipt, ok := cohortReceipts[cohort]
	if !ok || len(receipt.medians) < minCohortEmployers || receipt.posts < minCohortPosts {
		return yearBand{}, false
	}
	return yearBand{
		min: nearestRank(receipt.medians, 0.25), max: nearestRank(receipt.medians, 0.75),
		employers: len(receipt.medians), posts: receipt.posts,
	}, true
}

// nearestRank is the 1-based rank ceil(p*n) on an ascending slice.
func nearestRank(sorted []int, p float64) int {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	rank := int(math.Ceil(p * float64(n)))
	if rank < 1 {
		rank = 1
	}
	if rank > n {
		rank = n
	}
	return sorted[rank-1]
}
