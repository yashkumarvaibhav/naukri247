package extract

import (
	"encoding/csv"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type extractionScore struct{ correct, extra, missed int }

func (s *extractionScore) compare(want, got []string) {
	for _, term := range want {
		if slices.Contains(got, term) {
			s.correct++
		} else {
			s.missed++
		}
	}
	for _, term := range got {
		if !slices.Contains(want, term) {
			s.extra++
		}
	}
}

func (s extractionScore) report(t *testing.T, field string, snippets int, floor float64) {
	t.Helper()
	precision := float64(s.correct) / float64(max(1, s.correct+s.extra))
	recall := float64(s.correct) / float64(max(1, s.correct+s.missed))
	t.Logf("%s snippets=%d precision=%.4f recall=%.4f tp=%d fp=%d fn=%d",
		field, snippets, precision, recall, s.correct, s.extra, s.missed)
	if precision < floor {
		t.Errorf("%s precision %.4f below %.2f", field, precision, floor)
	}
}

func coverageRows(t *testing.T, name string) [][]string {
	t.Helper()
	file, err := os.Open("testdata/" + name) // #nosec G304 -- fixture filenames are static below.
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows[1:]
}

func TestArchivedCoverage(t *testing.T) {
	years := coverageRows(t, "archived-experience.csv")
	if len(years) < 200 {
		t.Fatalf("only %d archived experience snippets", len(years))
	}
	var yearScore extractionScore
	for _, row := range years {
		got := ExtractCoverage(row[2], row[3], "")
		prediction := numericPrediction(got)
		want := []string{row[4] + ":" + row[5]}
		yearScore.compare(want, prediction)
		if !slices.Equal(want, prediction) {
			t.Logf("job=%s %q expected=%v got=%v", row[0], row[3], want, prediction)
		}
	}
	yearScore.report(t, "years", len(years), .90)

	skills := coverageRows(t, "archived-skills.csv")
	var skillScore, mixedYears extractionScore
	headings := map[string]string{
		"required": "Requirements", "preferred": "Preferred qualifications", "responsibilities": "Responsibilities",
	}
	for _, row := range skills {
		got := ExtractCoverage("", headings[row[3]]+"\n"+row[4], "")
		req, pref := skillLabels(row[5]), skillLabels(row[6])
		prediction, wantYears := numericPrediction(got), skillLabels(row[7])
		mixedYears.compare(wantYears, prediction)
		if !slices.Equal(wantYears, prediction) {
			t.Logf("archive=%s.%s %q years=%v/%v", row[0], row[1], row[4], prediction, wantYears)
		}
		gotReq := got.required
		if got.requiredSource == "duties" {
			gotReq = nil
		}
		skillScore.compare(req, gotReq)
		skillScore.compare(pref, got.preferred)
		if !slices.Equal(req, gotReq) || !slices.Equal(pref, got.preferred) {
			t.Logf("archive=%s.%s %q required=%v/%v preferred=%v/%v",
				row[0], row[1], row[4], gotReq, req, got.preferred, pref)
		}
	}
	skillScore.report(t, "skills", len(skills), .85)
	mixedYears.report(t, "mixed_years", len(skills), .90)
}

func numericPrediction(got Coverage) []string {
	if !got.Exp.Known || got.EarlyCareerCue != "" {
		return nil
	}
	lo, hi := got.YearBounds()
	return []string{fmt.Sprintf("%s:%s", bound(lo), bound(hi))}
}

func bound(n *int16) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(int(*n))
}

func skillLabels(value string) []string {
	if value == "" {
		return nil
	}
	out := strings.Split(value, "|")
	slices.Sort(out)
	return out
}

func TestCoverageExperienceProvenance(t *testing.T) {
	for _, tc := range []struct {
		title, text, cue, years, suggestion string
	}{
		{text: "Who can apply: Freshers can apply.", cue: "freshers", years: "0:1"},
		{text: "This is a new grad role.", cue: "new grad", years: "0:1"},
		{text: "Entry-level position.", cue: "entry-level", years: "0:1"},
		{text: "This role is an internship for six months.", cue: "internship", years: "0:1"},
		{text: "No prior experience is required.", cue: "no prior experience is required", years: "0:1"},
		{text: "Minimum of three years of software development experience.", years: "3:"},
		{text: "3+ years of professional experience.\nPreferred: 5 years of Python experience.", years: "3:"},
		{text: "Requirements: 5+ years of experience. 3 years of experience with Python.", years: "5:"},
		{text: "Up to 1 year of experience.", years: ":1"},
		{text: "We celebrated 10 years of service. This is a 2-year contract."},
		{text: "This role mentors new grads.", title: "Senior Software Engineer"},
		{text: "Freshers can apply. No freshers are considered."},
		{text: "Freshers cannot apply."},
		{text: "Freshers can apply. 2+ years of experience.", years: "2:"},
		{title: "Senior Software Engineer", text: "Requirements: 2-4 years of experience. 5+ years of relevant experience."},
		{title: "Senior Software Engineer", text: "Freshers can apply."},
		{title: "Senior Software Engineer (L4)", suggestion: "senior"},
		{title: "Technical Lead", suggestion: "lead/staff"},
		{title: "Senior / Junior Software Engineer"},
		{title: "Senior/Staff/Principal Engineer"},
		{title: "SDE II"},
		{title: "Software Engineer L4"},
		{title: "Software Engineer Intern"},
	} {
		got := ExtractCoverage(tc.title, tc.text, "unknown")
		facts := got.details()
		years := ""
		if got.Exp.Known {
			lo, hi := got.YearBounds()
			years = bound(lo) + ":" + bound(hi)
		}
		suggestion := ""
		if got.Suggested != nil {
			suggestion = got.Suggested.Cohort
		}
		if years != tc.years || got.EarlyCareerCue != tc.cue || suggestion != tc.suggestion ||
			facts.EmployerNumericExperience != (tc.years != "" && tc.cue == "") {
			t.Errorf("%q %q: years=%q cue=%q suggestion=%q numeric=%v", tc.title, tc.text, years, got.EarlyCareerCue, suggestion, facts.EmployerNumericExperience)
		}
	}
}

func TestTitleSkillDoesNotNarrowOverall(t *testing.T) {
	got := ExtractCoverage("Software Engineer | 4–8 years", "6+ years with Python.", "full-time")
	facts := got.details()
	if !got.Exp.Known || got.Exp.Min != 4 || got.Exp.Max != 8 || got.Exp.MaxNil || got.Suggested != nil ||
		got.Exp.Selected != "title" || got.Exp.DescBound.Present || got.ExpSource != "title" ||
		facts.ExpMin == nil || facts.ExpMin.Value != 4 || facts.ExpMax == nil || facts.ExpMax.Value != 8 ||
		!facts.EmployerNumericExperience {
		t.Fatalf("skill narrowed filter %+v source %s facts %+v %+v", got.Exp, got.ExpSource, facts.ExpMin, facts.ExpMax)
	}
	crossed := ExtractCoverage("Software Engineer | 4 to 8 Years", "6+ years of experience.", "full-time")
	if !crossed.Exp.Known || crossed.Exp.Min != 6 || crossed.Exp.Max != 8 || crossed.Exp.Selected != "intersection" || crossed.Suggested != nil {
		t.Fatalf("role intersection %+v", crossed.Exp)
	}
}

func TestTitleAndDescriptionProvenance(t *testing.T) {
	got := ExtractCoverage(
		"Software Engineer | 4 to 8 Years",
		"5+ years of experience in Software Development, 3+ years of experience in C++.",
		"full-time",
	)
	facts := got.details()
	if !got.Exp.Known || got.Exp.Min != 5 || got.Exp.Max != 8 || got.Suggested != nil ||
		!facts.EmployerNumericExperience || facts.ExperienceProvenance == nil ||
		facts.ExperienceProvenance.Selected != "intersection" ||
		facts.ExperienceProvenance.Title == nil || facts.ExperienceProvenance.Title.MinYears != 4 ||
		facts.ExperienceProvenance.Title.MaxYears == nil || *facts.ExperienceProvenance.Title.MaxYears != 8 ||
		facts.ExperienceProvenance.Description == nil || facts.ExperienceProvenance.Description.MinYears != 5 ||
		facts.ExperienceProvenance.Description.MaxYears != nil {
		t.Fatalf("provenance exp %+v fact %+v", got.Exp, facts.ExperienceProvenance)
	}
	titleOnly := ExtractCoverage("ASIC Design Verification Engineer - 5 years to 13Years", "", "full-time")
	titleFacts := titleOnly.details()
	if titleOnly.ExpSource != "title" || !titleFacts.EmployerNumericExperience ||
		titleFacts.ExpMin == nil || titleFacts.ExpMin.Value != 5 || titleFacts.ExpMin.Source != "title" ||
		titleFacts.ExpMax == nil || titleFacts.ExpMax.Value != 13 {
		t.Fatalf("title evidence %+v source %s facts %+v %+v", titleOnly.Exp, titleOnly.ExpSource, titleFacts.ExpMin, titleFacts.ExpMax)
	}
}

func TestCoverageSeparatesSkillEvidence(t *testing.T) {
	text := `About us
We use Redis and we go through Python reports.
Responsibilities
Operate Jenkins. Mentor interns.
Technical skills: Proficient in C/C++, R, Go, Swift and Rust.
Experience with Java and Spring. Excellent ability to excel in a spring release.
Nice to have: Advanced Excel, Kubernetes and Python.
Python is required.
No prior Rust experience is required.
Benefits
Free GitHub Copilot courses.`
	got := ExtractCoverage("", text, "")
	req := skillLabels("C|C++|Go|Java|Python|R|Rust|Spring|Swift")
	pref := skillLabels("Kubernetes|Microsoft Excel")
	if !slices.Equal(req, got.required) || !slices.Equal(pref, got.preferred) {
		t.Fatalf("required=%v want %v preferred=%v want %v", got.required, req, got.preferred, pref)
	}
	got = ExtractCoverage("", "Hands-on experience with SQL and Java. Java and Docker are preferred.", "")
	if !slices.Equal(got.required, []string{"Java", "SQL"}) || !slices.Equal(got.preferred, []string{"Docker"}) {
		t.Fatalf("required=%v preferred=%v", got.required, got.preferred)
	}
}

func TestCoverageSkillListsAndProse(t *testing.T) {
	got := ExtractCoverage("", "Skills: C#/.NET/Angular, Selenium/Robot Framework, Verilog/System Verilog.", "")
	want := skillLabels(".NET|Angular|C#|Robot Framework|Selenium|SystemVerilog|Verilog")
	if !slices.Equal(want, got.required) {
		t.Fatalf("slash-separated skills %v, want %v", got.required, want)
	}
	got = ExtractCoverage("", "Requirements: Work with diverse teams and build a solid foundation.\nPreferred: Microsoft Teams.", "")
	if len(got.required) != 0 || !slices.Equal(got.preferred, []string{"Teams"}) {
		t.Fatalf("required=%v preferred=%v", got.required, got.preferred)
	}
}

func TestRegistryOnlyChangesSkills(t *testing.T) {
	if Version != 10 {
		t.Fatalf("extraction version %d", Version)
	}
	for _, text := range []string{
		"Minimum 5 years of experience.", "Freshers can apply.",
		"0-1 year of experience.", "8+ years of experience. Preferred: 10 years.",
	} {
		before := ExtractCoverage("Engineer", text, "full-time")
		after := ExtractCoverage("Engineer", text+"\nTechnical skills: Power BI, SAP, EKS/GKE, Tableau.", "full-time")
		if !slices.Contains(after.required, "Power BI") ||
			!slices.Equal(numericPrediction(before), numericPrediction(after)) ||
			before.Fresher != after.Fresher || before.Seniority != after.Seniority ||
			before.SeniorityConfidence != after.SeniorityConfidence {
			t.Errorf("unexpected coverage for %q: before=%+v after=%+v", text, before, after)
		}
	}
}
