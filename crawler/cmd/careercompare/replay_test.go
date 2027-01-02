package main

import (
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
)

// TestSavedReader uses the original URLs as keys only. In particular a missing
// detail never turns into a network request. Job IDs include location and
// experience, so compare known experience by employer, title and multiplicity.
func TestSavedReader(t *testing.T) {
	const dir = "../../internal/platform/careerpage/testdata/replay/"
	data, err := os.ReadFile(dir + "index.tsv")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	lists := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		f := strings.Split(line, "\t")
		files[f[1]] = f[2]
		if lists[f[0]] == "" {
			lists[f[0]] = f[1]
		}
	}
	if len(lists) != 71 {
		t.Fatalf("want 70 lists plus Mirafra, got %d", len(lists))
	}
	known := map[string]int{}
	emulation := 0
	for id, url := range lists {
		r, e := careerpage.Read(platform.Board{Token: url, Site: "page"}, func(u string) ([]byte, error) {
			if files[u] == "" {
				return nil, os.ErrNotExist
			}
			return os.ReadFile(dir + files[u])
		})
		open, tech, placed, long, years := 0, 0, 0, 0, 0
		for _, p := range r.Postings {
			if p.Closed {
				continue
			}
			open++
			x := extract.Run(extract.Input{Title: p.Title, Text: p.DescriptionPlain, Experience: p.Experience}).Exp

			if x.Known {
				years++
				known[id+"\t"+p.Title]++
			}
			if id == "MIRAFRA" && p.Title == "Emulation Engineer" {
				emulation++
				if !x.Known || x.Min != 3 || x.Max != 12 || len(p.Locations) == 0 || len(p.DescriptionPlain) < 100 {
					t.Errorf("emulation detail lost years, place or body: %+v", x)
				}
			}
			if !filter.Classify(p.Title, "", p.DescriptionPlain).Keep {
				continue
			}
			tech++
			var loc []filter.Loc
			for _, l := range p.Locations {
				loc = append(loc, filter.Loc{Text: l.Text})
			}
			if !filter.DecidePosting(p.Title, loc, false).Keep {
				continue
			}
			placed++
			if utf8.RuneCountInString(strings.Join(strings.Fields(p.DescriptionPlain), " ")) >= 100 {
				long++
			}
		}
		if id == "MIRAFRA" && (open != 47 || years != 47) {
			t.Errorf("Mirafra open=%d known=%d", open, years)
		}
		t.Logf("%s invalid=%t truncated=%t open=%d technical=%d placed=%d eligible=%d knownYears=%d", id, e != nil, r.Truncated, open, tech, placed, long, years)
	}

	if emulation != 1 {
		t.Errorf("expected one Emulation Engineer, got %d", emulation)
	}
	expected, err := os.ReadFile(dir + "known-years.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(expected), "\n"), "\n") {
		known[line]--
		if known[line] < 0 {
			t.Errorf("lost experience for %q", line)
		}
	}
}
