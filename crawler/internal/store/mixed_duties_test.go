package store

import (
	"reflect"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func checkMixedDuties(t *testing.T) {
	const procedures = "Roles and Responsibilities\n" +
		"Assist in development and implementation of quality assurance programs, policies, and procedures. " +
		"Monitor process compliance, investigate non-conformances and follow up corrective actions. " +
		"Participate in CAPA. Follow established Quality Management System procedures."
	const dev = "Codes and configures programs, objects, components and packaged software. Delivers working functionality each sprint, changes existing code and follows test automation practices and corrective actions."
	for _, tc := range []struct {
		name, title, department, team, body string
		listing, primary                    string // empty for a drop, "unsure" for a hidden keep
	}{
		{"coordinated metrics", "Quality Engineer", "", "",
			`Key Responsibilities
● Ensure process compliance. ● Implement, maintain, and improve QMS processes across software-development projects. ● Conduct internal audits. ● Define, analyse, and report SDLC and project-quality metrics. ● Track corrective actions. ● Support release-quality planning, governance, documentation, and traceability.`,
			"needs_description", "qa_test"},
		{"coordinated measures", "Quality Specialist", "", "",
			"Responsibilities\nMonitor software development lifecycle and delivery quality indicators. Prepare release quality reviews. Track corrective actions.",
			"needs_description", "qa_test"},
		{"coordinated audit", "Quality Engineer", "", "",
			"Key Responsibilities\n● Conduct internal audits. ● Ensure process compliance. ● Track corrective actions. ● Support release-quality planning and traceability.\nQualifications\nDefine, analyse, and report SDLC and project-quality metrics. CMMI.",
			"needs_description", "unsure"},
		{"coordinated nonsoftware", "Quality Specialist", "", "",
			"Responsibilities\nMonitor supplier and project-quality indicators. Review quality procedures and track corrective actions. Prepare release quality reviews.",
			"needs_description", ""},
		{"coordinated variants", "Junior Growth PM, Monetization", "Product", "",
			`What you'll do
• Build paywall, checkout and onboarding variants (JSON config, HTML, CSS and JavaScript) and ship them through code review and CI.
• Set up and launch A/B tests.
• Own the in-app cross-sell surfaces: where offers appear, when, and to whom.
• Interpret experiment results with SQL.`,
			"department_role", "product_management"},
		{"coordinated features", "Growth PM", "Product", "",
			"Responsibilities\nCreate subscription and upgrade features and release them to customers. Own the upgrade flows. Analyze experiment results in SQL.",
			"department_role", "product_management"},
		{"coordinated results", "Growth Analyst", "Product", "",
			"Responsibilities\nBuild reports on subscription and upgrade features and ship them to stakeholders. Own the upgrade flows. Analyze experiment results in SQL.",
			"department_role", "data_analytics"},
		{"coordinated measurement", "Growth Analyst", "Product", "",
			"Build checkout variants and ship them through review. Own analytics for checkout surfaces. Interpret experiment results with SQL.",
			"department_role", "data_analytics"},
		{"coordinated separate work", "Growth Analyst", "Product", "",
			"Build checkout variants. Prepare reports and ship them to stakeholders. Own the upgrade flows. Analyze experiment results in SQL.",
			"department_role", "data_analytics"},
		{"coordinated implementation", "Associate Engineer", "Engineering", "",
			"Build checkout and onboarding variants (HTML, CSS and JavaScript) and ship them through code review and CI. Implement designs supplied by Product.",
			"needs_description", "frontend"},
		{"release quality", "Quality Engineer", "", "",
			"Roles and Responsibilities\nEnsure process compliance, improve QMS across software-development projects, conduct internal audits, define and report SDLC metrics, track corrective actions and support release-quality planning and traceability.",
			"needs_description", "qa_test"},
		{"generic audits", "Quality Engineer", "", "",
			"About us\nWe build software. We define SDLC metrics and support release-quality planning and traceability.\nResponsibilities\nEnsure process compliance, improve QMS across projects, conduct internal audits, define and report audit metrics and track corrective actions.\nRequirements\nCMMI.",
			"needs_description", ""},
		{"growth delivery", "Junior Growth PM, Monetization", "Product", "",
			"Build and ship paywall and checkout variants through code review and CI, launch A/B tests, own in-app cross-sell surfaces and interpret experiment results with SQL.",
			"department_role", "product_management"},
		{"growth analysis", "Growth Analyst, Monetization", "Product", "",
			"Analyze paywall and checkout variants, launch A/B tests, measure in-app cross-sell surfaces and interpret experiment results with SQL.",
			"department_role", "data_analytics"},
		{"sprint delivery", "Agile Dev Team Member", "Support Functions", "", dev,
			"needs_description", "software_general"},
		{"sprint with owner", "Agile Dev Team Member", "Support Functions", "",
			"Works with the product owner to refine user stories. " + dev,
			"needs_description", "software_general"},
		{"sprint frontend", "Agile Dev Team Member", "Support Functions", "",
			"Build reusable React components. " + dev,
			"needs_description", "frontend"},
		{"sprint automation", "Agile Dev Team Member", "Support Functions", "",
			"Build test automation frameworks for web applications. " + dev,
			"needs_description", "qa_test"},
		{"release audits", "Quality Engineer", "", "",
			"Ensure process compliance. Review QMS procedures and track corrective actions. Define software development lifecycle metrics and support release quality planning.",
			"needs_description", "qa_test"},
		{"growth reporting", "Growth Analyst, Monetization", "Product", "",
			"Deliver reports on checkout variants, own analytics for in-app cross-sell surfaces and interpret experiment results with SQL.",
			"department_role", "data_analytics"},
		{"sprint code changes", "Team Member", "Support Functions", "",
			"Work with a product owner. Code and configure software components. Make changes to existing source code and follow test automation practices.",
			"needs_description", "software_general"},
		{"procedures", "Graduate Engineer Trainee", "", "", procedures,
			"needs_description", ""},
		{"procedures with tools", "Graduate Engineer Trainee", "", "", procedures + "\nRequirements\nUse SQL, Python and Power BI to prepare monthly audit summaries.",
			"needs_description", ""},
		{"system validation", "Systems Engineer", "IOT", "Team",
			"Define system interfaces across hardware, firmware, and software. Prepare verification and validation plans. Execute functional, performance, and reliability tests. Participate in root cause analysis and corrective actions. Maintain compliance with quality processes.",
			"needs_description", "it_systems"},
		{"suite rollout", "Project Manager", "Enterprise Systems Implementation", "",
			"Lead Acme Suite WMS implementation projects end to end, including design, configuration, testing, go-live and ERP integration.",
			"needs_description", "it_systems"},
		{"components", "Associate Engineer", "Engineering", "",
			"Build reusable React components and follow test automation practices for web applications. Implement corrective actions.",
			"needs_description", "frontend"},
		{"integrations", "Associate Engineer", "Engineering", "",
			"Code application integrations. Implement corrective actions and follow test automation practices for software releases.",
			"needs_description", "software_general"},
		{"pipelines", "Specialist", "Data Engineering", "",
			"Build ELT workflows and maintain data pipelines. Conduct exploratory data analysis to investigate ingestion gaps.\nRequirements\nSQL, Python, Spark and Airflow.",
			"department_role", "data_engineering"},
		{"monetization", "PM, Monetization", "Product", "",
			"Own the monetization roadmap and prioritize the product backlog. Analyze experiment results to refine software pricing.\nRequirements\nSQL and Python.",
			"department_role", "product_management"},
		{"test automation", "Associate Engineer", "Engineering", "",
			"Build test automation frameworks for web applications. Maintain automated regression tests. Implement corrective actions.",
			"needs_description", "qa_test"},
		{"analysis", "Specialist", "Data Engineering", "",
			"Conduct exploratory data analysis of retention trends and analyze experiment results. Report pipeline defects to the engineering team.\nRequirements\nSQL and Python.",
			"department_role", "data_analytics"},
		{"rollout communications", "Project Manager", "Operations", "",
			"Lead communications for Acme Suite WMS implementation. Prepare training schedules and distribute attendance records.",
			"needs_description", ""},
		{"pipeline consumer", "Specialist", "Data Engineering", "",
			"Build dashboards from data pipelines. Conduct exploratory data analysis and report experiment results.\nRequirements\nSQL and Python.",
			"department_role", "data_analytics"},
		{"testing practices", "Associate Engineer", "Engineering", "",
			"Build tests for React components. Develop automated API tests for application integrations and document corrective actions.",
			"needs_description", "qa_test"},
		{"product experiments", "PM - Monetization", "Product", "",
			"Drive monetization strategy. Conduct exploratory data analysis and visualize experiment results.\nRequirements\nSQL and Python.",
			"department_role", "product_management"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dept := platform.JoinFields(tc.department, tc.team)
			list := filter.ClassifyListing(tc.title, dept)
			full := filter.ClassifyWithBoilerplate(tc.title, dept, tc.body, nil)
			body, _ := gzipText(tc.body)
			labels := HoldLabels{CountryCodes: []string{"IN"}, WorkMode: "onsite", Domains: []string{"software_it"}, Subdomains: []string{"software_general"}}
			got := classifyStored(tc.title, tc.department, tc.team, []string{"Pune"}, labels, body, nil)
			if !reflect.DeepEqual(full, got) || !reflect.DeepEqual(filter.Classify(tc.title, dept, tc.body), full) {
				t.Fatalf("inconsistent JD and preview: full=%+v stored=%+v", full, got)
			}
			if list.Reason != tc.listing || (!list.Keep && !list.NeedsJD) {
				t.Fatalf("expected listing %s, got %+v", tc.listing, list)
			}
			if tc.primary == "" {
				if got.Keep || got.NeedsJD || got.DropReason == "" {
					t.Fatalf("expected explicit exclusion, got %+v", got)
				}
			} else if tc.primary == "unsure" {
				if !got.Keep || !got.Unsure || got.NeedsJD || got.Reason != "insufficient_role_evidence" {
					t.Fatalf("expected hidden unsure, got %+v", got)
				}
			} else if !got.Keep || got.Unsure || got.NeedsJD || len(got.Primary) != 1 ||
				got.Primary[0].ID != tc.primary || got.Primary[0].Provenance != "duties" ||
				got.EvidenceStrength != "corroborated" || !sameSet(got.Subdomains, []string{tc.primary}) {
				t.Fatalf("expected confident primary %s, got %+v", tc.primary, got)
			}
			t.Logf("mixed duties %s listing=%s full+stored=%s unsure=%t primary=%v", tc.name, list.Reason, got.Reason, got.Unsure, got.Primary)
		})
	}
}

func TestTradeStoredDecision(t *testing.T) {
	for _, tc := range []struct {
		title, duties string
		keep          bool
	}{
		{"Site Supervisor", "Build software applications.", false},
		{"Lead Engineer - Production Tools", "Debug protocol layers from packet captures.", true},
		{"Test Engineer", "Support factory production.\nRequirements\nPython programming and Docker.", true},
		{"Billing Analyst", "Define data mappings for SAP.", true},
		{"Electrical Engineer", "Debug to component level.", true},
		{"Plant Controls Engineer", "Program PLCs for turbines.", true},
		{"Fire Systems Engineer", "Design sprinkler networks using Revit.", false},
		{"Territory Head", "Manage distributors and sales quotas.", false},
		{"Front Office Application Analyst", "Configure trading applications.", true},
		{"BIM Automation Consultant", "Use drawing software and SQL.", false},
		{"Test Engineer", "Debug circuit boards during board bring-up.", true},
	} {
		text := "Responsibilities\n" + tc.duties
		body, _ := gzipText(text)
		fresh := filter.ClassifyWithBoilerplate(tc.title, "", text, nil)
		stored := classifyStored(tc.title, "", "", []string{"Pune"}, HoldLabels{CountryCodes: []string{"IN"}}, body, nil)
		if !reflect.DeepEqual(fresh, stored) || stored.Keep != tc.keep || stored.Unsure || stored.NeedsJD {
			t.Errorf("%s: fresh=%+v stored=%+v", tc.title, fresh, stored)
		}
	}
}
