package store

import (
	"reflect"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestStoredDutyDecisions(t *testing.T) {
	const (
		channel    = "Channel Alliances Associate (Fresher)"
		trainee    = "Graduate Engineer Trainee"
		analyst    = "Pega Business Analyst"
		procedures = "Follow healthcare quality procedures. Audit process compliance and document corrective actions."
		outreach   = "Build partner lists, conduct outreach and track the funnel in CRM."
		cases      = "Design case lifecycles. Configure case types and data objects in App Studio."
	)
	labels := HoldLabels{CountryCodes: []string{"IN"}, WorkMode: "onsite",
		Domains: []string{"software_it"}, Subdomains: []string{"software_general"}}
	cities := []string{"Bengaluru"}
	for _, tc := range []struct {
		name, title, dept, team, description string
		reason, sub                          string // empty sub denotes a drop
	}{
		{"outreach", channel, "Partnerships", "Growth",
			"About us\nWe build APIs for cloud applications.\nResponsibilities\n" + outreach + "\nRequirements\nExcel, SQL, Python and Power BI.",
			"contrary_duties", ""},
		{"integrations", channel, "Sales", "Partnerships",
			"Responsibilities\nBuild and maintain partner API integrations. Develop web services for reseller onboarding.",
			"jd_role", "software_general"},
		{"quality", trainee, "Engineering", "Quality",
			"Responsibilities\n" + procedures + "\nRequirements\nQA, Excel, SQL, Python and Power BI.",
			"contrary_duties", ""},
		{"automation", trainee, "Clinical", "QA",
			"Responsibilities\nDevelop automated regression tests for healthcare software and maintain test suites. Verify corrective actions and process compliance.\nRequirements\nSelenium and pytest.",
			"jd_role", "qa_test"},
		{"software testing", trainee, "Healthcare", "Operations",
			"Build test automation for healthcare software. Check process compliance and record corrective actions.",
			"jd_role", "qa_test"},
		{"case design", analyst, "Case Management", "Operations",
			"Responsibilities\n" + cases, "jd_role", "it_systems"},
		{"implementation", "Business Analyst", "Finance", "Transformation",
			"Implement enterprise applications. Configure ERP workflows and migrate approval rules.",
			"jd_role", "it_systems"},
		{"platform user", analyst, "Case Management", "Operations",
			"Responsibilities\nMaintain customer records in CRM and close cases in Pega.\nRequirements\nPython, SQL and Power BI.",
			"non_tech_department", ""},
		{"platform alone", analyst, "Engineering", "Platform",
			"Experience with Pega App Studio.", "insufficient_role_evidence", "software_general"},
		{"pre-sales", "Pre-sales Solutions Engineer", "Sales", "Channel",
			"Responsibilities\nDeploy production applications. Build partner APIs. Deliver demos to prospects.",
			"jd_role", "software_general"},
		{"exploration", "Analytics Intern", "Engineering", "Insights",
			"Conduct exploratory data analysis of weekly retention and publish findings.\nRequirements\nHands-on SQL and Python.",
			"jd_role", "data_analytics"},
		{"model results", "Analyst", "Finance", "Operations",
			"Analyze demand model outputs and visualize simulation results using Tableau.",
			"jd_role", "data_analytics"},
		{"analytics", "Business Analyst", "Sales", "Operations",
			"Responsibilities\nPerform statistical analysis of the outreach funnel. Build Power BI dashboards.\nRequirements\nSQL and Python.",
			"jd_role", "data_analytics"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dept := platform.JoinFields(tc.dept, tc.team)
			if list := filter.ClassifyListing(tc.title, dept); !list.NeedsJD {
				t.Fatalf("listing must request responsibilities: %+v", list)
			}
			full := filter.ClassifyWithBoilerplate(tc.title, dept, tc.description, nil)
			body, _ := gzipText(tc.description)
			got := classifyStored(tc.title, tc.dept, tc.team, cities, labels, body, jd.Boilerplate{})
			if !reflect.DeepEqual(full, got) {
				t.Fatalf("full=%+v stored=%+v", full, got)
			}
			wantUnsure := tc.reason == "insufficient_role_evidence"
			if got.NeedsJD || got.Reason != tc.reason || got.Keep != (tc.sub != "") || got.Unsure != wantUnsure ||
				got.Keep && !sameSet(got.Subdomains, []string{tc.sub}) {
				t.Fatalf("want %s %q, got %+v", tc.reason, tc.sub, got)
			}
			if tc.sub == "it_systems" && (len(got.Primary) != 1 || got.Primary[0].ID != tc.sub ||
				got.Primary[0].Provenance != "duties" || got.EvidenceStrength != "corroborated") {
				t.Fatalf("unexpected role evidence: %+v", got.Evidence())
			}
		})
	}
}

func TestStoredImplementationWorksite(t *testing.T) {
	const title = "Business Analyst (Saudi Arabia)"
	body, _ := gzipText("Responsibilities\nConfigure case types and data objects.\nCandidates must work in Saudi Arabia.")
	labels := HoldLabels{CountryCodes: []string{"IN"}, WorkMode: "onsite"}
	got := classifyStored(title, "Finance", "Operations", []string{"Pune"}, labels, body, nil)
	if got.Keep || got.DropReason != "foreign_worksite" {
		t.Fatalf("systems work overrode confirmed worksite: %+v", got)
	}
}

// These examples preserve the structure of the independently reviewed duties
// without using any stored posting or company identifier.
func traceDutyReview(t *testing.T) {
	for _, tc := range []struct{ title, dept, team, body string }{
		{"Pega Business Analyst", "Core Operations", "Technology",
			"Responsibilities\nTranslate business processes into case lifecycle designs with stages and steps.\nUse App Studio to capture and configure application requirements, including case types, data objects, specifications and low-code application setup."},
		{"Systems Engineer", "IOT", "Team",
			"Define interfaces across hardware, firmware and software. Execute validation tests. Monitor process compliance and follow up on corrective actions."},
		{"MES Engineer", "Solutions", "",
			"Configure, test and deploy manufacturing execution software under GMP. Ensure process compliance and document corrective actions."},
		{"Integration Consultant", "Engineering", "",
			"Build Workday interfaces to exchange payroll data."},
		{"Functional Consultant", "Technology", "",
			"Design and configure SAP SuccessFactors to implement performance review workflows."},
		{"Project Manager", "Technology", "",
			"Lead WMS implementation across distribution centers."},
		{"Reporting Analyst", "Analytics", "",
			"Responsibilities\nBuild automated dashboards for order quality.\nRequirements\nSQL and Python."},
		{"Analytics - Intern", "Analytics", "",
			"What You Will Do\nConduct rigorous exploratory data analysis to identify retention trends.\nRequirements\nHands-on SQL and Python."},
	} {
		dept := platform.JoinFields(tc.dept, tc.team)
		list := filter.ClassifyListing(tc.title, dept)
		full := filter.ClassifyWithBoilerplate(tc.title, dept, tc.body, nil)
		body, _ := gzipText(tc.body)
		got := classifyStored(tc.title, tc.dept, tc.team, []string{"Pune"}, HoldLabels{CountryCodes: []string{"IN"}, WorkMode: "onsite"}, body, nil)
		if !reflect.DeepEqual(full, got) {
			t.Errorf("%s full=%+v stored=%+v", tc.title, full, got)
		}
		t.Logf("review trace %q listing=%s full+stored=%s unsure=%t roles=%v", tc.title, list.Reason, got.Reason, got.Unsure, got.Subdomains)
	}
}
