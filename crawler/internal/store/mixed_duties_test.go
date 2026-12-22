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
	for _, tc := range []struct {
		name, title, department, team, body string
	}{
		{"procedures", "Graduate Engineer Trainee", "", "", procedures},
		{"procedures with tools", "Graduate Engineer Trainee", "", "", procedures + "\nRequirements\nUse SQL, Python and Power BI to prepare monthly audit summaries."},
		{"system validation", "Systems Engineer", "IOT", "Team",
			"Define system interfaces across hardware, firmware, and software. Prepare verification and validation plans. Execute functional, performance, and reliability tests. Participate in root cause analysis and corrective actions. Maintain compliance with quality processes."},
		{"suite rollout", "Project Manager", "Enterprise Systems Implementation", "",
			"Lead Acme Suite WMS implementation projects end to end, including design, configuration, testing, go-live and ERP integration."},
		{"components", "Associate Engineer", "Engineering", "",
			"Build reusable React components and follow test automation practices for web applications. Implement corrective actions."},
		{"integrations", "Associate Engineer", "Engineering", "",
			"Code application integrations. Implement corrective actions and follow test automation practices for software releases."},
		{"pipelines", "Specialist", "Data Engineering", "",
			"Build ELT workflows and maintain data pipelines. Conduct exploratory data analysis to investigate ingestion gaps.\nRequirements\nSQL, Python, Spark and Airflow."},
		{"monetization", "PM, Monetization", "Product", "",
			"Own the monetization roadmap and prioritize the product backlog. Analyze experiment results to refine software pricing.\nRequirements\nSQL and Python."},
		{"test automation", "Associate Engineer", "Engineering", "",
			"Build test automation frameworks for web applications. Maintain automated regression tests. Implement corrective actions."},
		{"analysis", "Specialist", "Data Engineering", "",
			"Conduct exploratory data analysis of retention trends and analyze experiment results. Report pipeline defects to the engineering team.\nRequirements\nSQL and Python."},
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
			t.Logf("mixed duties %s listing=%s full+stored=%s unsure=%t primary=%v", tc.name, list.Reason, got.Reason, got.Unsure, got.Primary)
		})
	}
}
