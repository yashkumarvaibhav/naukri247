package skills

import "testing"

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
	if n < 1900 || n > 2600 {
		t.Fatalf("extraction skills = %d, want about 2000", n)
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
