package extract

import (
	"slices"
	"strings"
	"testing"
)

// TestAuditHoldoutYears scores the employer statement's exact filter bounds.
// An incorrect prediction on a positive row is both an extra and a miss.
func TestAuditHoldoutYears(t *testing.T) {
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
		got := ExtractCoverage(row[1], strings.ReplaceAll(row[6], " ||| ", "\n"), "", nil)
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
	rows := coverageRows(t, "heldout-skills.csv")
	if len(rows) < 100 {
		t.Fatalf("only %d held-out skill excerpts", len(rows))
	}
	headings := map[string]string{
		"required": "Requirements", "preferred": "Preferred qualifications",
		"responsibilities": "Responsibilities", "other": "",
	}
	var score extractionScore
	for _, row := range rows {
		heading, ok := headings[row[3]]
		if !ok {
			t.Fatalf("unknown section %q in %s.%s", row[3], row[0], row[1])
		}
		got := ExtractCoverage("", heading+"\n"+row[4], "", nil)
		score.compare(skillLabels(row[5]), got.required)
		score.compare(skillLabels(row[6]), got.preferred)
	}
	score.report(t, "audit_skills", len(rows), 0)
}
