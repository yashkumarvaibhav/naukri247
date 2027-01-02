package careerpage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestSavedLinks(t *testing.T) {
	dir := os.Getenv("NAUKRI247_LINKS_PAGES")
	if dir == "" {
		t.Skip("set NAUKRI247_LINKS_PAGES to the directory containing p1.json through p7.json")
	}
	for i, tc := range []struct {
		site string
		want int
	}{
		{"https://mojgenie.com/career", 3},
		{"https://www.couture.ai/career/", 3},
		{"https://qualitlabs.com/careers/", 5},
		{"https://meridianit.com/careers", 5},
		{"https://palcnetworks.com/jobs/", 6},
		{"https://www.wsfxglobalpay.com/careers", 11},
		{"https://www.dataart.team/vacancies", 9},
	} {
		t.Run(fmt.Sprintf("p%d", i+1), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("p%d.json", i+1)))
			if err != nil {
				t.Fatal(err)
			}
			var pages map[string]string
			if err := json.Unmarshal(data, &pages); err != nil {
				t.Fatal(err)
			}
			list := (Source{}).jobLinks([]byte(pages[tc.site]), tc.site)
			reads := 0
			r, err := Read(platform.Board{Token: tc.site, Site: "links"}, func(u string) ([]byte, error) {
				body, ok := pages[u]
				if !ok {
					return nil, ErrMissingFile
				}
				reads++
				return []byte(body), nil
			})
			var titles []string
			seen := map[string]bool{}
			for _, p := range r.Postings {
				titles = append(titles, p.Title)
				if p.ApplyURL == tc.site || pages[p.ApplyURL] == "" || seen[p.ApplyURL] || strings.TrimSpace(p.DescriptionPlain) == "" {
					t.Errorf("missing or repeated detail or empty text for %q", p.Title)
				}
				seen[p.ApplyURL] = true
			}
			t.Logf("%s jobs=%d titles=%q candidates=%d reads=%d", tc.site, len(titles), titles, len(list.jobs), reads)
			if err != nil || len(titles) != tc.want {
				for _, p := range list.jobs {
					if !seen[p.ApplyURL] {
						t.Logf("missed %q strict=%t saved=%t", p.Title, list.fromSlug[p.SourceJobID], pages[p.ApplyURL] != "")
					}
				}
				t.Errorf("want %d jobs, got %d, err=%v", tc.want, len(titles), err)
			}
		})
	}
}
