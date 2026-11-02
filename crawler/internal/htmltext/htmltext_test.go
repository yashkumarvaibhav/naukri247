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

func TestEmpty(t *testing.T) {
	if ToText("  ") != "" {
		t.Fatal()
	}
}
