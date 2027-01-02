package main

import (
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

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
			t.Logf("ROLE %s %q %t %d %d %v %d", id, p.Title, x.Known, x.Min, x.Max, p.Locations, len(p.DescriptionPlain))
			if x.Known {
				years++
				t.Logf("YEARS %s %s %d %d", id, p.SourceJobID, x.Min, x.Max)
			}
			if p.Title == "Emulation Engineer" {
				t.Logf("EMULATION %q %+v", p.Experience, x)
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
		t.Logf("GAP %s %t %t %d %d %d %d %d", id, e != nil, r.Truncated, open, tech, placed, long, years)
	}
}
