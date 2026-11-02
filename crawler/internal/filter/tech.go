package filter

import (
	"regexp"
	"strings"
)

// Tech result categories stored on the job.
const (
	CatSoftware = "software"
	CatData     = "data"
	CatML       = "ml_ai"
	CatDevOps   = "devops_sre_cloud"
	CatQA       = "qa_test"
	CatSecurity = "security"
	CatHardware = "hardware_embedded"
	CatIT       = "it_support"
	CatProduct  = "product_management"
	CatDesign   = "ui_ux"
	CatTPM      = "technical_program"
	CatUnsure   = "unsure"
)

type techRule struct {
	re  *regexp.Regexp
	cat string
}

// Title rules are ordered. A specific tech role wins even when the title also
// names a non-tech function ("Finance Systems Engineer", "Marketing Data Analyst",
// "Legal Technology"). Bare "engineer" is not in this list: "Sales Engineer" is
// a sales role and is dropped later.
var titleRules = []techRule{
	{regexp.MustCompile(`(?i)\b(application security|appsec|devsecops|security engineer|security architect|security analyst|network security|cyber ?security|penetration tester|pen tester|soc analyst|information security|infosec|threat (advisor|analyst|hunter)|offensive security|security compliance|secops|identity.{0,12}access|identity specialist|\bgrc\b|cyber|threat intelligence|encryption|security consultant|security program)\b`), CatSecurity},
	{regexp.MustCompile(`(?i)\b(machine learning|deep learning|ml engineer|mlops|ai engineer|ai architect|ai scientist|applied ai|applied scientist|research scientist|research engineer|data scientist|data science|decision science|computer scientist|computational biology|nlp|computer vision|\bllm\b|ai researcher|ai builder|ai model|gen ai|generative ai engineer|algorithm\w*|ml researcher|\bml\b|\bclaude\b)\b`), CatML},
	{regexp.MustCompile(`(?i)\b(embedded|firmware|fpga|asic|vlsi|\brtl\b|hardware engineer|electronics engineer|hardware lab|\bpcb\b|technical steward|substation|semiconductor|electromechanical|\bhvdc\b)\b`), CatHardware},
	{regexp.MustCompile(`(?i)\b(devops|dev ops|site reliability|\bsre\b|platform engineer|cloud engineer|infrastructure engineer|\binfrastructure\b|system administrator|sysadmin|\bazure\b|cloud desk|cloud sme)\b`), CatDevOps},
	{regexp.MustCompile(`(?i)\b(qa engineer|quality assurance engineer|quality engineer|it quality|\bsdet\b|test engineer|automation engineer|software tester|test automation|automation development|test automation\w*|test lead|test analyst|testing analyst|\buat\b|\bqa\b)\b`), CatQA},
	{regexp.MustCompile(`(?i)\b(data engineer|data analyst|data analytics|data scientist|data science|analytics engineer|business intelligence|\bbi developer\b|\betl\b|data platform|data services|\banalytics\b|\bsql\b|data lead|data team|master data|data architecture|data product|data strategy|database design|data stewardship|data governance|data risk|data quality|data support|information mgt|statistical science|data sciences|data model\w*|data steward\w*|data delivery|data visualization|metadata|business data|database development|\bbi\b)\b`), CatData},
	{regexp.MustCompile(`(?i)\b(product designer|ux designer|ui designer|ux researcher|user researcher|ui/ux|ux/ui|interaction designer|product design|user experience|uiux|ux design)\b`), CatDesign},
	{regexp.MustCompile(`(?i)\b(technical program manager|technical programme manager|technical program management|\btpm\b)\b`), CatTPM},
	{regexp.MustCompile(`(?i)\b(product manager|product management|product owner|associate product manager|\bapm\b|product analyst|product strategy|digital product owner|product development|product squad|director\s*-\s*product)\b`), CatProduct},
	{regexp.MustCompile(`(?i)\b(it support|help ?desk|technical support|support engineer|desktop support|it engineer|technical account manager|technical writer|database administrator|\bdba\b|database support|db support|db designer|database designer|product support|it operations|business systems analyst|business system analyst|systems analyst|system analyst|is bus sys|is business analyst|is analyst|it analyst|it project|it technologist|information systems|applications? support|application support|apps support|service desk|incident management|platform administrator|systems? architect|\bsap\b|systems administrator|support analyst|it application|it business|it ops|it manager|manager,? it\b|it solutions|it/ot|factory it|tech svc desk|svc desk|tech advisor|linux|macos|mac os|\bexchange\b|o365|office 365|\bjira\b|netsuite|slurm|sharepoint|openshift|mulesoft|informatica|\blims\b|\bedi\b|service management|service delivery|systems reliability|applications? administrator|\berp\b|\boracle\b|\bincident\b|\bagile\b|\btechnology\b)\b`), CatIT},
	{regexp.MustCompile(`(?i)\b(software|backend|back-end|frontend|front-end|front end|full[- ]stack|fullstack|developer|programmer|\bprogramming\b|\bsde\b|\bswe\b|architect|\bios\b|android|web developer|member of technical staff|\bmts\b|engineering manager|software manager|director of engineering|head of engineering|vp of engineering|technical lead|tech lead|technical leader|engineering lead|systems engineer|system engineer|solution architect|solutions architect|solutions engineer|forward deployed|scrum master|\bjava\b|\bpython\b|\bangular\b|\breact\b|applications? development|apps development|integrations specialist|integration specialist|\bengineering\b|\bautomation\b|\bworkday\b|\barchitecture\b|s/w|\bsde\d*\b|\bapi\b|chip design|circuit design|hyperautomation|observability|\beng\b|integration consultant|\bplm\b|\bsas\b)\b`), CatSoftware},
}

// Bare "AI" and "technical" do not rescue a title that already matched a
// non-tech family (sales, finance, presales, account executive).
var lateRules = []techRule{
	{regexp.MustCompile(`(?i)\bai\b`), CatML},
	{regexp.MustCompile(`(?i)\btechnical\b`), CatIT},
	{regexp.MustCompile(`(?i)\bworkday\b`), CatIT},
	{regexp.MustCompile(`(?i)\bdata management\b`), CatData},
}

// These look technical and are still sales or creative roles.
var falseFriend = regexp.MustCompile(`(?i)\b(sales engineer|pre-?sales|solutions consultant|account executive|product specialist|product marketing|art director|graphic designer|motion designer|illustrator|visual designer|interior designer|fashion designer)\b`)

var bareEngineer = regexp.MustCompile(`(?i)\bengineers?\b`)

var dropTitle = regexp.MustCompile(`(?i)\b(` +
	`pharmac\w*|clinical|medical|physician|\bnurses?\b|nursing|patient|pharmacovigilance|care management|health ?care` +
	`|regulatory|compliance|\bkyc\b|\baml\b|sanctions` +
	`|financ\w*|accountants?|accounting|\bauditors?\b|\baudit\b|\btax\b|treasury|fp&a|\bfpa\b|payroll|reconcil\w*` +
	`|banking|credit risk|market risk|securities|derivatives|underwrit\w*|actuari\w*` +
	`|investment specialist|\bwealth\b|loan originator|insurance agent|collections|middle office` +
	`|human resources|\bhr\b|recruiters?|recruiting|talent acquisition|talent partner|\bl&d\b|learning (and|&) development|people director|people partner|people operations` +
	`|\bsales\b|business development|account management|account manager|customer success|customer service|customer support|customer experience|customer operations|call cent(er|re)|contact cent(er|re)` +
	`|marketing|\bbrand\b|content writer|content creator|social media|\bseo\b|public relations|analyst relations|user acquisition|field marketing|communications` +
	`|supply chain|procurement|logistics|sourcing|warehouse|fulfillment|merchandis\w*|demand planning|supply planner|supply planning` +
	`|formulation|\bgmp\b|manufacturing|packing|quality control|quality investigation|payor|commercial manager` +
	`|market research|government relations|public policy|executive assistant|administrative assistant|receptionist|chief of staff|paralegal|\bcounsel\b|attorney|\blegal\b` +
	`|facilities|office manager|copywriter|relationship manager|implementation consultant|phone operations|risk management|compensation` +
	`|inside sales|channel sales` +
	`|accounts? payable|customer care|store associate|shift supervisor` +
	`|production supervisor|production associate|production manager` +
	`|asset servicing|client onboard|cash (and|&) trade|total rewards` +
	`|study delivery|practice provider|materials handling|document control` +
	`|programmatic|non-tech|hse|graphic design|site manager|assembly technician` +
	`|ops sup|ops support|protein|biology|biostatistician|apprentice` +
	`|assembler|artwork|fabrication|transformer|payable|buyer|pricing` +
	`|credit|risk|quality|scientist|designer|supervisor|business r&d` +
	`|operations` +
	`)\b`)

var deptRules = []techRule{
	{regexp.MustCompile(`(?i)\b(security|infosec|cyber)\b`), CatSecurity},
	{regexp.MustCompile(`(?i)\b(machine learning|data science|\bai\b)\b`), CatML},
	{regexp.MustCompile(`(?i)\b(data|analytics)\b`), CatData},
	{regexp.MustCompile(`(?i)\b(qa|quality engineering|quality assurance)\b`), CatQA},
	{regexp.MustCompile(`(?i)\b(design|ux|ui)\b`), CatDesign},
	{regexp.MustCompile(`(?i)\bproduct\b`), CatProduct},
	{regexp.MustCompile(`(?i)(\binformation technology\b|\bit\b|tech support|help ?desk)`), CatIT},
	{regexp.MustCompile(`(?i)\b(engineering|software|technology|platform|infrastructure|developer|sre|devops)\b`), CatSoftware},
}

var dropDept = regexp.MustCompile(`(?i)\b(sales|marketing|finance|legal|human resources|\bhr\b|recruit|talent|accounting|clinical|medical|pharmac|customer|supply chain|procurement|logistics|regulatory|audit|banking|operations|administration|facilities|communications|commercial)\b`)

// ClassifyTech keeps software, data, ML, DevOps, QA, security, hardware,
// IT support, product, UI/UX and technical program roles. Finance, banking,
// accounting, audit, legal, HR, sales, marketing, pharmacy, clinical, medical,
// care, customer service, supply chain, procurement, regulatory and similar
// titles are dropped unless the title itself has a real tech role.
// A generic title is kept when the department or team is a tech org, and
// dropped when that org is one of the non-tech functions above.
// Technical writer is kept as IT (documentation for engineering).
// Graphic, motion, fashion and interior designers are dropped.
// Sales engineer, presales and solutions consultant are dropped.
// A short generic title with no function (Business Analyst, Consultant) stays unsure.
// Every other title that is not a tech role is dropped.
func ClassifyTech(title, department string) (category string, keep, unsure bool) {
	title = strings.TrimSpace(title)
	department = strings.TrimSpace(department)
	if title == "" && department == "" {
		return "", false, false
	}
	for _, r := range titleRules {
		if r.re.MatchString(title) {
			return r.cat, true, false
		}
	}
	if falseFriend.MatchString(title) || dropTitle.MatchString(title) {
		return "", false, false
	}
	if bareEngineer.MatchString(title) {
		return CatSoftware, true, false
	}
	for _, r := range lateRules {
		if r.re.MatchString(title) {
			return r.cat, true, false
		}
	}
	if cat, ok := departmentCategory(department); ok {
		return cat, true, false
	}
	if dropDept.MatchString(department) {
		return "", false, false
	}
	if genericTitle.MatchString(title) {
		return CatUnsure, true, true
	}
	return "", false, false
}

// genericTitle is a role with no function named in the title.
var genericTitle = regexp.MustCompile(`(?i)^(sr\.? |senior |junior |jr\.? |lead |principal |principle |staff |associate |assistant |entry |experienced |intermediate )*(business (senior |sr\.? )?analyst|analyst|specialist|consultant|manager|program manager|programme manager|project manager)s?$`)

func departmentCategory(department string) (string, bool) {
	if department == "" {
		return "", false
	}
	for _, r := range deptRules {
		if r.re.MatchString(department) {
			return r.cat, true
		}
	}
	return "", false
}
