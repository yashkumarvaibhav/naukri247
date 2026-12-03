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
	score.report(t, "audit_years", len(sample), 0)
}
