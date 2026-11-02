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
	{regexp.MustCompile(`(?i)\b(application security|appsec|devsecops|security engineer|security architect|security analyst|network security|cyber ?security|penetration tester|pen tester|soc analyst|information security|infosec|threat (advisor|analyst|hunter)|offensive security|security compliance)\b`), CatSecurity},
	{regexp.MustCompile(`(?i)\b(machine learning|deep learning|ml engineer|mlops|ai engineer|ai architect|applied ai|applied scientist|research scientist|research engineer|data scientist|nlp|computer vision|\bllm\b|ai researcher|ai builder|ai model|gen ai|generative ai engineer)\b`), CatML},
	{regexp.MustCompile(`(?i)\b(embedded|firmware|fpga|asic|vlsi|\brtl\b|hardware engineer|electronics engineer|\bpcb\b|technical steward)\b`), CatHardware},
	{regexp.MustCompile(`(?i)\b(devops|dev ops|site reliability|\bsre\b|platform engineer|cloud engineer|infrastructure engineer|\binfrastructure\b|system administrator|sysadmin)\b`), CatDevOps},
	{regexp.MustCompile(`(?i)\b(qa engineer|quality assurance engineer|\bsdet\b|test engineer|automation engineer|software tester|test automation|automation development|\bqa\b)\b`), CatQA},
	{regexp.MustCompile(`(?i)\b(data engineer|data analyst|data analytics|data scientist|analytics engineer|business intelligence|\bbi developer\b|\betl\b|data platform|data services|\banalytics\b|\bsql\b|data lead|data team)\b`), CatData},
	{regexp.MustCompile(`(?i)\b(product designer|ux designer|ui designer|ux researcher|user researcher|ui/ux|ux/ui|interaction designer|product design)\b`), CatDesign},
	{regexp.MustCompile(`(?i)\b(technical program manager|technical programme manager|technical program management|\btpm\b)\b`), CatTPM},
	{regexp.MustCompile(`(?i)\b(product manager|product management|product owner|associate product manager|\bapm\b|product analyst|product strategy|digital product owner)\b`), CatProduct},
	{regexp.MustCompile(`(?i)\b(it support|help ?desk|technical support|support engineer|desktop support|it engineer|technical account manager|technical writer|database administrator|\bdba\b|database support|db support|db designer|database designer|product support|it operations|business systems analyst|business system analyst|systems analyst|system analyst|is bus sys|it analyst|information systems|\btechnology\b)\b`), CatIT},
	{regexp.MustCompile(`(?i)\b(software|backend|back-end|frontend|front-end|full[- ]stack|fullstack|developer|programmer|\bsde\b|\bswe\b|architect|\bios\b|android|web developer|member of technical staff|\bmts\b|engineering manager|software manager|director of engineering|head of engineering|vp of engineering|technical lead|tech lead|technical leader|engineering lead|systems engineer|system engineer|solution architect|solutions architect|solutions engineer|forward deployed|scrum master|\bjava\b|\bpython\b|application development|integrations specialist|integration specialist|\bengineering\b)\b`), CatSoftware},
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
// Anything still ambiguous is kept and marked unsure.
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
	if cat, ok := departmentCategory(department); ok {
		return cat, true, false
	}
	if dropDept.MatchString(department) {
		return "", false, false
	}
	return CatUnsure, true, true
}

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
