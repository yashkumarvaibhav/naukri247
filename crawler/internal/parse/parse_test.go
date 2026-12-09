package parse

import "testing"

func TestExperience(t *testing.T) {
	e := ParseExperience("Backend Engineer", "We need 2-4 years of experience")
	if !e.Known || e.Min != 2 || e.Max != 4 {
		t.Fatalf("%+v", e)
	}
	e = ParseExperience("", "0-1 yrs")
	if !e.Known || e.Min != 0 || e.Max != 1 {
		t.Fatalf("0-1 %+v", e)
	}
	e = ParseExperience("", "3+ years")
	if !e.Known || e.Min != 3 || !e.MaxNil {
		t.Fatalf("3+ %+v", e)
	}
	e = ParseExperience("Fresher software engineer", "")
	if e.Known || e.FromTitle {
		t.Fatalf("fresher is not explicit years %+v", e)
	}
	e = ParseExperience("New grad", "")
	if e.Known || e.FromTitle {
		t.Fatalf("new grad is not explicit years %+v", e)
	}
	e = ParseExperience("Software Engineering Intern", "")
	if e.Known || e.FromTitle {
		t.Fatalf("intern title is not explicit years %+v", e)
	}
	e = ParseExperience("Jr. Engineer", "")
	if e.Known || e.FromTitle {
		t.Fatalf("jr is not explicit years %+v", e)
	}
	e = ParseExperience("Trainee Engineer", "")
	if e.Known || e.FromTitle {
		t.Fatalf("trainee is not explicit years %+v", e)
	}
	if JobType("", "Trainee Engineer", "") == "internship" {
		t.Fatal("trainee is not an internship")
	}
	if JobType("Full-time", "Software Engineer", "") != "full-time" {
		t.Fatal("ft")
	}
	if JobType("", "Software Engineering Intern", "") != "internship" {
		t.Fatal("intern type")
	}
	if JobType("Contract", "Engineer", "") != "contract" {
		t.Fatal("contract")
	}
	if JobType("Part-time", "Designer", "") != "part-time" {
		t.Fatal("pt")
	}
	if JobType("FullTime", "Engineer", "") != "full-time" {
		t.Fatal("fulltime")
	}
	if JobType("Regular", "Analyst", "") != "full-time" {
		t.Fatal("regular")
	}
	if JobType("Intern (Fixed Term)", "Analyst", "") != "internship" {
		t.Fatal("fixed term intern")
	}
	if JobType("Temporary", "Analyst", "") != "contract" {
		t.Fatal("temporary")
	}
	if JobType("", "International Marketing Manager", "") != "unknown" {
		t.Fatal("international is not an internship")
	}
	if JobType("Full-time", "Internship Program Manager", "") != "full-time" {
		t.Fatal("api employment wins")
	}
	if JobType("Full-time", "Optical Co-op", "") != "internship" {
		t.Fatal("co-op title is an internship")
	}
	if JobType("", "Optical Co-op", "") != "internship" {
		t.Fatal("co-op without employment")
	}
	e18 := ParseExperience("", "minimum of 18 months of experience")
	if n, known := e18.MinimumMonths(); !known || n != 18 || e18.HasTwoYearMinimum {
		t.Fatalf("18-month minimum %+v", e18)
	}
	e24 := ParseExperience("", "minimum of 24 months of experience")
	if n, known := e24.MinimumMonths(); !known || n != 24 || !e24.HasTwoYearMinimum {
		t.Fatalf("24-month minimum %+v", e24)
	}
}

func TestSalary(t *testing.T) {
	s := ParseSalary("Pay is 20-40 LPA", "")
	if !s.Known || s.Min != 2000000 || s.Max != 4000000 || s.Currency != "INR" || s.Period != "year" {
		t.Fatalf("%+v", s)
	}
	s = ParseSalary("", "₹15 LPA")
	if !s.Known || s.Min != 1500000 {
		t.Fatalf("one %+v", s)
	}
	s = ParseSalary("USD $120,000 - $150,000", "")
	if s.Known {
		t.Fatalf("usd must not be the salary %+v", s)
	}
	pay := ParsePay("USD $120,000 - $150,000", "")
	if pay.SalaryKnown || pay.Foreign == "" {
		t.Fatalf("foreign %+v", pay)
	}
	s = ParseSalary("Stipend ₹30,000 per month", "")
	if s.Known {
		t.Fatalf("stipend is not salary %+v", s)
	}
	pay = ParsePay("Stipend ₹30,000 per month", "")
	if !pay.StipendKnown || pay.StipendMin != 30000 {
		t.Fatalf("stipend %+v", pay)
	}
	if pay = ParsePay("Serving 10 lakh customers", ""); pay.SalaryKnown {
		t.Fatalf("customers %+v", pay)
	}
	if pay = ParsePay("loan offerings ranging from ₹50,000 to ₹5 Lakh", ""); pay.SalaryKnown {
		t.Fatalf("loan %+v", pay)
	}
	pay = ParsePay("USD 100k-120", "")
	if pay.SalaryKnown || pay.Foreign != "USD 100000-120000" {
		t.Fatalf("shorthand %+v", pay)
	}
	if pay = ParsePay("secured $200 million in Series B funding", ""); pay.Foreign != "" || pay.SalaryKnown {
		t.Fatalf("funding %+v", pay)
	}
	e := ParseExperience("", "minimum 5 years of experience")
	if !e.Known || e.Min != 5 || !e.MaxNil {
		t.Fatalf("at least %+v", e)
	}
	e = ParseExperience("", "0-2 yrs")
	if !e.Known || e.Min != 0 || e.Max != 2 {
		t.Fatalf("0-2 %+v", e)
	}
	e = ParseExperience("", "18 months of experience")
	if !e.Known || !e.MonthsKnown || e.MonthsMin != 18 {
		t.Fatalf("months %+v", e)
	}
	e = ParseExperience("", "two-year service agreement")
	if e.Known {
		t.Fatalf("bond years are not experience %+v", e)
	}
}

func TestSeniorExperienceEvidence(t *testing.T) {
	cases := []struct {
		title, text      string
		min, max         int
		open             bool
		selected         string
		titleMin         int
		titleOpen        bool
		descMin, descMax int
		descOpen         bool
	}{
		{
			text: "Has 12+ years of work experience in a Product Manager role. Atleast 7+ years experience in Fintech Space.",
			min:  12, open: true,
		},
		{
			text: "Total Experience Required: 8-10 years Technical Skills: Hadoop (5+ years of hands-on experience) Unix (7+ years of hands-on experience). Recommended Qualifications: 8-10 years of relevant experience.",
			min:  8, max: 10,
		},
		{
			text: "The ideal candidate blends 10+ years of robust full-stack and distributed backend engineering leadership. Recommended Qualifications: 13+ years of relevant experience.",
			min:  13, open: true,
		},
		{
			text: "Bachelor’s degree in Engineering or Master’s degree in Computer Science with 15+ years of proven industry experience. Python Backend Development: 8+ years of experience building scalable backend systems using Python. Ways of Working: 5+ years of experience working in Agile/Scrum.",
			min:  15, open: true,
		},
		{
			title: "Software Engineer - SDK Developer (7+ yrs)",
			text:  "8+ years of experience in Software Development, 5+ years of experience in C++ or Embedded Development. We’ve been innovating fearlessly for 40 years.",
			min:   8, open: true, selected: "description", titleMin: 7, titleOpen: true, descMin: 8, descOpen: true,
		},
		{
			title: "Software Engineer | 4 to 8 Years",
			text:  "5+ years of experience in Software Development, 3+ years of experience in C++.",
			min:   5, max: 8, selected: "intersection", titleMin: 4, descMin: 5, descOpen: true,
		},
		{
			title: "Software Engineer | 4 to 8 Years",
			text:  "6+ years of experience.",
			min:   6, max: 8, selected: "intersection", titleMin: 4, descMin: 6, descOpen: true,
		},
		{
			title: "Software Engineer | 4–8 years",
			text:  "6+ years with Python.",
			min:   4, max: 8, selected: "title", titleMin: 4,
		},
		{
			title: "Engineering Manager | 12-18 years",
			text:  "15+ years of industry experience. 8+ years of experience with Python.",
			min:   15, max: 18, selected: "intersection", titleMin: 12, descMin: 15, descOpen: true,
		},
		{
			title: "ASIC Design Verification Engineer - 5 years to 13Years - Bangalore",
			min:   5, max: 13, selected: "title", titleMin: 5,
		},
		{
			title: "SAP FICO Consultant with 3 - 5 yrs. experiance",
			min:   3, max: 5, selected: "title", titleMin: 3,
		},
		{
			text: "14-20 years of total experience. 6+ years of people management. 8+ years of development experience.",
			min:  14, max: 20,
		},
		{
			text: "Preferred qualifications: 20+ years of experience. Requirements: four to eight years of professional experience.",
			min:  4, max: 8,
		},
		{
			text: "Candidates should bring fourteen to twenty years of industry experience. Python is preferred: 8+ years of experience with Python.",
			min:  14, max: 20,
		},
	}
	for _, tc := range cases {
		got := ParseExperience(tc.title, tc.text)
		if !got.Known || got.Conflict || got.Min != tc.min || got.Max != tc.max || got.MaxNil != tc.open {
			t.Errorf("%q / %q got %+v", tc.title, tc.text, got)
		}
		if tc.selected != "" && (got.Selected != tc.selected || !got.TitleBound.Present || got.TitleBound.Min != tc.titleMin || got.TitleBound.Open != tc.titleOpen) {
			t.Errorf("%q provenance %+v", tc.title, got)
		}
		if tc.descMin != 0 || tc.descOpen || tc.descMax != 0 {
			if !got.DescBound.Present || got.DescBound.Min != tc.descMin || got.DescBound.Max != tc.descMax || got.DescBound.Open != tc.descOpen {
				t.Errorf("%q description bound %+v", tc.title, got.DescBound)
			}
		}
		if months, ok := got.MinimumMonths(); !ok || months < 24 || !got.HasTwoYearMinimum {
			t.Errorf("%q should veto early-career eligibility %+v", tc.title, got)
		}
	}
	if got := ParseExperience("VP / Senior Principal Engineer", "No numeric duration is stated."); got.Known || got.Selected != "" {
		t.Fatalf("mixed title invented years %+v", got)
	}
	if got := ParseExperience("Senior Engineer", "Requirements: 2-4 years of experience. 5+ years of relevant experience."); !got.Conflict || got.Known {
		t.Fatalf("different overall ranges stay unresolved %+v", got)
	}
	if got := ParseExperience("Engineer | 4-8 years", "Requirements: 2-4 years of experience. 5+ years of relevant experience."); !got.Conflict || got.Known || got.Selected != "" {
		t.Fatalf("title range must not paper over a role conflict %+v", got)
	}
}

func TestTitleScopeAndOptionalDurations(t *testing.T) {
	skill := ParseExperience("Software Engineer | 4–8 years", "6+ years with Python.")
	if !skill.Known || skill.Conflict || skill.Min != 4 || skill.Max != 8 || skill.MaxNil ||
		skill.Selected != "title" || skill.DescBound.Present || !skill.TitleBound.Present || skill.TitleBound.Min != 4 || skill.TitleBound.Max != 8 {
		t.Fatalf("skill duration narrowed the title %+v", skill)
	}
	leadership := ParseExperience("Software Engineer | 4-8 years", "6+ years of people management.")
	if !leadership.Known || leadership.Min != 4 || leadership.Max != 8 || leadership.Selected != "title" || leadership.DescBound.Present {
		t.Fatalf("leadership duration narrowed the title %+v", leadership)
	}
	pythonPhrase := ParseExperience("Software Engineer | 4-8 years", "6+ years of experience with Python.")
	if !pythonPhrase.Known || pythonPhrase.Min != 4 || pythonPhrase.Max != 8 || pythonPhrase.Selected != "title" {
		t.Fatalf("experience-with-Python narrowed the title %+v", pythonPhrase)
	}
	required := ParseExperience("Software Engineer | 4 to 8 Years", "")
	if !required.Known || required.Min != 4 || required.Max != 8 || required.Selected != "title" || required.DescBound.Present {
		t.Fatalf("required title suffix %+v", required)
	}
	emptyOverlap := ParseExperience("Engineer | 2-4 years", "10+ years of experience.")
	if emptyOverlap.Known || !emptyOverlap.Conflict || emptyOverlap.Selected != "conflict" ||
		!emptyOverlap.TitleBound.Present || emptyOverlap.TitleBound.Min != 2 || emptyOverlap.TitleBound.Max != 4 ||
		!emptyOverlap.DescBound.Present || emptyOverlap.DescBound.Min != 10 || !emptyOverlap.DescBound.Open {
		t.Fatalf("overall ranges that do not overlap %+v", emptyOverlap)
	}
	for _, title := range []string{
		"Backend Engineer (4-8 years preferred)",
		"Platform Engineer, 6+ years, preferred",
		"Data Engineer - 6+ years optional",
		"Nice to have: 4-8 years",
		"Site Reliability Engineer (5+ years, not required)",
		"Data Engineer - 2 year contract",
		"Celebrating 40 years of innovation",
	} {
		if got := ParseExperience(title, ""); got.Known || got.Selected != "" || got.TitleBound.Present {
			t.Errorf("%q became a requirement %+v", title, got)
		}
	}
	kept := ParseExperience("Backend Engineer (8+ years preferred)", "5-7 years of experience.")
	if !kept.Known || kept.Min != 5 || kept.Max != 7 || kept.Selected != "" || kept.TitleBound.Present {
		t.Fatalf("preferred title replaced the description %+v", kept)
	}
	if ParseSalary("3+ years of experience", "").Known {
		t.Fatal("years are not salary")
	}
}
