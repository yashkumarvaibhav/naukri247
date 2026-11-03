package filter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouteClearAndUnclear(t *testing.T) {
	if got := Route(Classify("Pharmacy Intern", "", "")); got != RouteClearDrop {
		t.Fatalf("pharmacy %s", got)
	}
	if got := Route(Classify("Software Engineer", "Engineering", "Build APIs in Go.")); got != RouteSubdomains {
		t.Fatalf("software %s", got)
	}
	if got := Route(Classify("Associate", "", "")); got != RouteDecide {
		t.Fatalf("needs jd %s", got)
	}
	jd := "Build REST APIs in Java. Java services. Spring Boot microservices. PostgreSQL."
	d := Classify("Associate", "", jd)
	if d.Stage != StageJD || !d.Keep {
		t.Fatalf("jd keep %+v", d)
	}
	if got := Route(d); got != RouteDecide {
		t.Fatalf("jd route %s", got)
	}
	drop := Classify("Associate", "", "Map the procurement process for the finance team.")
	if drop.Keep || drop.Stage != StageJD {
		t.Fatalf("jd drop %+v", drop)
	}
	if got := Route(drop); got != RouteDecide {
		t.Fatalf("ambiguous drop %s", got)
	}
}

func TestParseAnswerFixtures(t *testing.T) {
	ok, err := os.ReadFile("testdata/model/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	ans, err := ParseAnswer(string(ok))
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Keep || !sameSet(ans.Subdomains, []string{"backend"}) || !sameSet(ans.Domains, []string{DomainSoftware}) {
		t.Fatalf("%+v", ans)
	}
	fenced, err := os.ReadFile("testdata/model/fenced.txt")
	if err != nil {
		t.Fatal(err)
	}
	ans, err = ParseAnswer(string(fenced))
	if err != nil || ans.Keep {
		t.Fatalf("%v %+v", err, ans)
	}
	bad, err := os.ReadFile("testdata/model/unknown.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseAnswer(string(bad)); err == nil {
		t.Fatal("unknown id accepted")
	}
	if _, err := ParseAnswer(`{"keep":true,"domains":["software_it"],"subdomains":[],"confidence":0.4,"reason":"x"}`); err == nil {
		t.Fatal("empty subdomains accepted")
	}
	if _, err := ParseAnswer(`{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":2,"reason":"x"}`); err == nil {
		t.Fatal("confidence accepted")
	}
}

func TestCombineFallbackAndClearKeep(t *testing.T) {
	rules := Classify("Associate", "", "Map the procurement process.")
	got := Combine(rules, nil, false)
	if got.Keep || !got.Unsure {
		t.Fatalf("fallback %+v", got)
	}
	keep := Classify("Software Engineer", "", "")
	flip := Answer{Keep: false, Confidence: 0.99, Reason: "no"}
	got = Combine(keep, &flip, true)
	if !got.Keep || !sameSet(got.Subdomains, keep.Subdomains) {
		t.Fatalf("clear keep flipped %+v", got)
	}
	tags := Answer{Keep: true, Subdomains: []string{"ai_ml"}, Domains: []string{DomainSoftware}, Confidence: 0.9}
	got = Combine(keep, &tags, true)
	if !got.Keep || !sameSet(got.Subdomains, []string{"ai_ml"}) {
		t.Fatalf("tags %+v", got)
	}
	rescued := Answer{Keep: true, Subdomains: []string{"it_systems"}, Confidence: 0.7, Reason: "systems"}
	got = Combine(rules, &rescued, true)
	if !got.Keep || !sameSet(got.Subdomains, []string{"it_systems"}) || got.Unsure {
		t.Fatalf("rescue %+v", got)
	}
}

func TestPromptHasTaxonomyPrinciplesAndPosting(t *testing.T) {
	req, resp := SectionText("<p>Requirements</p><p>Build Go APIs.</p>")
	system, user := BuildPrompt("Backend Engineer", "Engineering", req, resp)
	for _, s := range AllSubdomains {
		if !strings.Contains(system, s.ID) {
			t.Fatalf("prompt missing %s", s.ID)
		}
	}
	for _, phrase := range []string{"software_it", "hardware_electronics", "Financial Systems", "presales", "service desk", "technical writing", "HVDC", "embedded_firmware"} {
		if !strings.Contains(strings.ToLower(system), strings.ToLower(phrase)) {
			t.Fatalf("principles missing %s", phrase)
		}
	}
	if !strings.Contains(user, "Backend Engineer") || !strings.Contains(user, "Go APIs") {
		t.Fatalf("user %s", user)
	}
	if strings.Contains(system, "underwater_welding") {
		t.Fatal("invented id")
	}
}

func TestSchemaMatchesTaxonomy(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "gpu", "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Domains    []string `json:"domains"`
		Subdomains []string `json:"subdomains"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	if !sameSet(schema.Domains, []string{DomainSoftware, DomainHardware}) {
		t.Fatalf("domains %v", schema.Domains)
	}
	var want []string
	for _, s := range AllSubdomains {
		want = append(want, s.ID)
	}
	if !sameSet(schema.Subdomains, want) {
		t.Fatalf("schema %v catalog %v", schema.Subdomains, want)
	}
}

func TestWrongRunDoesNotScoreAsThisCandidate(t *testing.T) {
	rows := []BenchRow{
		{Index: 1, Title: "Associate", Department: "", Requirements: "Map the procurement process.", WantKeep: true, WantDomains: []string{DomainSoftware}, WantSubs: []string{"it_systems"}},
	}
	prompts := map[int]PromptRef{
		1: {Index: 1, InferenceKey: "abc", ModelVersion: "model@rev+p1+tax", RunID: "run-new"},
	}
	old := []Completion{{
		Index: 1, Parsed: true, InferenceKey: "abc", ModelVersion: "model@rev+p1+tax", RunID: "run-old",
		Answer: Answer{Keep: true, Subdomains: []string{"it_systems"}, Confidence: 0.9},
	}}
	got := ScoreCandidate(rows, prompts, old)
	if got.Covered != 0 || got.ModelPass() || got.Rejected != 1 {
		t.Fatalf("old completion counted: %+v", got)
	}
	partial := []Completion{{
		Index: 1, Parsed: true, InferenceKey: "other", ModelVersion: "model@rev+p1+tax", RunID: "run-new",
		Answer: Answer{Keep: true, Subdomains: []string{"it_systems"}, Confidence: 0.9},
	}}
	got = ScoreCandidate(rows, prompts, partial)
	if got.ModelPass() || got.Covered != 0 {
		t.Fatalf("wrong key counted: %+v", got)
	}
}

func TestScoreUsesModelForUnclearAndRulesForClearDrop(t *testing.T) {
	rows := []BenchRow{
		{Index: 0, Title: "Pharmacy Intern", Department: "Pharmacy", Requirements: "Dispense medication.", WantKeep: false},
		{Index: 1, Title: "Software Engineer", Department: "Engineering", Requirements: "Build services.", WantKeep: true, WantDomains: []string{DomainSoftware}, WantSubs: []string{"backend"}},
		{Index: 2, Title: "Associate", Department: "", Requirements: "Map the procurement process.", WantKeep: true, WantDomains: []string{DomainSoftware}, WantSubs: []string{"it_systems"}},
	}
	// No model: the associate is a rules drop, so recall misses.
	miss := ScoreBench(rows, nil, nil)
	if miss.FN != 1 || miss.TP != 1 {
		t.Fatalf("rules fallback %+v", miss)
	}
	answers := map[int]Answer{
		1: {Keep: true, Subdomains: []string{"backend"}, Confidence: 0.9},
		2: {Keep: true, Subdomains: []string{"it_systems"}, Confidence: 0.8},
	}
	valid := map[int]bool{1: true, 2: true}
	got := ScoreBench(rows, answers, valid)
	if got.TP != 2 || got.FP != 0 || got.FN != 0 || got.SubdomainF1 < 0.99 {
		t.Fatalf("%+v", got)
	}
	// A model drop on the pharmacy title must not create a false keep.
	answers[0] = Answer{Keep: true, Subdomains: []string{"backend"}, Confidence: 0.99}
	valid[0] = true
	got = ScoreBench(rows, answers, valid)
	if got.FP != 0 {
		t.Fatalf("clear drop overridden %+v", got)
	}
}

func TestDescriptionHashMatchesClip(t *testing.T) {
	short := DescriptionHash("hello")
	if len(short) != 32 {
		t.Fatal(len(short))
	}
	long := strings.Repeat("a", 90000)
	if string(DescriptionHash(long)) == string(DescriptionHash(long+"b")) {
		return
	}
	t.Fatal("hash ignored the clip")
}
