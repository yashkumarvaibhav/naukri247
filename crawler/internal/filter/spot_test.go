package filter

import "testing"

func TestSpotRelevance(t *testing.T) {
	type sample struct{ Title, Department, Description, Label string }
	rows := readJSONL[sample](t, "testdata/spot.jsonl")
	if len(rows) != 336 {
		t.Fatalf("samples=%d", len(rows))
	}
	for _, r := range rows {
		d := ClassifyWithBoilerplate(r.Title, r.Department, r.Description, nil)
		switch r.Label {
		case "borderline":
			t.Logf("%q keep=%t unsure=%t reason=%s", r.Title, d.Keep, d.Unsure, d.Reason)
		case "keep", "foreign", "non_tech", "non_tech_foreign":
			if d.Keep != (r.Label == "keep") {
				t.Errorf("%s %q keep=%t reason=%s", r.Label, r.Title, d.Keep, d.Reason)
			}
		default:
			t.Fatalf("unknown label %q", r.Label)
		}
	}
}
