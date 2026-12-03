package skills

import "strings"

// Only the extraction dictionary uses these aliases and context rules.
var extractionAliases = map[string][]string{
	"Teams":                       {"microsoft teams", "ms teams"},
	"Foundation":                  {"foundation css", "zurb foundation"},
	"PrimeSim":                    {"synopsys primesim"},
	"Cadence Spectre":             {"spectre", "spectre circuit simulator"},
	"Cadence Virtuoso":            {"virtuoso eda"},
	"AWS RDS":                     {"rds", "amazon rds"},
	"STA":                         {"static timing analysis"},
	"JavaScript":                  {"java script"},
	"TypeScript":                  {"type script"},
	"Python":                      {"python 3"},
	"Go":                          {"go programming"},
	"Spring":                      {"spring"},
	"React":                       {"react js"},
	"Node.js":                     {"node js"},
	"Next.js":                     {"next js"},
	"Vue":                         {"vue js"},
	"PostgreSQL":                  {"postgre sql"},
	"Kubernetes":                  {"k8"},
	"CI/CD":                       {"ci cd", "continuous integration and continuous delivery", "continuous integration and deployment"},
	"Google Cloud":                {"google cloud platform"},
	"LLM":                         {"llm", "llms", "large language models"},
	"REST":                        {"restful api", "restful apis", "rest web services"},
	"SRE":                         {"site reliability engineering"},
	"Object-Oriented Programming": {"object oriented programming", "object oriented design", "ood"},
}

// Keep the canonical spelling the profile resolver already returned for
// each case or punctuation collision.
var duplicateCanonical = map[string]bool{
	"e language": true, "EditorConfig": true, "ruff": true, "lakeFS": true,
}

var coverageVocabulary = []Skill{
	{Name: "Microsoft Excel", Category: "tools", Aliases: []string{"excel", "ms excel", "advanced excel"}},
	{Name: "Google Sheets", Category: "tools", Aliases: []string{"google sheets"}},
	{Name: "SAP S/4HANA", Category: "software", Aliases: []string{"sap s/4hana", "s/4hana", "sap s4 hana"}},
	{Name: "Workday HCM", Category: "software", Aliases: []string{"workday hcm", "workday human capital management"}},
	{Name: "OpenShift", Category: "cloud", Aliases: []string{"red hat openshift", "openshift container platform"}},
	{Name: "OpenTelemetry", Category: "cloud", Aliases: []string{"opentelemetry", "otel"}},
	{Name: "eBPF", Category: "cloud", Aliases: []string{"ebpf", "extended berkeley packet filter"}},
	{Name: "GitOps", Category: "cloud", Aliases: []string{"gitops"}},
	{Name: "OpenTofu", Category: "cloud", Aliases: []string{"opentofu", "open tofu"}},
	{Name: "OPC UA", Category: "chips_electronics", Aliases: []string{"opc ua", "opc unified architecture"}},
	{Name: "Finacle", Category: "software", Aliases: []string{"infosys finacle"}},
	{Name: "Murex", Category: "software", Aliases: []string{"murex mx.3", "mx.3"}},
	{Name: "ServiceNow", Category: "software", Aliases: []string{"service now"}},
	{Name: "ITSM", Category: "software", Aliases: []string{"it service management"}},
	{Name: "Microsoft Office", Category: "tools", Aliases: []string{"ms office"}},
	{Name: "Microsoft Windows", Category: "tools", Aliases: []string{"windows os", "windows operating system"}},
	{Name: "Google Workspace", Category: "tools", Aliases: []string{"g suite", "gsuite"}},
	{Name: "Google Apps Script", Category: "software", Aliases: []string{"apps script"}},
	{Name: "VBA", Category: "software", Aliases: []string{"visual basic for applications", "excel vba"}},
	{Name: "SAP FICO", Category: "software", Aliases: []string{"sap fi/co", "sap finance and controlling"}},
	{Name: "NuGet", Category: "software", Aliases: []string{"nuget packages"}},
	{Name: "Robot Framework", Category: "software", Aliases: []string{"robotframework"}},
	{Name: "Bouncy Castle", Category: "software", Aliases: []string{"bouncycastle"}},
	{Name: "WebSocket", Category: "software", Aliases: []string{"websockets", "web sockets"}},
	{Name: "Generative AI", Category: "data", Aliases: []string{"genai", "gen ai"}},
	{Name: "RAG", Category: "data", Aliases: []string{"retrieval augmented generation"}},
	{Name: "Claude", Category: "data", Aliases: []string{"anthropic claude"}},
	{Name: "Amazon Quick Suite", Category: "data", Aliases: []string{"aws quick suite"}},
	{Name: "GPIO", Category: "chips_electronics", Aliases: []string{"general purpose input output"}},
	{Name: "NoC", Category: "chips_electronics", Aliases: []string{"network on chip"}},
	{Name: "SONiC", Category: "cloud", Aliases: []string{"software for open networking in the cloud"}},
	{Name: "ONIE", Category: "cloud", Aliases: []string{"open network install environment"}},
	{Name: "BMC", Category: "chips_electronics", Aliases: []string{"baseboard management controller"}},
	{Name: "IPMI", Category: "chips_electronics", Aliases: []string{"intelligent platform management interface"}},
	{Name: "Redfish", Category: "chips_electronics", Aliases: []string{"dmtf redfish"}},
	{Name: "SharePoint", Category: "tools", Aliases: []string{"microsoft sharepoint"}},
}

var coverageAmbiguous = map[string]bool{
	"spring": true, "excel": true, "react": true, "express": true, "helm": true,
	"salt": true, "flask": true, "bootstrap": true, "hive": true, "snowflake": true,
	"cypress": true, "playwright": true, "postman": true, "burp": true,
	"arm": true, "cadence": true, "kernel": true, "rails": true, "puppet": true,
	"less": true, "port": true, "rush": true, "lint": true, "airflow": true,
	"compose": true, "notion": true, "harness": true, "funnel": true, "access": true,
	"systems": true, "apex": true, "lean": true, "unity": true, "carbon": true,
	"warp": true, "ice": true, "beam": true, "ant": true, "vale": true, "yup": true,
	"js": true, "ts": true, "ui": true, "ux": true, "ams": true, "def": true, "sonic": true, "claude": true, "rag": true, "teams": true, "foundation": true,
}

func (d *Dictionary) splitSlash(toks []string) []string {
	var out []string
	for _, tok := range toks {
		if _, exact := d.alias[tok]; exact || !strings.Contains(tok, "/") {
			out = append(out, tok)
			continue
		}
		parts := strings.Split(tok, "/")
		hasSkill := false
		valid := true
		for i, part := range parts {
			part = strings.Trim(part, ".")
			if part == "" {
				valid = false // URL syntax and paths are not skill lists.
				break
			}
			parts[i] = part
			hasSkill = hasSkill || d.alias[part] != ""
		}
		if valid && hasSkill {
			out = append(out, parts...)
		} else {
			out = append(out, tok)
		}
	}
	return out
}

func anyCovered(tokens []bool) bool {
	for _, covered := range tokens {
		if covered {
			return true
		}
	}
	return false
}

func (d *Dictionary) contextOK(toks []string, covered []bool, i int) bool {
	before, after := "", ""
	if i > 0 {
		before = toks[i-1]
	}
	if i+1 < len(toks) {
		after = toks[i+1]
	}
	switch after {
	case "language", "programming", "developer", "framework":
		return true
	case "in", "with":
		// "Strong Go in production" names a language; "go in" in ordinary prose does not.
		return toks[i] == "go" && before == "strong"
	case "to", "through", "beyond", "across", "from":
		// Ordinary verbs ("excel in", "react to", "go with") and prose.
		return false
	}
	if toks[i] == "excel" && (after == "formulas" || after == "macros" || after == "spreadsheet" || after == "spreadsheets") {
		return true
	}
	if after != "" && !skillListWord[after] && !covered[i+1] && d.alias[after] == "" {
		return false
	}
	switch before {
	case "in", "with", "using", "of":
		for p := max(0, i-4); p < i-1; p++ {
			if skillContextWord[toks[p]] {
				return true
			}
		}
	}
	for _, dir := range []int{-1, 1} {
		for p := i + dir; p >= 0 && p < len(toks) && p >= i-5 && p <= i+5; p += dir {
			if covered[p] {
				return true
			}
			if !skillListWord[toks[p]] && d.alias[toks[p]] == "" {
				break
			}
		}
	}
	for _, tok := range toks {
		if d.alias[tok] == "" && !skillListWord[tok] {
			return false
		}
	}
	return true
}

var skillListWord = map[string]bool{
	"and": true, "or": true, "also": true,
	"required": true, "preferred": true, "mandatory": true, "optional": true, "is": true, "are": true,
}

var skillContextWord = map[string]bool{
	"experience": true, "experienced": true, "proficient": true, "proficiency": true,
	"fluency": true, "fluent": true, "written": true, "coding": true, "familiarity": true,
	"programming": true, "knowledge": true, "skills": true, "expertise": true, "hands": true,
}
