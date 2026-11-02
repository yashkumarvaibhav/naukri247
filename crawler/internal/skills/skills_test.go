package skills

import "testing"

func TestAliases(t *testing.T) {
	d := Load()
	got := map[string]bool{}
	for _, name := range d.Extract("We use k8s, JS and Postgres daily. Also golang and c++.") {
		got[name] = true
	}
	for _, want := range []string{"Kubernetes", "JavaScript", "PostgreSQL", "Go", "C++"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	// "go" must not match inside another word, or as the English verb.
	if names := d.Extract("ongoing goal"); len(names) != 0 {
		t.Fatalf("false positive %v", names)
	}
	if names := d.Extract("we will go to the office and then go through the plan"); len(names) != 0 {
		t.Fatalf("english go %v", names)
	}
	got = map[string]bool{}
	for _, name := range d.Extract("Proficient in Go, Java, and Python.") {
		got[name] = true
	}
	for _, want := range []string{"Go", "Java", "Python"} {
		if !got[want] {
			t.Errorf("context missing %s in %v", want, got)
		}
	}
	if names := d.Extract("the c of the matter"); len(names) != 0 {
		t.Fatalf("bare c %v", names)
	}
	if names := d.Extract("Proficient in C and Python"); !has(names, "C") || !has(names, "Python") {
		t.Fatalf("c context %v", names)
	}
}

func has(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
