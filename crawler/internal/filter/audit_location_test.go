package filter

import (
	"maps"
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
	counts := map[string]int{}
	for i, row := range rows {
		fields := strings.Split(row, "\t")
		country, text, label := fields[0], fields[1], fields[2]
		counts[label]++
		want := label == "keep" || label == "company"
		got := Decide([]Loc{{Text: text, Country: country}}, label == "company")
		if got.Keep != want {
			t.Errorf("row %d %q (%s): %+v", i+1, text, label, got)
		}
	}
	wantCounts := map[string]int{"keep": 457, "company": 1, "TN": 121, "UT": 83, "CT": 32, "TS": 14, "BR": 2, "foreign": 12}
	if !maps.Equal(counts, wantCounts) {
		t.Fatalf("audit labels = %v", counts)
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

func TestIndustrialTowns(t *testing.T) {
	for _, text := range []string{
		"Hosur, TN", "Sriperumbudur, TN", "Vellore, TN", "Manesar, HR",
		"Chakan, MH", "Dharwad, KA", "Pune, MH", "Kolkata, WB",
		"Oragadam", "Sanand", "Ranjangaon", "Bawal", "Neemrana", "Hubballi",
		"Hubli", "Belagavi", "Belgaum", "Tiruchirappalli", "Trichy", "Tirupati",
		"Sri City", "Dahej", "Halol", "Pithampur", "Aurangabad", "Kakkanad",
		"Bommasandra", "Attibele", "Siruseri", "Sholinganallur", "Thoraipakkam",
	} {
		got := Decide([]Loc{{Text: text}}, false)
		if !got.Keep || len(got.Cities) == 0 || !containsStr(got.CountryCodes, "IN") {
			t.Errorf("missing Indian town %q: %+v", text, got)
		}
	}
}
