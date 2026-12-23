package parse

import "testing"

func TestScopedRequirements(t *testing.T) {
	for _, tc := range []struct {
		text     string
		min, max int
		conflict bool
	}{
		{"Experience: 2–7 years and 5–9 years", 5, 7, false},
		{"2–5 and 6–9 years of experience", -1, -1, true},
		{"Experience: 7+ years. 3–4 years of experience with Python.", 7, -1, false},
		{"1+ year of SQL or 4+ years of Java. 3+ years of experience.", 3, -1, false},
		{"4+ years of Java or Python and 2+ years of SQL", 4, -1, false},
		{"4+ years of experience with a bachelor's degree or 2+ years of experience with a master's degree", 4, -1, false},
		{"6+ years with a master's degree or 3+ years with a doctorate", 3, -1, false},
		{"5+ years of experience is nice to have.", -1, -1, false},
		{"3 years of notice period. 1 year of contract. 2 years of bond.", -1, -1, false},
		{"Our company has 12 years of expertise in engineering. 4 years as a developer.", 4, 4, false},
		{"Up to 3 years of experience with Java", -1, 3, false},
		{"Minimum Experience: 10.0 years. Maximum Experience: 20.0 years", 10, 20, false},
		{"Preferred qualifications: 7+ years in SQL. MUST HAVES: 2+ years in Go", 2, -1, false},
		{"Preferred experience: 3+ years of SQL. Requirements and preferred experience: 6+ years of data engineering", 6, -1, false},
		{"5+ years of combined experience in software and operations", 5, -1, false},
		{"The founding team has over 15 years of combined security experience.", -1, -1, false},
		{"The company is 10 years old. Our founders bring 50 years of combined experience.", -1, -1, false},
	} {
		e, items := ReadExperience("", tc.text)
		lo, hi, selected := -1, -1, 0
		if e.Known && !e.MaxOnly {
			lo = e.Min
		}
		if e.Known && !e.MaxNil {
			hi = e.Max
		}
		for _, item := range items {
			if item.Selected {
				selected++
				if !item.Required {
					t.Errorf("preferred winner: %+v", item)
				}
			}
		}
		if lo != tc.min || hi != tc.max || e.Conflict != tc.conflict || e.Known != (selected == 1) {
			t.Errorf("%q got %+v items=%+v", tc.text, e, items)
		}
	}
}
