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
		"API, cloud, database, storage, full stack, backend, product management":                             {},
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
	if scan.Err() != nil || rows != 120 || total != 166 {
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
