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

func TestApplicantScope(t *testing.T) {
	for _, text := range []string{
		"About us\nWith over 14 years of experience, we build applications.",
		"Our team delivers products with over 18 years of expertise.",
		"Learn from mentors with cumulative 20+ years of experience.",
		"We have won this award eight years in a row.",
		"Minimum 25 years of experience.",
		"Minimum 300 months of experience.",
		"Experience:\nWhat success looks like\n12 months: deliver the roadmap.",
		"Onboarding\n3 months: pair with a senior. 12 months: lead a project.",
		"What you will own in 12 months as models improve.",
		"5+ years preferred.",
		"Qualifications\nSolid grasp of design.\nDesired Experience\n5+ years of Java.",
	} {
		e, items := ReadExperience("", text)
		if e.Known || e.Conflict || e.HasTwoYearMinimum {
			t.Errorf("%q %+v %+v", text, e, items)
		}
	}
	for _, f := range []string{"25+", "30-35 years", "300 months", "25 years 1 month"} {
		if _, ok := StructuredExperience(f); ok {
			t.Errorf("accepted %q", f)
		}
	}
	if e := ParseExperience("Engineer - 25+ years", ""); e.Known {
		t.Errorf("title %+v", e)
	}
}

func TestExperiencePreferencesInContext(t *testing.T) {
	for _, tc := range []struct {
		text     string
		min, max int
	}{
		{"Qualifications\n3+ years of backend development (Python preferred).", 3, 0},
		{"Required experience\n10+ years of development using Python (preferred) or Java.", 10, 0},
		{"Requirements\n4+ years of engineering experience in Python preferred.", 4, 0},
		{"Role Overview\nExperience: 4-7 years (preferred)\nDeliver products.", 4, 7},
		{"Responsibilities\nBuild tools.\nDesired Experience\n4+ years of software development.", 4, 0},
		{"Desired Experience\n6+ years in Linux.\nRequired Qualifications\n1+ year in SQL.", 1, 0},
		{"Required Skills\n2+ years of Java.\nDesired Experience\n7+ years of programming.", 2, 0},
		{"What you will do\n3 months: onboard. 12 months: scale.\nRequirements\n6 months of experience with Java.", 0, 1},
		{"Requirements\n24-30 years of experience.", 24, 30},
	} {
		got := ParseExperience("", tc.text)
		if !got.Known || got.Min != tc.min || got.Max != tc.max || got.MaxNil != (tc.max == 0) {
			t.Errorf("%q %+v", tc.text, got)
		}
	}
}

func TestSimultaneousScopeAndAlternatives(t *testing.T) {
	for _, tc := range []struct {
		text     string
		min, max int
		conflict bool
	}{
		{"Required skills\nJava: 10+ years\nSQL: 3+ years\nPython: 5+ years", 10, 0, false},
		{"Required experience\n7-9 years overall. 4-6 years relevant.", 7, 9, false},
		{"Requirements\nExperience: 7-9 years. Relevant experience: 4-6 years.", 7, 9, false},
		{"Requirements\n4-6 years of relevant experience. 7-9 years overall.", 7, 9, false},
		{"Requirements\n4-6 years of experience in Linux administration. 8+ years of overall experience.", 8, 0, false},
		{"Requirements\n10+ years of Unix administration. 3+ years in cloud engineering. 5+ years of scripting. 3-5 years of hardware management.", 10, 0, false},
		{"Requirements\nExperience: 2-5 years. 6-9 years overall.", 0, 0, true},
		{"Requirements\nExperience: 2-7 years. 6-9 years overall.", 6, 7, false},
		{"Requirements\n2-5 years overall. 6-9 years overall.", 0, 0, true},
		{"Qualifications\n4–7 years overall. 6–8 years of total experience.", 6, 7, false},
		{"Requirements\n3+ years with a Bachelor's or 6+ years of equivalent experience.", 3, 0, false},
		{"Requirements\nBachelor's degree with 3+ years of experience or 6+ years of equivalent professional experience without a degree.", 3, 0, false},
		{"Requirements\n6+ years of software development. Degree in computer science or 5+ years equivalent experience.", 6, 0, false},
		{"Requirements\n1+ year with a bachelor’s or 6+ years of equivalent experience.", 1, 0, false},
	} {
		e := ParseExperience("", tc.text)
		if e.Conflict != tc.conflict || e.Known == tc.conflict || e.Min != tc.min || e.Max != tc.max || e.Known && (e.MaxNil != (tc.max == 0) || e.HasTwoYearMinimum != (tc.min >= 2)) {
			t.Errorf("%q %+v", tc.text, e)
		}
	}
}

func TestExperienceMonthUpperLimit(t *testing.T) {
	e, items := ReadExperience("", "Up to 300 months of experience.")
	if !e.Known || !e.MonthsMaxOnly || e.Min != 0 || e.MonthsMax != 300 || e.HasTwoYearMinimum ||
		len(items) != 1 || items[0].Min != nil || !items[0].Selected {
		t.Fatalf("upper limit became a minimum: %+v %+v", e, items)
	}
}

func TestEducationPathsInContext(t *testing.T) {
	for _, tc := range []struct {
		text     string
		min, max int
	}{
		{"Qualifications\nAt least 8 years of related experience with a Bachelor's degree, or 6 years and a Master's, or a PhD with 3 years.", 8, 0},
		{"Minimum qualifications\n5-8 years (or 3+ years with a PhD).", 5, 8},
		{"Qualifications\n6+ years of software engineering experience with a BE (or 1+ year with a master's degree).", 6, 0},
		{"Education and experience\n8+ years of related experience [B.Tech] or 6+ years [MS].", 8, 0},
		{"Requirements\n8-13 years of work experience. Bachelor's and 4 years of related experience.", 8, 13},
		{"Qualifications\n5+ years overall. A degree or high school diploma with at least 6 years of experience.", 5, 0},
		{"Qualifications\n4+ years of engineering experience. Degree in CS or 5+ years equivalent experience.", 4, 0},
		{"Requirements\n2 ~ 5 years of development experience.", 2, 5},
		{"Experience\n10+ years' developing, testing and maintaining data pipelines.", 10, 0},
	} {
		e, items := ReadExperience("", tc.text)
		if !e.Known || e.Min != tc.min || e.Max != tc.max || e.MaxNil != (tc.max == 0) {
			t.Errorf("%q got %+v items=%+v", tc.text, e, items)
		}
	}
}
