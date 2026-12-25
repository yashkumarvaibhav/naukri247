package enterprise

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestClassicPageWidths(t *testing.T) {
	for _, tc := range []struct {
		width, total int
		pageOnly     bool
	}{{7, 16, false}, {10, 21, true}, {40, 40, false}, {7, 11, true}, {40, 43, false}} {
		calls := 0
		res, err := successFactors(platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
			start := calls * tc.width
			calls++
			if start >= tc.total || start != 0 && !strings.HasSuffix(u, fmt.Sprintf("&startrow=%d", start)) {
				t.Fatal(tc, u)
			}
			var body strings.Builder
			if start == 0 {
				body.WriteString(`<aside>Results 1 – 1 of 1<table><tr><td><a href="/job/Featured/999/">Featured</a></td></tr></table></aside>`)
			}
			end := min(start+tc.width, tc.total)
			if tc.pageOnly {
				fmt.Fprintf(&body, "Page %d of %d", calls, (tc.total+tc.width-1)/tc.width)
			} else {
				fmt.Fprintf(&body, "Results %d – %d of %d", start+1, end, tc.total)
			}
			body.WriteString(`<table id="searchresults">`)
			for i := start; i < end; i++ {
				fmt.Fprintf(&body, `<tr><td><a href="/job/Dev/%d/">Developer</a><span class="jobLocation">Delhi, IN</span></td></tr>`, i+1)
			}
			return []byte(body.String() + "</table>"), nil
		})
		if err != nil || res.Truncated || len(res.Postings) != tc.total || res.Postings[0].SourceJobID != "1" {
			t.Fatalf("%+v calls=%d count=%d err=%v", tc, calls, len(res.Postings), err)
		}
	}
}
func TestModernPlaces(t *testing.T) {
	data := []byte(`{"totalJobs":1,"jobSearchResult":[{"response":{"id":"8","urlTitle":"Developer","unifiedStandardTitle":"Developer","jobLocationShort":["London, GB","Bengaluru, IND-29, IND, 560035<br/>","IND-27, IND","Chennai, IND-33, IND<br>Hyderabad, IND-36, IND","IND-07, IND"]}}]}`)
	pg, err := modern(data, "https://jobs.fable.test")
	if err != nil || len(pg.rows) != 1 {
		t.Fatal(err)
	}
	locs := pg.rows[0].Locations
	want := []string{"London, GB", "Bengaluru, Karnataka, India", "Maharashtra, India", "Chennai, Tamil Nadu, India", "Hyderabad, Telangana, India", "Delhi, India"}
	if len(locs) != len(want) {
		t.Fatal(locs)
	}
	var places []filter.Loc
	for i, l := range locs {
		if l.Text != want[i] || i > 0 && l.Country != "IN" {
			t.Fatal(i, l)
		}
		places = append(places, filter.Loc{Text: l.Text, Country: l.Country})
	}
	if !filter.Decide(places, false).Keep {
		t.Fatal(places)
	}
}
func TestModernDateFallback(t *testing.T) {
	for _, tc := range []struct{ start, detail, want string }{
		{"", `<span data-careersite-propertyid="date">Dec 3, 2026</span>`, "2026-12-03"},
		{"", `<meta itemprop="datePosted" content="2026-11-01">`, "2026-11-01"},
		{"", `<script type="application/ld+json">{"@type":"JobPosting","datePosted":"2026-10-02"}</script>`, "2026-10-02"},
		{"", "", ""}, {"12/04/26", `<meta itemprop="datePosted" content="2026-11-01">`, "2026-12-04"},
	} {
		raw := `{"totalJobs":1,"jobSearchResult":[{"response":{"id":"7","urlTitle":"Engineer","unifiedStandardTitle":"Engineer"`
		if tc.start != "" {
			raw += `,"unifiedStandardStart":"` + tc.start + `"`
		}
		pg, err := modern([]byte(raw+"}}]}"), "https://jobs.fable.test")
		if err != nil {
			t.Fatal(err)
		}
		p := pg.rows[0]
		if err := htmlDetail([]byte(tc.detail+`<span itemprop="description">Build APIs</span>`), &p); err != nil {
			t.Fatal(err)
		}
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format("2006-01-02")
		}
		if got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
