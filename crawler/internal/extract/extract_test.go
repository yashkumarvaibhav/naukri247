package extract

import (
	"strings"
	"testing"
	"time"
)

func TestFieldSnippets(t *testing.T) {
	// Pattern fixtures for the edge cases in EXTRACTION.md. Public excerpts
	// are in public_sample_test.go. These stay as regressions.
	cases := []struct {
		name string
		in   Input
		ok   func(t *testing.T, r Result)
	}{
		{"work city unknown", Input{Title: "Software Engineer", Text: "Build APIs in Java.", LocationMode: "unknown"}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" || r.OfficeDays != nil {
				t.Fatalf("%+v", r)
			}
		}},
		{"work hybrid cloud", Input{Title: "DevOps Engineer", Text: "optimizing our hybrid cloud infrastructure"}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work remote support", Input{Title: "Support Analyst", Text: "Familiarity with remote support tools."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work not remote", Input{Title: "Engineer", Text: "This role is not a remote role."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work remote not allowed", Input{Title: "Engineer", Text: "Remote work is not allowed."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work remote allowed", Input{Title: "Engineer", Text: "Remote work is allowed."}, func(t *testing.T, r Result) {
			if r.WorkMode != "remote" || r.WorkSource != "rules" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work no hybrid", Input{Title: "Engineer", Text: "No hybrid work."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work hybrid affirmed", Input{Title: "Engineer", Text: "This role follows a hybrid work model."}, func(t *testing.T, r Result) {
			if r.WorkMode != "hybrid" || r.WorkSource != "rules" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work api beats negation", Input{Workplace: "hybrid", LocationMode: "onsite", Text: "Remote work is not allowed. No hybrid work."}, func(t *testing.T, r Result) {
			if r.WorkMode != "hybrid" || r.WorkSource != "api" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work location api beats negation", Input{LocationMode: "remote", Text: "No hybrid work. Remote work is not allowed."}, func(t *testing.T, r Result) {
			if r.WorkMode != "remote" || r.WorkSource != "api" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work remote-first boilerplate", Input{Title: "Engineer- Datacenter Operations", Text: "With over 1,200 employees and a remote-first approach, BrowserStack operates at the intersection of scale."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work remote-first role", Input{Title: "Engineer", Text: "This role is remote-first."}, func(t *testing.T, r Result) {
			if r.WorkMode != "remote" || r.WorkSource != "rules" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work remote-first company tail", Input{Text: "We follow a 100% remote-first approach."}, func(t *testing.T, r Result) {
			if r.WorkMode != "unknown" {
				t.Fatal(r.WorkMode)
			}
		}},
		{"work onsite word", Input{Title: "Software Engineer", Text: "This role is onsite in Bengaluru."}, func(t *testing.T, r Result) {
			if r.WorkMode != "onsite" || r.WorkSource != "rules" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work hybrid api", Input{Workplace: "hybrid", Text: "Work from home on Fridays.", LocationMode: "onsite"}, func(t *testing.T, r Result) {
			if r.WorkMode != "hybrid" || r.WorkSource != "api" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work remote location", Input{LocationMode: "remote", Text: "Join the platform team."}, func(t *testing.T, r Result) {
			if r.WorkMode != "remote" || r.WorkSource != "api" {
				t.Fatalf("%s %s", r.WorkMode, r.WorkSource)
			}
		}},
		{"work office days", Input{Text: "The team is in the office 3 days a week in office."}, func(t *testing.T, r Result) {
			if r.WorkMode != "hybrid" || r.OfficeDays == nil || *r.OfficeDays != 3 {
				t.Fatalf("mode %s days %v", r.WorkMode, r.OfficeDays)
			}
		}},
		{"work five days", Input{Text: "Expect 5 days a week in office."}, func(t *testing.T, r Result) {
			if r.WorkMode != "onsite" || r.OfficeDays == nil || *r.OfficeDays != 5 {
				t.Fatalf("%s %v", r.WorkMode, r.OfficeDays)
			}
		}},
		{"exp 3 plus", Input{Text: "3+ years of experience in Kubernetes"}, func(t *testing.T, r Result) {
			if !r.Exp.Known || r.Exp.Min != 3 || !r.Exp.MaxNil {
				t.Fatalf("%+v", r.Exp)
			}
		}},
		{"exp 0-2", Input{Text: "0-2 yrs of relevant experience"}, func(t *testing.T, r Result) {
			if r.Exp.Min != 0 || r.Exp.Max != 2 {
				t.Fatalf("%+v", r.Exp)
			}
		}},
		{"exp minimum", Input{Text: "Minimum of 4 years in backend systems."}, func(t *testing.T, r Result) {
			if r.Exp.Min != 4 || !r.Exp.MaxNil {
				t.Fatalf("%+v", r.Exp)
			}
		}},
		{"exp months", Input{Text: "We need 18 months of experience."}, func(t *testing.T, r Result) {
			if !r.Exp.MonthsKnown || r.Exp.MonthsMin != 18 || r.Exp.Min != 1 {
				t.Fatalf("%+v", r.Exp)
			}
		}},
		{"exp at least", Input{Text: "At least 2 years of experience in Go."}, func(t *testing.T, r Result) {
			if r.Exp.Min != 2 || !r.Exp.MaxNil {
				t.Fatalf("%+v", r.Exp)
			}
		}},
		{"seniority intern", Input{Title: "Software Engineering Intern"}, func(t *testing.T, r Result) {
			if r.Seniority != "intern" || r.JobType != "internship" || !r.Fresher {
				t.Fatalf("%s %s %v", r.Seniority, r.JobType, r.Fresher)
			}
		}},
		{"seniority senior", Input{Title: "Senior Backend Engineer"}, func(t *testing.T, r Result) {
			if r.Seniority != "senior" || r.SeniorityConfidence != "high" {
				t.Fatalf("%s %s", r.Seniority, r.SeniorityConfidence)
			}
		}},
		{"seniority manager", Input{Title: "Engineering Manager"}, func(t *testing.T, r Result) {
			if r.Seniority != "manager" {
				t.Fatal(r.Seniority)
			}
		}},
		{"seniority director", Input{Title: "Director of Engineering"}, func(t *testing.T, r Result) {
			if r.Seniority != "director+" {
				t.Fatal(r.Seniority)
			}
		}},
		{"seniority from years", Input{Title: "Backend Engineer", Text: "8+ years of experience"}, func(t *testing.T, r Result) {
			if r.Seniority != "lead/staff" || r.SeniorityConfidence != "medium" {
				t.Fatalf("%s %s", r.Seniority, r.SeniorityConfidence)
			}
		}},
		{"job full time", Input{Employment: "Full-time", Title: "Engineer"}, func(t *testing.T, r Result) {
			if r.JobType != "full-time" {
				t.Fatal(r.JobType)
			}
		}},
		{"internship program manager", Input{Employment: "Full-time", Title: "Internship Program Manager"}, func(t *testing.T, r Result) {
			if r.JobType != "full-time" || r.Seniority != "manager" || r.Fresher {
				t.Fatalf("%s %s fresher=%v", r.JobType, r.Seniority, r.Fresher)
			}
		}},
		{"eighteen month minimum", Input{Title: "Engineer", Text: "minimum of 18 months of experience"}, func(t *testing.T, r Result) {
			if r.Fresher || !r.Exp.MonthsKnown || r.Exp.MonthsMin != 18 {
				t.Fatalf("%+v fresher=%v", r.Exp, r.Fresher)
			}
		}},
		{"job contract", Input{Employment: "Contract", Title: "Engineer"}, func(t *testing.T, r Result) {
			if r.JobType != "contract" {
				t.Fatal(r.JobType)
			}
		}},
		{"job part time", Input{Employment: "Part-time", Title: "Designer"}, func(t *testing.T, r Result) {
			if r.JobType != "part-time" {
				t.Fatal(r.JobType)
			}
		}},
		{"job apprentice", Input{Title: "Data Apprentice", Text: "12 month apprenticeship"}, func(t *testing.T, r Result) {
			if r.JobType != "apprenticeship" || r.DurationMonths == nil || *r.DurationMonths != 12 {
				t.Fatalf("%s %v", r.JobType, r.DurationMonths)
			}
		}},
		{"intern months", Input{Title: "Backend Intern", Text: "6 month internship"}, func(t *testing.T, r Result) {
			if r.DurationMonths == nil || *r.DurationMonths != 6 {
				t.Fatal(r.DurationMonths)
			}
		}},
		{"shift us", Input{Text: "This role follows a US shift."}, func(t *testing.T, r Result) {
			if r.Shift != "US shift" {
				t.Fatal(r.Shift)
			}
		}},
		{"shift uk", Input{Text: "UK hours are required for this support role."}, func(t *testing.T, r Result) {
			if r.Shift != "UK shift" {
				t.Fatal(r.Shift)
			}
		}},
		{"shift night", Input{Text: "Night shift from 9pm."}, func(t *testing.T, r Result) {
			if r.Shift != "night" {
				t.Fatal(r.Shift)
			}
		}},
		{"shift rotational", Input{Text: "Rotational shift every month."}, func(t *testing.T, r Result) {
			if r.Shift != "rotational" {
				t.Fatal(r.Shift)
			}
		}},
		{"shift flexible", Input{Text: "We offer flexible hours."}, func(t *testing.T, r Result) {
			if r.Shift != "flexible" {
				t.Fatal(r.Shift)
			}
		}},
		{"edu bachelors cs cgpa", Input{Text: "B.Tech in Computer Science with CGPA of 7.5 or above."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "bachelor's" || r.MinCGPA == nil || *r.MinCGPA != 7.5 {
				t.Fatalf("%s %v", r.EducationLevel, r.MinCGPA)
			}
		}},
		{"edu masters ece", Input{Text: "Master's in ECE or equivalent experience."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "master's" || !strings.Contains(string(r.DetailsJSON), "ECE") || !strings.Contains(string(r.DetailsJSON), "equivalent_experience") {
				t.Fatalf("%s %s", r.EducationLevel, r.DetailsJSON)
			}
		}},
		{"edu phd", Input{Text: "A PhD in a relevant field is required."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "phd" {
				t.Fatal(r.EducationLevel)
			}
		}},
		{"edu diploma", Input{Text: "Diploma in engineering is the minimum."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "diploma" {
				t.Fatal(r.EducationLevel)
			}
		}},
		{"edu or lowest", Input{Text: "B.Tech or M.Tech in any engineering discipline."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "bachelor's" {
				t.Fatal(r.EducationLevel)
			}
		}},
		{"percent backlogs", Input{Text: "60% throughout and no active backlogs."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"min_percent"`) || !strings.Contains(string(r.DetailsJSON), `"backlogs_allowed"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"mca", Input{Text: "MCA graduates may apply."}, func(t *testing.T, r Result) {
			if r.EducationLevel != "master's" || !strings.Contains(string(r.DetailsJSON), "MCA") {
				t.Fatalf("%s %s", r.EducationLevel, r.DetailsJSON)
			}
		}},
		{"any degree", Input{Text: "Any degree with a strong project portfolio."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "any degree") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"it field", Input{Text: "B.Tech in Information Technology."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"IT"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"batch pair", Input{Text: "2025/2026 graduates are eligible."}, func(t *testing.T, r Result) {
			if len(r.BatchYears) != 2 || r.BatchYears[0] != 2025 || r.BatchYears[1] != 2026 || !r.Fresher {
				t.Fatalf("%v fresher %v", r.BatchYears, r.Fresher)
			}
		}},
		{"batch class", Input{Text: "Class of 2026."}, func(t *testing.T, r Result) {
			if len(r.BatchYears) != 1 || r.BatchYears[0] != 2026 {
				t.Fatal(r.BatchYears)
			}
		}},
		{"batch word", Input{Text: "2024 batch may apply."}, func(t *testing.T, r Result) {
			if len(r.BatchYears) != 1 || r.BatchYears[0] != 2024 {
				t.Fatal(r.BatchYears)
			}
		}},
		{"batch passing", Input{Text: "2023 passing out students."}, func(t *testing.T, r Result) {
			if len(r.BatchYears) != 1 || r.BatchYears[0] != 2023 {
				t.Fatal(r.BatchYears)
			}
		}},
		{"batch of", Input{Text: "Open to the batch of 2027."}, func(t *testing.T, r Result) {
			if len(r.BatchYears) != 1 || r.BatchYears[0] != 2027 {
				t.Fatal(r.BatchYears)
			}
		}},
		{"skills split", Input{Text: "Requirements\nProficient in Go and Python.\nPreferred\nKubernetes is a plus."}, func(t *testing.T, r Result) {
			js := string(r.DetailsJSON)
			if !strings.Contains(js, "Go") || !strings.Contains(js, "Python") || !strings.Contains(js, "Kubernetes") {
				t.Fatal(js)
			}
			if !strings.Contains(js, "skills_required") || !strings.Contains(js, "skills_preferred") {
				t.Fatal(js)
			}
		}},
		{"skills go english", Input{Text: "Requirements\nWe will go to the office."}, func(t *testing.T, r Result) {
			if strings.Contains(string(r.DetailsJSON), `"Go"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"skills c r", Input{Text: "Requirements\nProficient in C, R, and Python."}, func(t *testing.T, r Result) {
			js := string(r.DetailsJSON)
			if !strings.Contains(js, `"C"`) || !strings.Contains(js, `"R"`) {
				t.Fatal(js)
			}
		}},
		{"skills bare c", Input{Text: "Requirements\nThe c of the matter."}, func(t *testing.T, r Result) {
			if strings.Contains(string(r.DetailsJSON), `"C"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"skill years", Input{Text: "Requirements\n3+ years of experience in Kubernetes."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"skill":"Kubernetes"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"certs aws", Input{Text: "AWS Certified Solutions Architect is required."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "AWS Certified Solutions Architect") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"certs pmp", Input{Text: "PMP certification is preferred."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"PMP"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"certs cissp", Input{Text: "CISSP holders are welcome."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "CISSP") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"certs ccna", Input{Text: "A CCNA is required for this network role."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "CCNA") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"certs cka", Input{Text: "CKA or Certified Kubernetes Administrator."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "CKA") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"lang hindi", Input{Text: "Fluent in English and Hindi."}, func(t *testing.T, r Result) {
			js := string(r.DetailsJSON)
			if !strings.Contains(js, "English") || !strings.Contains(js, "Hindi") {
				t.Fatal(js)
			}
		}},
		{"lang japanese", Input{Text: "Japanese language required."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "Japanese") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"lang german", Input{Text: "Proficiency in German is required."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "German") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"lang none", Input{Text: "Write clean Python and review pull requests."}, func(t *testing.T, r Result) {
			if strings.Contains(string(r.DetailsJSON), `"languages"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"lang french", Input{Text: "You will speak French with the Paris team."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), "French") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"notice immediate", Input{Text: "Immediate joiners preferred."}, func(t *testing.T, r Result) {
			if r.NoticeDays == nil || *r.NoticeDays != 0 {
				t.Fatal(r.NoticeDays)
			}
		}},
		{"notice 30", Input{Text: "Notice period of 30 days."}, func(t *testing.T, r Result) {
			if r.NoticeDays == nil || *r.NoticeDays != 30 {
				t.Fatal(r.NoticeDays)
			}
		}},
		{"notice 15", Input{Text: "15 days notice is acceptable."}, func(t *testing.T, r Result) {
			if r.NoticeDays == nil || *r.NoticeDays != 15 {
				t.Fatal(r.NoticeDays)
			}
		}},
		{"notice 60", Input{Text: "Notice period: 60 days."}, func(t *testing.T, r Result) {
			if r.NoticeDays == nil || *r.NoticeDays != 60 {
				t.Fatal(r.NoticeDays)
			}
		}},
		{"notice within", Input{Text: "Candidates within 45 days notice."}, func(t *testing.T, r Result) {
			if r.NoticeDays == nil || *r.NoticeDays != 45 {
				t.Fatal(r.NoticeDays)
			}
		}},
		{"salary lpa", Input{Text: "India pay is 18-24 LPA CTC. The US range is $120,000 - $150,000."}, func(t *testing.T, r Result) {
			if !r.Pay.SalaryKnown || r.Pay.SalaryMin != 1800000 || r.Pay.SalaryMax != 2400000 || r.Pay.Basis != "ctc" {
				t.Fatalf("%+v", r.Pay)
			}
			if !strings.Contains(r.Pay.Foreign, "USD") || !strings.Contains(r.Pay.Foreign, "120000") {
				t.Fatal(r.Pay.Foreign)
			}
		}},
		{"salary usd only", Input{Text: "USD $140,000 - $180,000 per year."}, func(t *testing.T, r Result) {
			if r.Pay.SalaryKnown || !strings.Contains(r.Pay.Foreign, "USD") {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"salary one lpa", Input{Compensation: "₹15 LPA"}, func(t *testing.T, r Result) {
			if !r.Pay.SalaryKnown || r.Pay.SalaryMin != 1500000 || r.Pay.SalarySource != "api" {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"salary monthly", Input{Text: "Salary of ₹80,000 per month."}, func(t *testing.T, r Result) {
			if !r.Pay.SalaryKnown || r.Pay.SalaryMin != 960000 {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"salary fixed", Input{Text: "12 LPA fixed pay."}, func(t *testing.T, r Result) {
			if r.Pay.Basis != "fixed" || r.Pay.SalaryMin != 1200000 {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"stipend", Input{Title: "Design Intern", Text: "Stipend of ₹25,000 per month."}, func(t *testing.T, r Result) {
			if r.Pay.SalaryKnown || !r.Pay.StipendKnown || r.Pay.StipendMin != 25000 {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"stipend range", Input{Text: "Internship stipend ₹20,000 - ₹30,000 per month."}, func(t *testing.T, r Result) {
			if r.Pay.StipendMin != 20000 || r.Pay.StipendMax != 30000 {
				t.Fatalf("%+v", r.Pay)
			}
		}},
		{"bond two year", Input{Text: "This offer has a two-year service agreement."}, func(t *testing.T, r Result) {
			if r.BondMonths == nil || *r.BondMonths != 24 || r.Exp.Known {
				t.Fatalf("bond %v exp %+v", r.BondMonths, r.Exp)
			}
		}},
		{"bond none", Input{Text: "There is no bond."}, func(t *testing.T, r Result) {
			if r.BondMonths == nil || *r.BondMonths != 0 {
				t.Fatal(r.BondMonths)
			}
		}},
		{"bond one year", Input{Text: "A 1 year bond applies."}, func(t *testing.T, r Result) {
			if r.BondMonths == nil || *r.BondMonths != 12 {
				t.Fatal(r.BondMonths)
			}
		}},
		{"bond amount", Input{Text: "Service agreement of ₹1,00,000."}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"bond_amount"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"bond three", Input{Text: "Bond of three years."}, func(t *testing.T, r Result) {
			if r.BondMonths == nil || *r.BondMonths != 36 {
				t.Fatal(r.BondMonths)
			}
		}},
		{"dates", Input{Text: "Apply by 15 March 2026. Date of joining: 1 July 2026."}, func(t *testing.T, r Result) {
			if r.ApplyBy == nil || r.ApplyBy.Format("2006-01-02") != "2026-03-15" {
				t.Fatal(r.ApplyBy)
			}
			if r.StartDate == nil || r.StartDate.Format("2006-01-02") != "2026-07-01" {
				t.Fatal(r.StartDate)
			}
		}},
		{"apply iso", Input{Text: "Apply by 2026-12-01."}, func(t *testing.T, r Result) {
			if r.ApplyBy == nil || !r.ApplyBy.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
				t.Fatal(r.ApplyBy)
			}
		}},
		{"start only", Input{Text: "Joining date: 2 January 2027."}, func(t *testing.T, r Result) {
			if r.StartDate == nil || r.StartDate.Month() != time.January {
				t.Fatal(r.StartDate)
			}
		}},
		{"closes", Input{Text: "Closes on 30 November 2026."}, func(t *testing.T, r Result) {
			if r.ApplyBy == nil || r.ApplyBy.Day() != 30 {
				t.Fatal(r.ApplyBy)
			}
		}},
		{"valid through", Input{Text: "Valid through 2026-08-15."}, func(t *testing.T, r Result) {
			if r.ApplyBy == nil || r.ApplyBy.Month() != time.August {
				t.Fatal(r.ApplyBy)
			}
		}},
		{"agency client", Input{Text: "We are hiring for our client in Bengaluru."}, func(t *testing.T, r Result) {
			if !r.ViaAgency || r.AgencyConfidence != "high" {
				t.Fatalf("%v %s", r.ViaAgency, r.AgencyConfidence)
			}
		}},
		{"agency mnc", Input{Text: "Role at a leading MNC."}, func(t *testing.T, r Result) {
			if !r.ViaAgency || r.AgencyConfidence != "medium" {
				t.Fatalf("%v %s", r.ViaAgency, r.AgencyConfidence)
			}
		}},
		{"agency behalf", Input{Text: "Posted on behalf of the hiring company."}, func(t *testing.T, r Result) {
			if !r.ViaAgency {
				t.Fatal(r.ViaAgency)
			}
		}},
		{"agency staffing", Input{Text: "A staffing partner is managing this search."}, func(t *testing.T, r Result) {
			if !r.ViaAgency {
				t.Fatal(r.ViaAgency)
			}
		}},
		{"agency none", Input{Text: "Join our engineering team in Pune."}, func(t *testing.T, r Result) {
			if r.ViaAgency {
				t.Fatal("guessed agency")
			}
		}},
		{"internal", Input{Title: "Backend Engineer", Text: "Internal candidates only."}, func(t *testing.T, r Result) {
			if !r.InternalOnly {
				t.Fatal("expected drop")
			}
		}},
		{"internal employees", Input{Text: "Existing employees only."}, func(t *testing.T, r Result) {
			if !r.InternalOnly {
				t.Fatal("expected drop")
			}
		}},
		{"internal applicants", Input{Text: "Internal applicants only."}, func(t *testing.T, r Result) {
			if !r.InternalOnly {
				t.Fatal("expected drop")
			}
		}},
		{"internal position", Input{Text: "This is an internal position only."}, func(t *testing.T, r Result) {
			if !r.InternalOnly {
				t.Fatal("expected drop")
			}
		}},
		{"internal open", Input{Text: "Open to internal and external candidates."}, func(t *testing.T, r Result) {
			if r.InternalOnly {
				t.Fatal("should stay")
			}
		}},
		{"jd meta", Input{Text: "Build services with Go and the team. You need experience with APIs."}, func(t *testing.T, r Result) {
			js := string(r.DetailsJSON)
			if !strings.Contains(js, `"jd_length"`) || !strings.Contains(js, `"en"`) {
				t.Fatal(js)
			}
		}},
		{"jd hindi", Input{Text: "यह भूमिका बेंगलुरु में है और अनुभव चाहिए।"}, func(t *testing.T, r Result) {
			if !strings.Contains(string(r.DetailsJSON), `"hi"`) {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"jd empty", Input{Title: "Engineer"}, func(t *testing.T, r Result) {
			if strings.Contains(string(r.DetailsJSON), "jd_language") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"attachment", Input{Text: "See attached.", HTML: `Job description attached. <a href="https://cdn.example.com/jd.pdf">JD</a>`}, func(t *testing.T, r Result) {
			js := string(r.DetailsJSON)
			if !strings.Contains(js, `"has_attachment"`) || !strings.Contains(js, "jd.pdf") {
				t.Fatal(js)
			}
		}},
		{"no attachment", Input{Text: "Build APIs with Go and PostgreSQL. You need experience with the team and the product."}, func(t *testing.T, r Result) {
			if strings.Contains(string(r.DetailsJSON), "has_attachment") {
				t.Fatal(string(r.DetailsJSON))
			}
		}},
		{"fresher staff", Input{Title: "Staff Engineer", Text: "10+ years of experience building distributed systems."}, func(t *testing.T, r Result) {
			if r.Fresher || r.Seniority != "lead/staff" {
				t.Fatalf("fresher %v seniority %s", r.Fresher, r.Seniority)
			}
		}},
		{"fresher junior", Input{Title: "Junior Engineer"}, func(t *testing.T, r Result) {
			if !r.Fresher || r.Seniority != "entry" {
				t.Fatalf("%v %s", r.Fresher, r.Seniority)
			}
		}},
		{"up to years", Input{Title: "Engineer", Text: "Up to 3 years of experience."}, func(t *testing.T, r Result) {
			if r.Fresher || r.Exp.Max != 3 || !r.Exp.MaxOnly {
				t.Fatalf("fresher %v %+v", r.Fresher, r.Exp)
			}
		}},
	}
	if len(cases) < 70 {
		t.Fatalf("snippets %d", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.ok(t, Run(tc.in))
		})
	}
}

func TestCanonicalDetailsStable(t *testing.T) {
	in := Input{Title: "Senior Engineer", Text: "3+ years of experience. Hybrid. 20-40 LPA. Fluent in English."}
	a := Run(in).DetailsJSON
	b := CanonicalDetails(a)
	if string(a) != string(b) {
		t.Fatalf("not stable\n%s\n%s", a, b)
	}
}
