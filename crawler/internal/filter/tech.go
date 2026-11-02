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

// Decision is one keep or drop. NeedsJD means the title and department did not decide.
type Decision struct {
	Keep       bool
	Unsure     bool
	NeedsJD    bool
	Domains    []string
	Subdomains []string
	Stage      string
	DropReason string
}

type titleRule struct {
	re   *regexp.Regexp
	sub  string
	role bool
}

func rx(s string) *regexp.Regexp { return regexp.MustCompile(s) }

// Title rules name a sub-domain. role is false for a technology mention that
// does not itself name the job ("Generative AI" on an art director).
// Patterns are families from the taxonomy, not one-off titles.
var titleRules = []titleRule{
	{rx(`(?i)\b(back[- ]?end|server[- ]side)\b`), "backend", true},
	{rx(`(?i)\b(java|golang|node\.?js|python|kotlin|scala)\s+(developer|engineer)\b`), "backend", true},
	{rx(`(?i)\b(front[- ]?end|front end)\b`), "frontend", true},
	{rx(`(?i)\b(react|angular|vue)\s+(developer|engineer)\b`), "frontend", true},
	{rx(`(?i)\bfull[- ]?stack\b|\bmern\b|\bmean stack\b`), "full_stack", true},
	{rx(`(?i)\b(android|ios|iphone|flutter|react native)\b`), "mobile", true},
	{rx(`(?i)\b(machine learning|deep learning|mlops|ml engineer|ai engineer|ai architect|applied scientist|research scientist|research engineer|applied ai|ai researcher|nlp engineer|computer vision engineer)\b`), "ai_ml", true},
	{rx(`(?i)\b(data scientist|decision scientist|data science)\b`), "data_science", true},
	{rx(`(?i)\b(data engineer|analytics engineer|data platform|etl engineer)\b`), "data_engineering", true},
	{rx(`(?i)\b(data analyst|data analytics|business intelligence|\bbi developer\b|product analyst)\b`), "data_analytics", true},
	{rx(`(?i)\b(devops|dev ops|site reliability|\bsre\b|cloud engineer|infrastructure engineer|platform engineer|release engineer)\b`), "devops_cloud", true},
	{rx(`(?i)\b(sdet|qa engineer|quality assurance|test automation|software tester|test engineer|performance test)\b|\bqa\b`), "qa_test", true},
	{rx(`(?i)\b(application security|appsec|security engineer|security architect|security analyst|cyber ?security|penetration tester|pen tester|soc analyst|information security|infosec|network security)\b`), "security", true},
	{rx(`(?i)\b(it support|help ?desk|technical support|desktop support|system administrator|sysadmin|database administrator|\bdba\b|business systems analyst|systems analyst|it project|salesforce|\bworkday\b|\bsap\b)\b`), "it_systems", true},
	{rx(`(?i)\bsystems? engineer\b`), "it_systems", true},
	{rx(`(?i)\b(product manager|product management|product owner|associate product manager|\bapm\b)\b`), "product_management", true},
	{rx(`(?i)\b(product designer|ux designer|ui designer|ux researcher|user researcher|ui/ux|ux/ui|interaction designer)\b`), "ui_ux", true},
	{rx(`(?i)\b(technical program manag(?:er|ement)|technical programme manag(?:er|ement)|technical project manag(?:er|ement)|\btpm\b|scrum master|delivery manager)\b`), "technical_program", true},
	{rx(`(?i)\b(engineering manager|director of engineering|head of engineering|vp of engineering|\bcto\b|software manager)\b`), "engineering_management", true},
	{rx(`(?i)\b(solutions? architect|enterprise architect|technical architect|cloud architect|software architect)\b`), "solutions_architecture", true},
	{rx(`(?i)\b(technical writer|documentation engineer|developer advocate)\b`), "devrel_techwriting", true},
	{rx(`(?i)\b(software (engineer|developer|development)|application development|member of technical staff|\bmts\b|\bsde\b|\bswe\b|programmer|technical lead|tech lead|\bdeveloper\b)\b`), "software_general", true},
	{rx(`(?i)\b(rtl|asic|soc design|verilog|vhdl|digital design|chip design)\b`), "asic_digital_design", true},
	{rx(`(?i)\b(design verification|\bdv engineer\b|\buvm\b|systemverilog|formal verification)\b`), "design_verification", true},
	{rx(`(?i)\b(physical design|place and route|place & route|static timing)\b`), "physical_design", true},
	{rx(`(?i)\b(\bdft\b|atpg|mbist)\b`), "dft", true},
	{rx(`(?i)\b(analog design|mixed[- ]signal|rf ic|analog layout|\banalog\b)\b`), "analog_mixed_signal", true},
	{rx(`(?i)\b(post[- ]silicon|silicon validation|silicon bring[- ]up)\b`), "post_silicon_validation", true},
	{rx(`(?i)\bfpga\b`), "fpga", true},
	{rx(`(?i)\b(firmware|embedded)\b`), "embedded_firmware", true},
	{rx(`(?i)\b(pcb|board design|signal integrity|power integrity|power electronics)\b`), "board_hardware", true},
	{rx(`(?i)\b(semiconductor|tcad|yield engineer|process integration)\b`), "semiconductor_process", true},
	{rx(`(?i)\b(\beda\b|cad engineer|design methodology)\b`), "cad_eda", true},
	{rx(`(?i)\b(hardware engineer|electronics engineer)\b`), "hardware_general", true},
	{rx(`(?i)\b(gen(?:erative)? ai|\bllm\b|\bnlp\b|computer vision|machine learning)\b`), "ai_ml", false},
}

// excluded is the taxonomy's drop list. A title that also names a kept role stays.
var excluded = rx(`(?i)\b(` +
	`mechanical|structural engineer|civil engineer|environmental engineer|chemical engineer` +
	`|substation|\bhvdc\b|transformer` +
	`|manufacturing|production (?:engineer|supervisor|associate|manager)` +
	`|\behs\b|sustainability|quality control|\bgmp\b|\bqc\b` +
	`|financ\w*|accountants?|accounting|\bauditors?\b|\baudit\b|\btax\b|treasury|payroll` +
	`|banking|\bkyc\b|\baml\b` +
	`|\blegal\b|counsel|attorney|paralegal` +
	`|human resources|\bhr\b|recruiters?|recruiting|talent acquisition` +
	`|\bsales\b|pre-?sales|business development|account executive|account manager` +
	`|customer success|customer service|customer support|customer experience` +
	`|marketing|communications|public relations` +
	`|pharmac\w*|clinical|medical|physician|\bnurses?\b|nursing` +
	`|supply chain|procurement|logistics|warehouse` +
	`|regulatory|facilities|receptionist|office manager|administrative assistant` +
	`|art director|graphic designer|motion designer|visual designer|interior designer|fashion designer|illustrator` +
	`|product specialist|product marketing|solutions consultant` +
	`)\b`)

// hardDept drops even when the department also says "engineering" (sales engineering).
var hardDept = rx(`(?i)\b(sales|marketing|finance|legal|human resources|\bhr\b|recruit|talent|accounting|clinical|medical|pharmac|audit|banking)\b`)

var softDept = rx(`(?i)\b(customer|supply chain|procurement|logistics|regulatory|facilities|communications|commercial|operations|administration)\b`)

var deptRules = []titleRule{
	{rx(`(?i)\b(security|infosec|cyber)\b`), "security", true},
	{rx(`(?i)\b(machine learning|data science|\bai\b)\b`), "ai_ml", true},
	{rx(`(?i)\b(data|analytics)\b`), "data_analytics", true},
	{rx(`(?i)\b(qa|quality engineering|quality assurance)\b`), "qa_test", true},
	{rx(`(?i)\b(design|ux|ui)\b`), "ui_ux", true},
	{rx(`(?i)\bproduct\b`), "product_management", true},
	{rx(`(?i)(\binformation technology\b|\bit\b|tech support|help ?desk)`), "it_systems", true},
	{rx(`(?i)\b(hardware|silicon|vlsi|chip|electronics)\b`), "hardware_general", true},
	{rx(`(?i)\b(engineering|software|technology|platform|infrastructure|developer|sre|devops)\b`), "software_general", true},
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
	"LLM": "ai_ml", "CUDA": "ai_ml", "MLflow": "ai_ml", "Machine Learning": "ai_ml",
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

var nonTechSignal = rx(`(?i)\b(patients?|pharmac(?:y|ies|ist|ists)?|sales quotas?|ifrs|gaap|\bkyc\b|\baml\b|lab protocols?|general ledger|accounts payable|clinical trials?)\b`)

var techDictOnce sync.Once
var techDict *skills.Dictionary

func dictionary() *skills.Dictionary {
	techDictOnce.Do(func() { techDict = skills.Load() })
	return techDict
}

// Classify decides from the title, then the department, then the JD text.
// An empty jd on an unclear title returns NeedsJD so the crawler can fetch it.
func Classify(title, department, plain string) Decision {
	title = strings.TrimSpace(title)
	department = strings.TrimSpace(department)
	if title == "" && department == "" {
		return Decision{Stage: StageTitle, DropReason: "empty"}
	}
	if d, ok := fromTitle(title); ok {
		if d.Keep && strings.TrimSpace(plain) != "" {
			d = refine(d, plain)
		}
		return d
	}
	if d, ok := fromDepartment(department); ok {
		if d.Keep && strings.TrimSpace(plain) != "" {
			d = refine(d, plain)
		}
		return d
	}
	text := skillText(plain)
	if text == "" {
		if strings.TrimSpace(plain) == "" {
			return Decision{NeedsJD: true}
		}
		return Decision{Stage: StageJD, DropReason: "no_description"}
	}
	return fromJD(text)
}

func fromTitle(title string) (Decision, bool) {
	var roles, addons []string
	for _, r := range titleRules {
		if r.re.MatchString(title) {
			if r.role {
				roles = append(roles, r.sub)
			} else {
				addons = append(addons, r.sub)
			}
		}
	}
	roles = collapseRoles(roles)
	if len(roles) > 0 {
		subs := unique(append(roles, addons...))
		return kept(StageTitle, subs, false), true
	}
	if excluded.MatchString(title) {
		return Decision{Stage: StageTitle, DropReason: "excluded"}, true
	}
	if len(addons) > 0 {
		return kept(StageTitle, unique(addons), false), true
	}
	return Decision{}, false
}

func fromDepartment(department string) (Decision, bool) {
	if department == "" {
		return Decision{}, false
	}
	if hardDept.MatchString(department) {
		return Decision{Stage: StageDepartment, DropReason: "non_tech_department"}, true
	}
	for _, r := range deptRules {
		if r.re.MatchString(department) {
			unsure := r.sub == "software_general" || r.sub == "hardware_general"
			return kept(StageDepartment, []string{r.sub}, unsure), true
		}
	}
	if softDept.MatchString(department) {
		return Decision{Stage: StageDepartment, DropReason: "non_tech_department"}, true
	}
	return Decision{}, false
}

func fromJD(text string) Decision {
	names := dictionary().Extract(text)
	var tech []string
	for _, n := range names {
		if !weakSkill[n] {
			tech = append(tech, n)
		}
	}
	non := len(uniqueSignals(nonTechSignal.FindAllString(text, -1)))
	if len(tech) < 3 || len(tech) <= non {
		return Decision{Stage: StageJD, DropReason: "jd_not_tech"}
	}
	subs := families(tech, 2)
	if len(subs) == 0 {
		subs = []string{fallbackGeneral(tech)}
	}
	return kept(StageJD, subs, false)
}

func refine(d Decision, plain string) Decision {
	text := skillText(plain)
	if text == "" {
		return d
	}
	extra := families(dictionary().Extract(text), 2)
	if len(extra) == 0 {
		return d
	}
	d.Subdomains = unique(append(d.Subdomains, extra...))
	d.Domains = domainsOf(d.Subdomains)
	if specific(d.Subdomains) {
		d.Unsure = false
	}
	return d
}

func skillText(plain string) string {
	if strings.TrimSpace(plain) == "" {
		return ""
	}
	return strings.TrimSpace(jd.Split(plain).SkillText())
}

func families(names []string, min int) []string {
	count := map[string]int{}
	for _, n := range names {
		if f := skillFamily[n]; f != "" {
			count[f]++
		}
	}
	var out []string
	for f, n := range count {
		if n >= min {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

func fallbackGeneral(names []string) string {
	hard, soft := 0, 0
	for _, n := range names {
		f := skillFamily[n]
		if f == "" {
			continue
		}
		if hardwareSub[f] {
			hard++
		} else {
			soft++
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
	subs = unique(subs)
	return Decision{
		Keep: true, Unsure: unsure, Stage: stage,
		Domains: domainsOf(subs), Subdomains: subs,
	}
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
