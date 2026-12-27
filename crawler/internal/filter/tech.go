package filter

import (
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

// Domain ids from docs/TAXONOMY.md. Sub-domain ids live in the same doc.
const (
	DomainSoftware = "software_it"
	DomainHardware = "hardware_electronics"
)

// Stages recorded on each decision.
const (
	StageTitle      = "title"
	StageDepartment = "department"
	StageJD         = "jd"
)

// RoleLabel is one typed role for Stage 2. Provenance is title, department,
// duties, qualifications, or legacy. Strength is strong, corroborated,
// supporting, contrary, or legacy.
type RoleLabel struct {
	ID         string `json:"id"`
	Provenance string `json:"provenance"`
	Strength   string `json:"strength"`
}

// RoleEvidence is the Stage 2 contract stored on a posting. Version is 1.
// Primary is the deciding role. CoPrimary holds an additional role of the same
// strength, such as a hybrid title. Secondary holds a later refinement.
// LegacyFlat means the labels were read from an older flat subdomains array
// and are lower-confidence than strong or corroborated evidence.
type RoleEvidence struct {
	Version          int         `json:"version"`
	Decision         string      `json:"decision"`
	Reason           string      `json:"reason"`
	EvidenceStrength string      `json:"evidence_strength"`
	Primary          []RoleLabel `json:"primary"`
	CoPrimary        []RoleLabel `json:"co_primary"`
	Secondary        []RoleLabel `json:"secondary"`
	LegacyFlat       bool        `json:"legacy_flat"`
}

// Decision is one keep or drop. NeedsJD means the title and department did not decide.
// Weak is a keep that clear contrary duties may overturn.
type Decision struct {
	Keep              bool
	Unsure            bool
	NeedsJD           bool
	Weak              bool
	Domains           []string
	Subdomains        []string
	Stage             string
	DropReason        string
	Reason            string
	EvidenceStrength  string
	Primary           []RoleLabel
	CoPrimary         []RoleLabel
	Secondary         []RoleLabel
	Added             []string
	DepartmentSupport []string
}

type titleRule struct {
	re  *regexp.Regexp
	sub string
}

func rx(s string) *regexp.Regexp { return regexp.MustCompile(s) }

// Title rules name role families from the taxonomy.
var storageValidationTitle = rx(`(?i)\b(e?ssd|nand|nvme)\b.{0,45}\bvalidation\b|\bvalidation\b.{0,45}\b(e?ssd|nand|nvme)\b`)

var titleRules = []titleRule{
	{moduleWork, "it_systems"},
	{rx(`(?i)\bautomation\b.{0,60}\bapis?\b|\bapis?\b.{0,60}\bautomation\b`), "software_general"},
	{securityRoleTitle, "security"},
	{cloudArchitectTitle, "solutions_architecture"},
	{databaseEngineTitle, "backend"},
	{aiRuntimeTitle, "ai_ml"},
	{rx(`(?i)\b(back[- ]?end|server[- ]side)\b`), "backend"},
	{rx(`(?i)\b(java|golang|node\.?js|python|kotlin|scala)\s+(developer|engineer)\b`), "backend"},
	{rx(`(?i)\b(microservices|distributed systems|object storage|app platform)\b`), "backend"},
	{rx(`(?i)\bjava (?:manager|technology lead)\b|\bad[- ]server\b`), "backend"},
	{rx(`(?i)\barchitect\b.{0,50}\b(java|c\+\+|golang|python)\b|\b(java|c\+\+|golang|python)\b.{0,50}\barchitect\b`), "backend"},
	{rx(`(?i)\bsoftware engineer\b.{0,40}\bnetworking\b|\bnetworking\b.{0,40}\bsoftware\b`), "backend"},
	{rx(`(?i)\bsoftware engineer\b.{0,40}\bnetworking\b|\bnetworking\b.{0,40}\bsoftware\b`), "devops_cloud"},
	{rx(`(?i)\b(front[- ]?end|front end)\b`), "frontend"},
	{rx(`(?i)\b(react|angular|vue)\s+(developer|engineer)\b`), "frontend"},
	{rx(`(?i)\bfull[- ]?stack\b|\bmern\b|\bmean stack\b`), "full_stack"},
	{rx(`(?i)\b(android|flutter|react native)\b`), "mobile"},
	{rx(`(?i)\b(ios|iphone)\b.{0,30}\b(developer|engineer)\b|\b(developer|engineer)\b.{0,30}\b(ios|iphone)\b`), "mobile"},
	{rx(`(?i)\b(machine learning|deep learning|mlops|ml engineer|ai engineer|ai architect|applied scientist|applied ai|ai\s*/\s*ml|ai researcher|nlp engineer|computer vision engineer)\b|\bengineer,\s*ai\b`), "ai_ml"},
	{rx(`(?i)\bai solutions architect\b`), "ai_ml"},
	{rx(`(?i)\b(?:gen(?:erative)?[ -]?ai|llm) (?:engineer|developer|researcher|scientist|architect)\b`), "ai_ml"},
	{rx(`(?i)\b(data scientist|decision scientist|data science|computational biology|bioinformatics scientist)\b`), "data_science"},
	{rx(`(?i)\b(data engineer|analytics engineer|analytics engineering|data platform|etl engineer)\b`), "data_engineering"},
	{rx(`(?i)\b(data analyst|business intelligence|\bbi developer\b|product analyst|analytics engineer|analytics manager)\b`), "data_analytics"},
	{rx(`(?i)\b(manager|director|head|lead|scientist|engineer|architect)\b.{0,80}\bdata analytics\b|\bdata analytics\b.{0,80}\b(manager|director|head|lead|scientist|engineer|architect)\b`), "data_analytics"},
	{rx(`(?i)\b(business analyst|analyst)\b.{0,80}\b(python|sql|tableau|power bi|pyspark)\b|\b(python|sql|tableau|power bi)\b.{0,80}\b(business analyst|analyst)\b`), "data_analytics"},
	{rx(`(?i)\b(devops|dev ops|site reliability|\bsre\b|cloud engineer|infrastructure engineer|platform engineer|release engineer|reliability engineer|bizops engineer|\bhpc\b|high[- ]performance computing|openshift|\bkubernetes\b|\bk8s\b)\b`), "devops_cloud"},
	{rx(`(?i)\b(aws|azure|gcp|google cloud)\b.{0,50}\b(engineer|architect|developer|administrator|sre|support|lead|manager)\b|\b(engineer|architect|developer|administrator|sre|support|lead|manager)\b.{0,70}\b(aws|azure|gcp|google cloud)\b`), "devops_cloud"},
	{rx(`(?i)\bcloud\b.{0,50}\b(operation|operations|ops)\b`), "devops_cloud"},
	{rx(`(?i)\bcloud\b.{0,40}\b(engineer|developer)\b|\bcloud developer\b`), "devops_cloud"},
	{rx(`(?i)\bcloud support\b|\bapp platform\b`), "devops_cloud"},
	{rx(`(?i)\b(sdet|qa engineer|quality assurance|test automation|automation testing|automation tester|software tester|test engineer|performance test|verification and validation|software v\s*&\s*v|\bv\s*&\s*v\b)\b|\bqa\b`), "qa_test"},
	{rx(`(?i)\bfirmware test\b`), "qa_test"},
	{rx(`(?i)\b(application security|appsec|security engineer|security architect|security analyst|cyber ?security|security compliance|security admin(?:istrator)?|red team (?:specialist|operator|analyst)|penetration tester|pen tester|soc analyst|information security|infosec|network security|\bsiem\b|network and security)\b`), "security"},
	{rx(`(?i)\b(it support|support engineer|help ?desk|service desk|technical support|desktop support|system administrator|sysadmin|database administrator|\bdba\b|business systems|information systems|enterprise systems|enterprise software|financial systems|finance systems|production support|applications? support|is business analyst|product support engineer|technical services engineer|technical solutions engineer|escalation engineer|network engineer|network admin(?:istrator)?|it operations|it infrastructure|it enterprise applications|\btse\b|salesforce|\bworkday\b|\bsap\b|servicenow|\brpa\b|uipath|ui path|\bis engineer\b)\b`), "it_systems"},
	{rx(`(?i)\b(systems? (?:engineer|analyst|administrator|admin|lead|architect|consultant|specialist)|system administrator)\b`), "it_systems"},
	{rx(`(?i)\bit\b.{0,40}\boracle\b|\boracle\b.{0,30}\b(dba|database|administrator)\b`), "it_systems"},
	{rx(`(?i)\b(architect|engineer|consultant|specialist|lead|developer|analyst|administrator)\b.{0,70}\b(hr|human resources|finance|financial)\s+applications?\b`), "it_systems"},
	{rx(`(?i)\bcloud support\b|\bsupport\s*/\s*dev\s*ops\b|\bsupport\b.{0,12}\bdev\s*ops\b`), "it_systems"},
	{rx(`(?i)\b(virtualization|linux platform)\b`), "it_systems"},
	{rx(`(?i)\blicen[cs]e management\b`), "it_systems"},
	{rx(`(?i)\bconnectivity\b.{0,40}\bengineer\b|\bengineer\b.{0,80}\bconnectivity\b`), "it_systems"},
	{rx(`(?i)\b(?:engineer|supervisor|manager|lead)\s*[,–-]\s*it\b`), "it_systems"},
	{rx(`(?i)\b(product manager|product management|product owner|product lead|associate product manager|\bapm\b|technical pm|head of product)\b`), "product_management"},
	{rx(`(?i)\b(product designer|ux designer|ui designer|ux researcher|user researcher|ui/ux|ux/ui|interaction designer|user experience)\b`), "ui_ux"},
	{rx(`(?i)\b(technical program (?:operations )?manag(?:er|ement)|technical programme manag(?:er|ement)|technical project manag(?:er|ement)|\btpm\b|scrum master|delivery manager|program manager)\b`), "technical_program"},
	{rx(`(?i)\b(engineering manager|director of engineering|head of engineering|vp of engineering|chief technology officer|\bcto\b|software manager|java manager)\b`), "engineering_management"},
	{rx(`(?i)\b(manager|director|head)\b.{0,40}\bsoftware engineering\b|\bsoftware engineering\b.{0,40}\b(manager|director|head)\b`), "engineering_management"},
	{rx(`(?i)\bhead of\b.{0,40}\bengineering\b|\bcloud\b.{0,50}\b(leader|head|director)\b`), "engineering_management"},
	{rx(`(?i)\b(solutions? architect|enterprise architect|technical architect|cloud architect|software architect|integration architect|it architect|enterprise architecture|platform architect|ai solutions architect)\b`), "solutions_architecture"},
	{rx(`(?i)\b(lead|principal|staff|it|software|cloud|data|solution|solutions|integration|enterprise|technical|application|systems)\s+architect\b`), "solutions_architecture"},
	{rx(`(?i)\b(technical writer|technical writing|documentation engineer|developer advocate|community engineer|devrel)\b`), "devrel_techwriting"},
	{rx(`(?i)\b(software (engineer|developer|development|technology)|(?:gtm|go[- ]to[- ]market) (?:automation |software )?engineer(?:ing)?|application development|member of technical staff|\bmts\b|\bsde\b|\bswe\b|programmer|technical lead|tech lead|principal engineer|\bdeveloper\b)\b`), "software_general"},
	{rx(`(?i)\b(rtl|asic design|asic (?:principal |staff |design )?engineer|soc (?:design|power)|verilog|vhdl|digital design|chip (?:design|power estimation))\b`), "asic_digital_design"},
	{rx(`(?i)\b(design verification|\bdv engineer\b|\buvm\b|systemverilog|formal verification|verification engineer|pre[- ]silicon validation|ip verification|soc verification)\b|\b(ip|soc|asic|gpu|cpu|pcie)\b.{0,24}\bverification\b`), "design_verification"},
	{rx(`(?i)\b(physical design|place and route|place & route|static timing|\bsta\b|floor ?plan|asic layout|asic ip pd|soc timing)\b`), "physical_design"},
	{rx(`(?i)\b(\bdft\b|atpg|mbist)\b`), "dft"},
	{rx(`(?i)\b(analog design|mixed[- ]signal|rf ic|analog layout|memory circuit|(?:hbm|memory) layout|layout engineer|circuit design|\bams\b|\banalog\b)\b`), "analog_mixed_signal"},
	{rx(`(?i)\b(ams|analog|mixed[- ]signal)\b.{0,40}\bverification\b`), "analog_mixed_signal"},
	{rx(`(?i)\b(ams|analog|mixed[- ]signal)\b.{0,40}\bverification\b`), "design_verification"},
	{rx(`(?i)\b(post[- ]silicon|silicon validation|silicon bring[- ]up|asic power and thermal)\b`), "post_silicon_validation"},
	{rx(`(?i)\b(soc|chip|silicon)\b.{0,40}\b((?:functional |post-silicon |silicon )?)validation\b|\bfunctional validation\b.{0,40}\b(soc|chip|silicon)\b`), "post_silicon_validation"},
	{rx(`(?i)\bfpga\b`), "fpga"},
	{rx(`(?i)\b(firmware|embedded)\b`), "embedded_firmware"},
	{rx(`(?i)\b(pcb|board design|board level|signal integrity|power integrity|power delivery|power electronics|electronics design|hardware design|schematic capture)\b|\bhw eng`), "board_hardware"},
	{rx(`(?i)\b(semiconductor|tcad|yield engineer(?:ing)?|yield\s*[/&-]\s*integration|process integration|ic packag(?:e|ing))\b`), "semiconductor_process"},
	{rx(`(?i)\beda\b|\bcad engineer\b|\bcad methodology\b|\bdesign methodology\b|\bpdk\b`), "cad_eda"},
	{rx(`(?i)\bpdk\b`), "semiconductor_process"},
	{rx(`(?i)\b(hardware engineer|electronics engineer)\b`), "hardware_general"},
	{storageValidationTitle, "embedded_firmware"},
	{storageValidationTitle, "qa_test"},
}

// excluded is the taxonomy's drop list. A title that also names a kept role stays.
var excluded = rx(`(?i)\b(` +
	`mechanical|structural engineer|civil engineer|environmental engineer|chemical engineer` +
	`|substations?|\bhvdc\b|transformer` +
	`|manufacturing|production (?:engineer|supervisor|associate|manager)` +
	`|\behs\b|sustainability|quality control|\bgmp\b|\bqc\b` +
	`|financ\w*|accountants?|accounting|\bauditors?\b|\baudit\b|\btax\b|treasury|payroll` +
	`|banking|\bkyc\b|\baml\b` +
	`|\blegal\b|counsel|attorney|paralegal` +
	`|human resources|\bhr\b|recruiters?|recruiting|talent acquisition` +
	`|\bsales\b|pre-?sales|business development|account executive|account manager` +
	`|customer success|customer service|customer support|customer experience` +
	`|marketing|communications?|public relations` +
	`|communication designer|biostatistics|\bqms\b|switchgear` +
	`|pharmac\w*|clinical|medical|physician|\bnurses?\b|nursing` +
	`|supply chain|procurement|logistics|warehouse` +
	`|regulatory|facilities|receptionist|office manager|administrative assistant` +
	`|art director|graphic designer|motion designer|visual designer|interior designer|fashion designer|illustrator` +
	`|product specialist|product marketing|solutions consultant` +
	`)\b`)

// hardDept drops even when the department also says "engineering" (sales engineering).
var hardDept = rx(`(?i)\b(sales|marketing|finance|legal|human resources|\bhr\b|recruit|talent|accounting|clinical|medical|pharmac|audit|banking|manufacturing services)\b`)

var softDept = rx(`(?i)\b(customer|supply chain|procurement|logistics|regulatory|facilities|communications?|commercial|operations|administration|fulfill?ment|actuarial|underwriting|(?:provider|payer) (?:business|operations))\b`)

var deptRules = []titleRule{
	{rx(`(?i)\b(security|infosec|cyber)\b`), "security"},
	{rx(`(?i)\b(machine learning|data science|\bai\b)\b`), "ai_ml"},
	{rx(`(?i)\b(data science|data engineering|business intelligence)\b`), "data_analytics"},
	{rx(`(?i)\b(data|analytics)\b`), "data_analytics"},
	{rx(`(?i)\b(qa|quality engineering|quality assurance)\b`), "qa_test"},
	{rx(`(?i)\b(ux|ui|user experience|product design)\b`), "ui_ux"},
	{rx(`(?i)\bproduct\b`), "product_management"},
	{rx(`(?i)(\binformation technology\b|\bit\b|tech support|help ?desk)`), "it_systems"},
	{rx(`(?i)\b(hardware|silicon|vlsi|chip|electronics)\b`), "hardware_general"},
	{rx(`(?i)\b(engineering|software|technology|platform|infrastructure|developer|sre|devops)\b`), "software_general"},
}

var hardwareSub = map[string]bool{
	"hardware_general": true, "asic_digital_design": true, "design_verification": true,
	"physical_design": true, "dft": true, "analog_mixed_signal": true,
	"post_silicon_validation": true, "fpga": true, "embedded_firmware": true,
	"board_hardware": true, "semiconductor_process": true, "cad_eda": true,
}

// skillFamily maps a dictionary skill to a sub-domain. Two hits in one family
// are a strong JD signal. General skills (Python, SQL, Git) are intentionally absent.
var skillFamily = map[string]string{
	"PyTorch": "ai_ml", "TensorFlow": "ai_ml", "Keras": "ai_ml", "scikit-learn": "ai_ml",
	"Hugging Face": "ai_ml", "LangChain": "ai_ml", "OpenCV": "ai_ml", "spaCy": "ai_ml",
	"CUDA": "ai_ml", "MLflow": "ai_ml",
	"Deep Learning": "ai_ml", "Computer Vision": "ai_ml", "NLP": "ai_ml",
	"Pandas": "data_science", "NumPy": "data_science",
	"Spark": "data_engineering", "Hadoop": "data_engineering", "Airflow": "data_engineering",
	"dbt": "data_engineering", "Flink": "data_engineering", "Hive": "data_engineering",
	"Kafka": "data_engineering", "Snowflake": "data_engineering", "BigQuery": "data_engineering",
	"Redshift": "data_engineering",
	"React":    "frontend", "Vue": "frontend", "Angular": "frontend", "Next.js": "frontend",
	"CSS": "frontend", "HTML": "frontend", "Tailwind": "frontend", "Svelte": "frontend",
	"Java": "backend", "Go": "backend", "Node.js": "backend", "Spring": "backend",
	"Spring Boot": "backend", "Django": "backend", "FastAPI": "backend", "Flask": "backend",
	"gRPC": "backend", "C#": "backend", ".NET": "backend", "Ruby": "backend", "Rails": "backend",
	"Kotlin": "mobile", "Swift": "mobile", "SwiftUI": "mobile", "Flutter": "mobile",
	"React Native": "mobile", "Android SDK": "mobile", "Dart": "mobile",
	"Kubernetes": "devops_cloud", "Docker": "devops_cloud", "Terraform": "devops_cloud",
	"Ansible": "devops_cloud", "AWS": "devops_cloud", "Azure": "devops_cloud",
	"Google Cloud": "devops_cloud", "CI/CD": "devops_cloud", "Jenkins": "devops_cloud",
	"Prometheus": "devops_cloud", "Grafana": "devops_cloud", "Helm": "devops_cloud",
	"Selenium": "qa_test", "Playwright": "qa_test", "Cypress": "qa_test",
	"pytest": "qa_test", "JUnit": "qa_test",
	"OAuth": "security", "OWASP": "security", "Burp Suite": "security",
	"Wireshark": "security", "SIEM": "security", "Zero Trust": "security",
	"Verilog": "asic_digital_design", "VHDL": "asic_digital_design",
	"SystemVerilog": "design_verification", "UVM": "design_verification",
	"FPGA": "fpga", "Embedded C": "embedded_firmware", "RTOS": "embedded_firmware",
	"PCB": "board_hardware", "Altium": "board_hardware",
	"Cadence": "cad_eda", "Synopsys": "cad_eda",
}

var weakSkill = map[string]bool{
	"Git": true, "GitHub": true, "GitLab": true, "Jira": true, "Agile": true,
}

var nonTechSignal = rx(`(?i)\b(patients?|pharmac(?:y|ies|ist|ists)?|sales quotas?|ifrs|gaap|\bkyc\b|\baml\b|lab protocols?|general ledger|accounts payable|clinical trials?|procurement)\b`)

// These title exclusions are categorical. Mixed commercial and engineering
// titles instead go to the description in fromTitle.
var hardDropTitle = rx(`(?i)\b(?:production|manufacturing)\s+engineer(?:ing)?\b` +
	`|\b(?:content|training|course|curriculum|instructional)\s+developer\b` +
	`|\bcommunication designer\b`)

var enterpriseSystem = rx(`(?i)\b(sap|erp|workday|salesforce|servicenow|oracle|information systems|help ?desk|it support)\b`)

var techDictOnce sync.Once
var techDict *skills.Dictionary

func dictionary() *skills.Dictionary {
	techDictOnce.Do(func() { techDict = skills.Load() })
	return techDict
}

// Classify decides from the title, then a specific department, then the main
// duties and mandatory qualifications. A weak department label is supporting
// evidence and cannot admit a posting by itself.
func Classify(title, department, plain string) Decision {
	return classify(title, department, plain, nil, strings.TrimSpace(plain) != "")
}

// ClassifyWithBoilerplate decides an observed posting, including an empty JD.
func ClassifyWithBoilerplate(title, department, plain string, boilerplate jd.Boilerplate) Decision {
	return classify(title, department, plain, boilerplate, true)
}

func classify(title, department, plain string, boilerplate jd.Boilerplate, observed bool) Decision {
	title = strings.TrimSpace(title)
	department = strings.TrimSpace(department)
	support := departmentSupportLabels(department)
	if title == "" && department == "" {
		return finish(Decision{Stage: StageTitle, DropReason: "empty"})
	}
	if paidCourse.MatchString(title) || observed && courseFee.MatchString(plain) {
		return finish(Decision{Stage: StageTitle, DropReason: "paid_course"})
	}
	if supportDeskTitle.MatchString(title) && (frontlineDesk.MatchString(title) || deskLevel.MatchString(title)) &&
		(voiceDesk.MatchString(title) || languageDesk.MatchString(title)) {
		return finish(Decision{Stage: StageTitle, DropReason: "language_support_desk"})
	}
	if d, ok := tradeDecision(title); ok {
		if d.NeedsJD && observed {
			d = mixedDecision(title, department, jd.Split(boilerplate.Remove(plain)))
		}
		d.DepartmentSupport = support
		return finish(d)
	}
	if businessOccupation(title) || observed && salesEngineering.MatchString(title) {
		if !observed {
			return finish(Decision{NeedsJD: true, DepartmentSupport: support})
		}
		d := occupationDecision(title, jd.Split(boilerplate.Remove(plain)))
		d.DepartmentSupport = support
		return finish(d)
	}
	d, decided := fromTitle(title, department)
	if decided && !d.Keep && !d.NeedsJD {
		return finish(d)
	}
	s := jd.Split(boilerplate.Remove(plain))
	text, duties := s.SkillText(), s.RoleText()
	if observed {
		if researchAssociate.MatchString(title) && expertSourcing.MatchString(title+" "+department+" "+s.Other+" "+duties) {
			return finish(occupationDecision(title, s))
		}
		if !decided && systemMapping(title, s.Duties()) {
			d = kept(StageJD, []string{"it_systems"}, false)
			d.DepartmentSupport = support
			return finish(d)
		}
		if (!decided || d.Weak) && industrialRole.MatchString(title) &&
			(controlCode.MatchString(s.Duties()) || deviceWork.MatchString(s.Duties())) {
			d = installationDecision(s.Duties())
			d.DepartmentSupport = support
			return finish(d)
		}
		if outOfScopeTechnicalWork(title, duties, d.Subdomains) {
			return finish(Decision{Stage: StageJD, DropReason: "physical_production_duties", DepartmentSupport: support})
		}
		if !decided || d.Weak {
			if sub := engineeringEvidence(title, duties); sub != "" {
				d = kept(StageJD, []string{sub}, false)
				d.DepartmentSupport = support
				return finish(d)
			}
		}
		if electricalTitle.MatchString(title) && !decided && physicalObject.MatchString(s.Duties()) {
			d = installationDecision(s.Duties())
			d.DepartmentSupport = support
			return finish(d)
		}
		if d.NeedsJD && commercialTitle.MatchString(title) {
			d = commercialEngineeringDecision(title, s)
			d.DepartmentSupport = support
			return finish(d)
		}
		if !decided || d.Weak || d.NeedsJD || metrologyTitle.MatchString(title) {
			// Some feeds flatten the introduction and the responsibilities onto
			// one line. Use the suffix for actions without promoting qualifications.
			actions := s.Duties()
			if s.Responsibilities == "" {
				if parts := inlineDuties.Split(s.Other, 2); len(parts) == 2 {
					actions = parts[1]
					if duties == "" && (automationRole.MatchString(title) || strongAnalyticsTitle.MatchString(title)) {
						duties = actions
					}
				}
			}
			if automationRole.MatchString(title) {
				if sub := technicalDuty(actions); sub != "" {
					d = kept(StageJD, []string{sub}, false)
					d.DepartmentSupport = support
					return finish(d)
				}
			}
			if detailed, ok := dutyDecision(title, department, duties, actions); ok {
				detailed.DepartmentSupport = support
				return finish(detailed)
			}
		}
	}
	if d.NeedsJD {
		d.DepartmentSupport = support
		return finish(d)
	}
	if decided {
		d.DepartmentSupport = support
		if d.Weak && !observed {
			return finish(Decision{NeedsJD: true, DepartmentSupport: support})
		}
		d = overturnWeak(d, title, duties)
		if d.Keep && d.Weak && !corroboratingWork(duties) && !credibleTechWork(duties) && !technicalDeliveryWork.MatchString(duties) {
			if departmentDecision, ok := fromDepartment(department); ok && !departmentDecision.Keep {
				d = departmentDecision
			} else {
				d = unsureFrom(title, department, text)
			}
			d.DepartmentSupport = support
			return finish(d)
		}
		d = refine(d, text)
		if d.Weak && len(d.Added) > 0 {
			d.Subdomains = collapseRoles(d.Subdomains)
			d.Domains = domainsOf(d.Subdomains)
		}
		return finish(d)
	}
	if d, ok := fromDepartment(department); ok {
		d.DepartmentSupport = support
		if !d.Keep {
			if !observed {
				return finish(Decision{NeedsJD: true, DepartmentSupport: support})
			}
			if supported := fromJD(title, department, text, duties); supported.Keep && !supported.Unsure {
				supported.DepartmentSupport = support
				return finish(supported)
			}
			return finish(d)
		}
		d.Weak = true
		d = overturnWeak(d, title, duties)
		if observed && d.Keep && !corroboratingWork(duties) && !credibleTechWork(duties) {
			d = unsureFrom(title, department, text)
			d.DepartmentSupport = support
			return finish(d)
		}
		return finish(refine(d, text))
	}
	if !observed {
		return finish(Decision{NeedsJD: true, DepartmentSupport: support})
	}
	d = fromJD(title, department, text, duties)
	d.DepartmentSupport = support
	d.Weak = d.Keep
	return finish(overturnWeak(d, title, duties))
}

var physicalTradeTitle = rx(`(?i)\b(physical security|security guard|\bgsoc\b)\b`)

var contraryDuty = rx(`(?i)\b(patient (?:care|counsell?ing|intake)|treat(?:ing)? patients|bedside|nursing care|pharmacy dispensing|clinical (?:care|consultation|practice)|insulation|pipe ?fitter|\bfitter\b|aerodynamic|cfd annotation|data annotation|physical security|security guard|badge access|cctv|closed[- ]circuit|\bgsoc\b|debt collection|collections consulting|merchant settlement|settlement operations|payment operations)\b`)

func fromTitle(title, department string) (Decision, bool) {
	switch {
	case gigTitle.MatchString(title) || gigDepartment.MatchString(department) && !mlRoleTitle.MatchString(title) && !coreEngineeringTitle.MatchString(title):
		return Decision{Stage: StageTitle, DropReason: "gig"}, true
	case physicalTradeTitle.MatchString(title) || hardDropTitle.MatchString(title) || nonTechOccupation.MatchString(title) && !coreEngineeringTitle.MatchString(title) || physicalRoleTitle.MatchString(title) && !metrologyTitle.MatchString(title) && !namesSoftwareOrChipRole(title) || nonTechTradeTitle.MatchString(title) && !explicitTechTitle.MatchString(title):
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	if commercialTitle.MatchString(title) {
		if namesSoftwareOrChipRole(businessDeveloper.ReplaceAllString(title, "")) || clientTechnicalTitle.MatchString(title) {
			return Decision{NeedsJD: true}, true
		}
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	roles := titleSubdomains(title)
	if electricalTitle.MatchString(title) && !hasHardwareRole(roles) && !explicitTechTitle.MatchString(title) {
		return Decision{}, false
	}
	weak := !explicitTechTitle.MatchString(title) && !hasHardwareRole(roles) &&
		(weakTitle.MatchString(title) || contains(roles, "data_analytics") && additionalExcluded.MatchString(title))
	if len(roles) > 0 && !weak {
		return kept(StageTitle, roles, false), true
	}
	if excluded.MatchString(title) && !strongAnalyticsTitle.MatchString(title) && !namesTechnicalRole(title) {
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	if additionalExcluded.MatchString(title) && !businessAnalyticsTitle.MatchString(title) && !dutyDependentTitle.MatchString(title) && !namesTechnicalRole(title) {
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	if len(roles) > 0 {
		d := kept(StageTitle, roles, false)
		d.Weak = true
		return d, true
	}
	return Decision{}, false
}

func titleSubdomains(title string) []string {
	var roles []string
	for _, rule := range titleRules {
		if rule.re.MatchString(title) {
			roles = append(roles, rule.sub)
		}
	}
	return collapseRoles(adjustRoles(title, roles))
}

func adjustRoles(title string, roles []string) []string {
	if shiftTitle.MatchString(title) {
		roles = without(roles, "frontend")
	}
	if tradeTitle.MatchString(title) && !explicitTechTitle.MatchString(title) {
		roles = without(roles, "it_systems")
	}
	if aptitudeTitle.MatchString(title) {
		roles = without(roles, "qa_test")
	}
	if financeDelivery.MatchString(title) {
		roles = without(roles, "technical_program")
	}
	if contains(roles, "physical_design") || contains(roles, "post_silicon_validation") {
		if !explicitDigitalTitle.MatchString(title) {
			roles = without(roles, "asic_digital_design")
		}
	}
	if contains(roles, "devops_cloud") && rx(`(?i)\b(?:linux|systems?)\b.{0,25}\badministrator\b`).MatchString(title) {
		roles = append(roles, "it_systems")
	}
	// "Distributed Systems Lead" is backend, not an IT systems role.
	if rx(`(?i)\b(distributed|operating)\s+systems?\b`).MatchString(title) && !enterpriseSystem.MatchString(title) {
		roles = without(roles, "it_systems")
	}
	if rx(`(?i)\b(mechanical|civil|chemical|structural)\b`).MatchString(title) {
		roles = without(roles, "engineering_management")
		roles = without(roles, "software_general")
	}
	if rx(`(?i)\b(marketing|sales|event)\b`).MatchString(title) && !rx(`(?i)\btechnical program\b`).MatchString(title) {
		roles = without(roles, "technical_program")
	}
	return roles
}

func fromDepartment(department string) (Decision, bool) {
	if department == "" {
		return Decision{}, false
	}
	if nonITDepartment.MatchString(department) || hardDept.MatchString(department) {
		return Decision{Stage: StageDepartment, DropReason: "non_tech_department"}, true
	}
	for _, r := range deptRules {
		if r.re.MatchString(department) && !weakDepartmentRule(department, r.sub) {
			unsure := r.sub == "software_general" || r.sub == "hardware_general"
			return kept(StageDepartment, []string{r.sub}, unsure), true
		}
	}
	if softDept.MatchString(department) {
		return Decision{Stage: StageDepartment, DropReason: "non_tech_department"}, true
	}
	return Decision{}, false
}

// weakDepartmentRule is a board placeholder. It can support a later decision
// and cannot admit the posting on its own.
func weakDepartmentRule(department, sub string) bool {
	switch sub {
	case "software_general":
		return !rx(`(?i)\b(software|developer|sre|devops|infrastructure)\b`).MatchString(department)
	case "security":
		return !rx(`(?i)\b(cyber|infosec|appsec|information security|security operations|siem)\b`).MatchString(department)
	case "data_analytics":
		return !rx(`(?i)\b(data engineering|business intelligence|bi)\b`).MatchString(department)
	case "it_systems":
		return rx(`(?i)\bhelp ?desk\b`).MatchString(department) &&
			!rx(`(?i)\b(information technology|tech support|enterprise systems)\b`).MatchString(department)
	case "ai_ml":
		return true
	default:
		return false
	}
}

func departmentSupportLabels(department string) []string {
	if strings.TrimSpace(department) == "" {
		return nil
	}
	var out []string
	if rx(`(?i)\bplatform\b`).MatchString(department) {
		out = append(out, "platform")
	}
	if rx(`(?i)\bengineering\b`).MatchString(department) {
		out = append(out, "engineering")
	}
	if rx(`(?i)\bhelp ?desk\b`).MatchString(department) {
		out = append(out, "helpdesk")
	}
	if rx(`(?i)\banalytics\b`).MatchString(department) {
		out = append(out, "analytics")
	}
	if rx(`(?i)\bsecurity\b`).MatchString(department) {
		out = append(out, "security")
	}
	if rx(`(?i)\bai\b`).MatchString(department) {
		out = append(out, "ai")
	}
	return out
}

func fromJD(title, department, text, duties string) Decision {
	distinct, count, non := signals(text)
	technical := credibleTechWork(duties)
	if hasContraryWork(title, duties) && !technical {
		return Decision{Stage: StageJD, DropReason: "contrary_duties"}
	}
	if !technical && (distinct < 3 || distinct <= non) {
		return unsureRole(title, department, count)
	}
	subs := subsFrom(count)
	if len(subs) == 0 {
		subs = []string{fallbackFrom(count)}
	}
	return kept(StageJD, subs, false)
}

func unsureFrom(title, department, text string) Decision {
	_, count, _ := signals(text)
	return unsureRole(title, department, count)
}

func unsureRole(title, department string, count map[string]int) Decision {
	sub := fallbackFrom(count)
	if hardwareContext.MatchString(title + " " + department) {
		sub = "hardware_general"
	}
	d := kept(StageJD, []string{sub}, true)
	d.Weak = true
	d.Reason = "insufficient_role_evidence"
	return d
}

// supportingTool is a generic or preferred tool. It can support a real duty,
// and it cannot keep a weak decision whose duties point elsewhere.
var supportingTool = map[string]bool{
	"Python": true, "SQL": true, "NumPy": true, "Pandas": true,
	"C": true, "C++": true, "R": true, "MATLAB": true, "Excel": true,
}

func overturnWeak(d Decision, title, text string) Decision {
	if !d.Keep || !d.Weak {
		return d
	}
	if !hasContraryWork(title, text) {
		return d
	}
	if credibleTechWork(text) {
		return d
	}
	return Decision{
		Stage: StageJD, DropReason: "contrary_duties", Reason: "contrary_duties",
		EvidenceStrength: "contrary", DepartmentSupport: d.DepartmentSupport,
	}
}

// corroboratingWork is a duty the posting actually performs: a role phrase or
// a non-generic skill family. Python, SQL, NumPy, pandas and similar tools do
// not qualify, including when they are listed beside contrary duties.
func corroboratingWork(text string) bool {
	for _, p := range phrases {
		if p.re.MatchString(text) {
			return true
		}
	}
	for _, n := range dictionary().Extract(text) {
		if supportingTool[n] || weakSkill[n] {
			continue
		}
		if skillFamily[n] != "" {
			return true
		}
	}
	return false
}

func refine(d Decision, text string) Decision {
	if !d.Keep || text == "" {
		return d
	}
	_, count, _ := signals(text)
	extra := filterExtra(d.Subdomains, subsFrom(count))
	if d.Stage == StageTitle && !d.Weak && !contains(d.Domains, DomainHardware) {
		var software []string
		for _, sub := range extra {
			if !hardwareSub[sub] {
				software = append(software, sub)
			}
		}
		extra = software
	}
	if len(extra) == 0 {
		return d
	}
	merged := dropBareHardware(unique(append(d.Subdomains, extra...)))
	before := map[string]struct{}{}
	for _, s := range d.Subdomains {
		before[s] = struct{}{}
	}
	for _, s := range merged {
		if _, ok := before[s]; !ok {
			d.Added = append(d.Added, s)
		}
	}
	d.Subdomains = merged
	d.Domains = domainsOf(d.Subdomains)
	if specific(d.Subdomains) {
		d.Unsure = false
	}
	return d
}

// phrase is one distinct JD signal. Repeating it adds no evidence.
type phrase struct {
	id  string
	re  *regexp.Regexp
	sub string
}

var phrases = []phrase{
	{"app_dev", rx(`(?i)\bapplication development\b`), "software_general"},
	{"app_arch", rx(`(?i)\bapplication architecture\b`), "software_general"},
	{"soft_build", rx(`(?i)\bdesign, development, and testing\b|\bdesign, development, testing\b`), "software_general"},
	{"microservices", rx(`(?i)\bmicroservices\b`), "backend"},
	{"dist_sys", rx(`(?i)\bdistributed systems\b`), "backend"},
	{"data_pipe", rx(`(?i)\bdata pipelines?\b`), "data_engineering"},
	{"data_model", rx(`(?i)\b(process data model(?:ing|ling)|data model(?:ing|ling))\b`), "data_engineering"},
	{"biz_systems", rx(`(?i)\b(business systems|core business systems|enterprise systems)\b`), "it_systems"},
	{"workday", rx(`(?i)\bworkday\b`), "it_systems"},
	{"sap", rx(`(?i)\bsap\b`), "it_systems"},
	{"salesforce", rx(`(?i)\bsalesforce\b`), "it_systems"},
	{"servicenow", rx(`(?i)\bservicenow\b`), "it_systems"},
	{"ad", rx(`(?i)\bactive directory\b`), "it_systems"},
	{"svc_desk", rx(`(?i)\b(service desk|help ?desk)\b`), "it_systems"},
	{"prod_support", rx(`(?i)\b(production support|application support)\b`), "it_systems"},
	{"circuit", rx(`(?i)\b(circuit design|schematic capture)\b`), "analog_mixed_signal"},
	{"memory_if", rx(`(?i)\b(ddr[0-9]|lpddr[0-9]?|hbm[0-9]?)\b`), "analog_mixed_signal"},
	{"virtuoso", rx(`(?i)\b(virtuoso|hspice|spectre)\b`), "analog_mixed_signal"},
	{"board", rx(`(?i)\b(pcb|board design|signal integrity|power integrity|power delivery|\bpdn\b)\b`), "board_hardware"},
	{"board_debug", rx(`(?i)\b(?:board[- ]level (?:debug|testing)|schematics?|logic analy[sz]ers?|oscilloscopes?|board bring[- ]up|schematic capture)\b`), "board_hardware"},
	{"digital", rx(`(?i)\bdigital design\b`), "asic_digital_design"},
	{"cyber", rx(`(?i)\bcyber ?security\b`), "security"},
	{"appsec", rx(`(?i)\bapplication security\b|\bappsec\b`), "security"},
	{"siem", rx(`(?i)\bsiem\b`), "security"},
	{"secstd", rx(`(?i)\b(iec\s*62443|iso\s*27001|\bnist\b|\bcissp\b)\b`), "security"},
	{"scrum", rx(`(?i)\bscrum master\b`), "technical_program"},
	{"safe", rx(`SAFe`), "technical_program"},
	{"rtrain", rx(`(?i)\brelease train\b`), "technical_program"},
	{"sre", rx(`(?i)\bsite reliability\b`), "devops_cloud"},
	{"incident", rx(`(?i)\bmajor incident\b`), "devops_cloud"},
	{"rag", rx(`(?i)\bgraph\s?rag\b|\bretrieval[- ]augmented\b|\brag\b`), "ai_ml"},
	{"agents", rx(`(?i)\bmulti[- ]agent systems?|\bagentic workflows?\b`), "ai_ml"},
	{"ml_product", mlProductWork, "ai_ml"},
	{"ml_implementation", mlImplementation, "ai_ml"},
	{"ml_operations", rx(`(?i)\b(?:mlops|model (?:training|serving|monitoring)|training pipelines?)\b`), "ai_ml"},
	{"full_stack", fullStackWork, "full_stack"},
	{"cross_tier", rx(`(?i)\b(?:back[- ]?end and front[- ]?end|front[- ]?end and back[- ]?end) (?:coding|development|architecture|engineering)\b`), "full_stack"},
	{"search", rx(`(?i)\bsemantic search\b`), "ai_ml"},
	{"bio", rx(`(?i)\b(bioinformatics|computational biology)\b`), "data_science"},
	{"seq", rx(`(?i)\bsequencing pipelines?\b`), "data_science"},
	{"tw", rx(`(?i)\b(technical writing|technical publications|\bdita\b)\b`), "devrel_techwriting"},
	{"qa_phrase", rx(`(?i)\b(test automation|software testing|verification and validation)\b`), "qa_test"},
	{"bi", rx(`(?i)\b(power bi|tableau|looker)\b`), "data_analytics"},
	{"credit_model", rx(`(?i)\b(credit[- ]risk (?:analytics|models?|scorecards?)|risk scorecards?)\b`), "data_analytics"},
	{"credit_param", rx(`(?i)\b(probability of default|\blgd\b|loss given default)\b`), "data_analytics"},
}

func signals(text string) (distinct int, count map[string]int, non int) {
	ml := mlWork.MatchString(text)
	count = map[string]int{}
	seen := map[string]struct{}{}
	for _, n := range dictionary().Extract(text) {
		if weakSkill[n] || n == "LLM" || n == "Machine Learning" && !ml {
			continue
		}
		seen["s:"+strings.ToLower(n)] = struct{}{}
		if f := skillFamily[n]; f != "" && (f != "ai_ml" || ml) {
			count[f]++
		}
	}
	for _, p := range phrases {
		if p.sub == "ai_ml" && !ml || !distinctPhrase(p, text, seen) {
			continue
		}
		seen["p:"+p.id] = struct{}{}
		if p.sub == "" {
			continue
		}
		count[p.sub]++
	}
	return len(seen), count, len(uniqueSignals(nonTechSignal.FindAllString(text, -1)))
}

func distinctPhrase(p phrase, text string, seen map[string]struct{}) bool {
	for _, match := range p.re.FindAllString(text, -1) {
		if _, duplicate := seen["s:"+strings.ToLower(match)]; !duplicate {
			return true
		}
	}
	return false
}

// filterExtra keeps a JD family when the title did not already name a specialty,
// or when the two families are the same kind of work. A security title does not
// pick up a model name from the company introduction, and a board-design title
// does not also become analog because the JD mentions a circuit.
func filterExtra(have, extra []string) []string {
	if len(extra) == 0 {
		return nil
	}
	if !specific(have) {
		if hasSpecialty(extra) {
			var out []string
			for _, e := range extra {
				if e == "devops_cloud" || e == "backend" || e == "it_systems" {
					continue
				}
				out = append(out, e)
			}
			return out
		}
		return extra
	}
	var out []string
	for _, e := range extra {
		if relatedSub(have, e) {
			out = append(out, e)
		}
	}
	return out
}

func hasSpecialty(subs []string) bool {
	for _, s := range subs {
		switch s {
		case "devops_cloud", "backend", "it_systems", "software_general", "hardware_general":
			continue
		default:
			return true
		}
	}
	return false
}

func relatedSub(have []string, extra string) bool {
	for _, h := range have {
		switch h {
		case "ai_ml":
			if extra == "full_stack" {
				return true
			}
		case "data_science":
			if extra == "ai_ml" {
				return true
			}
		case "data_analytics":
			if extra == "data_engineering" {
				return true
			}
		case "data_engineering":
			if extra == "data_analytics" || extra == "ai_ml" {
				return true
			}
		case "it_systems":
			if extra == "devops_cloud" || extra == "data_engineering" {
				return true
			}
		case "devops_cloud":
			if extra == "it_systems" || extra == "security" || extra == "full_stack" || extra == "backend" {
				return true
			}
		case "backend":
			if extra == "devops_cloud" {
				return true
			}
		case "solutions_architecture":
			if extra == "ai_ml" || extra == "devops_cloud" {
				return true
			}
		case "engineering_management":
			if extra == "product_management" || extra == "ai_ml" {
				return true
			}
		case "product_management":
			if extra == "engineering_management" {
				return true
			}
		case "embedded_firmware":
			if extra == "qa_test" {
				return true
			}
		}
	}
	return false
}

func subsFrom(count map[string]int) []string {
	var out []string
	for f, n := range count {
		if n >= 2 {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

func fallbackFrom(count map[string]int) string {
	hard, soft := 0, 0
	for f, n := range count {
		if hardwareSub[f] {
			hard += n
		} else if f != "" {
			soft += n
		}
	}
	if hard > 0 && soft == 0 {
		return "hardware_general"
	}
	return "software_general"
}

func collapseRoles(roles []string) []string {
	roles = unique(roles)
	if contains(roles, "embedded_firmware") {
		roles = without(roles, "it_systems")
	}
	if !specific(roles) {
		return roles
	}
	var out []string
	for _, s := range roles {
		if s == "software_general" || s == "hardware_general" {
			continue
		}
		out = append(out, s)
	}
	return out
}

func specific(subs []string) bool {
	for _, s := range subs {
		if s != "software_general" && s != "hardware_general" {
			return true
		}
	}
	return false
}

func kept(stage string, subs []string, unsure bool) Decision {
	subs = dropBareHardware(unique(subs))
	return Decision{
		Keep: true, Unsure: unsure, Stage: stage,
		Domains: domainsOf(subs), Subdomains: subs,
	}
}

func dropBareHardware(subs []string) []string {
	for _, s := range subs {
		if s != "hardware_general" && hardwareSub[s] {
			return without(subs, "hardware_general")
		}
	}
	return subs
}

func domainsOf(subs []string) []string {
	soft, hard := false, false
	for _, s := range subs {
		switch {
		case s == "embedded_firmware":
			soft, hard = true, true
		case hardwareSub[s]:
			hard = true
		default:
			soft = true
		}
	}
	var out []string
	if soft {
		out = append(out, DomainSoftware)
	}
	if hard {
		out = append(out, DomainHardware)
	}
	if len(out) == 0 {
		out = []string{DomainSoftware}
	}
	sort.Strings(out)
	return out
}

func unique(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func uniqueSignals(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		s = strings.ToLower(s)
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func without(ss []string, drop string) []string {
	var out []string
	for _, s := range ss {
		if s != drop {
			out = append(out, s)
		}
	}
	return out
}

func finish(d Decision) Decision {
	if d.Reason == "" {
		switch {
		case d.DropReason != "":
			d.Reason = d.DropReason
		case d.NeedsJD:
			d.Reason = "needs_description"
		case d.Keep:
			d.Reason = d.Stage + "_role"
		}
	}
	if d.EvidenceStrength == "" {
		switch {
		case d.DropReason == "contrary_duties":
			d.EvidenceStrength = "contrary"
		case d.NeedsJD || d.Unsure:
			d.EvidenceStrength = "weak"
		case d.Keep && !d.Weak && d.Stage == StageTitle:
			d.EvidenceStrength = "strong"
		case d.Keep && d.Stage == StageJD:
			d.EvidenceStrength = "corroborated"
		case d.Keep:
			d.EvidenceStrength = "supporting"
		default:
			d.EvidenceStrength = "strong"
		}
	}
	if d.Keep {
		d.Primary, d.CoPrimary, d.Secondary = splitRoles(d)
	}
	return d
}

func splitRoles(d Decision) (primary, co, secondary []RoleLabel) {
	prov := "title"
	switch d.Stage {
	case StageDepartment:
		prov = "department"
	case StageJD:
		prov = "duties"
	}
	added := map[string]struct{}{}
	for _, s := range d.Added {
		added[s] = struct{}{}
	}
	var core, extra []string
	for _, s := range d.Subdomains {
		if _, ok := added[s]; ok {
			extra = append(extra, s)
		} else {
			core = append(core, s)
		}
	}
	if len(core) == 0 && len(extra) > 0 {
		core = append(core, extra[0])
		extra = extra[1:]
	}
	for i, s := range core {
		label := RoleLabel{ID: s, Provenance: prov, Strength: d.EvidenceStrength}
		if i == 0 {
			primary = append(primary, label)
		} else {
			co = append(co, label)
		}
	}
	for _, s := range extra {
		secondary = append(secondary, RoleLabel{ID: s, Provenance: "duties", Strength: "supporting"})
	}
	return labelsOrEmpty(primary), labelsOrEmpty(co), labelsOrEmpty(secondary)
}

func labelsOrEmpty(in []RoleLabel) []RoleLabel {
	if in == nil {
		return []RoleLabel{}
	}
	return in
}

// Evidence is the typed role contract for a decision.
func (d Decision) Evidence() RoleEvidence {
	decision := "drop"
	if d.Keep {
		decision = "keep"
	}
	return RoleEvidence{
		Version: 1, Decision: decision, Reason: d.Reason,
		EvidenceStrength: d.EvidenceStrength,
		Primary:          labelsOrEmpty(d.Primary),
		CoPrimary:        labelsOrEmpty(d.CoPrimary),
		Secondary:        labelsOrEmpty(d.Secondary),
	}
}

// LegacyFlatEvidence reads an older flat subdomains array as lower-confidence
// evidence. Stage 2 uses this when role_evidence is absent.
func LegacyFlatEvidence(subs []string) RoleEvidence {
	sec := make([]RoleLabel, 0, len(subs))
	for _, s := range unique(subs) {
		sec = append(sec, RoleLabel{ID: s, Provenance: "legacy", Strength: "legacy"})
	}
	decision := "drop"
	if len(sec) > 0 {
		decision = "keep"
	}
	return RoleEvidence{
		Version: 1, Decision: decision, Reason: "legacy_flat",
		EvidenceStrength: "legacy", LegacyFlat: true,
		Primary: []RoleLabel{}, CoPrimary: []RoleLabel{}, Secondary: sec,
	}
}
