package extract

import (
	"bufio"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

type testSkillFact struct {
	Value      []string `json:"value"`
	Source     string   `json:"source"`
	Confidence string   `json:"confidence"`
}

type testDetails struct {
	SkillsRequired  *testSkillFact `json:"skills_required"`
	SkillsPreferred *testSkillFact `json:"skills_preferred"`
	SkillsDuties    *testSkillFact `json:"skills_duties"`
}

func parseTestDetails(t *testing.T, raw []byte) testDetails {
	t.Helper()
	var d testDetails
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("unmarshal details: %v", err)
	}
	return d
}

func TestSkillsFromDutiesPostings(t *testing.T) {
	if Version != 10 {
		t.Fatalf("extract.Version = %d, want 10", Version)
	}

	t.Run("unknown_headings", func(t *testing.T) {
		text := `What you need to bring
- Golang, PostgreSQL, and Docker
Must-have skills
- Kubernetes
Required skills & qualifications
- 3+ years of experience with Terraform
Knowledge and skills
- Linux and Git`
		d := parseTestDetails(t, Run(Input{Title: "Backend Engineer", Text: text}).DetailsJSON)
		want := []string{"Docker", "Git", "Go", "Kubernetes", "Linux", "PostgreSQL", "Terraform"}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, want) ||
			d.SkillsRequired.Source != "rules" || d.SkillsRequired.Confidence != "high" {
			t.Fatalf("required = %+v, want %v rules/high", d.SkillsRequired, want)
		}
		if d.SkillsDuties != nil {
			t.Fatalf("unexpected skills_duties = %+v", d.SkillsDuties)
		}
	})

	t.Run("requirement_and_preferred_lines_under_duties", func(t *testing.T) {
		text := `Key Responsibilities
- Experience in Apache Kafka and Redis.
- Strong expertise in Python.
- Good understanding of Microservices.
- Must know SQL.
- Proficient in TypeScript.
- Familiarity with Docker is a plus.
- Ideally, you have experience with GraphQL.
- Nice to have: Helm.`
		d := parseTestDetails(t, Run(Input{Title: "Platform Engineer", Text: text}).DetailsJSON)
		wantReq := []string{"Kafka", "Microservices", "Python", "Redis", "SQL", "TypeScript"}
		wantPref := []string{"Docker", "GraphQL", "Helm"}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, wantReq) ||
			d.SkillsRequired.Source != "rules" || d.SkillsRequired.Confidence != "high" {
			t.Fatalf("required = %+v, want %v rules/high", d.SkillsRequired, wantReq)
		}
		if d.SkillsPreferred == nil || !slices.Equal(d.SkillsPreferred.Value, wantPref) {
			t.Fatalf("preferred = %+v, want %v", d.SkillsPreferred, wantPref)
		}
	})

	t.Run("pure_duties_promote_to_required_with_medium_duties", func(t *testing.T) {
		text := `Key Responsibilities
- Design APIs with Golang and gRPC.
- Administer Intune and Azure AD.
- Build data pipelines on Databricks.`
		d := parseTestDetails(t, Run(Input{Title: "Systems Engineer", Text: text}).DetailsJSON)
		want := []string{"Data pipelines", "Databricks", "Go", "Microsoft Entra ID", "Microsoft Intune", "gRPC"}
		if d.SkillsDuties == nil || !slices.Equal(d.SkillsDuties.Value, append([]string{"API design"}, want...)) {
			t.Fatalf("duties = %+v, want %v", d.SkillsDuties, want)
		}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, want) ||
			d.SkillsRequired.Source != "duties" || d.SkillsRequired.Confidence != "medium" {
			t.Fatalf("required = %+v, want %v duties/medium", d.SkillsRequired, want)
		}
	})

	t.Run("duties_capped_at_40", func(t *testing.T) {
		text := `What you'll do
- Operate Python, Go, Java, Rust, TypeScript, JavaScript, C++, C#, Ruby, Kotlin.
- Maintain PostgreSQL, MySQL, MongoDB, Redis, Cassandra, DynamoDB, Elasticsearch, Snowflake, BigQuery, Redshift.
- Run Docker, Kubernetes, Terraform, Ansible, Helm, Jenkins, GitLab, GitHub, Prometheus, Grafana.
- Support Kafka, RabbitMQ, Airflow, Spark, Flink, dbt, Databricks, Looker, Tableau, Power BI.
- Integrate React, Next.js, Angular, Vue, Django, FastAPI, Flask, Spring Boot, GraphQL, gRPC.`
		d := parseTestDetails(t, Run(Input{Title: "Staff Engineer", Text: text}).DetailsJSON)
		if d.SkillsDuties == nil || len(d.SkillsDuties.Value) != 40 {
			t.Fatalf("duties len = %v, want 40", d.SkillsDuties)
		}
		if d.SkillsRequired == nil || len(d.SkillsRequired.Value) != 40 ||
			d.SkillsRequired.Source != "duties" || d.SkillsRequired.Confidence != "medium" {
			t.Fatalf("required = %+v, want 40 duties/medium", d.SkillsRequired)
		}
	})

	t.Run("company_text_links_fraud_other_team_and_degrees_excluded", func(t *testing.T) {
		text := `About Acme
Acme uses Redis, Snowflake, and Kubernetes to power global logistics.

Benefits
Free GitHub Copilot and AWS certifications for all employees.

Your Privacy
Read our applicant privacy policy at https://acme.example.com/privacy.

Recruitment Scams: How to Protect Yourself
Acme does not send job offers from free email services. See https://careers.acme.example.com.

Equal Employment Opportunity
Acme is an equal opportunity employer and welcomes all applicants.

Cross-Functional Collaboration
Partner with ABAP, SAP, and Salesforce teams to align technical designs.

Qualifications
Bachelor's degree in Computer Science, Statistics, or Machine Learning.

Key Responsibilities
- Build REST APIs with Python.`
		d := parseTestDetails(t, Run(Input{Title: "Backend Developer", Text: text}).DetailsJSON)
		want := []string{"Python", "REST"}
		if d.SkillsDuties == nil || !slices.Equal(d.SkillsDuties.Value, []string{"API development", "Python", "REST"}) {
			t.Fatalf("duties = %+v, want %v", d.SkillsDuties, want)
		}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, want) ||
			d.SkillsRequired.Source != "duties" || d.SkillsRequired.Confidence != "medium" {
			t.Fatalf("required = %+v, want %v duties/medium", d.SkillsRequired, want)
		}
		if d.SkillsPreferred == nil || !slices.Equal(d.SkillsPreferred.Value, []string{"API development"}) {
			t.Fatalf("preferred = %+v", d.SkillsPreferred)
		}
	})

	t.Run("preferred_headings", func(t *testing.T) {
		text := `Requirements
- Experience in Java.

Preferred Qualifications / Experience
- Kafka and Docker.

How to stand out from the crowd
- Kubernetes and Terraform.`
		d := parseTestDetails(t, Run(Input{Title: "Software Engineer", Text: text}).DetailsJSON)
		wantReq := []string{"Java"}
		wantPref := []string{"Docker", "Kafka", "Kubernetes", "Terraform"}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, wantReq) ||
			d.SkillsRequired.Source != "rules" || d.SkillsRequired.Confidence != "high" {
			t.Fatalf("required = %+v, want %v rules/high", d.SkillsRequired, wantReq)
		}
		if d.SkillsPreferred == nil || !slices.Equal(d.SkillsPreferred.Value, wantPref) {
			t.Fatalf("preferred = %+v, want %v", d.SkillsPreferred, wantPref)
		}
	})

	t.Run("three_direct_skills_keep_duties_separate", func(t *testing.T) {
		text := `What you'll do
- Design APIs with Golang and gRPC.
- Administer Intune.

Required skills & qualifications
- Python and SQL.
Preferred: Docker.`
		d := parseTestDetails(t, Run(Input{Title: "Software Engineer", Text: text}).DetailsJSON)
		wantReq := []string{"Python", "SQL"}
		wantDuties := []string{"API design", "Go", "Microsoft Intune", "gRPC"}
		if d.SkillsRequired == nil || !slices.Equal(d.SkillsRequired.Value, wantReq) ||
			d.SkillsRequired.Source != "rules" || d.SkillsRequired.Confidence != "high" {
			t.Fatalf("required = %+v, want %v rules/high", d.SkillsRequired, wantReq)
		}
		if d.SkillsDuties == nil || !slices.Equal(d.SkillsDuties.Value, wantDuties) {
			t.Fatalf("duties = %+v, want %v", d.SkillsDuties, wantDuties)
		}
	})
}

func TestSkillExpansionDoesNotChangeJDClassifierOrExperience(t *testing.T) {
	base := `Responsibilities
Build reliable services with Go.
Requirements
3-5 years of experience.`
	expanded := `What you need to bring
- Python, PostgreSQL, Docker
Responsibilities
Build reliable services with Go, Kafka, and Kubernetes.
Preferred Qualifications / Experience
- Terraform
How to stand out from the crowd
- GraphQL
Requirements
3-5 years of experience.`

	baseSplit := jd.Split(base)
	expSplit := jd.Split(expanded)
	if baseSplit.Requirements != "3-5 years of experience." || expSplit.Requirements != "3-5 years of experience." {
		t.Fatalf("jd.Split requirements changed: base=%q expanded=%q", baseSplit.Requirements, expSplit.Requirements)
	}
	if expSplit.Preferred != "" || !strings.Contains(expSplit.Other, "What you need to bring") ||
		!strings.Contains(expSplit.Responsibilities, "How to stand out from the crowd") {
		t.Fatalf("jd.Split changed for new headings: %+v", expSplit)
	}

	bCov := ExtractCoverage("Senior Software Engineer", base, "full-time")
	eCov := ExtractCoverage("Senior Software Engineer", expanded, "full-time")
	if bCov.Exp.Min != eCov.Exp.Min || bCov.Exp.Max != eCov.Exp.Max || bCov.Exp.Known != eCov.Exp.Known ||
		bCov.Fresher != eCov.Fresher || bCov.Seniority != eCov.Seniority ||
		bCov.SeniorityConfidence != eCov.SeniorityConfidence ||
		!EqualSuggestions(bCov.Suggested, eCov.Suggested) {
		t.Fatalf("experience/fresher/seniority/suggested changed: base=%+v expanded=%+v", bCov, eCov)
	}

	bClass := filter.Classify("Engineer", "", base)
	eClass := filter.Classify("Engineer", "", `What you need to bring
- 3-5 years of experience.`)
	if !bClass.Keep || !bClass.Weak || !reflect.DeepEqual(bClass, eClass) {
		t.Fatalf("unexpected classifier behavior: base=%+v newHeadingOnly=%+v", bClass, eClass)
	}
}

func scoreDutiesDev(t *testing.T) {
	f, err := os.Open("testdata/duties-dev.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var total, right, noneWithSkills int
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		var c struct {
			N          int      `json:"n"`
			Title      string   `json:"title"`
			Heading    string   `json:"heading"`
			LineBefore string   `json:"line_before"`
			Text       string   `json:"text"`
			Skills     []string `json:"skills"`
			Answer     []string `json:"answer"`
		}
		if err := json.Unmarshal(scan.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		total++
		text := c.Text
		if c.Heading != "" {
			text = c.Heading + "\n" + c.Text
		}
		r := Run(Input{Title: c.Title, Text: text})
		// Compare the complete non-skill coverage with the original shared
		// section path on every dev example, including fresher provenance.
		want, cohort := extractExperience(c.Title, text, r.JobType, "", jd.Split(text))
		want.Suggested = globalSuggestion(cohort)
		got := r.Coverage
		got.required, got.preferred, got.duties, got.skillYears, got.requiredSource = nil, nil, nil, nil, ""
		if !reflect.DeepEqual(got, want) {
			t.Errorf("dev n=%d non-skill coverage changed: got %+v want %+v", c.N, got, want)
		}
		d := parseTestDetails(t, r.DetailsJSON)

		gotKind := "none"
		var gotSkills []string
		var allExtracted []string
		if d.SkillsRequired != nil {
			allExtracted = append(allExtracted, d.SkillsRequired.Value...)
		}
		if d.SkillsPreferred != nil {
			allExtracted = append(allExtracted, d.SkillsPreferred.Value...)
		}
		if d.SkillsDuties != nil {
			allExtracted = append(allExtracted, d.SkillsDuties.Value...)
		}

		switch {
		case d.SkillsRequired != nil && d.SkillsRequired.Source == "rules":
			gotKind = "required"
			gotSkills = d.SkillsRequired.Value
		case d.SkillsPreferred != nil && len(d.SkillsPreferred.Value) > 0:
			gotKind = "preferred"
			gotSkills = d.SkillsPreferred.Value
		case d.SkillsDuties != nil && len(d.SkillsDuties.Value) > 0:
			gotKind = "duty"
			gotSkills = d.SkillsDuties.Value
		case d.SkillsRequired != nil && d.SkillsRequired.Source == "duties":
			gotKind = "duty"
			gotSkills = d.SkillsRequired.Value
		}

		if len(c.Answer) == 1 && c.Answer[0] == "none" {
			if len(allExtracted) == 0 {
				right++
			} else {
				noneWithSkills++
				t.Logf("none_hit n=%d skills=%v heading=%q text=%q", c.N, allExtracted, c.Heading, c.Text)
			}
			continue
		}

		hasAllSkills := true
		for _, want := range c.Skills {
			if !slices.Contains(gotSkills, want) {
				hasAllSkills = false
				break
			}
		}
		if slices.Contains(c.Answer, gotKind) && hasAllSkills {
			right++
		} else {
			t.Logf("miss n=%d want=%v got_kind=%s want_skills=%v got_skills=%v heading=%q text=%q",
				c.N, c.Answer, gotKind, c.Skills, gotSkills, c.Heading, c.Text)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if total != 80 {
		t.Fatalf("duties-dev total = %d, want 80", total)
	}
	t.Logf("duties_dev total=%d right=%d (%.1f%%) none_with_skills=%d",
		total, right, 100*float64(right)/float64(total), noneWithSkills)
	if right*100 < 85*total || noneWithSkills > 2 {
		t.Errorf("duties_dev below target: right=%d/%d none_with_skills=%d", right, total, noneWithSkills)
	}
}

// Compare all three lists so a duty fallback cannot mask a demotion.
func TestSkillSectionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, text, required, preferred, duties string
	}{
		{"mixed SQL", "Requirements\nSolid SQL skills; PostgreSQL preferred.\nPython",
			"SQL|Python", "PostgreSQL", ""},
		{"mixed certifications", "Requirements\nCCNA required; CCNP preferred\nLinux",
			"CCNA|Linux", "CCNP", ""},
		{"optional sentence", "Requirements\nExperience with Kafka is preferred.\nRedis\nDocker is a strong plus.\nSQL",
			"Redis|SQL", "Kafka|Docker", ""},
		{"also have", "Qualifications\nYou must also have Python skills.\nSQL",
			"Python|SQL", "", ""},
		{"real preferred", "Required skills: Java\nStrongly Preferred Skills\nKafka",
			"Java", "Kafka", ""},
		{"approximation", "Requirements\nAbout 3 years of experience with Python\nSQL",
			"Python|SQL", "", ""},
		{"values as data", "Required skills\nValidate JSON values\nPostgreSQL",
			"JSON|PostgreSQL", "", ""},
		{"legacy heading", "Experience with SQL\nMust-haves\nPython and Docker",
			"SQL|Python|Docker", "", ""},
		{"legacy preferred", "What we would love\nRedis", "", "Redis", ""},
		{"after company", "About Adobe\nOur teams use Photoshop and Illustrator.\nWhat we are looking for in you\nSQL",
			"SQL", "", ""},
		{"after benefits", "What we offer\nFree AWS training\nWhat you’ll bring to the table\nJava",
			"Java", "", ""},
		{"after pitch", "About us\nWe use Salesforce.\nYou are likely to succeed if you\nKnow Python",
			"Python", "", ""},
		{"unknown boundary", "What we offer\nFree AWS exams\nYour first assignment:\nBuild services with Python.\nExperience with Redis.",
			"Redis|Python", "", "Python"},
		{"postfix requirement", "About us\nOur products use Python.\nSQL is required.\nMaintain Linux systems.",
			"SQL|Linux", "", "Linux"},
		{"unheaded restart", "About us\nWe have experience with AWS.\nStrong knowledge of SQL\nDesign dashboards in Tableau.",
			"SQL|Tableau", "", "Tableau"},
		{"certificate", "Qualifications\nMicrosoft Certified: Azure Data Engineer Associate",
			"Microsoft Certified Azure Data Engineer", "", ""},
		{"other team", "Requirements\nPartner with DevOps teams to deploy Python services.",
			"Python", "", ""},
		{"work management", "Qualifications\nComfortable working with Jira and Confluence for work management and team coordination.",
			"Jira|Confluence", "", ""},
		{"collaboration tool", "Experience working with Microsoft Teams and Jira.",
			"Teams|Jira", "", ""},
		{"inline punctuation", "Skills: C++", "C++", "", ""},
		{"company training", "Benefits\nYou will receive AWS training.\nOur team uses Java.\nMust know Docker.",
			"Docker", "", ""},
		{"privacy as work", "Requirements\nExperience with SQL for data privacy.\nPython",
			"SQL|Python", "", ""},
		{"agile teams", "Responsibilities\nExperience working with Kafka and Spark in agile teams",
			"Agile|Kafka|Spark", "", ""},
		{"product catalog", "Requirements\nSQL\nOur platform integrates with Jira, Confluence, Kafka, Spark, Redis, Docker and Kubernetes.\nOur products\nPython, PostgreSQL, Azure, AWS\nResponsibilities\nMaintain Linux servers.",
			"SQL|Linux", "", "Linux"},
		{"company subheading", "About us\nOur technology:\nJava, Azure, AWS\nOur customers use Python.\nRequirements: SQL",
			"SQL", "", ""},
		{"benefit and warning", "Responsibilities\nWe offer free AWS training.\nBeware of recruitment fraud via Teams.\nBuild with Python.",
			"Python", "", "Python"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, pref, duties, source, _ := skillSplit(tc.text)
			if !slices.Equal(req, skillLabels(tc.required)) || !slices.Equal(pref, skillLabels(tc.preferred)) ||
				!slices.Equal(duties, skillLabels(tc.duties)) {
				t.Errorf("required=%v (%s) preferred=%v duties=%v, want %q / %q / %q",
					req, source, pref, duties, tc.required, tc.preferred, tc.duties)
			}
		})
	}
}

func TestLongSkillListsNeedRoleEvidence(t *testing.T) {
	const stack = "Python, Java, Kotlin, TypeScript, JavaScript, C++, C#, Scala, PHP, Perl, " +
		"PostgreSQL, MySQL, MongoDB, Redis, Cassandra, DynamoDB, Elasticsearch, Snowflake, BigQuery, Redshift, " +
		"Docker, Kubernetes, Terraform, Ansible, Helm, Jenkins, GitLab, GitHub, Prometheus, Grafana, " +
		"Kafka, RabbitMQ, Airflow, Spark, Flink, dbt, Databricks, Looker, Tableau, Power BI, " +
		"React, Next.js, Angular, Vue, Django, FastAPI, Flask, Spring Boot, GraphQL, gRPC, " +
		"Jira, Confluence, Azure, AWS, GCP, SQL, Linux, Bash, PowerShell, Hadoop, Maven, Gradle"
	for _, prefix := range []string{"Our platform supports ", "We offer training in ", "Our customers use "} {
		req, pref, duties, _, _ := skillSplit("Requirements\nJSON\n" + prefix + stack)
		if !slices.Equal(req, []string{"JSON"}) || len(pref)+len(duties) != 0 {
			t.Errorf("%s leaked required=%v preferred=%v duties=%v", prefix, req, pref, duties)
		}
	}
	// The first unlabelled duty precedes the labelled block and must
	// survive the cap even when later lines contain dozens of skills.
	_, _, first, _, _ := skillSplit("Validate JSON values.\nResponsibilities\nOperate " + stack)
	if len(first) != maxDutySkills || !slices.Contains(first, "JSON") {
		t.Errorf("duty cap lost posting order: %v", first)
	}
	req, _, duties, source, _ := skillSplit("Experience with " + stack)
	if len(req) < 55 || len(duties) != 0 || source != "rules" {
		t.Errorf("explicit list truncated or demoted: %v (%s)", req, source)
	}
}
