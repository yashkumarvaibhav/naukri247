package extract

import (
	"slices"
	"strings"
	"testing"
)

// TestAuditHoldoutYears scores the employer statement's exact filter bounds.
// An incorrect prediction on a positive row is both an extra and a miss.
func TestAuditHoldoutYears(t *testing.T) {
	t.Run("Context", scoreExperienceContexts)
	sample := coverageRows(t, "old-years-sample.csv")
	labels := coverageRows(t, "old-years-labels.csv")
	if len(sample) != 80 || len(labels) != len(sample) {
		t.Fatalf("sample rows=%d label rows=%d", len(sample), len(labels))
	}
	var score extractionScore
	for i, row := range sample {
		label := labels[i]
		if row[0] != label[0] || (label[1] == "" && label[2] == "") != (label[3] != "") {
			t.Fatalf("invalid label for sample row %d, job %s", i+1, row[0])
		}
		var want []string
		if label[3] == "" {
			want = []string{label[1] + ":" + label[2]}
		}
		got := ExtractCoverage(row[1], strings.ReplaceAll(row[6], " ||| ", "\n"), "")
		prediction := numericPrediction(got)
		score.compare(want, prediction)
		if !slices.Equal(want, prediction) {
			t.Logf("job=%s expected=%v got=%v none_reason=%q", row[0], want, prediction, label[3])
		}
	}
	score.report(t, "audit_years", len(sample), .95)
	if score.correct*100 < 90*(score.correct+score.missed) {
		t.Errorf("audit years recall below 90%%")
	}
}

// TestAuditHoldoutSkills scores canonical name and required/preferred band.
func TestAuditHoldoutSkills(t *testing.T) {
	t.Run("DutiesDev", scoreDutiesDev)
	t.Run("CompanyLines", scoreCompanyLines)
	t.Run("ReviewedClauses", scoreRepeated)
	rows := coverageRows(t, "heldout-skills.csv")
	if len(rows) < 100 {
		t.Fatalf("only %d held-out skill excerpts", len(rows))
	}
	headings := map[string]string{
		"required": "Requirements", "preferred": "Preferred qualifications",
		"responsibilities": "Responsibilities", "other": "",
	}
	var score, direct extractionScore
	for _, row := range rows {
		heading, ok := headings[row[3]]
		if !ok {
			t.Fatalf("unknown section %q in %s.%s", row[3], row[0], row[1])
		}
		got := ExtractCoverage("", heading+"\n"+row[4], "")
		req, pref := skillLabels(row[5]), skillLabels(row[6])
		score.compare(req, got.required)
		score.compare(pref, got.preferred)
		// Keep the published-list metric above. These older labels have
		// no duty band, so report direct qualifications separately too.
		explicit := got.required
		if got.requiredSource == "duties" {
			t.Logf("audit duty fallback %s.%s %v", row[0], row[1], explicit)
			explicit = nil
		}
		direct.compare(req, explicit)
		direct.compare(pref, got.preferred)
	}
	score.report(t, "audit_skills", len(rows), 0)
	direct.report(t, "audit_direct_skills", len(rows), 0)
}

func TestFullDescriptionExperienceContext(t *testing.T) {
	for _, tc := range []struct {
		text string
		want string
	}{
		{"Responsibilities\nThe position requires 8+ years of relevant experience building APIs.", "8:"},
		{"The role requires at least 7 yrs of data analytics.", "7:"},
		{"Experience: 10 Years + relevant experience", "10:"},
		{"Min. 7 yrs of relevant experience.", "7:"},
		{"Candidates should have 3–4 years of hands-on expertise in cloud networks.", "3:4"},
		{"Qualifications: 3 - 4 years of relevant experience.", "3:4"},
		{"The Preferred - You Might Also Have: 3-4 years of relevant experience.", ""},
		{"Qualifications: 2+ years' experience in operations.", "2:"},
		{"Must have five or more years of professional experience working with supply chains.", "5:"},
		{"What you'll do:\nWrite code. You should bring 2–4 years of relevant experience.", "2:4"},
		{"Help us scale for years to come. Our company has 25 years of experience in retail.", ""},
		{"Benefits: 3 years of paid leave. Preferred Qualifications • 5+ years of Python experience.", ""},
		{"We offer extended parental leave after 2 years of service. We were founded 20 years ago.", ""},
		{"Preferred Qualifications • 7+ years of software experience. Required Qualifications • 3–5 years of engineering experience.", "3:5"},
		{"At least 4 years of experience, preferably in financial services.", "4:"},
		{"Minimum 8 years of experience in software development. Minimum 3 years of experience with Python.", "8:"},
		{"Bachelor’s degree and 6+ years of experience OR Master’s degree and 4+ years of experience.", "6:"},
		{"Bachelor of Science and 6+ years of experience or Master of Science and 4+ years of experience.", "6:"},
		{"Requirements: 4–5 years of relevant experience. Minimum Qualifications: Doctorate degree and 0 years of experience; Master's degree and 3 years of experience.", "4:5"},
		{"Master’s degree and 4+ years of experience OR\nBachelor’s degree and 6+ years of experience.", "6:"},
		{"Candidates need 6–9 years of total experience, including 3+ years in Go.", "6:9"},
		{"Requirements: 4–6 years of experience. A minimum of 12 years of experience.", ""},
	} {
		got := numericPrediction(ExtractCoverage("", tc.text, ""))
		var want []string
		if tc.want != "" {
			want = []string{tc.want}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q got %v want %v", tc.text, got, want)
		}
	}
}

func TestAuditFresher(t *testing.T) {
	rows := coverageRows(t, "heldout-fresher.csv")
	var score extractionScore
	positives := 0
	for _, row := range rows {
		if (row[5] != "1" && row[5] != "0") || row[6] == "" {
			t.Fatalf("invalid fresher label for %s/%s", row[0], row[1])
		}
		var want, prediction []string
		if row[5] == "1" {
			want = []string{"fresher"}
			positives++
		}
		got := Run(Input{Title: row[3], Text: row[4]})
		if got.Fresher {
			prediction = []string{"fresher"}
		}
		score.compare(want, prediction)
		if got.Fresher != (row[5] == "1") {
			t.Logf("fresher source=%s id=%s title=%q want=%s got=%t reason=%s",
				row[0], row[1], row[3], row[5], got.Fresher, row[6])
		}
	}
	if len(rows) < 100 || positives < 30 {
		t.Fatalf("fresher sample has %d rows and %d positives", len(rows), positives)
	}
	score.report(t, "audit_fresher", len(rows), .95)
}
