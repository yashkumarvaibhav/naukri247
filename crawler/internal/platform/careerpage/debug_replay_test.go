package careerpage

import (
	"os"
	"strings"
	"testing"
)

func TestSavedReaderReasons(t *testing.T) {
	data, err := os.ReadFile("testdata/replay/index.tsv")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		f := strings.Split(line, "\t")
		if seen[f[0]] {
			continue
		}
		seen[f[0]] = true
		body, err := os.ReadFile("testdata/replay/" + f[2])
		if err != nil {
			t.Fatal(err)
		}
		root, err := parseCareerHTML(body)
		if err != nil {
			t.Fatal(err)
		}
		parts := sections(root, true, pageCards(root, f[1]))
		joinPanels(parts[1:])
		groupInline(parts[1:])
		groupDestinations(parts[1:])
		pageApply := hasPageApply(parts)
		for _, s := range parts[1:] {
			if s.skip || s.card.link != "" {
				continue
			}
			text := strings.TrimSpace(s.body.String())
			proof := s.card.labelled || duties.MatchString(dutyText(text)) || experienceCue.MatchString(text) || jobTypeCue.MatchString(text) || len(s.locations) > 0
			if !proof || (!s.card.optional && !pageApply && !s.action && !apply.MatchString(text)) {
				t.Logf("CUT %s %q proof=%t apply=%t %s %.60s", f[0], s.name, proof, pageApply, s.heading.Data, clean(text))
			}
		}
		m := pagination(root, f[1])
		if m.total > 0 || m.partial || len(m.next) > 0 {
			t.Logf("META %s %d %t %d", f[0], m.total, m.partial, len(m.next))
		}
	}
}
