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

func TestPhysicalAndOfficeRoles(t *testing.T) {
	for _, title := range []string{
		"Deputy Construction Manager", "Senior Engineer – Mechanical", "Assistant Engineer, OHL",
		"Project Controls Associate", "Pipe Stress Specialist", "Senior Engineer - Civil Works",
		"Assistant Manager - Sales (On Field)", "Sales Executive – Outdoor", "Field Relationship Officer",
		"Manager - Administration", "Admin Assistant", "Assistant Manager - Accounts",
		"Mechanical Test Engineer II", "Production Quality Inspector", "Machining Supervisor", "Stores Incharge", "Resident Site Engineer", "Senior Quantity Surveyor",
		"Geotechnical Design Associate", "Town Planner", "Utility Relocation Engineer",
		"Distribution Line Inspector", "Senior Engineer – Power Transmission", "Piping Designer",
		"Assistant Manager – Front Office", "Back-office Executive", "Office Coordinator",
		"Senior Receptionist", "Executive Assistant to Director", "Front Desk Associate",
		"Territory Sales Officer", "Sales Representative (Field)", "Area Sales Manager",
		"Senior Billing Executive", "Invoice Processing Associate", "Accounts Clerk",
		"Computer Operator", "Junior Data Entry Operator", "Document Controller",
		"Workshop Supervisor", "Quality Engineer – Manufacturing", "QA/QC Inspector",
		"Assistant Manager, Supplier Quality", "Purchase Officer", "Deputy Manager - Procurement",
		"Stores Executive", "Senior Store Keeper", "Inventory Controller", "Warehouse Supervisor",
	} {
		for _, d := range []Decision{
			ClassifyListing(title, "IT"),
			ClassifyWithBoilerplate(title, "IT", "Responsibilities\nDeploy software applications and write Python scripts.", nil),
		} {
			if d.Keep || d.NeedsJD || d.Stage != StageTitle {
				t.Errorf("%s: %+v", title, d)
			}
		}
	}
}

func TestTradeDutyEvidence(t *testing.T) {
	for _, tc := range []struct{ title, work, sub string }{
		{"Front Office Systems Analyst", "Troubleshoot trading applications and configure order routing.", "it_systems"},
		{"Lease Implementation Consultant", "Configure billing workflows in the ERP platform.", "it_systems"},
		{"Product Designer - Public Health", "Design user flows and prototypes for mobile apps.", "ui_ux"},
		{"BIM Automation Specialist", "Write C# plugins to automate model checks.", "software_general"},
		{"CAD Automation Lead", "Develop Python scripts for drawing generation.", "software_general"},
		{"Utilities Test Engineer", "Run regression tests on web applications.", "qa_test"},
		{"Test Engineer", "Test Android and iOS releases.", "qa_test"},
		{"Senior Test Engineer", "Perform board bring-up and debug prototype PCBs.", "board_hardware"},
		{"Workshop Validation Engineer", "Validate electronic circuits on prototype boards.", "board_hardware"},
		{"Back Office Support Analyst", "Provide application support for trading desks.", "it_systems"},
	} {
		if d := ClassifyListing(tc.title, ""); !d.NeedsJD {
			t.Errorf("%s did not request duties: %+v", tc.title, d)
		}
		text := "Responsibilities\n" + tc.work
		for _, d := range []Decision{Classify(tc.title, "", text), ClassifyWithBoilerplate(tc.title, "", text, nil)} {
			if !d.Keep || d.Unsure || !contains(d.Subdomains, tc.sub) {
				t.Errorf("%s: %+v", tc.title, d)
			}
		}
	}
	for _, title := range []string{"BIM Automation Specialist", "CAD Automation Lead", "Leasing Software Coordinator"} {
		text := "About us\nWe develop software applications.\nResponsibilities\nPrepare drawings using CAD software.\nPreferred\nWrite automation scripts."
		if d := ClassifyWithBoilerplate(title, "IT", text, nil); d.Keep || d.NeedsJD {
			t.Errorf("%s: %+v", title, d)
		}
	}
}

func TestTechnicalDomainsInTradeTitles(t *testing.T) {
	for _, title := range []string{
		"DevOps Engineer - Test Environment", "Front Office Java Developer", "Product Owner - Public Health",
		"Construction Platform Backend Engineer", "Power Electronics Design Engineer", "Procurement SAP Consultant",
		"Field Sales Data Scientist", "Automotive Embedded Software Engineer", "Physical Design Engineer - ASIC",
		"Office Network Security Engineer", "Warehouse Robotics Firmware Engineer",
	} {
		if d := ClassifyWithBoilerplate(title, "", "", nil); !d.Keep || d.Unsure {
			t.Errorf("%s: %+v", title, d)
		}
	}
}

func TestTradeActionObjects(t *testing.T) {
	for _, tc := range []struct{ title, work string }{
		{"Billing Tech Lead - Subscriptions", "Build software applications and deploy APIs."},
		{"QA Lead - Test Environments", "Manage software testing and releases."},
		{"Front Office Engineer", "Configure and deploy trading systems."},
		{"BIM Coordinator - Automation", "Build custom tools with the design API."},
		{"Technical Consultant - Procurement", "Implement and configure procurement modules."},
		{"Design Automation Engineer", "Create plug-ins to automate drawing reviews."},
		{"BIM Computational Designer", "Write scripts for model conversion."},
		{"Billing Systems Engineer", "Deploy databases and administer cloud infrastructure."},
		{"Office IT Analyst", "Configure firewalls and maintain servers."},
		{"Test Environment Engineer", "Maintain test environments and automate deployments."},
		{"Front Office Analyst", "Support the trading platform and resolve application incidents."},
		{"Public Health Product Designer", "Prototype dashboards and user journeys for a SaaS application."},
		{"Structural Design Automation Engineer", "Use Python to automate drawing production."},
		{"BIM Technical Specialist", "Develop add-ins for the model authoring team."},
		{"Test Engineer", "Run functional tests on mobile devices."},
		{"QA Engineer - Billing Platform", "Verify software releases and report defects."},
		{"Electrical Validation Engineer - Utilities", "Bring up and debug custom controller boards."},
	} {
		if d := ClassifyWithBoilerplate(tc.title, "", "Responsibilities\n"+tc.work, nil); !d.Keep || d.Unsure {
			t.Errorf("%s: %+v", tc.title, d)
		}
	}
	for _, work := range []string{
		"Maintain drawings using design software.",
		"Test concrete samples using software.",
		"Develop layouts in drafting software.",
		"Inspect mechanical components and log results in SAP.",
	} {
		if d := ClassifyWithBoilerplate("Construction Automation Specialist", "", work, nil); d.Keep {
			t.Errorf("%s: %+v", work, d)
		}
	}
}
