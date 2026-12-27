package filter

import "testing"

func TestTechnicalObjects(t *testing.T) {
	for _, pair := range [][2]string{
		{"Staff Engineer, Production Development", "Analyse packet captures and software traces to isolate faults."},
		{"Lead Engineer - Production Dev and Test Automation", "Debug protocol layers using log files."},
		{"Principal Engineer | Production Engineering", "Investigate crash dumps with debuggers."},
		{"Production Engineering - Software Developer", "Write regression tests for service failures."},
		{"Systems Engineer, Production Reliability", "Find root causes across the software stack from logs."},
		{"Production Support - Senior Engineer", "Inspect packet captures and debug protocol errors."},
		{"Engineer II, Production Tools", "Correlate stack traces with application logs."},
		{"Test Automation Engineer - Production Engineering", "Build test harnesses for distributed services."},
		{"Production Engineer, Backend Software", "Debug application crashes using stack traces."},
		{"Technical Lead, Production Diagnostics", "Perform root cause analysis with protocol traces."},
		{"Test Engineer", "Review factory production yields.\nQualifications\nPython programming, Docker and TCP/IP."},
		{"Staff Test Engineer", "Run NPI trials.\nRequirements\nProgramming in Python and container orchestration."},
		{"Test Engineer III", "Conduct thermal analysis.\nQualifications\nPython, Kubernetes and network protocols."},
		{"Lead Test Engineer II", "Check mechanical assembly.\nRequirements\nWrite Python test scripts with Docker."},
		{"Principal Test Engineer", "Support new product introduction.\nRequirements\nPython, containers and networking."},
		{"Senior Test Engineer IV", "Measure power quality.\nQualifications\nExperience in software testing."},
		{"Junior Test Engineer", "Assist factory production.\nRequirements\nAutomated web application testing."},
		{"Test Engineer - Lead", "Perform thermal simulation.\nQualifications\nContainerized workloads, networks and Python."},
		{"Billing Analyst", "Design data mappings and transformation rules for SAP FICO."},
		{"Senior Analyst - Billing", "Define file formats and field mappings in Oracle Financials."},
		{"Invoicing Analyst II", "Develop data transformation logic for Workday."},
		{"Finance Analyst", "Specify source-to-target mappings for SAP FI."},
		{"Analyst, Invoicing", "Create interface file layouts for NetSuite."},
		{"Revenue Systems Analyst", "Maintain SAP data mapping specifications."},
		{"Billing Operations Analyst", "Design inbound file formats for Dynamics 365."},
		{"Accounting Analyst", "Define field transformations in PeopleSoft."},
		{"Lead Billing Analyst - SAP", "Build data mappings for journal imports."},
		{"Analyst - Accounts Payable", "Document source to target mappings for Oracle ERP."},
		{"Electrical Engineer II", "Define system hardware architecture."},
		{"Electrical Design Specialist", "Debug down to component level on routers."},
		{"Lead Hardware Engineer", "Trace faults down to board level."},
		{"Engineer - Electrical", "Own the hardware life cycle of networking products."},
		{"Board Engineer", "Perform component-level debugging on compute modules."},
		{"Principal Electrical Engineer", "Debug failures to the component level."},
		{"Systems Hardware Architect", "Define server hardware architecture."},
		{"Engineer, Board Integration", "Manage the hardware lifecycle for computers."},
		{"Senior Design Engineer", "Debug circuit boards down to component level."},
		{"Electrical Systems Engineer", "Own the full hardware lifecycle of network appliances."},
		{"Building Controls Engineer", "Program PLCs to sequence air handlers."},
		{"Plant Power Systems Engineer", "Develop SCADA applications for substations."},
		{"Control Systems Engineer", "Write ladder logic for industrial controllers."},
		{"Hydraulic Systems Engineer", "Program robotic arms for assembly."},
		{"Low Voltage Embedded Engineer", "Debug firmware for sensor boards."},
		{"Building Services Robotics Engineer", "Build robotic controllers."},
		{"Fire Systems Electronics Designer", "Design PCBs for smoke detectors."},
		{"Electrical Engineer - Plant Automation", "Implement PLC logic for turbines."},
		{"Territory Platform Software Engineer", "Build routing APIs."},
		{"Process Improvement Manager - IT", "Deploy enterprise applications."},
	} {
		checkVisibleTech(t, pair[0], "Responsibilities\n"+pair[1])
	}
}

func TestPhysicalAndCommercialObjects(t *testing.T) {
	for _, pair := range [][2]string{
		{"Electrical Systems Engineer", "Calculate cable sizes using design software."},
		{"Senior Electrical Design Engineer", "Produce lighting layouts using Revit."},
		{"Electrical Engineer", "Design power distribution for office buildings."},
		{"Lead Engineer - Electrical Services", "Prepare load schedules in AutoCAD."},
		{"Electrical Technology Specialist", "Specify switchgear and distribution panels."},
		{"Building Electrical Systems Lead", "Plan cable routes and lighting."},
		{"Fire Systems Engineer", "Design fire detection systems."},
		{"Fire Protection Technology Engineer", "Prepare sprinkler layouts."},
		{"Fire and Life Safety Designer", "Check escape routes and smoke control."},
		{"Engineer, Fire Detection", "Specify alarms for warehouses."},
		{"Fire Fighting Systems Engineer", "Size pumps for hydrants."},
		{"Hydraulic Design Engineer", "Calculate pipe diameters."},
		{"Hydraulic Systems Specialist", "Model flow through water mains."},
		{"Hydraulics Platform Engineer", "Prepare drainage calculations with modelling software."},
		{"Plumbing Systems Engineer", "Design drainage networks and size pipes."},
		{"Public Health and Plumbing Technology Lead", "Coordinate sanitary layouts."},
		{"Low Voltage Systems Engineer", "Design access control cabling."},
		{"Extra Low Voltage Designer", "Prepare conduit drawings."},
		{"ELV System Engineer", "Review cable trays and risers."},
		{"Engineer - LV Distribution", "Plan feeder routes."},
		{"Low-Voltage Technology Consultant", "Specify building wiring."},
		{"Building Control Systems Engineer", "Design control panels for chillers."},
		{"Controls Engineer", "Prepare instrumentation drawings for plant equipment."},
		{"Control System Designer", "Size control valves."},
		{"Instrumentation & Control Systems Engineer", "Develop plant instrumentation layouts."},
		{"Building Management Systems Engineer", "Specify field wiring for ventilation."},
		{"Building Systems Architect", "Coordinate mechanical services drawings."},
		{"Building Technology Engineer", "Check envelope heat loads."},
		{"Building Physics Consultant", "Simulate daylight and thermal comfort."},
		{"Lead - Building Performance", "Model energy use with simulation software."},
		{"BMS Design Engineer", "Plan HVAC controls and duct sensors."},
		{"Plant Power Engineer", "Calculate transformer ratings."},
		{"Power Plant Technology Specialist", "Specify turbine auxiliaries."},
		{"Plant Electrical Engineer", "Inspect motor feeders."},
		{"Power Systems Engineer", "Run load flow studies in calculation software."},
		{"Plant Control Platform Engineer", "Design control cabinets for a refinery."},
		{"Regional Head", "Manage branch revenue."},
		{"Territory Head - North", "Meet dealer sales targets."},
		{"Head of Region", "Recruit distributors and grow sales."},
		{"Region Manager", "Allocate sales quotas."},
		{"Territory Manager", "Visit dealers to secure orders."},
		{"Operational Excellence Manager", "Reduce packing waste."},
		{"Manager - Continuous Improvement", "Review factory productivity."},
		{"Head, Business Excellence", "Oversee branch performance."},
		{"Process Improvement Manager", "Shorten warehouse picking time."},
		{"Billing Analyst", "Post invoices in SAP and check file formats."},
		{"Analyst - Billing", "Reconcile invoice totals using Oracle."},
		{"Plant Automation Engineer", "Review PLC panel wiring and SCADA drawings."},
	} {
		text := "Responsibilities\n" + pair[1] + "\nRequirements\nExcel, AutoCAD, Revit and calculation software."
		if d := ClassifyWithBoilerplate(pair[0], "Engineering", text, nil); d.Keep || d.NeedsJD {
			t.Errorf("retained %q: %+v", pair[0], d)
		}
	}
}

func TestObjectEvidenceBoundaries(t *testing.T) {
	for _, pair := range [][2]string{
		{"Test Engineer", "Run mechanical tests.\nPreferred\nPython programming, Docker and networking."},
		{"Test Engineer", "Support factory production.\nRequirements\nFamiliarity with Python and containers."},
		{"Billing Analyst", "Review invoices.\nPreferred\nDesign SAP data transformations."},
		{"Production Engineer", "Inspect production lines and review maintenance logs."},
		{"Electrical Design Engineer", "Plan cable trays using engineering software."},
		{"Water Systems Engineer", "Design water networks using hydraulic modelling software."},
		{"Building Services Engineer", "Configure access controls for building entrances."},
		{"Plant Control Engineer", "Support plant systems and operate equipment."},
	} {
		if d := ClassifyWithBoilerplate(pair[0], "", "Responsibilities\n"+pair[1], nil); d.Keep || d.NeedsJD {
			t.Errorf("weak evidence admitted %q: %+v", pair[0], d)
		}
	}
	for _, pair := range [][2]string{
		{"Electrical Systems Engineer", "Debug to the board level on server products."},
		{"Senior Hardware Engineer", "Define system hardware architecture."},
		{"Product Engineer", "Manage hardware lifecycle for networking devices."},
	} {
		d := ClassifyWithBoilerplate(pair[0], "", pair[1], nil)
		if d.Unsure || !contains(d.Domains, DomainHardware) {
			t.Errorf("lost electronics domain for %q: %+v", pair[0], d)
		}
	}
}

func TestIndustrialProgrammingAndDeviceWork(t *testing.T) {
	for _, pair := range [][2]string{
		{"Electrical Engineer", "Program PLCs for turbine controls."},
		{"Industrial Automation Engineer", "Develop SCADA software for plant commissioning."},
		{"Engineer, Automation and Controls", "Write ladder logic for packaging machines."},
		{"Control Engineer", "Develop embedded software for electric drives."},
		{"Automation Engineer - Power Distribution", "Build PLC programs for substations."},
		{"Plant Engineer", "Program robotic arms for plant production."},
		{"Electrical Engineer", "Develop firmware for smart relays."},
		{"Production Engineering, Principal Engineer", "Analyse logs and packet captures to identify service faults."},
		{"Production Engineering - Test Automation Lead", "Debug failures in the software stack."},
		{"Plant Automation Specialist", "Create SCADA scripts to control pumps."},
		{"Control Systems Engineer", "Program industrial robots and conveyors."},
		{"Power Systems Test Engineer", "Test web applications for grid operation."},
		{"Building Systems Engineer", "Configure routers for IP networks."},
		{"BMS Engineer", "Design electronic circuits for battery packs."},
	} {
		checkVisibleTech(t, pair[0], pair[1])
	}
}

func TestEquipmentAndControlObjects(t *testing.T) {
	for _, pair := range [][2]string{
		{"Procurement Manager - Electronics", "Negotiate vendor rates for circuit boards."},
		{"Electronics Purchasing Officer", "Obtain supplier quotes and order components."},
		{"Buyer, Electronics and Robotics", "Place purchase orders for robot parts."},
		{"Electrical Platform Engineer", "Calculate transformer loads using simulation software."},
		{"Plant Systems Platform Engineer", "Size power distribution equipment for the plant."},
	} {
		if d := ClassifyWithBoilerplate(pair[0], "Engineering", pair[1], nil); d.Keep || d.NeedsJD {
			t.Errorf("retained equipment work %q: %+v", pair[0], d)
		}
	}
	for _, pair := range [][2]string{
		{"Controls Engineer", "Design OT cybersecurity for industrial networks."},
		{"Control Systems Specialist", "Implement network security for plant controllers."},
		{"Platform Engineer - Building Services", "Deploy cloud infrastructure for HVAC telemetry."},
		{"Electronics Engineer - Procurement Tools", "Design and debug PCBs."},
		{"Software Engineer, Electronics Procurement", "Build inventory applications."},
	} {
		checkVisibleTech(t, pair[0], pair[1])
	}
}
