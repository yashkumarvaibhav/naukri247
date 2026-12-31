package store

import (
	"strings"
	"testing"
)

func TestReleaseSharedStart(t *testing.T) {
	const menu = "Home Careers Explore all opportunities\n"
	titles := []string{"Analyst", "Developer", "Designer"}
	for _, tc := range []struct {
		line string
		keep bool
	}{
		{"Hiring now Ref. BA001", true},
		{"Open Ref X2B", true},
		{"Ref: 12345", true},
		{"Engineering · SE-04", true},
		{"Finance BA-102", true},
		{"Call 800-555-0100", false},
		{"Cambridge MA 02142", false},
		{"Ref guide", false},
		{"Role: Software Developer", true},
		{"Pune", true},
		{"Posted date: 2026-12-01", true},
		{"Apply by 2027-01-01", true},
	} {
		t.Run(tc.line, func(t *testing.T) {
			var texts, want []string
			var places [][]string
			for _, title := range titles {
				body := title + "\n" + strings.Repeat("Build reliable systems. ", 12)
				texts = append(texts, menu+tc.line+"\n"+body)
				if tc.keep {
					body = tc.line + "\n" + body
				}
				want = append(want, body)
				places = append(places, []string{"Pune"})
			}
			for i, cut := range sharedStartCuts(texts, titles, places, "Example") {
				if texts[i][cut:] != want[i] {
					t.Fatalf("unexpected cut for %s at byte %d", titles[i], cut)
				}
			}
			for i, cut := range sharedStartCuts(want, titles, places, "Example") {
				if cut != 0 {
					t.Fatalf("reread removed %d bytes from %s", cut, titles[i])
				}
			}
		})
	}
}

func TestDistinctReferencesSurviveSharedMenu(t *testing.T) {
	const menu = "Home Careers Explore all opportunities\n"
	titles := []string{"Analyst", "Developer", "Designer"}
	refs := []string{"Hiring now Ref. BA001", "Engineering · SE-04", "Design UX-12"}
	var texts []string
	for i, title := range titles {
		texts = append(texts, menu+refs[i]+"\n"+title+"\n"+strings.Repeat("Work with our team. ", 15))
	}
	for i, cut := range sharedStartCuts(texts, titles, nil, "Example") {
		if cut != len(menu) {
			t.Errorf("%s: cut %d, want %d", refs[i], cut, len(menu))
		}
	}
}
