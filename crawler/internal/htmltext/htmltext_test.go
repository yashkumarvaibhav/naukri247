package htmltext

import (
	"strings"
	"testing"
)

func TestToText(t *testing.T) {
	in := `<div><script>alert(1)</script><p>Hello <b>team</b></p><ul><li>Go</li><li>Kubernetes</li></ul><style>.x{}</style></div>`
	got := ToText(in)
	if strings.Contains(got, "<") || strings.Contains(got, "alert") || strings.Contains(got, ".x") {
		t.Fatalf("markup left: %q", got)
	}
	if !strings.Contains(got, "Hello team") || !strings.Contains(got, "• Go") || !strings.Contains(got, "• Kubernetes") {
		t.Fatalf("text %q", got)
	}
}

func TestNormalizeEscapedHTMLAndLeavesGenerics(t *testing.T) {
	got := Normalize("&lt;h3&gt;Requirements&lt;/h3&gt;&lt;p&gt;Java and vector&lt;int&gt;&lt;/p&gt;")
	if strings.Contains(got, "<h3>") || strings.Contains(got, "&lt;") || !strings.Contains(got, "Requirements") || !strings.Contains(got, "Java") {
		t.Fatalf("%q", got)
	}
	plain := Normalize("Use vector<int> and List<String> in C++.")
	if !strings.Contains(plain, "vector<int>") || !strings.Contains(plain, "List<String>") {
		t.Fatalf("%q", plain)
	}
}

func TestEmpty(t *testing.T) {
	if ToText("  ") != "" {
		t.Fatal()
	}
}

func TestBlockBoundaries(t *testing.T) {
	for _, src := range []string{
		"<dl><dt>City</dt><dd>Pune</dd></dl>",
		"<table><tr><th>City<td>Pune</tr></table>",
		"<article>City</article><article>Pune</article>",
		"City<hr>Pune",
	} {
		if got := strings.Join(strings.Fields(Normalize(src)), " "); got != "City Pune" {
			t.Errorf("%s became %q", src, got)
		}
	}
}
