package filter

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// Public title sample, preserving input order. No employer is used.
// Columns: prior/new promotion or neither, openings, department, title.
func TestMissingTitleSample(t *testing.T) {
	data, err := os.ReadFile("testdata/title_only.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(rows) != 544 {
		t.Fatalf("rows %d", len(rows))
	}
	var total, added, openings, extra int
	for i, line := range rows {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			t.Fatalf("row %d", i+1)
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		got := ClassifyWithBoilerplate(parts[3], parts[2], "", nil)
		promoted := got.Keep && !got.Unsure && got.Reason == MissingTitleReason
		if promoted != (parts[0] != "-") {
			t.Errorf("row %d %q: expected %s, got %s", i+1, parts[3], parts[0], got.Reason)
		}
		if promoted {
			total++
			openings += n
			if parts[0] == "new" {
				added++
				extra += n
			}
		}
	}
	if total != 59 || added != 17 || openings != 109 || extra != 22 {
		t.Errorf("promotions %d (%d new), openings %d (%d new)", total, added, openings, extra)
	}
}
