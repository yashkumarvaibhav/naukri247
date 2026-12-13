package filter

import (
	"os"
	"strings"
	"testing"
)

func TestAuditLocations(t *testing.T) {
	data, err := os.ReadFile("testdata/rawloc.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(rows) != 722 {
		t.Fatalf("audit rows = %d", len(rows))
	}
	for i, row := range rows {
		fields := strings.Split(row, "\t")
		country, text, label := fields[0], fields[1], fields[2]
		want := label == "keep" || label == "company"
		got := Decide([]Loc{{Text: text, Country: country}}, label == "company")
		if got.Keep != want {
			t.Errorf("row %d %q (%s): %+v", i+1, text, label, got)
		}
	}
}

func TestStateContext(t *testing.T) {
	for _, text := range []string{"Chennai, TN", "Bengaluru, KA", "Hyderabad, TS", "Noida, UP", "IN-KA", "Remote - India"} {
		if !Decide([]Loc{{Text: text}}, false).Keep {
			t.Errorf("lost %q", text)
		}
	}
	for _, text := range []string{"TN", "KA", "TS", "UT", "CT", "BU3-Budapest GTC White House Vaci ut 47"} {
		if Decide([]Loc{{Text: text}}, false).Keep || !Decide([]Loc{{Text: text, Country: "IN"}}, false).Keep {
			t.Errorf("wrong country precedence for %q", text)
		}
	}
	for _, text := range []string{"Nashville, TN", "Bloomfield, CT", "Salt Lake City, UT", "Chantilly, VA - TS/SCI clearance", "Franklin, TN or Remote", "Remote - TS/SCI clearance required", "KA", "TN"} {
		if Decide([]Loc{{Text: text}}, true).Keep {
			t.Errorf("employer fallback accepted %q", text)
		}
	}
}
