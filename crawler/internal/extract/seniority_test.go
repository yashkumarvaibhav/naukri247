package extract

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTitleSeniorityAndSuggestions(t *testing.T) {
	if SuggestedExperienceLabel != "Naukri24x7 suggested" {
		t.Fatal(SuggestedExperienceLabel)
	}
	senior, ok := bandFor("senior")
	lead, leadOK := bandFor("lead/staff")
	principal, principalOK := bandFor("principal")
	if !ok || !leadOK || !principalOK || senior.min != 5 || senior.max != 7 || lead.min != 6 || lead.max != 9 || principal.min != 10 || principal.max != 14 {
		t.Fatalf("bands senior=%+v lead=%+v principal=%+v", senior, lead, principal)
	}
	if senior.employers != 39 || senior.posts != 100 || lead.employers != 33 || lead.posts != 101 || principal.employers != 29 || principal.posts != 97 {
		t.Fatalf("receipts %+v %+v %+v", senior, lead, principal)
	}
	for _, cohort := range []string{"entry", "intern", "mid", "manager", "director+", "vp", "avp", "director", "head"} {
		if _, found := bandFor(cohort); found {
			t.Fatalf("%s has a numeric guess", cohort)
		}
	}

	cases := []struct {
		title, text, employment string
		seniority               string
		explicit                bool
		min, max                int
		open                    bool
		suggest                 string
		fresher                 bool
	}{
		{title: "Senior Backend Engineer", seniority: "senior", suggest: "senior"},
		{title: "Sr Software Engineer", seniority: "senior", suggest: "senior"},
		{title: "Sr. Software Engineer", seniority: "senior", suggest: "senior"},
		{title: "Sr.Engineer", seniority: "senior", suggest: "senior"},
		{title: "SR, Engineer", seniority: "senior", suggest: "senior"},
		{title: "Staff Engineer", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Staff Software Engineer", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Senior Staff SQA Engineer", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Member of Technical Staff", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Technical Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Tech Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Tech. Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Technical Leader", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Technical Delivery Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Team Leader", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Team Lead, Payments", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Team-Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Lead Software Engineer", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Lead Java full stack developer", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Power Automate and Power Apps Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Principal Software Engineer", seniority: "principal", suggest: "principal"},
		{title: "Senior Principal Engineer", seniority: "principal", suggest: "principal"},
		{title: "Jr. Engineer", seniority: "entry", fresher: true},
		{title: "Jr Engineer", seniority: "entry", fresher: true},
		{title: "Junior Developer", seniority: "entry", fresher: true},
		{title: "Trainee Software Engineer", seniority: "entry", fresher: true},
		{title: "Graduate Engineer Trainee", seniority: "entry", fresher: true},
		{title: "Fresher Software Engineer", seniority: "entry", fresher: true},
		{title: "Associate Software Engineer", seniority: "entry"},
		{title: "Engineering Manager", seniority: "manager"},
		{title: "Senior Engineering Manager", seniority: "manager"},
		{title: "Director of Engineering", seniority: "director+"},
		{title: "VP / Senior Principal Engineer", seniority: "director+"},
		{title: "VP of Engineering", seniority: "director+"},
		{title: "AVP, Platform Engineering", seniority: "director+"},
		{title: "Head of Engineering", seniority: "director+"},
		{title: "Lead Java Developer - Vice President", seniority: "director+"},
		{title: "Software Engineering Intern", seniority: "intern", fresher: true},
		{title: "Mid-level Engineer", seniority: "mid"},
		{title: "SRE"},
		{title: "Lead Generation Specialist"},
		{title: "Lead Gen Specialist"},
		{title: "Growth Lead"},
		{title: "Support Staff"},
		{title: "Customer Support Staff"},
		{title: "IT Support Staff"},
		{title: "Support Staff Engineer"},
		{title: "MDM Lead"},
		{title: "Manufacturing Group Leader"},
		{title: "Staffing Coordinator"},
		{title: "Lead Generation Team Lead", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Staff Engineer, Customer Support", seniority: "lead/staff", suggest: "lead/staff"},
		{title: "Senior Engineer", text: "5 years of experience", seniority: "senior", explicit: true, min: 5, max: 5},
		{title: "Senior Engineer", text: "0-2 years of experience", seniority: "senior", explicit: true, min: 0, max: 2},
		{title: "Senior Engineer", text: "Up to 3 years of experience.", seniority: "senior", explicit: true, max: 3},
		{title: "Lead Generation Specialist", text: "3 years of experience", seniority: "mid", explicit: true, min: 3, max: 3},
		{title: "Backend Engineer", text: "8+ years of experience", seniority: "lead/staff", explicit: true, min: 8, open: true},
		{title: "Junior Engineer", text: "2-4 years of experience", seniority: "entry", explicit: true, min: 2, max: 4},
	}
	for _, tc := range cases {
		got := Run(Input{Title: tc.title, Text: tc.text, Employment: tc.employment})
		if got.Seniority != tc.seniority {
			t.Errorf("%q seniority %q want %q", tc.title, got.Seniority, tc.seniority)
		}
		if got.Exp.Known != tc.explicit || (tc.explicit && (got.Exp.Min != tc.min || got.Exp.Max != tc.max || got.Exp.MaxNil != tc.open)) {
			t.Errorf("%q explicit %+v", tc.title, got.Exp)
		}
		if got.Fresher != tc.fresher {
			t.Errorf("%q fresher %v", tc.title, got.Fresher)
		}
		js := string(got.DetailsJSON)
		if tc.suggest == "" {
			if got.Suggested != nil || strings.Contains(js, "suggested_experience") {
				t.Errorf("%q unexpected suggestion %s", tc.title, js)
			}
		} else {
			band, found := bandFor(tc.suggest)
			if !found || got.Suggested == nil || got.Suggested.Cohort != tc.suggest || got.Suggested.Label != "Naukri24x7 suggested" || got.Suggested.MinYears != band.min || got.Suggested.MaxYears != band.max {
				t.Errorf("%q suggestion %+v", tc.title, got.Suggested)
			}
			if strings.Contains(js, `"exp_min"`) || strings.Contains(js, `"exp_max"`) {
				t.Errorf("%q suggestion leaked into explicit years %s", tc.title, js)
			}
			var details Details
			if err := json.Unmarshal(got.DetailsJSON, &details); err != nil {
				t.Fatal(err)
			}
			again := CanonicalDetails(got.DetailsJSON)
			if string(again) != string(got.DetailsJSON) {
				t.Errorf("%q details not canonical", tc.title)
			}
			if details.SuggestedExperience == nil || details.SuggestedExperience.Label != "Naukri24x7 suggested" || details.SuggestedExperience.Cohort != tc.suggest {
				t.Errorf("%q fact %+v", tc.title, details.SuggestedExperience)
			}
		}
		if tc.explicit && (strings.Contains(js, "suggested_experience") || got.Suggested != nil) {
			t.Errorf("%q explicit years mixed with suggestion %s", tc.title, js)
		}
	}

	paid := Run(Input{Title: "Senior Backend Engineer", Text: "Pay is 20-40 LPA."})
	if !paid.Pay.SalaryKnown || paid.Pay.SalaryMin != 2_000_000 || paid.Pay.SalaryMax != 4_000_000 {
		t.Fatalf("pay %+v", paid.Pay)
	}
	if paid.Suggested == nil || paid.Exp.Known {
		t.Fatalf("pay row %+v %+v", paid.Suggested, paid.Exp)
	}
	foreign := Run(Input{Title: "Staff Engineer", Text: "USD $120,000 - $150,000"})
	if foreign.Pay.SalaryKnown || foreign.Pay.Foreign == "" || foreign.Suggested == nil || foreign.Suggested.Cohort != "lead/staff" {
		t.Fatalf("foreign %+v suggestion %+v", foreign.Pay, foreign.Suggested)
	}
	fullTimeIntern := Run(Input{Employment: "Full-time", Title: "Internship Program Manager"})
	if fullTimeIntern.Seniority != "manager" || fullTimeIntern.Fresher || fullTimeIntern.Suggested != nil || fullTimeIntern.JobType != "full-time" {
		t.Fatalf("program manager %+v seniority %s fresher %v", fullTimeIntern.Suggested, fullTimeIntern.Seniority, fullTimeIntern.Fresher)
	}
}
