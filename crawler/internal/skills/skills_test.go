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
	// "go" must not match inside another word.
	if names := d.Extract("ongoing goal"); len(names) != 0 {
		t.Fatalf("false positive %v", names)
	}
}
