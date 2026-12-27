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

// Each row pairs technology jobs with a different family of trade wording.
// Require a viable listing decision and a visible result on observed duties.
func TestTechnologyAcrossTradeGroups(t *testing.T) {
	for _, pair := range [][2]string{
		{"Engineering Manager - Civil Structures Team", "Infrastructure Architect - Roads and Bridges"},
		{"Platform Engineer, Rail Track Design", "Engineering Manager - Railway Alignment Tools"},
		{"Infrastructure Architect - Water Networks", "Platform Engineer, Flood and Drainage Models"},
		{"Engineering Manager, HVAC Controls Team", "Infrastructure Architect - Fire Safety Services"},
		{"Platform Engineer - Building Architecture", "Engineering Manager - Building Electrical Models"},
		{"Infrastructure Architect, Interior Design Suite", "Platform Engineer - Wayfinding"},
		{"Engineering Manager - BIM Tools", "Infrastructure Architect - CAD Drawings"},
		{"Platform Engineer - Air Quality", "Engineering Manager, Public Health Services"},
		{"Infrastructure Architect, Field Sales", "Platform Engineer - Lease Renewals"},
		{"Engineering Manager - Security Officer Portal", "Infrastructure Architect - Watchman Service"},
		{"Platform Engineer - Back Office", "Engineering Manager - Office Administration Suite"},
		{"Infrastructure Architect - Admin Support", "Platform Engineer, Administrative Assistant Tools"},
		{"Engineering Manager - Construction Kit", "Infrastructure Architect - Quantity Surveying"},
		{"Platform Engineer - Town Planning", "Engineering Manager - Land Surveying Tools"},
		{"Infrastructure Architect - Metro Rail", "Platform Engineer, Traffic Engineering"},
		{"Engineering Manager - Scaffolding Team", "Infrastructure Architect - Piping Models"},
		{"Platform Engineer - Mechanical Simulation", "Engineering Manager, Project Controls"},
		{"Infrastructure Architect - Cost Estimator", "Platform Engineer, Fit-out Planning"},
		{"Engineering Manager - Utilities Team", "Infrastructure Architect, Substations"},
		{"Platform Engineer - Power Distribution", "Engineering Manager - Switchgear Monitoring"},
		{"Infrastructure Architect, Street Lighting", "Platform Engineer - Transmission Line Monitoring"},
		{"Engineering Manager - Waste Management", "Infrastructure Architect - Chillers"},
		{"Platform Engineer, Sanitation Analytics", "Engineering Manager - Storm Water Models"},
		{"Infrastructure Architect - Front Desk", "Platform Engineer - Office Operations"},
		{"Engineering Manager - Accounts Portal", "Infrastructure Architect - Manager Administration"},
		{"Platform Engineer - Executive Assistant", "Engineering Manager - Admin Staff Tools"},
		{"Infrastructure Architect - Facilities Manager Suite", "Platform Engineer, Facility Coordinators"},
		{"Engineering Manager - Area Sales Tools", "Platform Engineer - Sales Representatives"},
		{"Infrastructure Architect - Billing Operations", "Platform Engineer - Invoicing Assistants"},
		{"Engineering Manager - Billing Services", "Infrastructure Architect - Supervisor Invoicing Suite"},
		{"Platform Engineer - Invoice Processing", "Engineering Manager - Cashier Services"},
		{"Infrastructure Architect - Document Control", "Platform Engineer - Accounts Payable"},
		{"Engineering Manager - Bookkeepers Portal", "Platform Engineer, Bookkeeper Workflows"},
		{"Engineering Manager - AI Factory", "Infrastructure Architect - Supplier Quality"},
		{"Platform Engineer - QA/QC Tools", "Engineering Manager - Production Quality"},
		{"Infrastructure Architect, CNC Operators", "Platform Engineer - CNC Machinists Portal"},
		{"Engineering Manager - App Stores", "Infrastructure Architect - Procurement Services"},
		{"Platform Engineer, Inventory Control", "Engineering Manager - Stock Management Tools"},
		{"Infrastructure Architect - Warehouse Operations", "Platform Engineer, Material Planners"},
		{"Engineering Manager - Dispatch Executives Portal", "Infrastructure Architect, Dispatch Officers"},
	} {
		for _, title := range pair {
			if !tradeWork.MatchString(title) {
				t.Errorf("missing trade coverage for %q", title)
			}
			checkVisibleTech(t, title, "Responsibilities\nDeploy cloud infrastructure and maintain production APIs.")
		}
	}
}

func checkVisibleTech(t *testing.T, title, text string) {
	t.Helper()
	if d := ClassifyListing(title, ""); !d.Keep && !d.NeedsJD {
		t.Errorf("premature exclusion %q", title)
	}
	if d := ClassifyWithBoilerplate(title, "", text, nil); !d.Keep || d.NeedsJD || d.Unsure {
		t.Errorf("lost %q: %+v", title, d)
	}
}

func TestTradeRoleAndObject(t *testing.T) {
	for _, title := range []string{
		"Engineering Manager - Data Factory", "Staff Engineer, Feature Store", "Architect - Software Factory",
		"App Stores – Staff Engineer", "Construction Kit | Principal Engineer",
		"Reliability Engineer - App Stores", "Principal Engineer - Construction Kit",
	} {
		checkVisibleTech(t, title, "Build distributed services and deploy APIs.")
	}
	for _, title := range []string{
		"SAP Materials and Procurement Consultant", "Configuration Specialist - Purchasing - ERP",
		"Architect, Supplier Quality and Logistics, Oracle", "ServiceNow Facilities Administrator",
		"Salesforce Field Sales Functional Consultant", "Administrator - Workday Accounts Payable",
	} {
		if d := ClassifyListing(title, ""); !d.Keep || d.Unsure || !contains(d.Subdomains, "it_systems") {
			t.Errorf("enterprise role %q: %+v", title, d)
		}
	}
	for _, title := range []string{
		"ERP Training Consultant", "Workday Training Specialist", "Supplier Quality Engineer", "Stores Assistant", "Inventory Executive", "Accounts Officer",
		"Executive Assistant", "Front Desk Officer", "Transmission Line Designer", "Transmission Tower Design Engineer",
		"Project Supervisor - Building Site", "Electrical Engineer - Power Plant", "Procurement Manager, SAP User",
	} {
		if d := ClassifyWithBoilerplate(title, "IT", "Use CRM, ERP, Python and Excel for reports.", nil); d.Keep || d.NeedsJD {
			t.Errorf("physical or business role %q: %+v", title, d)
		}
	}
}

func TestSharedRoleDuties(t *testing.T) {
	for _, pair := range [][2]string{
		{"Resident Engineer", "Configure customer routers and troubleshoot routing protocols."},
		{"BIM Administrator", "Configure access permissions and administer the collaboration platform."},
		{"Document Control Administrator", "Maintain user accounts and configure document workflows."},
		{"Senior Test Engineer", "Responsibilities\nReview results.\nQualifications\nExperience testing web and mobile applications."},
		{"Test Engineer - III", "Qualifications\nPython, Kubernetes, and containerized test harnesses."},
		{"Test Engineer II", "Requirements\nBuild Python test systems with Docker containers."},
		{"Test Engineer", "Qualifications\nExperience with automated test equipment."},
		{"Senior Test Engineer II", "Requirements\nExperience in web and mobile testing."},
		{"Lead Test Engineer", "Perform hardware-in-the-loop validation."},
		{"Senior Delivery Lead", "Own production cutovers and on-call escalation."},
		{"Delivery Manager", "Lead cutover and rollback for production migrations. Own on-call readiness."},
		{"Migration Lead - Utilities", "Coordinate production migration, cutover and rollback."},
		{"Electrical Engineer", "Own board-level debugging for network switches."},
		{"Senior Electrical Engineer", "Manage hardware lifecycle for server and networking equipment."},
		{"Engineer - Electrical", "Board level debug and system hardware architecture."},
		{"Electrical Design Engineer", "Define system hardware architecture for routers."},
	} {
		checkVisibleTech(t, pair[0], pair[1])
	}
	for _, pair := range [][2]string{
		{"Resident Engineer", "Supervise construction crews and inspect concrete on site."},
		{"BIM Administrator", "Track drawing revisions and file paperwork."},
		{"Document Control Administrator", "Register and distribute project documents."},
		{"Test Engineer", "Perform mechanical tests on steel.\nPreferred\nPython and Docker."},
	} {
		if d := ClassifyWithBoilerplate(pair[0], "", pair[1], nil); d.Keep && !d.Unsure {
			t.Errorf("nontechnical %q: %+v", pair[0], d)
		}
	}
}

// Exercise remaining alternatives with both role-first and domain-first wording.
func TestTradeObjectVariants(t *testing.T) {
	for _, object := range []string{
		"Structural", "Highways", "Pavements", "Tunnels", "Airfields", "Track Alignment",
		"Permanent Way", "Rail Trackwork", "Wastewater", "Sewerage", "Hydrology", "Hydraulics",
		"Irrigation", "Building Services", "MEP", "Plumbing", "Firefighting", "Facades",
		"Electrical Design for Buildings", "Building and Site Electrical", "Architectural",
		"Landscape Architect", "Urban Design", "Interior Architect", "Building Information Modeling",
		"Revit", "AutoCAD", "CAD Technician", "CAD Automation", "Draughting", "Draftsman",
		"Environmental", "Environment Safety", "Ecology", "Ecologists", "Sustainability",
		"Sales - Field", "Leasing", "Tenancy", "Property Management", "Security Personnel",
		"Security Supervisors", "Front Office", "Office Manager", "Administrative Officers",
		"Site Inspectors", "Resident Engineer", "Geotechnical", "Town Planners", "Urban Planners",
		"Transport Planners", "Railways", "Trackwork", "Viaducts", "Transportation Engineering",
		"Concrete", "Steel Detailing", "Masonry", "Pipe Layout", "OHL", "CFD",
		"Instrumentation and Control", "Building Design", "Estimation Engineer", "Utility Relocation",
		"Switchyards", "HVDC", "Electrical Maintenance", "Overhead Lines", "Electrical Distribution",
		"Earthing", "Solar PV", "Wind Turbines", "Boilers", "Fire Alarm", "Public Health Engineering",
		"Sewage", "Reception", "Personal Assistants", "Secretarial", "Administrative Associates",
		"Sales Officers - Territory", "Field Marketing", "Business Development Executives",
		"Medical Billing", "Bill Processing", "Clerks", "Clerical", "Typists", "Stenographers",
		"Computer Operators", "Data Entry", "Workshop", "Shop Floor", "Machine Shop",
		"Fabrication Shop", "Assembly Line", "Quality Inspection", "QC Engineers", "Plant Operators",
		"Purchasing", "Buyers", "Store Managers", "Store Keepers", "Dispatch Supervisors",
		"Power Lines", "Tower Design", "Transmission Towers", "Building Sites", "Project Supervision",
	} {
		if !tradeWork.MatchString(object) {
			t.Errorf("missing trade variant %q", object)
		}
		checkVisibleTech(t, "Engineering Manager - "+object+" Portal", "Lead software engineering for the portal.")
		checkVisibleTech(t, object+" Tools - Infrastructure Architect", "Deploy cloud infrastructure.")
	}
}

func TestSharedRoleEvidenceBoundaries(t *testing.T) {
	for _, title := range []string{"Resident Engineer", "Building Information Systems Administrator", "Document Platform Administrator"} {
		if !ClassifyListing(title, "").NeedsJD {
			t.Errorf("expected duties for %s", title)
		}
		if d := ClassifyWithBoilerplate(title, "", "Coordinate site supervision and file construction paperwork.", nil); d.Keep {
			t.Errorf("paperwork kept for %s", title)
		}
		if d := ClassifyWithBoilerplate(title, "", "", nil); !d.Unsure {
			t.Errorf("missing duties for %s: %+v", title, d)
		}
	}
	for _, title := range []string{"Electrical Engineer", "Hardware Engineer", "Electrical Design Engineer"} {
		d := ClassifyWithBoilerplate(title, "", "Own system hardware architecture for network equipment.", nil)
		if d.Unsure || !contains(d.Domains, DomainHardware) {
			t.Errorf("missing electronics domain for %s: %+v", title, d)
		}
	}
	for _, text := range []string{
		"Responsibilities\nCheck measurements.\nPreferred\nWeb application testing with Selenium.",
		"About us\nWe build automated test equipment.\nRequirements\nExcel and Python.",
		"Responsibilities\nPerform mechanical tests.\nRequirements\nFamiliarity with Python and Docker.",
	} {
		if d := ClassifyWithBoilerplate("Test Engineer", "", text, nil); d.Keep && !d.Unsure {
			t.Errorf("unsupported testing decision for %q: %+v", text, d)
		}
	}
}
