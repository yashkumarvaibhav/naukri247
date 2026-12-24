package extract

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestWorkAfterEmployerReview(t *testing.T) {
	for _, tc := range []struct{ text, skills string }{
		{"We use React and Go", "React|Go"},
		{"For testing, we use Jest and Playwright", "Jest|Playwright"},
		{"We build our services in Java", "Java"},
		{"Experience with health insurance claims data in SQL", "SQL"},
		{"Build reimbursement workflows in Salesforce", "Salesforce"},
		{"The Systems Developer provides L2 technical support and engineering ownership for business-critical automation solutions built using Microsoft Power Platform and RPA technologies", "Power Platform|RPA"},
		{"The Senior Staff Architect provides enterprise-wide architectural, design, and technical leadership for Generative AI and agentic AI solutions across multiple Scrum teams", "Generative AI|AI agents|Scrum"},
		{"AI Skills: You use AI coding assistants (Copilot, Cursor, Claude Code, or similar) every day and review their output critically", "GitHub Copilot|Cursor|Claude Code"},
		{"In this role, we create new models, algorithms and approaches to solve challenging machine learning problems", "Machine Learning"},
		{"Join the Micron HBM team where you will drive verification architecture for next-generation HBM", "HBM"},
		{"Nexus is Corporater's new platform for managing leads, cases, partners and the sales pipeline, built in-house as a custom application on AWS", "AWS"},
		{"If you are passionate about software development, enjoy working in a collaborative environment, and have a strong background in .NET development, then this is the perfect opportunity for you.", ".NET"},
	} {
		for _, prefix := range []string{"", "Required\n", "Responsibilities\n", "Preferred Skills\n"} {
			got := companyLineSkills(prefix + tc.text)
			for _, name := range skillLabels(tc.skills) {
				if !slices.Contains(got, name) {
					t.Errorf("%q lost %s under %q, got %v", tc.text, name, prefix, got)
				}
			}
		}
	}
}

// Negative examples are stored only as independently computed reference
// digests. Positive examples exercise the complete extraction path.
func scoreRepeated(t *testing.T) {
	f, err := os.Open("testdata/repeated.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	var none, keep, missed int
	var hashes []string
	for scan.Scan() {
		var row struct {
			N          int
			Text, Hash string
			Skills     []string
		}
		if err := json.Unmarshal(scan.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Hash != "" {
			none++
			hashes = append(hashes, row.Hash)
			continue
		}
		keep++
		got := companyLineSkills(row.Text)
		for _, name := range row.Skills {
			if !slices.Contains(got, name) {
				missed++
				t.Logf("repeated miss n=%d want=%v got=%v headed=%v", row.N, row.Skills, got, companyLineSkills("Requirements\n"+row.Text))
				break
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("repeated kept=%d/%d negative references=%d", keep-missed, keep, none)
	if keep != 447 || none != 181 || missed != 0 {
		t.Error("repeated review mismatch")
	}
	unique := map[clauseHash]bool{}
	for _, hash := range hashes {
		raw, err := hex.DecodeString(hash)
		if err != nil || len(raw) != len(clauseHash{}) {
			t.Fatalf("invalid reference hash %q", hash)
		}
		key := clauseHash(raw)
		if !ignoredClauses[key] {
			t.Errorf("missing reviewed digest %s", hash)
		}
		unique[key] = true
	}
	if len(unique) != len(ignoredClauses) {
		t.Errorf("loaded %d hashes, expected %d", len(ignoredClauses), len(unique))
	}
	t.Logf("repeated indexed=%d unique=%d", len(hashes), len(unique))
}

func TestReviewedClauseLoader(t *testing.T) {
	const valid = `{"hash":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","employers":["Example"],"first":"one two three four"}`
	if _, err := loadIgnoredClauses([]byte("[" + valid + "]")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"null", "[]", "[{}]", "[" + valid + "," + valid + "]", "[" + valid + "] []",
		"[" + strings.Replace(valid, "0123", "G123", 1) + "]",
		"[" + strings.Replace(valid, "0123", "", 1) + "]",
		"[" + strings.Replace(valid, "Example", " ", 1) + "]",
		"[" + strings.Replace(valid, "Example", `Example","Example`, 1) + "]",
		"[" + strings.Replace(valid, "four", "four five", 1) + "]",
		"[" + strings.Replace(valid, "four", "FOUR", 1) + "]",
		"[" + strings.Replace(valid, "first", "sentence", 1) + "]",
	} {
		if _, err := loadIgnoredClauses([]byte(bad)); err == nil {
			t.Errorf("accepted bad entry %q", bad)
		}
	}
}

func TestReviewedClauseBoundaries(t *testing.T) {
	if got := normalizeClause("  ÉTÉ_ß … 世界  Ａ3 + 42—年! "); got != "été ß 世界 ａ3 42 年" {
		t.Fatalf("normalized %q", got)
	}
	for _, head := range []string{"", "Required", "Responsibilities", "Who can apply", "Preferred Skills"} {
		text := head + "\nPython;  ACCELDATA—FOR...ALL!  ; SQL"
		got := companyLineSkills(text)
		if slices.Contains(got, "Acceldata") || !slices.Contains(got, "Python") || !slices.Contains(got, "SQL") {
			t.Errorf("%s: %v", head, got)
		}
	}
	if !slices.Contains(companyLineSkills("Experience with Acceldata for all deployments"), "Acceldata") {
		t.Error("partial clause matched")
	}
}
