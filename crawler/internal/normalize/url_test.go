package normalize

import "testing"

func TestApplyURL(t *testing.T) {
	got := ApplyURL("https://Example.com/jobs/1/?utm_source=li&gh_src=abc&gh_jid=1&lever-source=x&source=y&ref=z&src=q&keep=1")
	want := "https://example.com/jobs/1?keep=1"
	if got != want {
		t.Fatalf("got %s", got)
	}
	if ApplyURL("https://jobs.example.com/a/") != "https://jobs.example.com/a" {
		t.Fatal("slash")
	}
	if ApplyURL("") != "" {
		t.Fatal("empty")
	}
}
