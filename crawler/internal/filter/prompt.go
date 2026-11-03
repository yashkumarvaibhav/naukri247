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
// p4 starts from the specialties named in the title, then edits that list
// from the duties. It does not ask for a single core role and a pile of exceptions.
func BuildPrompt(title, department, requirements, responsibilities string) (system, user string) {
	var b strings.Builder
	b.WriteString("You label one job posting for naukri247. Reply with a single JSON object and no other text.\n")
	b.WriteString("Keys: keep (boolean), domains (array of ids), subdomains (array of ids), confidence (number from 0 to 1), reason (one short sentence).\n")
	b.WriteString("When keep is false, domains and subdomains are empty.\n\n")
	b.WriteString("Procedure:\n")
	b.WriteString("1. From the title alone, list every specialty it names. Ignore seniority such as Senior, Staff, Lead, Principal, Associate, and Vice President.\n")
	b.WriteString("2. Ignore company history, benefits, and equal-opportunity text. If the rest does not say what the person will do, keep the title specialties and nothing else. A title with no specialty, and no duties, is a drop.\n")
	b.WriteString("3. If the text states the work, drop a title specialty only when the text contradicts it. Add a specialty the title did not name only when the text assigns that kind of work.\n")
	b.WriteString("4. A language, a cloud host, a product name, a coding assistant, or a tool the person must know is not a specialty. Two specialties are allowed only when the title or the duties assign two kinds of work. Use software_general or hardware_general only when no specialty applies, and drop the general tag when a specialty applies.\n\n")
	b.WriteString("Domains, one or both when keep is true:\n")
	b.WriteString("- software_it: Software & IT\n")
	b.WriteString("- hardware_electronics: Chips & Electronics. embedded_firmware uses both domains.\n\n")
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
	b.WriteString("\nKeep or drop:\n")
	b.WriteString("- Keep work that builds or runs software, data, or IT systems, or that designs chips or electronics.\n")
	b.WriteString("- A bare title such as Engineer, Analyst, Associate, Specialist, Consultant, or Project Manager proves nothing. Use the duties.\n")
	b.WriteString("- Service desk and technical support are it_systems. Financial Systems, SAP, Workday, and other enterprise systems are it_systems. Finance, HR, and tax work itself is a drop.\n")
	b.WriteString("- Presales, sales, technical marketing, and customer success are a drop, even if the title also says architect. An architect who designs the system is solutions_architecture.\n")
	b.WriteString("- Technical writing and developer relations are devrel_techwriting.\n")
	b.WriteString("- Power and energy (HVDC, substations), mechanical, civil, plant, and clinical work are a drop unless the title itself names a kept specialty.\n")
	b.WriteString("- Do not invent ids.\n\n")
	b.WriteString("Examples:\n")
	b.WriteString(example("Pharmacy Intern", "Pharmacy", "Dispense medication and counsel patients.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.95,"reason":"Pharmacy work, not software or electronics."}`))
	b.WriteString(example("Backend Engineer", "Engineering", "Our mission is to change the world. Equal opportunity employer.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.84,"reason":"The body is company text, so the title specialty stands."}`))
	b.WriteString(example("Engineering Manager - Backend", "Engineering", "Lead the backend engineering team and stay hands-on in the service design.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["backend","engineering_management"],"confidence":0.86,"reason":"The title names the team leadership and the backend work."}`))
	b.WriteString(example("Software Engineer", "Engineering", "Train and evaluate LLM features with PyTorch.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["ai_ml"],"confidence":0.9,"reason":"The duties contradict a general software tag."}`))
	b.WriteString(example("Full Stack Engineer", "Engineering", "Ship the UI and the APIs. Use Copilot while coding. Deploy on AWS.", "",
		`{"keep":true,"domains":["software_it"],"subdomains":["full_stack"],"confidence":0.9,"reason":"The title specialty stands. The assistant and the cloud host are not more roles."}`))
	b.WriteString(example("Sales Engineer", "Sales", "Run demos and hit a quarterly quota.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.96,"reason":"Presales, not a role that builds or runs the system."}`))
	b.WriteString(example("Substation Engineer", "Power", "Protection settings for HVDC and transformers.", "",
		`{"keep":false,"domains":[],"subdomains":[],"confidence":0.95,"reason":"Electrical power, not chips or software."}`))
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
