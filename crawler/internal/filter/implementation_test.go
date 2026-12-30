package filter

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestAmbiguousDuties(t *testing.T) {
	for _, tc := range []struct {
		title, dept, body, reason string
	}{
		{"Associate", "Alliances", "We are a leading firm. We build APIs. Key Responsibilities: Run partner outreach and track the pipeline funnel.", "contrary_duties"},
		{"Associate", "Technology", "Maintain lists of potential resellers in CRM. Run outbound calls and follow up on opportunities.\nPreferred\nBuild partner APIs.", "contrary_duties"},
		{"Engineer", "Healthcare", "Follow quality procedures, perform root cause analysis and track corrective actions.\nRequirements\nSQL and Python.", "contrary_duties"},
		{"Analyst", "Healthcare", "Track process compliance and corrective actions. Perform statistical analysis and build Power BI dashboards.\nRequirements\nSQL and Python.", "jd_role"},
		{"Engineer", "Quality Assurance", "Responsibilities\nReview quality audits and coordinate corrective and preventive actions.\nRequirements\nKnowledge of software testing and QA.", "contrary_duties"},
		{"Associate", "Engineering", "Responsibilities\nMaintain leads and contact records in CRM.", "insufficient_role_evidence"},
		{"Business Analyst", "Finance", "Create reports for existing case types and data objects. Maintain case records in CRM.", "non_tech_department"},
		{"Specialist", "", "Implement Workday integrations. Identify process improvement opportunities. Maintain status reports.", "jd_role"},
		{"Analyst", "Operations", "Troubleshoot enterprise networks. Log tickets in the CRM.", "jd_role"},
		{"Business Analyst", "Finance", "Use Pega to update case status.\nPreferred\nConfigure case types and data objects.", "non_tech_department"},
		{"Analyst", "Operations", "Requirements\nExperience with Pega, SQL, Python, Excel and Power BI.", "non_tech_department"},
		{"Trainee", "QA", "Quality assurance. Excel, SQL, pandas, Python and Tableau.", "insufficient_role_evidence"},
		{"Quality Engineer", "", "Requirements\nCMMI and experience in internal audits.", "insufficient_role_evidence"},
		{"Quality Engineer", "", "Responsibilities\nConduct internal audits.\nPreferred\nDefine SDLC metrics and support release-quality planning.", "insufficient_role_evidence"},
		{"Engineer", "", "Healthcare clients require corrective actions.", "insufficient_role_evidence"},
		{"Associate", "", "Maintain a list of partners.", "insufficient_role_evidence"},
		{"Analyst", "Operations", "Design the case lifecycle and configure custom case types.", "jd_role"},
	} {
		d := ClassifyWithBoilerplate(tc.title, tc.dept, tc.body, nil)
		if d.Reason != tc.reason || d.Unsure != (tc.reason == "insufficient_role_evidence") {
			t.Errorf("%s / %s: want %s, got %+v", tc.title, tc.body, tc.reason, d)
		}
	}
}

func TestImplementationRequiresRoleEvidence(t *testing.T) {
	const repeated = "Design case lifecycles and configure case types and data objects for enterprise applications used throughout the organization."
	cohort := jd.Boilerplate{}
	for _, role := range []string{"Coordinator", "Consultant", "Analyst"} {
		cohort.Observe(role + "\n" + repeated)
	}
	for _, body := range []string{
		"About us\nWe build APIs. We configure case types and data objects.\nResponsibilities\nReview pending requests.",
		"Responsibilities\n" + repeated + "\nReview pending requests.",
	} {
		d := ClassifyWithBoilerplate("Business Analyst", "Operations", body, cohort)
		if d.Keep || d.Reason != "non_tech_department" {
			t.Fatalf("employer prose established systems work: %+v", d)
		}
	}
}

func TestElectronicsProductDuties(t *testing.T) {
	const body = "Benchmark consumer electronics hardware by price and features. Coordinate sample validation and document results."
	for _, tc := range []struct{ title, work, sub string }{
		{"Product Management Intern", body, "product_management"},
		{"Electrical Engineer", body + " Design PCB layouts and debug board-level circuits.", "board_hardware"},
	} {
		d := ClassifyWithBoilerplate(tc.title, "", tc.work, nil)
		if !d.Keep || d.Unsure || !sameSet(d.Subdomains, []string{tc.sub}) {
			t.Errorf("%s: %+v", tc.title, d)
		}
	}
}

func TestSystemIntegrationVersusAccounting(t *testing.T) {
	for _, work := range []string{
		"Implement enterprise software and configure financial modules. Integrate procurement with accounts payable.",
		"Configure the ERP finance module. Design interfaces between the general ledger and inventory.",
		"Implement and configure the accounting platform. Map and test integrations with accounts payable.",
	} {
		d := ClassifyWithBoilerplate("Consultant", "Finance", "Responsibilities\n"+work, nil)
		if !d.Keep || d.Unsure || d.Reason != "jd_role" || !sameSet(d.Subdomains, []string{"it_systems"}) {
			t.Errorf("%s: %+v", work, d)
		}
	}
	for _, work := range []string{
		"Use enterprise software for general ledger reconciliations. Process invoices in the ERP finance module.",
		"Implement accounting policies and configure reports in the ERP. Review accounts payable.",
		"Process invoices and reconcile the general ledger.\nPreferred\nImplement and configure the accounting platform. Map and test integrations with accounts payable.",
		"About us\nWe implement and configure enterprise software.\nResponsibilities\nPost invoices to accounts payable.",
	} {
		d := ClassifyWithBoilerplate("Consultant", "Finance", "Responsibilities\n"+work, nil)
		if d.Keep && !d.Unsure {
			t.Errorf("business use promoted: %s: %+v", work, d)
		}
	}
}

func TestEnterpriseDeliveryEvidence(t *testing.T) {
	const work = "Implement and configure a cloud ERP solution for customers. Integrate the purchasing module with the general ledger."
	if d := ClassifyListing("Functional Consultant", ""); !d.NeedsJD {
		t.Fatalf("list stage blocked detail: %+v", d)
	}
	for _, body := range []string{
		work,
		"Implementing and configuring financial modules. Designing and testing integrations between procurement and accounts payable.",
		"Implement the new business software. Configure workflows and integrate inventory with the general ledger.",
		"Configure financial modules and test integration with accounts payable. Train users to process invoices.",
		"Implementation and configuration of financial modules. Build interfaces with the general ledger.",
	} {
		d := ClassifyWithBoilerplate("Functional Consultant", "", "Responsibilities\n"+body, nil)
		if !d.Keep || d.Unsure || len(d.Primary) != 1 || d.Primary[0].ID != "it_systems" || d.Primary[0].Provenance != "duties" {
			t.Errorf("%s: %+v", body, d)
		}
	}
	repeated := jd.Boilerplate{}
	for _, title := range []string{"Associate", "Consultant", "Analyst"} {
		repeated.Observe(title + "\n" + work)
	}
	for _, body := range []string{
		"Responsibilities\nProcess invoices. Maintain the general ledger in ERP.",
		"Responsibilities\nImplement tax policies in ERP. Post invoices to accounts payable.",
		"Responsibilities\nConfigure reports in accounting software and reconcile the general ledger.",
		"Responsibilities\nUse the accounting platform to process invoices. Attend integration testing.",
		"Responsibilities\nImplement accounting policies in ERP. Configure reports in ERP for the finance team.",
		"Responsibilities\nMaintain the general ledger in ERP. Use automated integrations to post invoices.",
		"Responsibilities\nProcess invoices and reconcile the general ledger.\nRequirements\nExperience implementing and configuring enterprise software.",
		"Responsibilities\n" + work + "\nPost invoices to accounts payable.",
	} {
		d := ClassifyWithBoilerplate("Functional Consultant", "", body, repeated)
		if d.Keep && !d.Unsure {
			t.Errorf("routine use or non-duty evidence promoted: %s: %+v", body, d)
		}
	}
}
