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
	if !FresherFriendly("Jr. Engineer", "", Experience{}) || !FresherFriendly("Trainee Engineer", "", Experience{}) {
		t.Fatal("jr and trainee stay fresher-friendly")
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
	e18 := ParseExperience("", "minimum of 18 months of experience")
	if !e18.MonthsKnown || e18.MonthsMin != 18 || FresherFriendly("", "minimum of 18 months of experience", e18) {
		t.Fatalf("18 months %+v fresher", e18)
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
	if ParseSalary("3+ years of experience", "").Known {
		t.Fatal("years are not salary")
	}
}
