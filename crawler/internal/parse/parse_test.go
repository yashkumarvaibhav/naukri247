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
	if !e.Known || e.Min != 0 || e.Max != 1 {
		t.Fatalf("fresher %+v", e)
	}
	e = ParseExperience("New grad", "")
	if !e.Known || e.Max != 1 {
		t.Fatalf("new grad %+v", e)
	}
	e = ParseExperience("Software Engineering Intern", "")
	if !e.Known || e.Min != 0 {
		t.Fatalf("intern %+v", e)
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
	if !FresherFriendly("Junior Engineer", "", Experience{}) {
		t.Fatal("junior")
	}
	if FresherFriendly("Staff Engineer", "10+ years", ParseExperience("", "10+ years")) {
		t.Fatal("staff should not be fresher")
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
	if ParseSalary("3+ years of experience", "").Known {
		t.Fatal("years are not salary")
	}
}
