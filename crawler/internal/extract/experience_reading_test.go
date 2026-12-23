package extract

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

// One excerpt per development label, in file order. A colon separates
// inclusive bounds. Missing sides are unstated, ":" means no number.
// The optional fifth column asserts the written rule where a label is
// disputed or requires missing source fields. Score the original either way.
func scoreExperienceReading(t *testing.T) {
	data, err := os.ReadFile("testdata/experience-reading.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(rows) != 98 {
		t.Fatalf("got %d excerpts", len(rows))
	}
	type score struct{ correct, total int }
	scores := map[string]score{}
	var order []string
	correct := 0
	for i, line := range rows {
		f := strings.Split(line, "\t")
		if len(f) != 4 && len(f) != 5 {
			t.Fatalf("malformed row %d", i+1)
		}
		got := ExtractCoverage(f[2], strings.ReplaceAll(f[3], `\n`, "\n"), "")
		prediction := strings.Join(numericPrediction(got), "")
		if prediction == "" {
			prediction = ":"
		}
		count := scores[f[0]]
		if count.total == 0 {
			order = append(order, f[0])
		}
		count.total++
		if prediction == f[1] {
			count.correct++
			correct++
		} else {
			t.Logf("row=%d label=%s got=%s rule=%s", i+1, f[1], prediction, f[0])
		}
		scores[f[0]] = count
		want := f[1]
		if len(f) == 5 {
			want = f[4]
		}
		if prediction != want {
			t.Errorf("row=%d want=%s got=%s rule=%s", i+1, want, prediction, f[0])
		}
	}
	for _, rule := range order {
		c := scores[rule]
		t.Logf("experience %s %d/%d", rule, c.correct, c.total)
	}
	t.Logf("experience exact %d/%d", correct, len(rows))
}

func TestExperienceDecisions(t *testing.T) {
	for _, tc := range []struct {
		text, want    string
		veto, fresher bool
	}{
		{"8+ years overall and 2+ years of dbt", "8:", true, false},
		{"2+ years in Go. 7+ years of engineering.", "7:", true, false},
		{"Experience: 3–8 years. 5–10 years of experience.", "5:8", true, false},
		{"4+ years of Java or 1+ year of Python", "1:", false, true},
		{"Master's with 1 year or a PhD with 3 years", "1:1", false, true},
		{"BS + 1 year or MS + 2 years", "1:1", false, true},
		{"Preferred skills: 8 years of Python. MUST HAVES: 1+ year of Java", "1:", false, true},
		{"Nice to have (Go) Must Have 10+ years", "10:", true, false},
		{"Desired: 8 years of Java. Mandatory requirements: 3+ years of SQL", "3:", true, false},
		{"Required experience: 9 years and above", "9:", true, false},
		{"Preferred: 3+ years of Java", "", false, false},
		{"5+ years of Go desired", "", false, false},
		{"Our founders have 20 years of combined experience. Within 5 years of graduation.", "", false, false},
		{"Contract: 2 years. Bond: 3 years. Notice period: 6 months.", "", false, false},
	} {
		got := ExtractCoverage("Engineer", tc.text, "")
		if strings.Join(numericPrediction(got), "") != tc.want || got.Exp.HasTwoYearMinimum != tc.veto || got.Fresher != tc.fresher || got.Suggested != nil {
			t.Errorf("%q got %+v fresher=%t want %s veto=%t fresher=%t", tc.text, got.Exp, got.Fresher, tc.want, tc.veto, tc.fresher)
		}
	}
	for _, text := range []string{"3+ years as a data engineer", "2–5 years of experience. 6–9 years of experience."} {
		if c := ExtractCoverage("Senior Engineer", text, ""); c.Suggested != nil || c.Fresher || !c.Exp.Known && !c.Exp.Conflict {
			t.Errorf("%q %+v", text, c)
		}
	}
}

func TestExperienceRequirements(t *testing.T) {
	text := "Preferred skills: 2+ years of dbt. Required experience: 1 year of people management. " + strings.Repeat("6 months of experience with Java. ", 8) + "Bachelor's degree with 8+ years of experience " + strings.Repeat("語", 125)
	r := Run(Input{Title: "Engineer", Text: text})
	var doc struct {
		Items []struct {
			Min, Max                         *int
			Unit, Kind, Skill, Degree, Quote string
			Required, Selected               bool
		} `json:"experience_requirements"`
	}
	if err := json.Unmarshal(r.DetailsJSON, &doc); err != nil || len(doc.Items) != 8 {
		t.Fatalf("requirements %v %s", err, r.DetailsJSON)
	}
	selected := 0
	for _, item := range doc.Items {
		if item.Quote == "" || !strings.Contains(text, item.Quote) || utf8.RuneCountInString(item.Quote) > 120 {
			t.Errorf("quote %q", item.Quote)
		}
		if item.Selected {
			selected++
			if !item.Required || item.Kind != "degree" || item.Degree != "bachelor" || item.Min == nil || *item.Min != 8 || item.Max != nil || item.Unit != "years" {
				t.Errorf("winner %+v", item)
			}
		}
	}
	if selected != 1 || doc.Items[0].Required || doc.Items[0].Skill != "dbt" || doc.Items[1].Kind != "leadership" || doc.Items[2].Unit != "months" {
		t.Fatalf("evidence %+v", doc.Items)
	}
	if string(CanonicalDetails(r.DetailsJSON)) != string(r.DetailsJSON) {
		t.Fatal("lost evidence")
	}
	empty, err := ExtractCoverage("Engineer", "", "").CoverageDetails(r.DetailsJSON)
	if err != nil || strings.Contains(string(empty), "experience_requirements") {
		t.Errorf("stale evidence %v %s", err, empty)
	}
}

func TestStoredExperienceReading(t *testing.T) {
	for _, tc := range []struct {
		field, text, selected string
		fresher               bool
	}{
		{"5-7 Years", "1+ year of experience with Go", "5-7 Years", false},
		{"1 year 6 months", "2 years of experience with Java", "1 year 6 months", false},
		{"Fresher", "3 years of experience with Go", "", true},
		{"", "4+ years in Java or 1+ year in Go", "4+ years in Java or 1+ year in Go", true},
	} {
		r := Run(Input{Title: "Engineer", Experience: tc.field, Text: tc.text})
		c, err := ExtractStoredCoverage("Engineer", tc.text, r.JobType, r.DetailsJSON)
		if err != nil || c.Exp != r.Exp || c.Fresher != tc.fresher || c.Suggested != nil {
			t.Fatalf("replay %+v %v", c, err)
		}
		selected := 0
		for _, item := range c.details().ExperienceRequirements {
			if item.Selected {
				selected++
				if !item.Required || item.Quote != tc.selected {
					t.Errorf("unexpected selected statement %+v", item)
				}
			}
		}
		if tc.selected != "" && selected != 1 || tc.selected == "" && selected != 0 {
			t.Errorf("%s selected=%d", tc.field, selected)
		}
	}
}
