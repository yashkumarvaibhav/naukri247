package filter

import "testing"

func TestTradeTitlesDecideBeforeDuties(t *testing.T) {
	for _, title := range []string{
		"Design Lead – Civil", "Principal Engineer, Highway Drainage", "QA Manager - Industrial Structures",
		"Rail Track Designer", "Engineer - Bridge Rehabilitation", "Water Networks Planner",
		"HVAC Commissioning Lead", "Plumbing Supervisor", "Fire Protection Designer", "Facade Consultant",
		"Electrical Engineer (Building Services)", "Architectural Draftsperson", "Building Architect II",
		"BIM Coordinator", "CAD Engineer - Industrial Buildings and Structures", "Environmental Field Sales Engineer", "CAD Drawing Technician", "Air Quality Advisor", "Environmental Planner",
		"Regional Field Sales Executive", "Lease Administration Analyst", "Leasing Officer",
		"Interior Design Lead", "Vigilance and Security Officer", "Guarding Supervisor", "Physical Security Analyst - Sites",
		"Office Administration Lead", "Administrative Support Coordinator",
	} {
		for _, d := range []Decision{
			ClassifyListing(title, "Cloud Engineering"),
			ClassifyWithBoilerplate(title, "Cloud Engineering", "Responsibilities\nBuild software and deploy APIs. Maintain servers in Python and Go.", nil),
		} {
			if d.Keep || d.Unsure || d.NeedsJD || d.Stage != StageTitle || d.DropReason != "excluded" {
				t.Errorf("%s: %+v", title, d)
			}
		}
	}
}

func TestTradeTitleTechnicalWork(t *testing.T) {
	for _, title := range []string{
		"Drainage GIS Specialist", "GIS Implementation Consultant", "Model Automation Specialist - Design API", "BIM Automation Engineer - Revit API",
		"Structural Design Software Developer", "Lease Administration Data Engineer",
		"SAP Functional Consultant - Manufacturing and Warehouse", "Oracle Fusion Analyst - Leasing",
		"WMS Support Engineer - Warehouse Operations", "Warehouse Engineering Manager",
		"Product Manager - Field Sales SaaS", "Bridge Monitoring Firmware Engineer",
		"HVAC Embedded Systems Engineer", "EDA CAD Engineer", "Physical Security Software Developer", "Robotics Developer - Building Services", "Bridge Controller PCB Design Engineer", "Vehicle Software Developer - Roads",
	} {
		d := ClassifyWithBoilerplate(title, "", "", nil)
		if !d.Keep || d.Unsure || d.NeedsJD {
			t.Errorf("%s: %+v", title, d)
		}
	}
}

func TestGenericTradeTitlesNeedDescription(t *testing.T) {
	for _, title := range []string{"Electrical Engineer", "Test Engineer", "Quality Engineer", "Project Manager", "Architect"} {
		if d := ClassifyListing(title, ""); !d.NeedsJD {
			t.Errorf("%s: %+v", title, d)
		}
	}
}
