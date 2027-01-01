package extract

import (
	"strings"
	"testing"
)

func TestWholeJobOverField(t *testing.T) {
	for _, tc := range []struct{ field, text string }{
		{"2-4", "Experience: 6-8 years"},
		{"2-4", "Experience:\n6-8 years"},
		{"2-4", "6+ years of total experience, including 2 years with Java"},
		{"2-4", "6+ years of professional experience"},
		{"2-4", "6+ years of industry experience"},
		{"2-4", "6+ years of software development experience"},
		{"2-4", "6+ years of experience as a backend engineer"},
		{"8+", "Experience required: 3-6 years"},
		{"18 months", "Experience: 2-3 years"},
		{"2+", "Experience: 12-18 months"},
		{"7-9", "Experience: 0-1 years"},
	} {
		in := Input{Title: "Backend Engineer", Experience: tc.field, Text: tc.text}
		got := Run(in)
		in.Experience = ""
		want := Run(in)
		if !got.Exp.Known || got.Exp != want.Exp || got.ExpSource != "rules" || got.Seniority != want.Seniority || got.Fresher != want.Fresher || got.EarlyCareerCue != want.EarlyCareerCue || !strings.Contains(string(got.DetailsJSON), "text over site field") || !strings.Contains(string(got.DetailsJSON), tc.field) {
			t.Errorf("%s vs %s: %s", tc.field, tc.text, got.DetailsJSON)
		}
		replay, err := ExtractStoredCoverage(in.Title, in.Text, got.JobType, got.DetailsJSON)
		if err != nil || replay.Exp != want.Exp || replay.ExpSource != "rules" {
			t.Errorf("stored %s %+v %v", tc.text, replay, err)
		}
		reverted, err := ExtractStoredCoverage(in.Title, "", got.JobType, got.DetailsJSON)
		details, mergeErr := reverted.CoverageDetails(got.DetailsJSON)
		if err != nil || mergeErr != nil || reverted.ExpSource != "api" || strings.Contains(string(details), "text over site field") {
			t.Errorf("stale decision %s", details)
		}
	}
}

func TestKeepSiteYears(t *testing.T) {
	for _, body := range []string{
		"6 years of experience with Rust", "6 years of experience using Terraform", "6 years of Salesforce experience",
		"6 years of experience in banking and 2 years of experience in lending",
		"6 years of experience leading people", "6 years of professional experience preferred",
		"Nice to have: 6 years of industry experience", "Typically 6 years of experience",
		"Our company has 6 years of experience", "6 years of education", "Contract duration: 6 years", "Notice period: 6 months",
		"About us\n• 9 years of industry experience\n• 500 employees",
		"Redis experience: 7 years", "Experience: 8 years with Kubernetes",
		"Experience: 8 years. Experience: 3", "Experience: 6–8+ years",
		"Other openings: Designer - Experience: 6-9 years",
		"Experience: 6-9 years. Total experience: 7-8 years",
		"Level I: 6 years. Level II: 9 years of professional experience",
		"London: 6 years. Paris: 9 years of professional experience",
		"Experience: 2-5 years. 7 years of overall experience",
		"Experience: 4-8 years", "Experience: 1-2 years", "Experience: 24-36 months", "Experience: 3+ years",
	} {
		got := Run(Input{Title: "Engineer", Text: body, Experience: "2-4"})
		if got.ExpSource != "api" || !got.Exp.Known || got.Exp.Min != 2 || got.Exp.Max != 4 {
			t.Errorf("%s: %s", body, got.DetailsJSON)
		}
	}
	for _, tc := range []struct{ title, field, body string }{
		{"Engineering Intern", "0-1", "Our milestones\n• 8 years of industry experience"},
		{"Engineer 5-8 years", "2-4", "Experience: 6-8 years"},
		{"Engineer 6+ years", "2-4", "Build systems"},
		{"Engineer", "2+", "Experience: 6+ years"},
		{"Engineer", "18-24 months", "Experience: 2-4 years"},
	} {
		if got := Run(Input{Title: tc.title, Text: tc.body, Experience: tc.field}); got.ExpSource != "api" || !got.Exp.Known {
			t.Errorf("%+v: %s", tc, got.DetailsJSON)
		}
	}
}

func TestSiteFieldContext(t *testing.T) {
	for _, body := range []string{
		"Experience: 8+ years\nAt least 3 years of experience with Python",
		"Total experience: 8-9 years\nRelevant experience: Minimum 3 years of hands-on experience in Python",
		"8+ years of overall experience\n3 years of development experience using Ruby",
		"Minimum of eight years of professional experience. Our firm began 11 years ago.",
		"Bachelor’s degree with 8-9 years of manufacturing industry experience",
		"Job Title: Platform Engineer Location: Remote Experience Required: 8-9 years",
		"8+ years of hands-on platform engineering experience",
		"8 years of experience in production support with 2 years leading a team",
		"8-10 years of overall experience, including 3 years of hands-on implementation",
		"Requirements\n8 years of IT experience and at least 3 years with Linux",
	} {
		r := Run(Input{Title: "Platform Engineer", Text: body, Experience: "3-5"})
		if r.ExpSource != "rules" || !r.Exp.Known || r.Exp.Min != 8 {
			t.Errorf("%q: %s", body, r.DetailsJSON)
		}
	}
	for _, body := range []string{
		"With 3 9 years of professional experience", "Experience: 7 9 yrs",
		"Suggested:\n8 years of professional experience",
		"Suggested: 8 years of overall experience", "Ideally 8 years of work experience",
		"Preferably 8 years of industry experience", "A minimum of 8 years of professional experience would be a plus",
		"Experience: 8 years\nExperience: 3 years", "8 years of engineering experience\n3 years of professional experience",
		"8 years of hands-on Docker experience", "8 years of experience with Terraform and 2 years in testing",
		"Experience: 8-10 years\nBerlin: 4-6 years", "Experience: 8 years\nJunior: 4 years",
	} {
		r := Run(Input{Title: "Platform Engineer", Text: body, Experience: "3-5"})
		if r.ExpSource != "api" || !r.Exp.Known || r.Exp.Min != 3 || r.Exp.Max != 5 {
			t.Errorf("%q: %s", body, r.DetailsJSON)
		}
	}
}
