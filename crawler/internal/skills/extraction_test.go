package skills

import (
	"slices"
	"testing"
)

func TestClassifierCatalogFrozen(t *testing.T) {
	d := Load()
	if n := len(d.Skills()); n != 161 {
		t.Fatalf("classifier dictionary changed: %d skills", n)
	}
	got := map[string]bool{}
	for _, name := range d.Extract("Proficient in Go, Java, and Python.") {
		got[name] = true
	}
	for _, want := range []string{"Go", "Java", "Python"} {
		if !got[want] {
			t.Fatalf("missing %s in %v", want, got)
		}
	}
	if names := d.Extract("we will go to the office"); len(names) != 0 {
		t.Fatalf("classifier go %v", names)
	}
}

func TestExtractionVocabulary(t *testing.T) {
	d := LoadExtraction()
	n := len(d.Skills())
	t.Logf("extraction_skills=%d classifier_skills=%d", n, len(Load().Skills()))
	t.Run("dev", func(t *testing.T) { scoreDev(t, d) })
	if n != len(d.cat) || n == 0 {
		t.Fatalf("extraction skills = %d, want unique names", n)
	}
	if len(Load().Skills()) != 161 {
		t.Fatal("extraction load changed the classifier dictionary")
	}
	families := map[string]int{}
	for _, s := range d.Skills() {
		families[s.Category]++
	}
	for _, family := range []string{"software", "data", "cloud", "tools", "chips_electronics", "certification"} {
		if families[family] < 40 {
			t.Fatalf("family %s has %d skills", family, families[family])
		}
	}
	got := map[string]bool{}
	for _, name := range d.Extract("Proficient in Go, Java, and Python. Also Pulumi and Verilog.") {
		got[name] = true
	}
	for _, want := range []string{"Go", "Java", "Python", "Pulumi", "Verilog"} {
		if !got[want] {
			t.Fatalf("missing %s in %v", want, got)
		}
	}
	if names := d.Extract("we will go to the office and then go through the plan"); len(names) != 0 {
		t.Fatalf("english go %v", names)
	}
	if names := d.Extract("the c of the matter and an r in the margin"); len(names) != 0 {
		t.Fatalf("bare c/r %v", names)
	}
	got = map[string]bool{}
	for _, name := range d.Extract("Proficient in C, R, and Python.") {
		got[name] = true
	}
	for _, want := range []string{"C", "R", "Python"} {
		if !got[want] {
			t.Fatalf("context missing %s in %v", want, got)
		}
	}
}

func TestContextReviewedSkills(t *testing.T) {
	prose := "Understand customer retention, teams, linear growth, hypothesis testing, specify datasets, factory assembly, power transformers, express opinions, electron microscopy, sheet metal, CDC guidance, lean manufacturing, spring 2027, and go to level C or item R."
	want := []string{"Retention", "Teams", "Linear", "Hypothesis", "Specify", "Datasets", "Assembly", "Transformers", "Express", "Electron", "Metal", "CDC", "Lean", "Spring", "Go", "C", "R"}
	tools := "UPF retention cells; Microsoft Teams; Linear issue tracking and Jira; pytest and Hypothesis library; Specify app; Hugging Face Datasets and neural Transformers; x86 assembly; Node.js and Express; Electron framework; Apple Metal shaders; RTL and CDC signoff; Lean theorem prover; Java and Spring framework; Go, C, R and Python"
	d := LoadExtraction()
	for _, dict := range []*Dictionary{Load(), d} {
		if names := dict.Extract("We use Go and PostgreSQL."); !slices.Contains(names, "Go") {
			t.Errorf("missing Go in the programming stack: %v", names)
		}
	}
	for _, name := range append(want, "Understand") {
		for _, match := range d.Extract(prose) {
			if match == name {
				t.Errorf("ordinary prose matched %q", name)
			}
		}
	}
	got := map[string]bool{}
	for _, name := range d.Extract(tools) {
		got[name] = true
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("missing contextual %q in %v", name, got)
		}
	}
}
