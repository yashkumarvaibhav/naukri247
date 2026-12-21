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
		{"lifecycle deliverables", "Pega Business Analyst", "Core Operations", "Technology",
			"Responsibilities\nTranslate business processes into case lifecycle designs with stages and steps.\nUse App Studio to capture and configure application requirements, including case types, data objects, specifications and low-code application setup.",
			"jd_role", "it_systems"},
		{"connected systems", "Systems Engineer", "IOT", "Team",
			"Define interfaces across hardware, firmware and software. Execute validation tests. Monitor process compliance and follow up on corrective actions.",
			"jd_role", "it_systems"},
		{"execution software", "MES Engineer", "Solutions", "",
			"Configure, test and deploy manufacturing execution software under GMP. Ensure process compliance and document corrective actions.",
			"jd_role", "it_systems"},
		{"enterprise interfaces", "Integration Consultant", "Engineering", "",
			"Build Workday interfaces to exchange payroll data.",
			"jd_role", "it_systems"},
		{"hr platform configuration", "Functional Consultant", "Technology", "",
			"Design and configure SAP SuccessFactors to implement performance review workflows.",
			"jd_role", "it_systems"},
		{"warehouse rollout", "Project Manager", "Technology", "",
			"Lead WMS implementation across distribution centers.",
			"jd_role", "it_systems"},
		{"automated reports", "Reporting Analyst", "Analytics", "",
			"Responsibilities\nBuild automated dashboards for order quality.\nRequirements\nSQL and Python.",
			"jd_role", "data_analytics"},
		{"separate analytics requirements", "Analytics - Intern", "Analytics", "",
			"What You Will Do\nConduct rigorous exploratory data analysis to identify retention trends.\nRequirements\nHands-on SQL and Python.",
			"jd_role", "data_analytics"},
		{"case entry", analyst, "Core Operations", "Technology",
			"What You Will Do\nEnter cases in App Studio and update case status in Pega. Follow existing stages and steps. Review case types, data objects and specifications.\nRequirements\nSQL, Python and Tableau.",
			"non_tech_department", ""},
		{"application familiarity", analyst, "Core Operations", "Technology",
			"Requirements\nExperience with Pega App Studio, Excel, Python, SQL and Power BI.",
			"non_tech_department", ""},
		{"workflow design", "Consultant", "Operations", "Delivery",
			"Map business rules into case life cycle designs. Configure application components including:\n• Case types\n• Data objects",
			"jd_role", "it_systems"},
		{"process audits", "Systems Engineer", "IOT", "Team",
			"Review quality procedures, audit process compliance and track corrective actions.\nPreferred\nDefine software interfaces and perform validation tests.",
			"contrary_duties", ""},
		{"compliance alone", "Engineer", "Solutions", "",
			"Monitor process compliance and document corrective actions.",
			"insufficient_role_evidence", "software_general"},
		{"routine hr", "Functional Consultant", "Core Operations", "Technology",
			"Update employee records in Workday and log cases in SAP SuccessFactors.",
			"non_tech_department", ""},
		{"interface user", "Integration Consultant", "Core Operations", "Technology",
			"Review Workday interface status and enter missing employee records in Workday.",
			"non_tech_department", ""},
		{"process quality", "MES Engineer", "Solutions", "",
			"Audit quality procedures for GMP documentation. Review process compliance and track corrective actions. Use MES reports.",
			"contrary_duties", ""},
		{"warehouse deployment", "Consultant", "Operations", "",
			"Lead the implementation of a warehouse management system across new sites.",
			"jd_role", "it_systems"},
		{"routine warehouse", "Project Manager", "Operations", "",
			"Use the warehouse management system to check inventory. Attend WMS implementation training.",
			"non_tech_department", ""},
		{"dashboard reader", "Reporting Analyst", "Operations", "",
			"Review automated dashboards and export daily totals.\nPreferred\nSQL and Python.",
			"non_tech_department", ""},
		{"optional tools", "Analytics - Intern", "Analytics", "",
			"What You Will Do\nConduct rigorous exploratory data analysis.\nPreferred\nSQL and Python.",
			"insufficient_role_evidence", "software_general"},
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
			if direct := filter.Classify(tc.title, dept, tc.description); !reflect.DeepEqual(direct, full) {
				t.Fatalf("direct=%+v observed=%+v", direct, full)
			}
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
