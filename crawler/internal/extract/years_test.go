package extract

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestYearsReading(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"Seeking a systems architect (7+ YOE)", "7:"},
		{"Experience (years) : 4+ years", "4:"},
		{"Experience (years)\n3-9", "3:9"},
		{"Experience (years):\n6+", "6:"},
		{"• 4–5\nyears of relevant experience", "4:5"},
		{"Product version 7.2", ":"}, {"Experience (years)\nRelease 8", ":"},
		{"Experience (years)\n4.2", ":"}, {"Notice period: 7 years", ":"},
		{"Experience (years)\n30 days", ":"}, {"Reference 7", ":"},
		{"Preferred Qualifications\nExperience Criteria:\n4+ years of experience", "4:"},
		{"Benefits\nExperience & Education\n3–7 years of experience", "3:7"},
		{"Preferred certifications:\nExperience Level 6-8 years", "6:8"},
		{"Preferred location:\nDelhi\n7+ years of experience", "7:"},
		{"Preferred skills in Rust and Go\n8 to 15 years of experience required", "8:15"},
		{"Benefits\nQualifications & Requirements:\n12-18 yrs of experience", "12:18"},
		{"Preferred Qualifications\n5 years of experience", ":"},
		{"Nice to have: 7+ years of experience", ":"},
		{"Experience: 5 years preferred", ":"},
		{"Experience: 4-6 years would be preferable", ":"},
		{"Experience: 3-7 years (preferred)", "3:7"},
		{"Desired Experience\n5+ years of experience", "5:"},
		{"Required Skills\nRust\nDesired Experience\n5+ years of experience", ":"},
		{"Min Exp: 4 years\nMax Exp: 9 years", "4:9"},
		{"Min Exp: 3 years", "3:"}, {"Max Exp: 6 years", ":6"},
		{"Experience: 3 years", "3:3"},
		{"Experience required3-7 years of development experience", "3:7"},
		{"SKUrequired3-7 years of experience", ":"},
		{"Code A12-6 years of experience", ":"},
		{"Experience required3.5 years", ":"},
		{"Experience: 6 years+ to 11 years", "6:11"},
		{"Experience: 26 years+ to 32 years", ":"},
		{"Experience: 7-10 years. Experience: 5-8 years", "7:8"},
		{"Experience: 5-8 years. 8+ years of experience", "8:8"},
		{"Experience: 5-8 years. 10+ years of experience", "conflict"},
		{"10+ years overall. 3-5 years leading teams", "10:"},
		{"7+ years overall. 2-4 years of experience with SQL", "7:"},
		{"6+ years (senior) or 2-4 years (junior) of experience", "2:4"},
		{"Bachelor's with 7-9 years of experience or Post Graduate Degree with 6-8 years of experience", "7:9"},
		{"6+ years overall. Bachelor's with 4+ years of experience or Master's with 2+ years of experience", "6:"},
		{"Our company has 19 years of expertise. We need 4 years of experience", "4:4"},
		{"Benefits aside, our firm has 18 years of expertise", ":"},
		{"With 12 years of expertise, our organization delivers products", ":"},
		{"Our ideal candidate has 7 years of experience", "7:7"},
		{"Our ideal candidate has over 7 years of expertise", "7:"},
		{"Our team seeks candidates with 6+ years of experience", "6:"},
		{"Entry-level certifications are welcome", ":"},
		{"An entry level certification is preferred", ":"},
		{"Entry-level position", "0:1"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			r := Run(Input{Title: "Engineer", Text: tc.body})
			lo, hi := r.YearBounds()
			got := bound(lo) + ":" + bound(hi)
			if r.Exp.Conflict {
				got = "conflict"
			}
			if got != tc.want {
				t.Errorf("got %s want %s", got, tc.want)
			}
			selected := 0
			for _, item := range r.requirements {
				if item.Selected {
					selected++
					if !item.Required {
						t.Error("selected preference")
					}
				}
				if !strings.Contains(strings.Join(strings.Fields(tc.body), " "), strings.Join(strings.Fields(item.Quote), " ")) {
					t.Errorf("changed quote %q", item.Quote)
				}
			}
			if (r.Exp.Known && r.EarlyCareerCue == "") != (selected == 1) {
				t.Errorf("selected %d", selected)
			}
			checkYearsStored(t, r, tc.body)
		})
	}
}

func checkYearsStored(t *testing.T, r Result, body string) {
	t.Helper()
	stored, err := ExtractStoredCoverage("Engineer", body, r.JobType, r.DetailsJSON)
	if err != nil || !reflect.DeepEqual(stored, r.Coverage) {
		t.Fatalf("stored mismatch %v", err)
	}
}

func TestYearsFieldParity(t *testing.T) {
	const body = "Experience: 6-8 years. Required skills: Python and SQL."
	for _, tc := range []struct{ raw, want string }{
		{"5-30", "5:30/api"}, {"12-14", "12:14/api"}, {"2+", "2:/api"}, {"25+", "6:8/rules"}, {"unknown", "6:8/rules"}, {"", "6:8/rules"},
	} {
		r := Run(Input{Title: "Engineer", Text: body, Experience: tc.raw})
		lo, hi := r.YearBounds()
		if got := fmt.Sprintf("%s:%s/%s", bound(lo), bound(hi), r.ExpSource); got != tc.want {
			t.Errorf("%s got %s", tc.raw, got)
		}
		checkYearsStored(t, r, body)
	}
}
