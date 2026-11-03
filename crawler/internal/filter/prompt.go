package filter

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

// Subdomain is one taxonomy id the model is allowed to emit.
type Subdomain struct {
	ID     string
	Name   string
	Domain string
	Hint   string
}

// AllSubdomains is the closed set from docs/TAXONOMY.md.
// embedded_firmware is stored under chips and maps to both domains.
var AllSubdomains = []Subdomain{
	{"software_general", "Software engineering (general)", DomainSoftware, "Software Engineer, SDE, MTS, programmer, no specialty stated"},
	{"backend", "Backend", DomainSoftware, "Backend, API, server-side, microservices"},
	{"frontend", "Frontend", DomainSoftware, "Frontend, web UI, React, Angular, Vue"},
	{"full_stack", "Full stack", DomainSoftware, "Full stack, MERN, MEAN"},
	{"mobile", "Mobile", DomainSoftware, "Android, iOS, Flutter, React Native"},
	{"ai_ml", "AI / ML", DomainSoftware, "ML, AI, LLM, NLP, computer vision, MLOps, applied scientist"},
	{"data_science", "Data science", DomainSoftware, "Data scientist, modelling, decision science"},
	{"data_engineering", "Data engineering", DomainSoftware, "Data engineer, ETL, pipelines, data platform"},
	{"data_analytics", "Data / BI analytics", DomainSoftware, "Data analyst, BI, Power BI, Tableau, SQL reporting"},
	{"devops_cloud", "DevOps / Cloud / SRE", DomainSoftware, "DevOps, SRE, cloud, Kubernetes, platform, infrastructure"},
	{"qa_test", "QA / Test", DomainSoftware, "QA, SDET, test automation"},
	{"security", "Security", DomainSoftware, "AppSec, SOC, pentest, IAM, security engineering"},
	{"it_systems", "IT support and enterprise systems", DomainSoftware, "IT support, service desk, sysadmin, DBA, SAP, Workday, Salesforce, ERP, finance/HR systems"},
	{"product_management", "Product management", DomainSoftware, "Product manager, product owner, APM"},
	{"ui_ux", "UI / UX design", DomainSoftware, "Product designer, UX, UI, UX research"},
	{"technical_program", "Technical program management", DomainSoftware, "TPM, technical project manager, scrum master"},
	{"engineering_management", "Engineering leadership", DomainSoftware, "Engineering manager, director of engineering, CTO"},
	{"solutions_architecture", "Solutions architecture", DomainSoftware, "Solution, enterprise, or technical architect who designs systems, not presales"},
	{"devrel_techwriting", "DevRel / technical writing", DomainSoftware, "Technical writer, documentation, developer advocate"},
	{"hardware_general", "Hardware / electronics (general)", DomainHardware, "Hardware or electronics engineer, no specialty stated"},
	{"asic_digital_design", "Digital / ASIC / RTL", DomainHardware, "RTL, ASIC, SoC, Verilog, VHDL design"},
	{"design_verification", "Design verification", DomainHardware, "DV, UVM, SystemVerilog verification, formal"},
	{"physical_design", "Physical design / STA", DomainHardware, "Place and route, STA, floorplanning"},
	{"dft", "DFT / test", DomainHardware, "DFT, ATPG, scan, MBIST"},
	{"analog_mixed_signal", "Analog / mixed-signal / RF", DomainHardware, "Analog, AMS, RF IC, memory circuit, analog layout"},
	{"post_silicon_validation", "Post-silicon validation", DomainHardware, "Silicon bring-up, characterization"},
	{"fpga", "FPGA", DomainHardware, "FPGA design or prototyping"},
	{"embedded_firmware", "Embedded / firmware", DomainHardware, "Firmware, embedded C, BSP, drivers, RTOS. Both domains."},
	{"board_hardware", "Board / electronics hardware", DomainHardware, "PCB, signal integrity, electronics hardware"},
	{"semiconductor_process", "Semiconductor process", DomainHardware, "Process, yield, device, TCAD, packaging"},
	{"cad_eda", "CAD / EDA", DomainHardware, "EDA, CAD methodology, design flows"},
}

// SectionText pulls the requirements and responsibilities the model should read.
// When the posting has no headings, the whole plain text is the requirements.
func SectionText(plain string) (requirements, responsibilities string) {
	plain = htmltext.Normalize(plain)
	sec := jd.Split(plain)
	requirements = clipRunes(sec.Requirements, 3500)
	responsibilities = clipRunes(sec.Responsibilities, 3500)
	if strings.TrimSpace(requirements) == "" && strings.TrimSpace(responsibilities) == "" {
		requirements = clipRunes(sec.SkillText(), 3500)
		if strings.TrimSpace(requirements) == "" {
			requirements = clipRunes(plain, 3500)
		}
	}
	return requirements, responsibilities
}

// BuildPrompt returns the system instructions and the posting block.
// The wording comes from the taxonomy and the labelling principles.
func BuildPrompt(title, department, requirements, responsibilities string) (system, user string) {
	var b strings.Builder
	b.WriteString("You label one job posting for naukri247. Reply with a single JSON object and no other text.\n")
	b.WriteString("Keys: keep (boolean), domains (array of ids), subdomains (array of ids), confidence (number from 0 to 1), reason (one short sentence).\n")
	b.WriteString("When keep is false, domains and subdomains are empty.\n\n")
	b.WriteString("Domains, one or both when keep is true:\n")
	b.WriteString("- software_it: Software & IT\n")
	b.WriteString("- hardware_electronics: Chips & Electronics\n\n")
	b.WriteString("Sub-domains (ids only, one or more when keep is true):\n")
	for _, s := range AllSubdomains {
		b.WriteString("- ")
		b.WriteString(s.ID)
		b.WriteString(": ")
		b.WriteString(s.Name)
		b.WriteString(". ")
		b.WriteString(s.Hint)
		b.WriteString("\n")
	}
	b.WriteString("\nLabelling principles:\n")
	b.WriteString("- Keep when the core work is building or running software, data, or IT systems, or designing chips or electronics.\n")
	b.WriteString("- A bare title such as Engineer, Analyst, Associate, Specialist, Consultant, or Project Manager proves nothing. Decide from the requirements and responsibilities.\n")
	b.WriteString("- Business analysis or analytics without tech tooling (procurement, credit policy, process mapping) is a drop. The same title with SQL, Python, BI, or data engineering is a keep, usually data_analytics.\n")
	b.WriteString("- Technical support, service desk, and technical services engineers are a keep: it_systems.\n")
	b.WriteString("- Finance, HR, and tax systems roles (ERP, Workday, SAP, Financial Systems, tax technology) are a keep: it_systems. Finance, HR, and tax roles themselves are a drop.\n")
	b.WriteString("- Presales, sales engineers, solutions engineers who sell, technical marketing, and customer success are a drop. A customer-facing architect who designs the system is a keep: solutions_architecture.\n")
	b.WriteString("- Technical writing and developer relations are a keep: devrel_techwriting.\n")
	b.WriteString("- Memory and analog circuit design, PCB and board design, and electronics design are a keep in hardware_electronics.\n")
	b.WriteString("- Power and energy (HVDC, substations, switchgear), mechanical, civil, plant, manufacturing, quality systems, and clinical work are a drop, unless the title clearly names a kept sub-domain.\n")
	b.WriteString("- Use software_general or hardware_general only when the domain is clear and no specialty is. Drop the general tag when a specialty applies. embedded_firmware uses both domains.\n")
	b.WriteString("- Tag the core role. Add a second sub-domain only when the posting assigns two different kinds of work, such as building the system and also leading the engineering team, or firmware plus a separate architecture duty. A tool, a product name, a company description, or a technology the person must know is not a second role.\n")
	b.WriteString("- Do not add ai_ml for coding assistants, for evaluating AI tools, or because the product being supported is an AI product. Add ai_ml only when building or researching models is the work. GenAI, RAG, and agents are ai_ml. Analytical models without model training or LLMs are data_science only.\n")
	b.WriteString("- Do not add devops_cloud because an application is deployed or hosted in the cloud. Add it when CI/CD, release engineering, SRE, or platform engineering is the core role.\n")
	b.WriteString("- Do not add engineering_management for a Lead, Principal, Staff, Director, or Vice President who still writes or designs software, or who mentors. Add it only when the core duty is the engineering team itself. An unspecialized Senior, Staff, or Principal engineer is software_general.\n")
	b.WriteString("- Do not add security, backend, or frontend beside the core role. full_stack already covers the UI and the API. qa_test is only for a job whose work is testing. The stack under test is not backend or devops_cloud, and test cases inside a support or tooling role are not qa_test.\n")
	b.WriteString("- Chip work has one specialty. RTL or logic design is asic_digital_design. UVM, testbenches, and coverage are design_verification. Floorplanning, place and route, or STA as the job is physical_design. DFT, ATPG, scan, or MBIST as the job is dft. SRAM and other memory circuit design, analog, AMS, RF, SerDes, and PLL design are analog_mixed_signal.\n")
	b.WriteString("- Firmware, BSP, device drivers, embedded Linux, and RTOS are embedded_firmware. Add solutions_architecture only when systems architecture is itself a duty.\n")
	b.WriteString("- Technical support, L3 product support, service desk, managed services, and escalations that resolve hardware or software issues are it_systems, even when the title says Manager and the person talks to customers. Customer success and relationship management without that resolution are a drop.\n")
	b.WriteString("- Implementing or consulting on Workday, SAP, Oracle, or another ERP is it_systems, including a manager of those consultants.\n")
	b.WriteString("- Partner engagement and alliances are a drop when the duties are relationships rather than designing the system, even if the title says solutions architecture. Stakeholder forums inside ServiceNow or ITSM delivery are not presales.\n")
	b.WriteString("- Do not invent ids.\n\n")
	b.WriteString("Examples:\n")
	b.WriteString(example("Pharmacy Intern", "Pharmacy", "Dispense medication and counsel patients.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.95,"reason":"Pharmacy work, not software or electronics."}`))
	b.WriteString(example("Backend Engineer", "Engineering", "Build REST APIs in Go and PostgreSQL.", "Own the order service.",
		`{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.95,"reason":"The role builds server-side software."}`))
	b.WriteString(example("Associate", "", "Build the React web UI and the Java APIs behind it.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["backend","frontend"],"confidence":0.8,"reason":"The title is empty of function, and the requirements are web and API software."}`))
	b.WriteString(example("Financial Systems Lead", "Finance", "Configure SAP and Workday for the finance team.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.9,"reason":"This is an enterprise-systems role, not a finance role."}`))
	b.WriteString(example("Tax Analyst", "Finance", "Prepare income-tax workings and IFRS filings.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.93,"reason":"Tax accounting, not a tax-technology system."}`))
	b.WriteString(example("Sales Engineer", "Sales", "Run demos and hit a quarterly quota.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.96,"reason":"Presales, not a role that builds or runs the system."}`))
	b.WriteString(example("Solutions Architect", "Engineering", "Design the cloud system the customer will run in production.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["solutions_architecture"],"confidence":0.9,"reason":"The architect designs the system."}`))
	b.WriteString(example("Technical Writer", "Developer Experience", "Write the API reference and developer guides.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["devrel_techwriting"],"confidence":0.92,"reason":"Technical writing for a software product."}`))
	b.WriteString(example("Service Desk Analyst", "IT", "Resolve laptop, Active Directory, and VPN tickets.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.9,"reason":"IT support."}`))
	b.WriteString(example("Business Analyst", "Operations", "Map the procurement process and write requirements documents.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.86,"reason":"Process analysis with no data tooling."}`))
	b.WriteString(example("Business Analyst", "Analytics", "Build the weekly Power BI reports from the warehouse SQL.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["data_analytics"],"confidence":0.88,"reason":"Analytics work done with SQL and BI tools."}`))
	b.WriteString(example("Software Engineer", "Engineering", "Train and evaluate LLM features with PyTorch.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.9,"reason":"The work is machine learning, so the general software tag does not apply."}`))
	b.WriteString(example("Embedded Software Engineer", "Firmware", "Write bare-metal C and RTOS device drivers.", "",
		`{"keep":true,"domains":["hardware_electronics","software_it"],"subdomains":["embedded_firmware"],"confidence":0.93,"reason":"Firmware sits in both domains."}`))
	b.WriteString(example("PCB Design Engineer", "Hardware", "Schematic capture and signal-integrity checks for the board.", "",
		`{"keep":true,"domains":["hardware_electronics"],"subdomains":["board_hardware"],"confidence":0.94,"reason":"Board-level electronics design."}`))
	b.WriteString(example("Substation Engineer", "Power", "Protection settings for HVDC and transformers.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.95,"reason":"Electrical power, not chips or software."}`))
	b.WriteString(example("Java Technology Lead", "Engineering", "Build Java services and APIs. Mentor juniors. Evaluate AI coding tools.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.9,"reason":"The core work is backend software. Mentoring and AI tools are not extra roles."}`))
	b.WriteString(example("Principal Engineer", "Engineering", "General engineering track across software teams, with no specialty named.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["software_general"],"confidence":0.84,"reason":"No specialty is stated, and seniority is not engineering management."}`))
	b.WriteString(example("Systems Architect", "Engineering", "Own the embedded Linux architecture and the system design. Cybersecurity is one requirement.", "",
		`{"keep":true,"domains":["hardware_electronics","software_it"],"subdomains":["embedded_firmware","solutions_architecture"],"confidence":0.88,"reason":"Architecture and firmware are both duties. Cybersecurity is not a separate role."}`))
	b.WriteString(example("SRAM Circuit Design Engineer", "Hardware", "Design SRAM memory circuits.", "",
		`{"keep":true,"domains":["hardware_electronics"],"subdomains":["analog_mixed_signal"],"confidence":0.93,"reason":"Memory circuit design is analog, not DFT."}`))
	b.WriteString(example("Manager, ERP Consulting", "Services", "Lead consultants who implement Workday and SAP.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.9,"reason":"Managing ERP implementation is an enterprise-systems role."}`))
	b.WriteString(example("Managed Services Lead", "IT", "Run ServiceNow incidents, changes, and the service transition. Stakeholder forums are part of delivery.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.9,"reason":"ITSM delivery is it_systems, not presales."}`))
	b.WriteString(example("Software Solutions Engineer", "Customer Engineering", "Resolve customer production issues and build deployment tooling. The product is an AI platform.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["devops_cloud","it_systems"],"confidence":0.86,"reason":"The duties are support and deployment tooling. The AI product is not another role."}`))
	b.WriteString(example("Full Stack Engineer", "Engineering", "Ship the UI and the APIs. Use Copilot while coding.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["full_stack"],"confidence":0.9,"reason":"A coding assistant is not an AI role."}`))
	b.WriteString(example("Automation Engineer", "Quality", "Write Cypress tests and do manual testing for a Rails service on Kubernetes.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["qa_test"],"confidence":0.9,"reason":"Testing is the job. Rails and Kubernetes are the system under test."}`))
	b.WriteString(example("Director, Partner Architecture", "Partners", "Own partner engagement, success plans, and executive relationships.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.88,"reason":"Partner engagement, not a role that designs the system."}`))
	system = b.String()

	dept := strings.TrimSpace(department)
	if dept == "" {
		dept = "(none)"
	}
	var u strings.Builder
	u.WriteString("Title: ")
	u.WriteString(oneLine(title))
	u.WriteString("\nDepartment: ")
	u.WriteString(oneLine(dept))
	u.WriteString("\nRequirements:\n")
	u.WriteString(blank(requirements))
	u.WriteString("\nResponsibilities:\n")
	u.WriteString(blank(responsibilities))
	u.WriteString("\n")
	return system, u.String()
}

// BuildSubsetPrompt asks for a subset of an already-built candidate list.
// The caller rejects any id that was not a candidate.
func BuildSubsetPrompt(title, department, requirements, responsibilities string, candidates []string) (string, string) {
	var b strings.Builder
	b.WriteString("You choose sub-domain ids for one job. Reply with one JSON object and no other text.\n")
	b.WriteString("Keys: keep (boolean), domains (array), subdomains (array of ids), confidence (number from 0 to 1), reason (one short sentence).\n")
	b.WriteString("Use only ids from the candidate list. Do not invent ids. One id is the usual answer. Add a second id only when the title or the duties assign two different kinds of work. A language, a tool, or a cloud host is not a second job.\n")
	b.WriteString("Candidates:\n")
	byID := map[string]Subdomain{}
	for _, s := range AllSubdomains {
		byID[s.ID] = s
	}
	for _, id := range candidates {
		s, ok := byID[id]
		if !ok {
			continue
		}
		b.WriteString("- ")
		b.WriteString(s.ID)
		b.WriteString(": ")
		b.WriteString(s.Name)
		b.WriteString(". ")
		b.WriteString(s.Hint)
		b.WriteString("\n")
	}
	system := b.String()
	dept := strings.TrimSpace(department)
	if dept == "" {
		dept = "(none)"
	}
	var u strings.Builder
	u.WriteString("Title: ")
	u.WriteString(oneLine(title))
	u.WriteString("\nDepartment: ")
	u.WriteString(oneLine(dept))
	u.WriteString("\nRequirements:\n")
	u.WriteString(blank(requirements))
	u.WriteString("\nResponsibilities:\n")
	u.WriteString(blank(responsibilities))
	u.WriteString("\n")
	return system, u.String()
}

func example(title, dept, req, resp, json string) string {
	var b strings.Builder
	b.WriteString("Title: ")
	b.WriteString(title)
	b.WriteString("\nDepartment: ")
	if dept == "" {
		b.WriteString("(none)")
	} else {
		b.WriteString(dept)
	}
	b.WriteString("\nRequirements: ")
	b.WriteString(req)
	b.WriteString("\nResponsibilities: ")
	if resp == "" {
		b.WriteString("(none)")
	} else {
		b.WriteString(resp)
	}
	b.WriteString("\n")
	b.WriteString(json)
	b.WriteString("\n\n")
	return b.String()
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

func blank(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(none)"
	}
	return s
}

func clipRunes(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n]))
}
