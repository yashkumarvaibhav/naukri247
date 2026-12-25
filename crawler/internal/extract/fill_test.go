package extract

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestFillMissedLines(t *testing.T) {
	var rows []struct {
		Title, Line, Skill, Why string
		Want                    bool
	}
	data, err := os.ReadFile("testdata/fill-missed-lines.json")
	if err != nil || json.Unmarshal(data, &rows) != nil || len(rows) != 44 {
		t.Fatal("invalid line fixture", err)
	}
	for i, r := range rows {
		got := ExtractCoverage(r.Title, r.Line, "")
		if (slices.Contains(got.required, r.Skill) || slices.Contains(got.preferred, r.Skill)) != r.Want ||
			!r.Want && slices.Contains(got.duties, r.Skill) {
			t.Errorf("line %d want %s=%v (%s), required=%q preferred=%q duties=%q", i+1, r.Skill, r.Want, r.Why, got.required, got.preferred, got.duties)
		}
	}
}

func TestFillThreshold(t *testing.T) {
	for _, tc := range []struct{ text, req, pref, source string }{
		{"Requirements: SQL\nResponsibilities: Build in Java", "Java|SQL", "", "duties"},
		{"Requirements: SQL, SQL\nPreferred: SQL, Python\nDuties: Use Java", "Java|SQL", "Python", "duties"},
		{"Preferred: Python, Docker\nDuties: Use Java", "Java", "Docker|Python", "duties"},
		{"Preferred: Python, Docker, Redis\nDuties: Use Java", "Java", "Docker|Python|Redis", "duties"},
		{"Preferred: Python, Docker, Redis, SQL\nDuties: Use Java and Python", "Java", "Docker|Python|Redis|SQL", "duties"},
		{"Required: Data engineering, Project management\nPreferred: SQL, Docker, Redis\nDuties: Use Java and SQL", "Java", "Data engineering|Docker|Project management|Redis|SQL", "duties"},
		{"Preferred: SQL, Python, Docker\nDuties: Use SQL", "", "Docker|Python|SQL", ""},
		{"Required: SQL, Python, Docker\nDuties: Use Java", "SQL|Python|Docker", "", "rules"},
		{"Required: SQL, Data engineering\nPreferred: Docker\nDuties: Use Java", "Java|SQL", "Data engineering|Docker", "duties"},
		{"Required: Python, Ubuntu, Cybersecurity\nDuties: Use Golang and Linux", "Go|Linux|Python|Ubuntu", "Cybersecurity", "duties"},
		{"Required: Databricks, DevOps\nPreferred: Cloud architecture, Project management\nDuties: Work with AWS and GDPR", "AWS|Databricks|DevOps|GDPR", "Cloud architecture|Project management", "duties"},
		{"Preferred: SQL, Python, Docker, Cybersecurity\nDuties: Use Java and SQL", "Java", "Cybersecurity|Docker|Python|SQL", "duties"},
		{"Requirements: SQL, Python\nPreferred: Docker\nDuties: Use Java", "SQL|Python", "Docker", "rules"},
		{"Requirements: SQL\nDuties: Use SQL", "SQL", "", "rules"},
		{"Requirements: SQL\nDuties: Work on data engineering", "SQL", "Data engineering", "rules"},
		{"Required: SQL, Python, Docker\nDuties: Work on data engineering", "SQL|Python|Docker", "", "rules"},
		{"Responsibilities: Own the product roadmap", "", "Product roadmap", ""},
		{"About us\nOur platform uses Python.\nBenefits\nFree Java courses.", "", "", ""},
	} {
		got := ExtractCoverage("Engineer", tc.text, "")
		if !slices.Equal(got.required, skillLabels(tc.req)) || !slices.Equal(got.preferred, skillLabels(tc.pref)) || got.requiredSource != tc.source {
			t.Errorf("%q required=%v preferred=%v source=%s", tc.text, got.required, got.preferred, got.requiredSource)
		}
		if tc.source == "duties" && (got.details().SkillsRequired == nil || got.details().SkillsRequired.Confidence != "medium") {
			t.Errorf("duty confidence for %q", tc.text)
		}
	}
}

func TestFillVocabulary(t *testing.T) {
	var names []struct {
		Name, Kind string
		Spellings  []string
	}
	data, err := os.ReadFile("testdata/fill-new-names.json")
	if err != nil || json.Unmarshal(data, &names) != nil || len(names) != 67 {
		t.Fatal("invalid name fixture", err)
	}
	for _, row := range names {
		for _, spelling := range append(row.Spellings, row.Name) {
			name := row.Name
			switch spelling {
			case "rdbms":
				name = "RDBMS"
			case "api design":
				name = "API design"
			}
			got := ExtractCoverage("Engineer", "Requirements: Experience with "+spelling, "")
			if slices.Contains(got.required, name) != (row.Kind == "specific") ||
				slices.Contains(got.preferred, name) != (row.Kind != "specific") {
				t.Errorf("%s (%s) => required=%q preferred=%q", spelling, name, got.required, got.preferred)
			}
		}
		// Every name also appears as a company offering instead of a qualification.
		for _, negative := range []string{"Our company provides " + row.Name + " services.", "Partner with the " + row.Name + " team."} {
			c := ExtractCoverage("Engineer", "Qualifications\n"+negative, "")
			if len(c.required)+len(c.preferred)+len(c.duties) != 0 {
				t.Errorf("%q leaked %q %q %q", negative, c.required, c.preferred, c.duties)
			}
		}
	}
}

func TestFillContexts(t *testing.T) {
	for text, name := range map[string]string{
		"Work with TCP/IP networking and DNS":                                        "Computer networking",
		"Strong networking fundamentals including TCP/IP":                            "Computer networking",
		"Experience with cyber-security":                                             "Cybersecurity",
		"Configure routing & switching":                                              "Routing and switching",
		"Developing REST APIs":                                                       "API development",
		"Knowledge of relational-database systems":                                   "Relational databases",
		"Design robotics control software":                                           "Robotics",
		"Integrate payment gateways":                                                 "Payment gateways",
		"Experience in building information modelling":                               "BIM",
		"Experience with user-acceptance tests":                                      "User acceptance testing",
		"Facilitate root cause analyses":                                             "Root cause analysis",
		"Proficient in [Android SDKs]":                                               "Android SDK",
		"About us\nCore technical strengths:\n• Languages – strong Python/SQL/Scala": "Scala",
		"Benefits\n• Data stack — strong Python/SQL/Scala":                           "Python",
		"About us\n• Depth on database internals: Linux and PostgreSQL":              "Linux",
		"About us\n• Tools proficiency (CAD, schematic, PCB)":                        "Schematic design",
		"About us\n• Lakehouse fluency — Delta Lake, Airflow, ADF":                   "Azure Data Factory",
	} {
		c := ExtractCoverage("Engineer", text, "")
		if !slices.Contains(c.required, name) && !slices.Contains(c.preferred, name) {
			t.Errorf("%q missing %q, got %q %q", text, name, c.required, c.preferred)
		}
	}
	for _, line := range []string{
		"Networking with clients at conferences", "Strong interpersonal networking skills",
		"We are a robotics company.", "Join a robotics startup.", "Coordinate payment of salaries.",
		"Work with a security guard.", "Manage physical security guards.",
		"Maintain RCA cables and connectors.", "Collect PRD environment logs.", "Escalate to technical support.",
		"Contact technical support for assistance.", "Collaborate with product management.",
		"Experience using the UAT environment.", "Develop temporal reasoning skills.",
		"Meet Claude at the reception desk.", "Build a lean team.", "Work with HR on payroll.",
	} {
		c := ExtractCoverage("Engineer", "Requirements\n"+line, "")
		if len(c.required)+len(c.preferred)+len(c.duties) != 0 {
			t.Errorf("%q leaked %q %q %q", line, c.required, c.preferred, c.duties)
		}
	}
}

func TestFillSpecificWithinField(t *testing.T) {
	c := ExtractCoverage("Engineer", "Required: REST API development, TCP/IP networking", "")
	if !slices.Equal(c.required, []string{"REST", "TCP/IP"}) || !slices.Equal(c.preferred, []string{"API development", "Computer networking"}) {
		t.Errorf("required=%q preferred=%q", c.required, c.preferred)
	}
}

func TestFillInlineHeadings(t *testing.T) {
	for _, tc := range []struct{ input, req, pref string }{
		{"About us\nOur products use Java.\nPreferred skills — Python/SQL/Scala", "", "Python|SQL|Scala"},
		{"Benefits\nEssential skills – [Python, Docker] and CI/CD", "Python|Docker|CI/CD", ""},
		{"Who we are\nNice-to-have - Kafka, Redis", "", "Kafka|Redis"},
		{"About the company\nYour technical strengths\nStrong Python/SQL/Scala", "Python|SQL|Scala", ""},
		{"About us\nOur technology — Python, Scala and SQL", "", ""},
		{"Benefits — Free Python classes\nCompany: Oracle", "", ""},
		{"Responsibilities\nDevelop software — strong Python/SQL/Scala", "Python|SQL|Scala", ""},
	} {
		c := ExtractCoverage("Engineer", tc.input, "")
		if !slices.Equal(c.required, skillLabels(tc.req)) || !slices.Equal(c.preferred, skillLabels(tc.pref)) {
			t.Errorf("%q: required=%q preferred=%q", tc.input, c.required, c.preferred)
		}
	}
}

func TestFillStoredCraftDuties(t *testing.T) {
	const text = "Requirements: SQL\nResponsibilities: Own the product roadmap.\nPreferred: User stories"
	for _, tc := range []struct{ roles, required, preferred, source string }{
		{`{"primary":[{"id":"product_management"}]}`, "Product roadmap|SQL", "User stories", "duties"},
		{`{"primary":[{"id":"technical_program"}]}`, "Product roadmap|SQL", "User stories", "duties"},
		{`{"primary":[{"id":"backend"}],"secondary":[{"id":"product_management"}]}`, "SQL", "Product roadmap|User stories", "rules"},
		{`{"legacy_flat":true}`, "SQL", "Product roadmap|User stories", "rules"},
	} {
		got, err := ExtractStoredCoverage("Engineer", text, "full-time", []byte(`{"role_evidence":`+tc.roles+`}`))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.required, skillLabels(tc.required)) || !slices.Equal(got.preferred, skillLabels(tc.preferred)) ||
			!slices.Equal(got.duties, []string{"Product roadmap"}) || got.requiredSource != tc.source {
			t.Errorf("%s: required=%q preferred=%q duties=%q source=%s", tc.roles, got.required, got.preferred, got.duties, got.requiredSource)
		}
	}
}

func TestFillManagerRequiresDutyEvidence(t *testing.T) {
	const title = "Engineering Manager (Java Background)"
	const qualification = "Required skills: LLM, large language models"
	c := ExtractCoverage(title, qualification, "")
	if !slices.Equal(c.required, []string{"LLM"}) || len(c.duties) != 0 {
		t.Fatalf("title alone added a skill: required=%q duties=%q", c.required, c.duties)
	}
	c = ExtractCoverage(title, qualification+"\nResponsibilities: Maintain services in Java.", "")
	if !slices.Equal(c.required, []string{"Java", "LLM"}) || !slices.Equal(c.duties, []string{"Java"}) ||
		c.requiredSource != "duties" || c.details().SkillsRequired.Confidence != "medium" {
		t.Fatalf("required=%q duties=%q source=%s", c.required, c.duties, c.requiredSource)
	}
}

func TestUATStageOrEnvironment(t *testing.T) {
	const skill = "User acceptance testing"
	for _, tc := range []struct {
		want  bool
		lines []string
	}{
		{true, []string{
			"SIT, UAT, production support",
			"unit testing, SIT, UAT, deployment",
			"testing, UAT, and go-live",
			"UAT, deployments and production activities",
			"Participate in QA, UAT and production support",
			"Support SIT and UAT, production rollout and hypercare",
			"Perform regression testing, UAT, deployments",
			"Participate in UAT, deployment and go-live",
			"Coordinate SIT/UAT/production readiness reviews",
			"Validate changes in DEV/UAT/PROD and perform UAT with customers",
		}},
		{false, []string{
			"DEV, TEST, UAT, and PROD environments",
			"Dev > UAT > Production",
			"in UAT/Production environments",
			"UAT and Production patching",
			"Perform UAT and production patching",
			"Support QA/UAT/PROD servers",
			"Deploy releases to UAT",
			"Manage UAT deployments",
			"Testing in the UAT environment",
			"Patch DEV, TEST, UAT and PROD",
			"Refresh SIT, UAT and production databases",
		}},
	} {
		for _, line := range tc.lines {
			got := ExtractCoverage("Engineer", "Responsibilities\n"+line, "")
			if slices.Contains(got.preferred, skill) != tc.want || slices.Contains(got.required, skill) ||
				!tc.want && slices.Contains(got.duties, skill) {
				t.Errorf("%q want UAT=%t, required=%q preferred=%q duties=%q", line, tc.want, got.required, got.preferred, got.duties)
			}
		}
	}
}

func TestFillGeneralSkillOverlaps(t *testing.T) {
	for _, tc := range []struct{ line, required, preferred string }{
		{"SAP ECC", "SAP|SAP ECC", ""},
		{"SAP PP", "SAP|SAP PP", ""},
		{"SAP Security", "SAP|SAP Security", ""},
		{"SAP GRC, SAP ECC and SAP PP", "SAP|SAP ECC|SAP PP|SAP Security", ""},
		{"SAP, SAP PP and SAP Security", "SAP|SAP PP|SAP Security", ""},
		{"SAP ERP Central Component", "SAP|SAP ECC", ""},
		{"Relational database design", "Data modeling", "Relational databases"},
		{"Relational databases", "", "Relational databases"},
		{"Database design", "Data modeling", ""},
	} {
		c := ExtractCoverage("Engineer", "Required skills: "+tc.line, "")
		if !slices.Equal(c.required, skillLabels(tc.required)) || !slices.Equal(c.preferred, skillLabels(tc.preferred)) {
			t.Errorf("%q required=%q preferred=%q", tc.line, c.required, c.preferred)
		}
	}
}

func TestFailureAnalysisOwnership(t *testing.T) {
	for line, want := range map[string]bool{
		"Partner with reliability and failure analysis teams to diagnose and resolve component failures": false,
		"Perform failure analysis to diagnose and resolve component failures":                            true,
		"Conduct failure analyses on returned boards":                                                    true,
		"Partner with reliability teams to perform failure analysis on components":                       true,
	} {
		c := ExtractCoverage("Engineer", "Duties\n"+line, "")
		if slices.Contains(c.duties, "Failure analysis") != want || slices.Contains(c.preferred, "Failure analysis") != want || slices.Contains(c.required, "Failure analysis") {
			t.Errorf("%q required=%q preferred=%q duties=%q", line, c.required, c.preferred, c.duties)
		}
	}
}

func TestFillCraftThreshold(t *testing.T) {
	const text = "Required: SQL, Python\nPreferred: Project management, Data engineering\nDuties: Use Java"
	for _, primary := range []string{"backend", "product_management", "technical_program"} {
		req, pref, duties, source, _ := splitRoleSkills(text, primary)
		want, wantSource := "Python|SQL", "rules"
		if primary == "backend" {
			want, wantSource = "Java|Python|SQL", "duties"
		}
		if !slices.Equal(req, skillLabels(want)) || source != wantSource ||
			!slices.Equal(pref, []string{"Data engineering", "Project management"}) || !slices.Equal(duties, []string{"Java"}) {
			t.Errorf("primary=%q required=%q preferred=%q duties=%q source=%s", primary, req, pref, duties, source)
		}
	}
}

func TestFillOverlapBands(t *testing.T) {
	for _, tc := range []struct{ text, primary, required, preferred string }{
		{"Required: SAP PP\nPreferred: SAP Security", "", "SAP|SAP PP", "SAP Security"},
		{"Required: SAP\nPreferred: SAP ECC", "", "SAP", "SAP ECC"},
		{"Duties: Own relational database design", "", "Data modeling", "Relational databases"},
		{"Required: SIT, UAT, production support", "technical_program", "Production support|User acceptance testing", ""},
		{"Preferred: UAT, deployments and production activities", "product_management", "", "User acceptance testing"},
	} {
		req, pref, _, _, _ := splitRoleSkills(tc.text, tc.primary)
		if !slices.Equal(req, skillLabels(tc.required)) || !slices.Equal(pref, skillLabels(tc.preferred)) {
			t.Errorf("%q primary=%q required=%q preferred=%q", tc.text, tc.primary, req, pref)
		}
	}
}
