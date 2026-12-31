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
		"Java Developer", "C++ Engineer", "C# Architect", ".NET Technical Lead", "PHP Engineer", "React Developer",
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
	}
	for _, group := range []struct {
		titles []string
		want   bool
	}{{yes, true}, {no, false}} {
		for _, title := range group.titles {
			t.Run(title, func(t *testing.T) {
				if got := missingTitleRole(title); (got != "") != group.want {
					t.Errorf("role %q, want match %t", got, group.want)
				}
				for _, dept := range []string{"", "Software Engineering", "Sales"} {
					for _, body := range []string{"", "  \n", "Responsibilities\nProcess invoices and reconcile the general ledger.", "Responsibilities\nBuild software applications and deploy services on AWS."} {
						before := classify(title, dept, body, nil, true)
						got := ClassifyWithBoilerplate(title, dept, body, nil)
						if before.Keep && before.Unsure && group.want && strings.TrimSpace(body) == "" {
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
