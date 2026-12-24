package extract

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// Score only the target sentence. A previous line can name a skill in
// its own right, so prepending it would contaminate both labels.
func scoreCompanyLines(t *testing.T) {
	f, err := os.Open("testdata/duties-company.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var none, leaks, keep, kept, contextLeaks, contextKept int
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		var row struct {
			N                     int
			Text, Answer, Heading string
			Previous              string `json:"line_before"`
			Skills                []string
		}
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		got := companyLineSkills(row.Text)
		// Also replay the supplied context. Count only newly introduced
		// names on negatives and require every expected name on positives.
		prefix := row.Heading
		if row.Previous != row.Heading {
			prefix += "\n" + row.Previous
		}
		withContext := companyLineSkills(prefix + "\n" + row.Text)
		switch row.Answer {
		case "none":
			none++
			before := companyLineSkills(prefix)
			for _, name := range withContext {
				if !slices.Contains(before, name) {
					contextLeaks++
					t.Logf("company contextual leak n=%d added=%s", row.N, name)
					break
				}
			}
			if len(got) != 0 {
				leaks++
				t.Logf("company leak n=%d got=%v", row.N, got)
			}
		case "keep":
			keep++
			ok, contextOK := true, true
			for _, name := range row.Skills {
				if !slices.Contains(withContext, name) {
					contextOK = false
				}
				if !slices.Contains(got, name) {
					ok = false
				}
			}
			if contextOK {
				contextKept++
			} else {
				t.Logf("company contextual miss n=%d want=%v got=%v", row.N, row.Skills, withContext)
			}
			if ok {
				kept++
			} else {
				t.Logf("company miss n=%d want=%v got=%v", row.N, row.Skills, got)
			}
		default:
			t.Fatalf("bad label n=%d", row.N)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("company none_leaks=%d/%d kept=%d/%d", leaks, none, kept, keep)
	t.Logf("company contextual none_leaks=%d/%d kept=%d/%d", contextLeaks, none, contextKept, keep)
	if none != 50 || keep != 33 || leaks > 4 || kept < 32 || contextLeaks > 4 || contextKept < 32 {
		t.Error("company sample outside targets")
	}
}

func companyLineSkills(text string) []string {
	req, pref, duty, _, _ := skillSplit(text)
	return slices.Concat(req, pref, duty)
}

func TestEmployerProseInEverySection(t *testing.T) {
	// Use actual reviewed employer text across sections. Unseen pitches
	// no longer have a general wording rule, unlike clear notices/perks.
	texts := []string{
		"Our customers use PostgreSQL and Kafka.",
		"AI tools are used in recruiting at Snowflake.",
		"We supply a MacBook and a WiFi allowance.",
		"Our recruiting team will never ask you for money via Microsoft Teams.",
		"WiFi reimbursement and a Linux laptop for every employee.",
		"We may use machine learning tools to screen applications.",
		"Beware of fake recruiters claiming to represent Snowflake.",
	}
	f, err := os.Open("testdata/duties-company.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		var row struct{ Answer, Text string }
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Answer == "none" {
			if !reviewedBoilerplate(row.Text) {
				t.Errorf("unrecognized reviewed text %q", row.Text)
			}
			texts = append(texts, row.Text)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	for _, heading := range []string{"", "Responsibilities", "Qualifications", "Preferred Skills", "Who can apply"} {
		for _, text := range texts {
			req, pref, duty, _, _ := skillSplit(heading + "\nSQL\n" + text + "\nPython")
			got := slices.Concat(req, pref)
			slices.Sort(got)
			if !slices.Equal(got, []string{"Python", "SQL"}) || len(duty) > 2 {
				t.Errorf("%q %q: required=%v preferred=%v duties=%v", heading, text, req, pref, duty)
			}
		}
	}
}

func TestRoleEvidenceBesideEmployerText(t *testing.T) {
	for _, tc := range []struct{ text, skill string }{
		{"Experience with Snowflake.", "Snowflake"},
		{"Our stack is React and PostgreSQL.", "PostgreSQL"},
		{"You will use Docker to deploy services.", "Docker"},
		{"We need someone who can operate Kafka.", "Kafka"},
		{"We are looking for someone with Python experience.", "Python"},
		{"Our team builds services in Go.", "Go"},
		{"Our team uses Kubernetes to deploy services.", "Kubernetes"},
		{"Salesforce integration and maintenance.", "Salesforce"},
		{"Snowflake is required for this role.", "Snowflake"},
		{"Develop recruiting software using Python.", "Python"},
		{"You will use SQL to analyze health insurance claims.", "SQL"},
		{"We need engineers with Python for our hiring process automation product.", "Python"},
		{"At Acme, we are looking for someone with Snowflake experience.", "Snowflake"},
		{"Experience with PostgreSQL backed by Redis.", "Redis"},
	} {
		req, pref, duty, _, _ := skillSplit(tc.text)
		if !slices.Contains(slices.Concat(req, pref, duty), tc.skill) {
			t.Errorf("%s lost %s", tc.text, tc.skill)
		}
	}
}

func TestCandidateHeadings(t *testing.T) {
	for _, h := range []string{"Required", "The experience we need", "What you need to succeed in this role", "What you’ll bring to our team", "What you need to be successful", "What you'll bring to the role"} {
		req, _, _, source, _ := skillSplit("About us\n" + h + "\nPython")
		if source != "rules" || !slices.Equal(req, []string{"Python"}) {
			t.Errorf("%s: %v %s", h, req, source)
		}
	}
	req, pref, _, _, _ := skillSplit("Ideally, you’ll have:\nPython\nRequired\nSQL")
	if !slices.Equal(req, []string{"SQL"}) || !slices.Equal(pref, []string{"Python"}) {
		t.Errorf("required=%v preferred=%v", req, pref)
	}
}
