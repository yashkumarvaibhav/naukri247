package extract

import (
	"strconv"
	"testing"
	"time"
)

func TestCompanyLadderLeaveOneOut(t *testing.T) {
	ladder := NewCompanyLadder(time.Date(2026, 12, 4, 6, 0, 0, 0, time.UTC))
	for _, years := range []int{2, 3, 3, 3, 3, 4} {
		ladder.Observe(1, "Senior Software Engineer", "full-time", years)
	}
	for range 4 {
		ladder.Observe(2, "Senior Backend Engineer", "full-time", 8)
	}
	for range 5 {
		ladder.Observe(1, "Junior Software Engineer", "full-time", 0)
	}
	for _, title := range []string{"Software Engineer", "Junior / Senior Engineer"} {
		ladder.Observe(2, title, "full-time", 8)
	}

	want := SuggestedExperience{MinYears: 3, MaxYears: 3, Cohort: "senior", Label: SuggestedExperienceLabel,
		Source: "title", Confidence: "medium", Method: companyMethod, EvidenceDate: "2026-12-04",
		EvidenceEmployers: 1, EvidencePosts: 6}
	if got := ladder.suggestion(1, "senior"); got == nil || *got != want {
		t.Fatalf("company suggestion = %+v", got)
	}
	if got := ladder.suggestion(2, "senior"); !EqualSuggestions(got, globalSuggestion("senior")) {
		t.Fatalf("sparse company suggestion = %+v", got)
	}
	if got := ladder.suggestion(1, "entry"); got == nil || got.EvidencePosts != 5 || got.MinYears != 0 || got.MaxYears != 0 {
		t.Fatalf("entry suggestion = %+v", got)
	}
	if got := ladder.suggestion(2, "entry"); got != nil {
		t.Fatalf("sparse entry suggestion = %+v", got)
	}

	report := ladder.LeaveOneOut()
	if len(report) != 2 || report[0] != (CohortCalibration{Cohort: "entry", Stated: 5}) {
		t.Fatalf("entry leave-one-out = %+v", report)
	}
	wantMetrics := CohortCalibration{
		Cohort: "senior", Stated: 10,
		Company:         PredictionMetrics{Predicted: 6, Covered: 4, TotalWidth: 0},
		Global:          PredictionMetrics{Predicted: 10, Covered: 0, TotalWidth: 20},
		GlobalOnCompany: PredictionMetrics{Predicted: 6, Covered: 0, TotalWidth: 12},
	}
	if report[1] != wantMetrics {
		t.Fatalf("senior leave-one-out = %+v, want %+v", report[1], wantMetrics)
	}
}

func TestCompanyLadderNearestRank(t *testing.T) {
	ladder := NewCompanyLadder(time.Now())
	for company := 5; company <= 8; company++ {
		for years := range company {
			ladder.Observe(int64(company), "Principal Engineer", "full-time", years)
		}
	}
	for _, tc := range []struct{ n, low, high int }{{5, 1, 3}, {6, 1, 4}, {7, 1, 5}, {8, 1, 5}} {
		got := ladder.suggestion(int64(tc.n), "principal")
		if got == nil || got.MinYears != tc.low || got.MaxYears != tc.high {
			t.Errorf("n=%s: got %+v, want %d–%d", strconv.Itoa(tc.n), got, tc.low, tc.high)
		}
	}
}
