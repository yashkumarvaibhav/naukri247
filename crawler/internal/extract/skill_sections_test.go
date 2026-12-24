package extract

import (
	"slices"
	"testing"
)

func TestSkillFactLabels(t *testing.T) {
	req, _, _, _, _ := skillSplit("Location: Pune Experience: 5 years Key Skills: 1. Strong expertise in React and TypeScript")
	if !slices.Contains(req, "React") || !slices.Contains(req, "TypeScript") {
		t.Errorf("flattened skills = %v", req)
	}
	for _, label := range []string{"Location: Pune", "Company: Oracle", "Employment Type: Full time", "Job ID:"} {
		for heading, kind := range map[string]int{"Requirements": skillSecReq, "Preferred": skillSecPref, "Responsibilities": skillSecResp, "Benefits": skillSecIgnore, "About us": skillSecIgnore} {
			lines := skillSections(heading + "\n" + label + "\nPython")
			want := []skillLine{{kind, "Python"}}
			if kind == skillSecIgnore {
				want = nil
			}
			if !slices.Equal(lines, want) {
				t.Errorf("%s / %s: got %v, want %v", heading, label, lines, want)
			}
		}
	}
}
