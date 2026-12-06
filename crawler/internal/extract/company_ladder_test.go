package extract

import (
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

func TestExecutiveCohortsNeedTheirOwnEvidence(t *testing.T) {
	ladder := NewCompanyLadder(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	for range 5 {
		ladder.Observe(1, "Director of Engineering", "full-time", 12)
	}
	for range 4 {
		ladder.Observe(1, "Vice President of Engineering", "full-time", 15)
	}
	for range 5 {
		ladder.Observe(2, "VP / Senior Principal Engineer", "full-time", 18)
	}
	for range 5 {
		ladder.Observe(2, "Lead Java Developer - Vice President", "full-time", 16)
	}
	for range 6 {
		ladder.Observe(3, "Assistant Vice President, Engineering", "full-time", 8)
	}
	for range 5 {
		ladder.Observe(4, "Head of Security Operations", "full-time", 10)
	}
	director := ladder.suggestion(1, "director")
	if director == nil || director.Cohort != "director" || director.EvidencePosts != 5 ||
		director.EvidenceEmployers != 1 || director.Label != SuggestedExperienceLabel ||
		director.MinYears != 12 || director.MaxYears != 12 {
		t.Fatalf("director band %+v", director)
	}
	if got := ladder.suggestion(1, "vp"); got != nil {
		t.Fatalf("four VP posts produced %+v", got)
	}
	if got := ladder.suggestion(2, "vp"); got != nil {
		t.Fatalf("mixed technical titles produced a VP band %+v", got)
	}
	avp := ladder.suggestion(3, "avp")
	if avp == nil || avp.Cohort != "avp" || avp.EvidencePosts != 6 || avp.Label != SuggestedExperienceLabel {
		t.Fatalf("avp band %+v", avp)
	}
	head := ladder.suggestion(4, "head")
	if head == nil || head.Cohort != "head" || head.EvidencePosts != 5 {
		t.Fatalf("head band %+v", head)
	}
	stated := map[string]int{}
	for _, row := range ladder.LeaveOneOut() {
		stated[row.Cohort] = row.Stated
	}
	if stated["director"] != 5 || stated["vp"] != 4 || stated["avp"] != 6 || stated["head"] != 5 || stated["principal"] != 0 {
		t.Fatalf("cohorts pooled or mixed titles were counted: %+v", stated)
	}
	for _, title := range []string{
		"VP / Senior Principal Engineer, Durable Execution Platform",
		"Lead Java Developer - Vice President",
		"Director of Engineering",
		"Head of Security Operations",
	} {
		got := ExtractCoverage(title, "Build and operate the platform.", "full-time")
		if got.Suggested != nil || got.Exp.Known {
			t.Fatalf("%q suggested %+v exp %+v", title, got.Suggested, got.Exp)
		}
	}
	statedYears := ExtractCoverage("Director of Engineering", "12+ years of work experience in this role.", "full-time")
	if !statedYears.Exp.Known || statedYears.Exp.Min != 12 || statedYears.Suggested != nil || !statedYears.details().EmployerNumericExperience {
		t.Fatalf("employer years lost precedence %+v suggestion %+v", statedYears.Exp, statedYears.Suggested)
	}
}

func TestExecutiveGradeAliases(t *testing.T) {
	for _, title := range []string{
		"Associate Vice President, Engineering",
		"Assistant Vice President, Engineering",
		"Assistant-Vice-President",
		"Associate-Vice-President, Technology",
		"AVP, Engineering",
		"AVP / Assistant Vice President",
		"Associate Vice President / AVP",
	} {
		if cohort, ok := estimateCohort(title, "full-time"); !ok || cohort != "avp" {
			t.Errorf("%q cohort %q ok %v", title, cohort, ok)
		}
		if rank, ok := titleSeniority(title, "full-time"); !ok || rank != "director+" {
			t.Errorf("%q display %q ok %v", title, rank, ok)
		}
	}
	for _, title := range []string{
		"Vice President of Engineering",
		"Senior Vice President",
		"Executive Vice President",
		"Senior-Vice-President",
		"Group Vice President",
		"SVP",
		"EVP",
		"VP / Vice President",
		"SVP / Senior Vice President",
	} {
		if cohort, ok := estimateCohort(title, "full-time"); !ok || cohort != "vp" {
			t.Errorf("%q cohort %q ok %v", title, cohort, ok)
		}
	}
	for _, title := range []string{"Senior Vice President", "Executive-Vice-President", "VP / Vice President"} {
		if rank, ok := titleSeniority(title, "full-time"); !ok || rank != "director+" {
			t.Errorf("%q display %q ok %v", title, rank, ok)
		}
	}
	for _, title := range []string{"SVP", "EVP"} {
		if _, ok := titleSeniority(title, "full-time"); ok {
			t.Errorf("%q changed display seniority", title)
		}
	}
	for _, title := range []string{
		"VP / Director",
		"VP / Director of Engineering",
		"AVP / VP",
		"Associate Vice President / Director",
		"Assistant Vice President / Vice President",
		"VP / Senior Principal Engineer",
		"Lead Java Developer - Vice President",
	} {
		if cohort, ok := estimateCohort(title, "full-time"); ok {
			t.Errorf("%q entered cohort %s", title, cohort)
		}
	}
	for _, title := range []string{"VP / Director", "AVP / VP", "VP / Senior Principal Engineer", "Lead Java Developer - Vice President"} {
		if rank, ok := titleSeniority(title, "unknown"); !ok || rank != "director+" {
			t.Errorf("%q display %q ok %v", title, rank, ok)
		}
	}
	if cohort, ok := estimateCohort("Associate Software Engineer", "full-time"); !ok || cohort != "entry" {
		t.Fatalf("associate engineer cohort %q ok %v", cohort, ok)
	}
	for _, cohort := range []string{"vp", "avp", "director", "head", "director+"} {
		if _, found := bandFor(cohort); found {
			t.Fatalf("%s gained a global band", cohort)
		}
	}

	ladder := NewCompanyLadder(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	for _, title := range []string{
		"AVP, Engineering",
		"Associate Vice President, Engineering",
		"Assistant-Vice-President",
		"AVP / Assistant Vice President",
		"Associate Vice President / AVP",
	} {
		ladder.Observe(1, title, "full-time", 8)
	}
	avp := ladder.suggestion(1, "avp")
	if avp == nil || avp.Cohort != "avp" || avp.EvidencePosts != 5 || avp.MinYears != 8 || avp.MaxYears != 8 ||
		avp.Label != SuggestedExperienceLabel {
		t.Fatalf("same-grade AVP aliases %+v", avp)
	}
	for range 5 {
		ladder.Observe(2, "VP / Director of Engineering", "full-time", 15)
		ladder.Observe(2, "AVP / VP", "full-time", 12)
		ladder.Observe(2, "VP / Senior Principal Engineer", "full-time", 18)
	}
	if got := ladder.suggestion(2, "vp"); got != nil {
		t.Fatalf("mixed grades produced %+v", got)
	}
	if got := ladder.suggestion(2, "avp"); got != nil || ladder.suggestion(2, "director") != nil {
		t.Fatalf("mixed grades produced avp %+v director %+v", got, ladder.suggestion(2, "director"))
	}
	for range 4 {
		ladder.Observe(3, "Executive Vice President", "full-time", 14)
	}
	if got := ladder.suggestion(3, "vp"); got != nil {
		t.Fatalf("four VP posts produced %+v", got)
	}
	ladder.Observe(3, "SVP / Senior Vice President", "full-time", 14)
	vp := ladder.suggestion(3, "vp")
	if vp == nil || vp.Cohort != "vp" || vp.EvidencePosts != 5 || vp.Label != SuggestedExperienceLabel {
		t.Fatalf("same-grade VP aliases %+v", vp)
	}
	stated := map[string]int{}
	for _, row := range ladder.LeaveOneOut() {
		stated[row.Cohort] = row.Stated
	}
	if stated["avp"] != 5 || stated["vp"] != 5 || stated["director"] != 0 || stated["principal"] != 0 {
		t.Fatalf("mixed grades were counted %+v", stated)
	}
	statedYears := ExtractCoverage("Associate Vice President, Engineering", "10+ years of work experience.", "full-time")
	if !statedYears.Exp.Known || statedYears.Exp.Min != 10 || statedYears.Suggested != nil ||
		statedYears.Seniority != "director+" || !statedYears.details().EmployerNumericExperience {
		t.Fatalf("employer years lost precedence %+v seniority %s", statedYears.Exp, statedYears.Seniority)
	}
	plain := ExtractCoverage("VP / Director of Engineering", "Build the platform.", "full-time")
	if plain.Suggested != nil || plain.Exp.Known || plain.Seniority != "director+" {
		t.Fatalf("mixed grade suggestion %+v seniority %s exp %+v", plain.Suggested, plain.Seniority, plain.Exp)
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
			t.Errorf("n=%d: got %+v, want %d–%d", tc.n, got, tc.low, tc.high)
		}
	}
}
