package skills

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestClassifierIsolation(t *testing.T) {
	b, err := os.ReadFile("catalog.go")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "d6d89717cf39fa950f45afea07fee9d6982c41a5b704835c68fe068984fb6173" {
		t.Fatal("classifier input changed", err)
	}
	for _, d := range []*Dictionary{Load(), LoadExtraction(), Load()} {
		want := []string{"GitHub", "Presto", "SQL"}
		if d.extraction {
			want = []string{"GitHub Copilot", "Power BI", "SQL Server", "Trino"}
		}
		if got := d.Extract("Trino, MS SQL, GitHub Copilot, Power BI"); !slices.Equal(got, want) {
			t.Errorf("extraction=%v: got %v want %v", d.extraction, got, want)
		}
	}
}

func TestRegistryPhrases(t *testing.T) {
	d := LoadExtraction()
	for text, want := range map[string][]string{
		"Embedded C/ C/ C++":                 {"C", "C++", "Embedded C"},
		"HTML/CSS, HTML 5, Node JS, C#.NET":  {"C#", "CSS", "HTML", "Node.js"},
		"AWS (Lambda, S3), EKS/GKE":          {"AWS", "AWS EKS", "AWS Lambda", "Amazon S3", "Google Kubernetes Engine"},
		"Blue Prism, GitHub Copilot, MS SQL": {"Blue Prism", "GitHub Copilot", "SQL Server"},
		"we can render a bonus scheme, stimulus, backbone, beats, collaborator, cursor position, apex court": {},
		"CAN bus, Salesforce and Apex, AI editor Cursor":                                                     {"Apex", "CAN bus", "Cursor", "Salesforce"},
		"API, cloud, database, storage, full stack, backend, product management":                             {"Product management"},
	} {
		slices.Sort(want)
		if got := d.Extract(text); !slices.Equal(got, want) {
			t.Errorf("%q got %q want %q", text, got, want)
		}
	}
}

func TestRegistryNames(t *testing.T) {
	d := LoadExtraction()
	for alias, name := range map[string]string{
		"MS SQL": "SQL Server", "Node JS": "Node.js", "HTML 5": "HTML", "C#.NET": "C#",
		"AWS Redshift": "Redshift", "Tailwind": "Tailwind CSS", "Certified Kubernetes Administrator": "CKA",
		"Trino": "Trino", "PowerBI": "Power BI", "PL/SQL": "PL/SQL", "C++": "C++",
		"  POWER_bi ": "Power BI", "Node-JS": "Node.js", "C sharp": "C#", ".NET": ".NET",
		"CI/CD": "CI/CD", "GitHub-Copilot": "GitHub Copilot", "s/4hana": "SAP S/4HANA",
		"AZ-900": "Microsoft Certified Azure Fundamentals", "ASP.NET": "ASP.NET",
	} {
		if got := d.alias[registryKey(alias)]; got != name {
			t.Errorf("%s => %s, want %s", alias, got, name)
		}
	}
}

func scoreDev(t *testing.T, d *Dictionary) {
	f, err := os.Open("testdata/dev.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	resolve := func(name string) string {
		if v := d.alias[registryKey(name)]; v != "" {
			return v
		}
		return name
	}
	var total, found, wrong, hits, rows int
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		var c struct {
			N        int
			Text     string
			Must, OK []string
		}
		if err := json.Unmarshal(scan.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		rows++
		got := d.Extract(c.Text)
		hits += len(got)
		allowed := map[string]bool{}
		for _, label := range c.Must {
			total++
			name := resolve(label)
			allowed[name] = true
			if slices.Contains(got, name) {
				found++
			} else {
				t.Logf("miss %d %s", c.N, label)
			}
		}
		for _, label := range c.OK {
			allowed[resolve(label)] = true
		}
		for _, name := range got {
			if !allowed[name] {
				wrong++
				t.Logf("wrong %d %s", c.N, name)
			}
		}
	}
	if scan.Err() != nil || rows != 120 || total != 170 {
		t.Fatal("invalid sample", scan.Err(), rows, total)
	}
	t.Logf("dev clauses=%d must=%d found=%d hits=%d wrong=%d", rows, total, found, hits, wrong)
	if found*100 < 95*total || wrong*100 > 3*hits {
		t.Error("outside registry quality targets")
	}
}

func TestRegistryIntegrity(t *testing.T) {
	taxonomy, err := os.ReadFile("../../../docs/TAXONOMY.md")
	if err != nil {
		t.Fatal(err)
	}
	taxonomyText := string(taxonomy)
	d := LoadExtraction()
	byID := map[string]Skill{}
	validID := regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	for _, s := range d.Skills() {
		if !validID.MatchString(s.ID) || byID[s.ID].Name != "" || s.Category == "" || s.Name == "" ||
			s.Aliases == nil || s.Families == nil || s.Implies == nil {
			t.Errorf("invalid or duplicate row %+v", s)
		}
		byID[s.ID] = s
		switch s.Kind {
		case "standard", "technology", "certification", "practice":
		default:
			t.Errorf("invalid kind %+v", s)
		}
		for _, links := range [][]string{s.Families, s.Implies} {
			for i, v := range links {
				if slices.Contains(links[:i], v) {
					t.Errorf("duplicate metadata reference %s on %s", v, s.ID)
				}
			}
		}
		for _, family := range s.Families {
			if !strings.Contains(taxonomyText, "| `"+family+"` |") {
				t.Errorf("%s unknown family %s", s.ID, family)
			}
		}
		for _, a := range append([]string{s.Name}, s.Aliases...) {
			if d.alias[registryKey(a)] != s.Name {
				t.Errorf("ambiguous %q", a)
			}
		}
	}
	visited := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		if done, ok := visited[id]; ok {
			if !done {
				t.Errorf("cycle at %s", id)
			}
			return
		}
		visited[id] = false
		s, ok := byID[id]
		if !ok {
			t.Errorf("unknown implied id %s", id)
		}
		for _, other := range s.Implies {
			visit(other)
		}
		visited[id] = true
	}
	for id := range byID {
		visit(id)
	}
	if len(byID["git"].Families) != 0 || !slices.Contains(byID["spring-boot"].Families, "backend") ||
		!slices.Equal(byID["spring-boot"].Implies, []string{"spring", "java"}) ||
		!slices.Equal(byID["aws-eks"].Implies, []string{"kubernetes", "aws"}) {
		t.Error("missing registry relationships")
	}
	if got := d.Extract("Spring Boot, EKS"); !slices.Equal(got, []string{"AWS EKS", "Spring Boot"}) {
		t.Errorf("inferred skills leaked into extraction: %v", got)
	}
}

func TestOccurrenceCuesAndListBoundaries(t *testing.T) {
	d := LoadExtraction()
	for text, want := range map[string][]string{
		"SQL, Server administration, GitHub, Copilot Studio":                                                       {"SQL", "GitHub", "Copilot Studio"},
		"CI/CD/PL/SQL, JavaScript/HTML/CSS":                                                                        {"CI/CD", "PL/SQL", "JavaScript", "HTML", "CSS"},
		"Apex court, Python, SQL, cursor position, CAN you help?":                                                  {"Python", "SQL"},
		"Linux, Python, a bonus scheme, backbone of the team, random stimulus, render images, quality beats speed": {"Linux", "Python"},
		"Salesforce, Apex, LWC":                                                                                    {"Salesforce", "Apex", "Lightning Web Components"},
		"Oracle APEX, Blue Prism, AWS Redshift, Tailwind CSS":                                                      {"Oracle APEX", "Blue Prism", "Redshift", "Tailwind CSS"},
		"Azure AKS, Amazon EKS, GKE":                                                                               {"Azure Kubernetes Service", "AWS EKS", "Google Kubernetes Engine"},
		"PySpark, Trino, Presto, ASP.NET, AngularJS":                                                               {"PySpark", "Trino", "Presto", "ASP.NET", "AngularJS"},
		"Scheme programming, Backbone.js, Stimulus.js, Elastic Beats, Render.com":                                  {"Scheme", "Backbone", "Stimulus", "Beats", "Render"},
		"CAN/LIN, UART, SPI, I2C":                                                                                  {"CAN bus", "LIN", "UART", "SPI", "I2C"},
	} {
		slices.Sort(want)
		if got := d.Extract(text); !slices.Equal(got, want) {
			t.Errorf("%q got %q want %q", text, got, want)
		}
	}
}

func TestLiveAuditFixes(t *testing.T) {
	d := LoadExtraction()
	for text, want := range map[string][]string{
		// 1. Web links and emails never emit skills; HTTP/S and HTTPS in lists still count.
		"https://jobs.citi.com/dei":                {},
		"Atlys http://atlys.com/ is changing that": {},
		"OpenAI https://thenewstack.io/how-ray-a-distributed-ai-framework-helps-power-chatgpt/": {},
		"Email no-reply@ashbyhq.com or mailto:jobs@react.dev":                                   {},
		"TCP/IP, DNS, HTTP/S, HTTPS":                                                            {"DNS", "HTTP", "HTTPS", "TCP/IP"},
		// 2. Wrong meanings: GTM, Hong Kong, degree fields, employers, everyday words, acronyms.
		"Work closely with Partner and GTM teams":                                              {},
		"F5 products: LTM, GTM/DNS, ASM, APM":                                                  {"DNS"},
		"GA4, GTM, and Google Tag Manager":                                                     {"Google Analytics", "Google Tag Manager"},
		"Analytics and tag management with GTM":                                                {"Google Tag Manager"},
		"Offices in Singapore, India, and Hong Kong":                                           {},
		"Service meshes such as Istio, Kong, or Linkerd":                                       {"Istio", "Kong", "Linkerd"},
		"Bachelors - Statistics":                                                               {},
		"degree in Mathematics, Statistics or related":                                         {},
		"Bachelor's degree in Data Analytics, Computer Science, Statistics, or related field":  {},
		"strong statistics skills":                                                             {"Statistics"},
		"A high degree of proficiency in Linux administration and Shell scripting (Bash, Awk)": {"AWK", "Bash", "Linux"},
		"Axi is a leading provider of margin and FX":                                           {},
		"Backed by SAIF Partners":                                                              {},
		"One of the most successful VCs in India":                                              {},
		"Cisco 8000 Platform (IOS-XR) and Cisco (IOS, NX-OS)":                                  {"Cisco IOS", "Cisco NX-OS", "Cisco networking"},
		"Device management solutions (MDM) via Intune":                                         {"Microsoft Intune"},
		"Security Service Edge (SSE) and SASE":                                                 {},
		"Programmatic advertising, RTB, DSP/SSP systems":                                       {},
		"While we may challenge you, rest assured, your dedication will be rewarded":           {},
		"Knowing when to zoom out to empower teams and zoom in":                                {},
		"DHCP client/server/relay":                                                             {"DHCP"},
		"SAS, SQL, Crystal Reports":                                                            {"SAS", "SQL"},
		"Just as Ant Financial did for Alibaba":                                                {},
		"DRC/LVS/ANT/ERC/DFM":                                                                  {"DFM", "DRC", "LVS"},
		"Software Builder Tools (SBT) team":                                                    {},
		"Protection relays, Auxiliary relays, Meters, AVR":                                     {},
		"Direct Flash Module (DFM)":                                                            {},
		"Customers including Stripe, Sovrn, Roadie":                                            {},
		"AWS Certified Welding Inspector":                                                      {},
		"Reconfigurable Dataflow Unit":                                                         {},
		"Sales, Technical Pre-Sales, and JPA partners":                                         {},
		// 3. Bare lines, short skill/product lists, everyday-verb exceptions.
		"Flask":                                {"Flask"},
		"Calico":                               {"Calico"},
		"Spark":                                {"Spark"},
		"- Ruby":                               {"Ruby"},
		"- Cypress":                            {"Cypress"},
		"Hive":                                 {"Hive"},
		"Apex":                                 {"Apex"},
		"Snowflake":                            {"Snowflake"},
		"Helm":                                 {"Helm"},
		"dbt":                                  {"dbt"},
		"Airflow":                              {"Airflow"},
		"dbt, Informatica, Matillion":          {"Informatica", "Matillion", "dbt"},
		"Cisco (IOS, NX-OS)":                   {"Cisco NX-OS", "Cisco networking"},
		"Experience with REST interfaces":      {"REST"},
		"Data structure & algorithms":          {"Algorithms", "Data Structures"},
		"Oracle EBS and APEX":                  {"Oracle EBS"},
		"Java21, C++20, DDR7, LPDDR6":          {"C++", "DDR", "Java", "LPDDR"},
		"Familiarity with Apex and Omniscript": {"Apex"},
		"Python, REST, Jenkins":                {"Jenkins", "Python", "REST"},
		"REST, Thrift":                         {"Apache Thrift", "REST"},
		"Time Series Forecasting Models (AR, ARMA, ARIMA, Matrix Profile, Prophet)": {"Prophet", "Time series analysis"},
		"Oracle, MongoDB, Snowflake":                                                        {"MongoDB", "Oracle Database", "Snowflake"},
		"Experience with Helm and Kustomize":                                                {"Helm", "Kustomize"},
		"Knowledge of Jira, Postman, or any bug-tracking tool":                              {"Defect management", "Jira", "Postman"},
		"Snowflake, DBT, and related orchestration tools (e.g., Fivetran, Airflow, GitHub)": {"Airflow", "Fivetran", "GitHub", "Snowflake", "dbt"},
		"SAS, Python, PYspark, Scala and Excel":                                             {"Microsoft Excel", "PySpark", "Python", "SAS", "Scala"},
		"React and Apollo Client":                                                           {"Apollo", "React"},
		"PDN analysis tools like Totem/VoltusXFA/XA":                                        {"XA"},
		"Snowpark, Cortex AI, Cortex Search":                                                {"Snowflake Cortex", "Snowpark"},
		"Prisma Cloud / Cortex Cloud":                                                       {"Cortex"},
		"IBM App Connect Enterprise (ACE / IIB)":                                            {"IBM ACE"},
		"NoC-based interconnects and coherency fabrics in SoCs":                             {"NoC", "SoC"},
		"react to customer feedback and excel in Microsoft cloud":                           {},
		"every story begins with a spark of ambition":                                       {},
		"at the helm of engineering":                                                        {},
		"SKILL":                                                                             {},
		"GCC market experience and NOC/SOC monitoring":                                      {},
		// 4. Versions don't hide a name.
		"JUnit 5":                 {"JUnit"},
		"PCIe Gen5/6/7":           {"PCIe"},
		"Java 21":                 {"Java"},
		"DDR4/5":                  {"DDR"},
		"LPDDR5/6, HBM3, USB 3.0": {"HBM", "LPDDR", "USB"},
		// 5. Compound phrases and generic words.
		"Data structures and algorithms": {"Algorithms", "Data Structures"},
		"DSA":                            {"Data Structures"},
		"Linux administration":           {"Linux"},
		"Red Hat Enterprise Linux and Spring Boot": {"RHEL", "Spring Boot"},
		// 6. Registry audit leftovers: colon certificates, SWIFT banking, Excel verb.
		"Microsoft Certified: Azure Data Engineer Associate":          {"Microsoft Certified Azure Data Engineer"},
		"Microsoft Certified: Power BI Data Analyst Associate":        {"Microsoft Certified Power BI Data Analyst"},
		"Languages: Python, Go":                                       {"Go", "Python"},
		"AWS: VPC, EC2":                                               {"AWS", "Amazon EC2", "VPC"},
		"Experience with SWIFT, SEPA, ISO 8583, ISO 20022 and IBM MQ": {"IBM MQ"},
		"Experience with SWIFT payments processing":                   {},
		"Build iOS payments app in Swift and SwiftUI":                 {"Swift", "SwiftUI", "iOS"},
		"Who will excel in a collaborative environment":               {},
		"Where agents excel and where they fail":                      {},
		"Candidates who thrive and excel when owning hard problems":   {},
		"Excel as a pod lead in distributed systems":                  {"Distributed Systems"},
		"Tools: Word, Excel, when needed":                             {"Microsoft Excel", "Microsoft Word"},
	} {
		slices.Sort(want)
		if got := d.Extract(text); !slices.Equal(got, want) {
			t.Errorf("%q got %q want %q", text, got, want)
		}
	}
}

func TestIndustryMeanings(t *testing.T) {
	d := LoadExtraction()
	for _, tc := range []struct{ name, positive, negative string }{
		{"AWS ECR", "Push Docker images to ECR", "Manage ECO/ECR approvals"},
		{"AWS ECR", "Use ECR for containers", "ECR and engineering change requests"},
		{"CISA", "CISA certification preferred", "Monitor CISA advisories and alerts"},
		{"CISA", "Hold a valid CISA", "Threat intelligence from CISA"},
		{"FishEye", "Atlassian FishEye for code review", "Calibrate a fisheye camera lens"},
		{"FishEye", "Use FishEye and Jira", "Image correction with fisheye optics"},
	} {
		if !slices.Contains(d.Extract(tc.positive), tc.name) || slices.Contains(d.Extract(tc.negative), tc.name) {
			t.Errorf("%s: positive=%v negative=%v", tc.name, d.Extract(tc.positive), d.Extract(tc.negative))
		}
	}
}

func TestLiteralSkillsInsidePhrases(t *testing.T) {
	d := LoadExtraction()
	for text, want := range map[string][]string{
		"system integration testing": {"Integration testing", "System integration"},
		"system integration":         {"System integration"},
		"Lean Six Sigma":             {"Lean", "Six Sigma"},
		"Six Sigma":                  {"Six Sigma"},
		"Android SDKs":               {"Android", "Android SDK"},
		"Linux kernel internals":     {"Linux", "Linux kernel"},
		"embedded kernel drivers":    {"Linux kernel"},
		"build REST APIs":            {"API development", "REST"},
		"API development":            {"API development"},
		"TCP/IP networking":          {"Computer networking", "TCP/IP"},
		"computer networks":          {"Computer networking"},
		"Microsoft SQL Server":       {"SQL Server"},
	} {
		if got := d.Extract(text); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestFillAmbiguousMeanings(t *testing.T) {
	d := LoadExtraction()
	for _, tc := range []struct{ name, yes, no string }{
		{"Project management", "Own project management plans", "Partner closely with the project management team"},
		{"Relational databases", "Tune relational databases", "Work with non-relational databases"},
		{"DRAM", "Tune HBM and DRAM timings", "Our portfolio of DRAM and memory products"},
		{"Business intelligence", "Build BI dashboards", "Send bi-weekly reporting updates"},
		{"Computer networking", "Linux networking and DNS", "Professional networking with people in cloud computing"},
		{"Robotics", "Experience in robotics", "We are a robotics firm"},
		{"Information security", "Experience with InfoSec", "Complete information security awareness training"},
		{"Network security", "Design network security controls", "Schedule a network security guard"},
		{"Payment gateways", "Integrate a payment system", "Receive payment of salaries"},
		{"Technical support", "Provide technical support", "Contact technical support for help"},
		{"Root cause analysis", "Conduct RCA on incidents", "Order RCA cables"},
		{"Product requirements", "Write PRDs", "Deploy to PRD"},
		{"User acceptance testing", "Conduct UAT", "Use the UAT environment"},
		{"User acceptance testing", "Run UAT with customers", "Perform UAT and production patching"},
		{"User acceptance testing", "Lead the UAT phase", "Deploy builds into DEV/UAT/PROD"},
		{"Go-to-market", "Create a GTM strategy", "Go to market to buy supplies"},
		{"CDC", "Streaming CDC ingestion", "Follow CDC guidelines"},
		{"Oracle Database", "Spring, Oracle and JDBC", "Oracle ERP system"},
		{"Azure Data Factory", "Build pipelines with Azure ADF", "Build screens in Oracle ADF"},
		{"Lean", "Lean Six Sigma", "Keep meetings lean"},
		{"Capacitor", "Power capacitors in electrical circuits", "Attend a Capacitor company event"},
	} {
		if !slices.Contains(d.Extract(tc.yes), tc.name) || slices.Contains(d.Extract(tc.no), tc.name) {
			t.Errorf("%s: positive=%q negative=%q", tc.name, d.Extract(tc.yes), d.Extract(tc.no))
		}
	}
}
