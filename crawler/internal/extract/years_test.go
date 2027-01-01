package extract

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestYearsReading(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"At least 9 years of IT industry experience preferably in commerce. 3-4 years as a systems analyst or similar role. Experience: 7-9 years", "9:9"},
		{"3-4 years as a systems analyst or similar role", "3:4"},
		{"8+ years overall. 3-4 years of overall experience", "conflict"},
		{"8+ years overall. 3-4 years of experience", "conflict"},
		{"Experience: 10+ years overall experience preferred", ":"},
		{"Preferred tools: Rust and Go\nExperience Level: 5-8 years", "5:8"},
		{"Experience: 3+ years. Preferred Qualifications: 6-9 years of experience", "3:"},
		{"Experience: 6+ years of industry experience preferably in finance", "6:"},
		{"Experience: 3 years with Python preferred", "3:3"},
		{"Experience\n7+ years (5 with an advanced degree)", "7:"},
		{"Experience\n7 years of service", ":"},
		{"Experience\n7 years warranty", ":"},
		{"Experience\n7 years (contract)", ":"},
		{"2-4 years (junior) or 6+ years (senior)", "2:4"},
		{"6+ years (senior) or 2-4 years (junior)", "2:4"},
		{"2-4 years (junior) or 6+ years (senior). 3+ years overall", "3:4"},
		{"Experience: 6+ years to 10 years", "6:10"},
		{"Experience: 6 yrs+ to 10 yrs", "6:10"},
		{"Min Exp: 4 years\nNew opening\nMax Exp: 8 years", "4:"},
		{"Min Exp: 4 years\nMax Exp: 8 months", "4:"},
		{"Min Exp: 8 years\nMax Exp: 6 years", "conflict"},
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

func TestTitleKeepsIndependentRoleEvidence(t *testing.T) {
	const title = "Developer 3-12 years"
	for _, tc := range []struct{ body, want string }{
		{"Experience: 4-10 years. 7+ years with Java", "4:10"},
		{"Experience: 5-9 years. 6+ years leading teams", "5:9"},
		{"7+ years with Java", "3:12"},
		{"Preferred qualifications: 8-10 years of experience", "3:12"},
		{"Experience: 4-8 years. Experience: 10-12 years", "conflict"},
	} {
		r := Run(Input{Title: title, Text: tc.body})
		lo, hi := r.YearBounds()
		got := bound(lo) + ":" + bound(hi)
		if r.Exp.Conflict {
			got = "conflict"
		}
		if got != tc.want || len(r.requirements) == 0 {
			t.Errorf("%s got %s want %s", tc.body, got, tc.want)
		}
		stored, err := ExtractStoredCoverage(title, tc.body, r.JobType, r.DetailsJSON)
		if err != nil || !reflect.DeepEqual(stored, r.Coverage) {
			t.Error("stored title mismatch")
		}
	}
}

func TestLimitUnits(t *testing.T) {
	for _, tc := range []struct {
		body     string
		min, max int
		open     bool
	}{
		{"Min Exp: 15 months\nMax Exp: 22 months", 15, 22, false},
		{"Min Exp: 15 months\nMax Exp: 3 years", 15, 0, true},
		{"Min Exp: 15 months", 15, 0, true},
		{"Experience: 15 months", 15, 15, false},
	} {
		r := Run(Input{Title: "Engineer", Text: tc.body})
		e := r.Exp
		if !e.MonthsKnown || e.MonthsMin != tc.min || e.MonthsMinOnly != tc.open || !tc.open && e.MonthsMax != tc.max {
			t.Errorf("%q %+v", tc.body, e)
		}
		checkYearsStored(t, r, tc.body)
	}
}

// Repeated fields and role-prefixed abbreviated labels retain the
// pre-v10 reading. No attempt to infer which opening the reader wants.
func TestYearsAudit(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"Min-Max Experience: 3–8 years\n2+ years with Go", "3:8"},
		{"Min–Max Experience: 4-7 years", "4:7"},
		{"Experience4-9 years total\n2+ years with Go", "4:9"},
		{"Experience3–6 years total", "3:6"},
		{"CodeExperience4-9 years total\n2+ years with Go", "2:"},
		{"REF_Experience4-9 years total", ":"},
		{"RefA4-9 years total", ":"},
		{"Max Exp: 8 years", ":8"},
		{"Maximum experience: 6 years", ":6"},
		{"Minimum Experience: 6 years", "6:"},
		{"Editor: Min Exp: 2 years\nProducer: Max Exp: 9 years", "9:9"},
		{"Designer: Min Exp: 4 years\nWriter: Max Exp: 5 years", "5:5"},
		{"Experience: 6-12 years\nOther opening\nExperience (years): 4-8 years", "6:12"},
		{"Experience: 8+ years\nOther opening\nExperience (years): 4-6 years", "8:"},
		{"Experience (years): 4-8 years\nExperience: 6-12 years", "6:12"},
		{"Experience (years): 4-8 years\nExperience (years): 6-9 years", ":"},
		{"Our 11 years of experience shape our work", ":"},
		{"Our 12 years of expertise support our clients. 3+ years of experience required", "3:"},
		{"Required: 4 years undergraduate course", ":"},
		{"Required: 3 years of undergraduate study", ":"},
		{"Required: 2 years of full-time education", ":"},
		{"Our ideal candidate has 6 years of experience", "6:6"},
		{"Our applicants need 4 years of experience", "4:4"},
		{"Our team requires applicants with 5+ years of experience", "5:"},
		{"Experience Level 5+ years of data modelling experience preferred", ":"},
		{"Experience Level 6 years of systems engineering experience is preferred", ":"},
		{"Preferred Qualifications\nExperience Level 8+ years of experience", ":"},
		{"Preferred Qualifications\nQualification & Years of Experience\n3 to 6 years of relevant experience", "3:6"},
		{"Benefits\nQualifications and Years of Experience:\n4-7 years of experience", "4:7"},
		{"Preferred location: Pune\nExperience: 2–5 years", "2:5"},
		{"Experience Level 5+ years of experience in SQL preferred", "5:"},
		{"Experience: 3-8 years (preferred)", "3:8"},
		{"Preferred Qualifications\n4 years of experience", ":"},
		{"Nice to have: 8 years of experience", ":"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			r := Run(Input{Title: "Engineer", Text: tc.body})
			checkYearsStored(t, r, tc.body)
			lo, hi := r.YearBounds()
			if got := bound(lo) + ":" + bound(hi); got != tc.want || r.Exp.Conflict {
				t.Errorf("got %s conflict %t want %s", got, r.Exp.Conflict, tc.want)
			}
			selected := 0
			for _, s := range r.requirements {
				if s.Selected {
					selected++
					if !s.Required {
						t.Error("optional winner")
					}
				}
				if !strings.Contains(tc.body, s.Quote) {
					t.Errorf("quote %q", s.Quote)
				}
			}
			if selected > 1 || (selected == 1) != r.Exp.Known {
				t.Errorf("selection count %d", selected)
			}
		})
	}
}
