package filter

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestRelevanceDuties(t *testing.T) {
	tests := []struct {
		title, department, text string
		keep                    bool
		subs                    []string
	}{
		{"Specialist", "Technology", "At Acme, we build agentic AI products with PyTorch, TensorFlow and Java.\n\nReview accounts payable and match invoices.", false, nil},
		{"Processing Associate", "Non IT Services", "Requirements\nCoordinate payments and update case fields.", false, nil},
		{"Systems Engineer", "Technology", "Responsibilities\nSize turbines and configure power quality systems.\nPreferred\nPython and Kubernetes.", false, nil},
		{"Electrical Engineer", "Engineering", "Responsibilities\nDesign PCB layouts and capture schematics for board-level test.", true, []string{"board_hardware"}},
		{"Electrical Engineer", "Engineering", "Responsibilities\nLead NPI and PCB fabrication quality reviews.\nRequirements\nFamiliarity with PCB layout and schematics.", false, nil},
		{"Software Engineer", "", "Requirements\nBuild services. Familiarity with AI, LLM, GenAI, AI and GenAI.", true, []string{"software_general"}},
		{"Software Engineer", "", "Requirements\nBuild machine learning models with PyTorch and TensorFlow.", true, []string{"software_general", "ai_ml"}},
		{"Software Engineer", "", "Responsibilities\nBuild software for power systems. Experience with PCB and Verilog.", true, []string{"software_general"}},
		{"Technical Support Executive - Level 1 - Spanish", "Support", "", false, nil},
		{"Technical Support Engineer - Spanish", "Support", "", true, []string{"it_systems"}},
		{"Bash Developer - Freelance AI Trainer", "Coding", "", false, nil},
		{"Data Quality Analyst", "Operations", "Responsibilities\nReview claims submissions and run SQL scripts to perform day-to-day process steps. Prepare daily dashboards and scrub input data.", false, nil},
		{"Operations Analyst", "", "Responsibilities\nPerform statistical analysis of portfolio trends and build risk scorecards.\nRequirements\nHands-on SQL and Python.", true, []string{"data_analytics"}},
		{"Network Operations Manager", "", "Responsibilities\nCoordinate staffing and govern dashboards for a logistics network.\nRequirements\nExcel required. SQL and Python preferred.", false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.title, func(t *testing.T) {
			got := Classify(tc.title, tc.department, tc.text)
			if got.Keep != tc.keep || !sameSet(got.Subdomains, tc.subs) {
				t.Fatalf("decision %+v, want keep=%t subs=%v", got, tc.keep, tc.subs)
			}
		})
	}
}

func TestClassificationIgnoresEmployerCohortAndRepeatedPhrases(t *testing.T) {
	intro := "The enterprise platform applies Java, Terraform and Kubernetes in infrastructure spanning the entire customer fleet across many regions."
	stored := jd.Boilerplate{}
	stored.Observe(intro + "\n" + intro)
	stored.Observe(intro)
	if got := ClassifyWithBoilerplate("Specialist", "Technology", intro, stored); !got.Keep {
		t.Fatalf("two postings accidentally met the three-posting threshold: %+v", got)
	}
	stored.Observe(intro)
	if got := ClassifyWithBoilerplate("Specialist", "Technology", intro, stored); !got.Keep || !got.Unsure {
		t.Fatalf("repeated employer paragraph decided relevance: %+v", got)
	}
	for _, body := range []string{"Experience with microservices. Microservices. Microservices.", "Experience with PCB. PCB. PCB."} {
		if got := Classify("Software Engineer", "", body); !sameSet(got.Subdomains, []string{"software_general"}) {
			t.Fatalf("one repeated skill refined the role: %+v", got)
		}
	}
}

func TestCommercialEngineeringTitleWaitsForDuties(t *testing.T) {
	const browserStack = "SDE - Customer Engineering - Automation Testing - Selenium - Pre-sales - Post-sales"
	const engineering = "Responsibilities\nBuild Selenium test suites and maintain automated tests in source code. Integrate test frameworks into CI/CD pipelines."
	const selling = "Responsibilities\nLead product demos for leads and manage customer accounts. Meet quarterly sales quotas.\nRequirements\nExperience writing automated tests is preferred."
	for _, tc := range []struct {
		title, description string
		needsJD, keep      bool
		stage              string
		subs               []string
	}{
		{browserStack, engineering, true, true, StageJD, []string{"qa_test"}},
		{"DevOps Engineer, Customer Support", "Responsibilities\nBuild deployment pipelines and automate deployments.", true, true, StageJD, []string{"devops_cloud"}},
		{"Software Development Engineer - Customer Success", "Responsibilities\nDevelop and test software for customer integrations.", true, true, StageJD, []string{"software_general"}},
		{"SDE - Pre-sales", selling, true, false, StageJD, nil},
		{"Pre-sales Solutions Engineer", selling, false, false, StageTitle, nil},
		{"Sales Engineer", selling, false, false, StageTitle, nil},
		{"Pre-sales Solutions Consultant", selling, false, false, StageTitle, nil},
		{"Customer Success Manager", selling, false, false, StageTitle, nil},
	} {
		t.Run(tc.title, func(t *testing.T) {
			initial := Classify(tc.title, "", "")
			if initial.Keep || initial.NeedsJD != tc.needsJD {
				t.Fatalf("title-only decision %+v, want needsJD=%t", initial, tc.needsJD)
			}
			got := Classify(tc.title, "", tc.description)
			if got.Keep != tc.keep || got.Stage != tc.stage || !sameSet(got.Subdomains, tc.subs) ||
				tc.keep && !sameSet(got.Domains, []string{DomainSoftware}) {
				t.Fatalf("decision %+v, want keep=%t stage=%s subs=%v", got, tc.keep, tc.stage, tc.subs)
			}
		})
	}
}

func TestInsufficientEvidenceDoesNotHideAnObservedJob(t *testing.T) {
	for _, tc := range []struct {
		title, department, description, sub string
	}{
		{"Specialist", "Technology", "", "software_general"},
		{"Principal Engineer", "Technology", "Benefits\nFlexible hours.", "software_general"},
		{"Engineer", "Silicon Engineering", "See attached description.", "hardware_general"},
		{"SDE - Pre-sales", "", "Benefits\nFlexible hours.", "software_general"},
	} {
		got := ClassifyWithBoilerplate(tc.title, tc.department, tc.description, nil)
		if !got.Keep || !got.Unsure || got.NeedsJD || got.Reason != "insufficient_role_evidence" ||
			got.EvidenceStrength != "weak" || !sameSet(got.Subdomains, []string{tc.sub}) {
			t.Errorf("%s (%s): %+v", tc.title, tc.department, got)
		}
	}
	tech := Classify("Specialist", "Finance", "Responsibilities\nMaintain software systems for treasury.")
	if !tech.Keep || tech.Unsure {
		t.Fatalf("non-tech department hid actual software duties: %+v", tech)
	}
	nonTech := Classify("Technical Lead", "Finance", "Qualifications\nPrior team management.")
	if nonTech.Keep || nonTech.DropReason != "non_tech_department" {
		t.Fatalf("non-tech department with no tech duties: %+v", nonTech)
	}
}

func TestCustomerTechnicalWorkAndScopeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		title, desc string
		keep        bool
		sub         string
	}{
		{"Technical Delivery Manager", "Responsibilities\nPartner with business stakeholders and manage client relationships. Deploy cloud services and configure customer environments.", true, ""},
		{"Technical Account Manager - Pre-sales", "Responsibilities\nConfigure enterprise networks and migrate customer databases. Present product demos and guide technical handovers with customer teams.", true, "software_general"},
		{"Professional Services Consultant", "Responsibilities\nLead demos with stakeholders. Configure firewalls and migrate enterprise networks.", true, ""},
		{"Associate", "Responsibilities\nGuide customer demonstrations and collaborate with stakeholders.", true, "software_general"},
		{"Associate", "Responsibilities\nOwn sales quotas, qualify leads and close deals.", false, ""},
		{"Principal Engineer - Commercial Operations", "Responsibilities\nDesign enterprise systems for commercial teams.", true, "it_systems"},
		{"Freelance LLM Engineer", "Responsibilities\nDeploy machine learning models.", true, "ai_ml"},
		{"Freelance Data Annotator", "Responsibilities\nLabel response data.", false, ""},
		{"Metrology Engineer", "Responsibilities\nDevelop measurement methodologies for wafer process development.", true, "semiconductor_process"},
		{"Metrology Engineer", "Responsibilities\nProvide support to production processes in the cleanroom.", false, ""},
		{"Technical Support Engineer - Type Test", "Responsibilities\nCertify protection relays and type test switchgear. Read schematics for equipment setup.", false, ""},
		{"Embedded Software Engineer", "Responsibilities\nBuild firmware for plant equipment. Collaborate with manufacturing customers.", true, "embedded_firmware"},
		{"Switchgear Firmware Architect", "Responsibilities\nBuild firmware for plant equipment.", true, "embedded_firmware"},
	} {
		got := Classify(tc.title, "", tc.desc)
		if got.Keep != tc.keep || tc.sub != "" && !contains(got.Subdomains, tc.sub) {
			t.Errorf("%s: got %+v, want keep=%t sub=%q", tc.title, got, tc.keep, tc.sub)
		}
	}
}
