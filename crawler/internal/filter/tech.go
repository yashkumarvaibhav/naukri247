package filter

import "regexp"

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

var techRules = []techRule{
	{regexp.MustCompile(`(?i)\b(application security|appsec|devsecops|security engineer|cyber ?security|penetration tester|pen tester|soc analyst|information security|infosec)\b`), CatSecurity},
	{regexp.MustCompile(`(?i)\b(machine learning|deep learning|ml engineer|mlops|ai engineer|artificial intelligence|data scientist|nlp|computer vision|\bllm\b|generative ai)\b`), CatML},
	{regexp.MustCompile(`(?i)\b(embedded|firmware|fpga|asic|vlsi|\brtl\b|hardware engineer|electronics engineer|\bpcb\b)\b`), CatHardware},
	{regexp.MustCompile(`(?i)\b(devops|dev ops|site reliability|\bsre\b|platform engineer|cloud engineer|infrastructure engineer|system administrator|sysadmin)\b`), CatDevOps},
	{regexp.MustCompile(`(?i)\b(qa engineer|quality assurance|\bsdet\b|test engineer|automation engineer|software tester)\b`), CatQA},
	{regexp.MustCompile(`(?i)\b(data engineer|data analyst|analytics engineer|business intelligence|bi developer|\betl\b|data platform)\b`), CatData},
	{regexp.MustCompile(`(?i)\b(product designer|ux designer|ui designer|ux researcher|user researcher|ui/ux|ux/ui|interaction designer)\b`), CatDesign},
	{regexp.MustCompile(`(?i)\b(technical program manager|technical programme manager|\btpm\b)\b`), CatTPM},
	{regexp.MustCompile(`(?i)\b(product manager|product owner|associate product manager|\bapm\b)\b`), CatProduct},
	{regexp.MustCompile(`(?i)\b(it support|help ?desk|technical support|support engineer|desktop support|it engineer)\b`), CatIT},
}

var genericTech = regexp.MustCompile(`(?i)\b(software|backend|back-end|frontend|front-end|full[- ]stack|developer|programmer|engineer|sde\b|swe\b|architect|\bios\b|android|web developer|member of technical staff|\bmts\b|engineering manager|software manager|director of engineering|head of engineering|vp of engineering)\b`)

var nonTech = regexp.MustCompile(`(?i)\b(account executive|sales|recruiter|talent acquisition|human resources|\bhr\b|payroll|accountant|financial analyst|finance manager|legal counsel|\bcounsel\b|attorney|paralegal|marketing|brand manager|content writer|social media|customer success|business development|office manager|receptionist|administrative assistant|operations manager|supply chain|procurement|store manager|nurse|physician|pharmacist|fashion designer|interior designer|chief of staff|copywriter|seo specialist)\b`)

var nonTechDept = regexp.MustCompile(`(?i)\b(sales|marketing|human resources|\bhr\b|finance|legal|recruiting|talent|accounting|operations|retail|clinical)\b`)

var techDept = regexp.MustCompile(`(?i)\b(engineering|technology|product|design|data|security|it|research|r&d)\b`)

// ClassifyTech keeps software, data, ML, DevOps, QA, security, hardware,
// IT support, product, UI/UX and technical program roles. Clearly non-tech
// titles are dropped. Anything unsure is kept and marked unsure.
func ClassifyTech(title, department string) (category string, keep, unsure bool) {
	blob := title
	for _, r := range techRules {
		if r.re.MatchString(blob) {
			return r.cat, true, false
		}
	}
	if nonTech.MatchString(blob) {
		// A specific category already returned. Generic "engineer" does not save a sales title.
		return "", false, false
	}
	if genericTech.MatchString(blob) {
		return CatSoftware, true, false
	}
	if stringsTrim(title) == "" && stringsTrim(department) == "" {
		return "", false, false
	}
	if nonTechDept.MatchString(department) && !techDept.MatchString(department) {
		return "", false, false
	}
	return CatUnsure, true, true
}

func stringsTrim(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n') {
		j--
	}
	return s[i:j]
}
