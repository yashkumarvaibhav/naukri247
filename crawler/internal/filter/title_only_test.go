package filter

import (
	"reflect"
	"strings"
	"testing"
)

func TestMissingDescriptionEvidence(t *testing.T) {
	yes := []string{
		"Playwright-Technical Specialist-Testing Services", "Boomi Sr Technical Lead-App Development", "JDE Technical", "Technical Lead-App Development",
		"Sr Engineer-Cloud & Infra Engg", "Technical Specialist-Testing Services", "Senior Associate Technology L2_Python", "Technical Lead-Enterprise Apps",
		"JIRA Admin", "OIC Architect", "MS Fabric Architect", "Databricks Architect", "Palantir Foundry - Architect",
		"Service Now Testing - Technical Specialist", "Senior Associate Technology L1_Endur", "Technical Team Lead (.NET / SQL Server)",
		"SAP Techno-functional Consultant", "Oracle Technical Consultant", "Biztalk and Azure Tech Lead", "Teamcenter Developers",
		"Java Developer", "C++ Engineer", "C# Architect", ".NET Technical Lead", "PHP Engineer", "React Developer", "Salesforce Technical Consultant",
		"PostgreSQL Administrator", "MongoDB Admin", "GCP Architect", "AWS Engineer", "Terraform Technical Lead",
		"Selenium Tester", "Cypress Engineer", "Splunk Technical Consultant", "CyberArk Admin", "Okta Engineer",
		"VLSI Engineer", "Chip Design Engineer", "Embedded Engineer", "Robotics Software Engineer", "Hardware Development Engineer",
		"AUTOSAR Engineer", "Technical Specialist-BI", "Technical Specialist-Data Engg", "Technical Lead-Gen AI", "Cloud Administrator",
	}
	no := []string{
		"Architect", "Engineer", "Technical Lead", "Automation Engineer", "Senior Automation Engineer", "Subcontractor",
		"Playwright - Subcontractor", "Business Analyst (IT)", "SAP Business Analyst", "Java Project Manager", "AWS Program Manager",
		"Azure Delivery Manager", "SAP Functional Consultant", "Oracle Functional Consultant", "Sales Engineer - AWS", "Python Training Engineer",
		"Content Developer - Java", "RCM Specialist", "Coder - Professional", "Medical Coding Engineer", "Plant Engineer", "Assembly Engineer",
		"Quality Engineer", "Maintenance Engineer", "Electrical Engineer", "Solar Engineer", "Fibre Engineer", "Tower Engineer",
		"Data Entry", "MIS", "Production", "Operations", "Engineer - Production", "Test Lead", "Project Lead-App Development",
		"Azure Databricks", "JDE CNC", "Senior Technical Consultant", "Lead Consultant - Enterprise Apps", "Oracle Delivery Leader",
		"Senior Engineer - Search", "Engineer - Product Testing", "Robotics Engineering Intern", "Technical Officer", "Azure Architect - Pre-sales",
		"SAP Plant Engineer", "Python Developer Training", "AWS Technical Recruiter", "JDE Technical Project Manager", "ServiceNow Operations Engineer",
		"Go to Market Engineer", "Developer Relations - AWS", "Technical Lead - Marketing", "Engineering Manager", "Manager Technology / Python",
		"AWS Technical Writer", "Oracle Technical Salesman", "Technical Account Executive - Azure", "JDE Technical Trainer", "SAP Business-Analyst Engineer",
		"Java Technical Interviewer", "Solar-Power Engineer Azure", "Fibre Optic Engineer - AWS", "Cloud Engineer - Data-Entry",
	}
	for _, group := range []struct {
		titles []string
		want   bool
	}{{yes, true}, {no, false}} {
		for _, title := range group.titles {
			t.Run(title, func(t *testing.T) {
				if got := missingTitleRole(title, ""); (got != "") != group.want {
					t.Errorf("role %q, want match %t", got, group.want)
				}
				for _, dept := range []string{"", "Software Engineering", "Sales"} {
					for _, body := range []string{"", "  \n", "Responsibilities\nProcess invoices and reconcile the general ledger.", "Responsibilities\nBuild software applications and deploy services on AWS."} {
						before := classify(title, dept, body, nil, true)
						got := ClassifyWithBoilerplate(title, dept, body, nil)
						if before.Keep && before.Unsure && (group.want || title == "Senior Engineer - Search" && dept == "Software Engineering") && strings.TrimSpace(body) == "" {
							if !got.Keep || got.Unsure || got.Stage != StageTitle || got.EvidenceStrength != "strong" {
								t.Errorf("%q: missing promotion %+v", dept, got)
							}
						} else if !reflect.DeepEqual(before, got) {
							t.Errorf("%q %q: changed ordinary result", dept, body)
						}
					}
				}
			})
		}
	}
}

func TestDescriptionArrives(t *testing.T) {
	for _, title := range []string{"Playwright-Technical Specialist-Testing Services", "Boomi Sr Technical Lead-App Development", "JDE Technical", "Technical Lead-App Development"} {
		if !ClassifyListing(title, "").NeedsJD {
			t.Errorf("%s: skipped detail", title)
		}
		d := ClassifyWithBoilerplate(title, "", "", nil)
		if !d.Keep || d.Unsure {
			t.Errorf("%s: %+v", title, d)
		}
		d = ClassifyWithBoilerplate(title, "", "The company is hiring.", nil)
		if d.Keep && !d.Unsure {
			t.Errorf("%s: admission persisted", title)
		}
	}
}

// The positive rows from the public review sample exercise the complete
// observed classifier, including the fallback and existing exclusions.
func TestMissingTitleReview(t *testing.T) {
	for _, title := range []string{
		"Engineer - AI",
		"Robotics & AI Research Engineer",
		"Biztalk and Azure Tech Lead",
		"Boomi Sr Technical Lead-App Development",
		"EDI Technical- Sr Technical Lead-App Development",
		"Engineer-Cloud & Infra Engg",
		"JIRA Admin",
		"Manual Testing-Technical Specialist-Testing Services",
		"OIC Architect",
		"Palantir Foundry - Architect",
		"Playwright Senior Developer - Technical Lead-Testing Services",
		"Service Now- Sr Technical Lead-App Development",
		"Sr Lead Admin-Enterprise Apps",
		"Technical Lead-App Development",
		"Technical Lead-Enterprise Apps",
		"Technical Lead-Gen AI lead",
		"Technical Lead-service integration SME",
		"Technical Specialist-App Development",
		"Technical Specialist-BI",
		"Technical Specialist-Data Engg",
		"Technical Specialist - Service Now Testing",
		"Senior AUTOSAR Engineer",
		"TinyML Engineer",
		"Senior Engineer - Cloud Infra",
		"BI Architect",
		"Databricks Architect",
		"MS Fabric Architect",
		".NET Architect",
		".NET Technical Lead",
		"Technical Team Lead (.NET / SQL Server)",
		"Senior PHP Engineer",
		"Job Category: APLM Teamcenter Developers",
		"Cloud Administrator",
		"Lead Engineer - Java, Angular - Bangalore",
		"Senior Engineer - AI",
		"Staff Engineer – Observability Platform",
		"Senior Associate Technology L1_Endur",
		"Senior Associate Technology L2_Endur",
		"Senior Associate Technology L2_Python",
		"MQ Administrator",
		"Senior Field Application Engineer - VLSI",
	} {
		dept := ""
		if title == "Senior Engineer - AI" || title == "Staff Engineer – Observability Platform" {
			dept = "Engineering"
		}
		d := ClassifyWithBoilerplate(title, dept, "", nil)
		if !d.Keep || d.Unsure || d.Reason != MissingTitleReason {
			t.Errorf("%s: %+v", title, d)
		}
	}
}

func TestLaterDutiesDecide(t *testing.T) {
	for _, tc := range []struct {
		title, body string
		want        bool
	}{
		{"JDE Technical", "Follow quality procedures, perform root cause analysis and track corrective actions.", false},
		{"Engineer", "Build backend APIs using Java and Spring Boot. Deploy services on AWS and maintain Kubernetes clusters.", true},
	} {
		d := ClassifyWithBoilerplate(tc.title, "", "Responsibilities\n"+tc.body, nil)
		if (d.Keep && !d.Unsure) != tc.want || d.Reason == MissingTitleReason {
			t.Errorf("%s: %+v", tc.title, d)
		}
	}
}

func TestEmptyDescription(t *testing.T) {
	const title = "Automation engineer"
	for _, body := range []string{
		"", "  ", ".", ". .", "—", "JD", "jd:", "NULL NULL", "NA", "N/A", "TBD",
		"Job description", "Automation engineer JD", "AUTOMATION ENGINEER", "Engineer - Automation",
		"Area(s) of responsibility . Area(s) of responsibility .",
		"Responsibilities & Key Deliverables Experience Industry Preferred Qualifications General Requirements",
		"Responsibilities:", "Qualifications", "Experience", "Requirements", "Job Description: TBD",
		"Areas of responsibility", "Key Deliverables", "JD / NULL / NA",
	} {
		if !EmptyDescription(title, body) {
			t.Errorf("missed placeholder %q", body)
		}
	}
	for _, body := range []string{
		"Software Testing, performance testing", "SDET - API, Automation testing, Selenium",
		"Join our team as a Senior Engineer and help shape the future of API development.",
		"Test APIs", "Write code", "Java", "Go", "SQL", "C++", "5 years", "Remote",
		"Experience: 2", "Industry: Banking", "Qualifications: BSc", "Responsibilities: sell",
		"Automation engineer JD Selenium", "Build automation", "Engineer needed", "हिंदी", "管理",
		"General Requirements: Linux", "NULL audit", "JD Edwards", "QA", "Lead a team",
	} {
		if EmptyDescription(title, body) {
			t.Errorf("lost text %q", body)
		}
	}
	if d := ClassifyWithBoilerplate("JDE Technical", "", "JDE Technical JD", nil); d.Reason != MissingTitleReason {
		t.Errorf("placeholder decision %+v", d)
	}
}
