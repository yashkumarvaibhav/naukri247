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
	var p platform.Posting
	for _, raw := range []string{"London, GB", "Bengaluru, IND-29, IND, 560035<br/>", "IND-27, IND", "Chennai, IND-33, IND<br>Hyderabad, IND-36, IND", "IND-07, IND"} {
		modernPlaces(&p, raw)
	}
	locs := p.Locations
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
		{"", "", ""}, {"12/04/26", `<meta itemprop="datePosted" content="2026-11-01">`, "2026-11-01"},
	} {
		p := platform.Posting{SourceJobID: "7", Title: "Engineer", PostedAt: date(tc.start)}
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

// Synthetic shapes only. The hostname exercises normal SuccessFactors code.
func TestHCLTechPublication(t *testing.T) {
	for idx, tc := range []struct{ html, day string }{
		{`<span data-careersite-propertyid="postingStartDate">28/10/2025</span>`, "2025-10-28"},
		{`<span class="joblayouttoken-label">Job Posting Date:</span><span lang="en-IN">02/03/2025</span>`, "2025-03-02"},
		{`<span data-careersite-propertyid="postingEndDate">2025-11-04</span>`, ""},
		{`<span data-careersite-propertyid="postingStartDate">02/03/2025</span>`, ""},
		{`<meta property="article:published_time" content="2025-09-12">`, "2025-09-12"},
		{`<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","datePosted":"2025-10-01"}</script>`, "2025-10-01"},
	} {
		p := platform.Posting{Title: "Engineer", SourceJobID: "7", ApplyURL: "https://careers.hcltech.com/job/Engineer/7/"}
		if err := htmlDetail([]byte("<h1>Engineer</h1>"+tc.html+`<span itemprop="description">Build APIs</span>`), &p); err != nil {
			t.Fatal(err)
		}
		day := ""
		if p.PostedAt != nil {
			day = p.PostedAt.Format("2006-01-02")
		}
		if day != tc.day {
			fmt.Printf("::error title=%s::Synthetic case %d got %q want %q\n", t.Name(), idx, day, tc.day)
			t.Errorf("%s got %s want %s", tc.html, day, tc.day)
		}
	}
}

func TestFableMillStateFields(t *testing.T) {
	for _, state := range []string{"TG", "MH", "UP", "KA", "GJ", "TN", "AR", "GA"} {
		var p platform.Posting
		html := `<h1>Software Engineer</h1><meta itemprop="addressRegion" content="` + state + `"><meta itemprop="addressCountry" content="IN"><div itemprop="description">Build software at Fable Mill.</div>`
		if err := htmlDetail([]byte(html), &p); err != nil {
			t.Fatal(err)
		}
		var locs []filter.Loc
		for _, l := range p.Locations {
			locs = append(locs, filter.Loc{Text: l.Text, Country: l.Country, Region: l.Region})
		}
		if got := filter.Decide(locs, false); strings.Join(got.CountryCodes, ",") != "IN" {
			t.Errorf("%s: %+v => %v", state, locs, got.CountryCodes)
		}
	}
	for _, label := range []string{"Fort Wayne, IN", "Lome, TG", "Majuro, MH"} {
		var p platform.Posting
		addLocation(&p, label)
		if p.Locations[0].Country == "IN" {
			t.Errorf("%s treated as India", label)
		}
	}
}

func TestFableMillPostalPairs(t *testing.T) {
	for _, label := range []string{"IN, TG", "IN, MH", "IN, UP", "IN, KA", "GJ, IN", "India, UK"} {
		var p platform.Posting
		addLocation(&p, label)
		if p.Locations[0].Country != "IN" {
			t.Errorf("%s: %+v", label, p.Locations)
		}
	}
	for label, want := range map[string]string{"Lome, TG": "TG", "Majuro, MH": "MH", "Luanda, AO": "AO"} {
		var p platform.Posting
		addLocation(&p, label)
		if p.Locations[0].Country != want {
			t.Errorf("%s lost %s", label, want)
		}
	}
}
