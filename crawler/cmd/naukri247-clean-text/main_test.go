package main

import (
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	var out strings.Builder
	err := preview(strings.NewReader(`{"title":"Developer","platform":"careerpage","text":"Skip to content\nC++"}
{"title":"QA","platform":"keka","text":"ExperienceBachelor"}
bad
`), &out)
	if err == nil || !strings.Contains(err.Error(), "line 3") || out.String() != `{"title":"Developer","platform":"careerpage","text":"C++"}
{"title":"QA","platform":"keka","text":"ExperienceBachelor"}
` {
		t.Fatalf("%v %q", err, out.String())
	}
}
