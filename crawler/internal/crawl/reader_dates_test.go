package crawl

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Capture the real ApplyBoard input. The writer still checks discovery and
// the current clock, so an input timestamp alone does not prove publication.
type dateReader struct {
	name, token, id      string
	listPath, detailPath string
	list, detail         string
}

func (d dateReader) read(t *testing.T, known map[string]store.SourceInfo, recoverDates, wantDetail bool) store.Posting {
	t.Helper()
	var details atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case d.listPath:
			_, _ = io.WriteString(w, d.list)
		case d.detailPath:
			details.Add(1)
			_, _ = io.WriteString(w, d.detail)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	if known == nil {
		known = map[string]store.SourceInfo{}
	}
	fake := &fakeApply{known: known}
	b := seed.Board{Company: "Acme", Domain: "acme.test", Platform: d.name, Token: d.token}
	var out strings.Builder
	sum, err := Run(t.Context(), Options{Client: sfTestClient(), BaseURL: server.URL, Applier: fake,
		Seeds: []seed.Board{b}, Out: &out, RecoverPublicationDates: recoverDates})
	if err != nil || sum.BoardsOK != 1 || fake.last.Truncated || fake.applied != 1 {
		t.Fatalf("crawl %v, %s", err, out.String())
	}
	if n := details.Load(); n > 1 || (n == 1) != wantDetail {
		t.Fatalf("detail reads %d, want detail %t", n, wantDetail)
	}
	for _, row := range fake.last.Postings {
		if row.SourceJobID == d.id {
			return row
		}
	}
	t.Fatalf("missing %s row %s, %s", d.name, d.id, out.String())
	return store.Posting{}
}

func checkReaderDate(t *testing.T, row store.Posting, source, value, precision, utc string) {
	t.Helper()
	stamp := ""
	if row.PostedAt != nil {
		stamp = row.PostedAt.UTC().Format(time.RFC3339Nano)
	}
	var want *platform.DateFact
	if source != "" {
		want = &platform.DateFact{Kind: "posted", Source: source, Date: value, Precision: precision}
	}
	if stamp != utc || (row.DateFact == nil) != (want == nil) || want != nil && *row.DateFact != *want {
		t.Errorf("id %s got %s %+v, want %s %+v", row.SourceJobID, stamp, row.DateFact, utc, want)
	}
}

func TestSuccessFactorsReaderDates(t *testing.T) {
	const list = `Results 1 - 1 of 1<table id="searchresults"><tr><td>
	<a href="/job/Software-Engineer/7/">Software Engineer</a>
	<span class="jobLocation">Pune, IN, 411001</span><span class="jobDate">DATE</span></td></tr></table>`
	const detail = `<h1>Software Engineer</h1><div itemprop="description">Build Go APIs.</div>`
	for _, tc := range []struct{ name, card, extra, source, day, precision, stamp string }{
		{"classic", "Dec 11, 2024", "", "sf.jobDate", "2024-12-11", "day", "2024-12-11T00:00:00Z"},
		{"absent", "", "", "", "", "", ""},
		{"edit and expiry", "", `<meta itemprop="dateModified" content="2024-01-02"><span data-careersite-propertyid="postingEndDate">2024-01-03</span>`, "", "", "", ""},
		{"ambiguous", "02/03/2024", "", "", "", "", ""},
		{"field locale", "", `<span class="joblayouttoken-label">Job Posting Date:</span><span lang="en-IN">02/03/2024</span>`, "sf.postingLabel", "2024-03-02", "day", "2024-03-02T00:00:00Z"},
		{"earlier detail", "Dec 11, 2024", `<span data-careersite-propertyid="postingStartDate">28/10/2024</span>`, "sf.postingstartdate+reposted", "2024-10-28", "day", "2024-10-28T00:00:00Z"},
		{"related job", "", `<aside class="related-jobs"><a href="/job/Analyst/9/">Analyst</a><meta itemprop="datePosted" content="2024-01-02"></aside>`, "", "", "", ""},
		{"same title different URL", "", `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","url":"https://jobs.fable.test/job/Software-Engineer/99/","datePosted":"2024-01-02"}</script>`, "", "", "", ""},
		{"list period", "2024-10", "", "sf.jobDate", "2024-10", "month", ""},
		{"detail period", "", `<span data-careersite-propertyid="postingStartDate">2024-10</span>`, "sf.postingstartdate", "2024-10", "month", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := dateReader{platform.SuccessFactors, "jobs.fable.test", "7", "/search/", "/job/Software-Engineer/7/",
				strings.Replace(list, "DATE", tc.card, 1), detail + tc.extra}
			checkReaderDate(t, d.read(t, nil, false, true), tc.source, tc.day, tc.precision, tc.stamp)
		})
	}
}

func TestFreshteamReaderDates(t *testing.T) {
	list, err := os.ReadFile("../platform/freshteam/testdata/list.html")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("../platform/freshteam/testdata/detail.html")
	if err != nil {
		t.Fatal(err)
	}
	// Isolate the fixture card from its pagination link.
	card, _, _ := strings.Cut(string(list), `<link rel="next"`)
	d := dateReader{platform.Freshteam, "acme.freshteam.com", "FS123", "/jobs", "/jobs/FS123/software-engineer", card, string(detail)}
	row := d.read(t, nil, false, true)
	checkReaderDate(t, row, "jsonld.datePosted", "2026-11-28", "day", "2026-11-28T00:00:00Z")
	if row.ListSignature == "" {
		t.Fatal("missing fixture card signature")
	}
	known := map[string]store.SourceInfo{d.id: {Stored: true, PostedMissing: true, ListSignature: row.ListSignature}}
	const field = `"datePosted": "2026-11-28",`
	for _, tc := range []struct{ name, replacement, source, day, precision, stamp string }{
		{"absent", "", "", "", "", ""},
		{"edited", `"dateModified":"2024-04-01",`, "", "", "", ""},
		{"UTC", `"datePosted":"2024-04-01 18:30:00 UTC",`, "jsonld.datePosted", "2024-04-02", "instant", "2024-04-01T18:30:00Z"},
		{"period", `"datePosted":"2024",`, "jsonld.datePosted", "2024", "year", ""},
		{"future input", `"datePosted":"2099-01-02",`, "jsonld.datePosted", "2099-01-02", "day", "2099-01-02T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := d
			reader.detail = strings.Replace(string(detail), field, tc.replacement, 1) +
				`<script type="application/ld+json">{"@type":"JobPosting","title":"Other","url":"https://acme.freshteam.com/jobs/OTHER/other","description":"Other job","datePosted":"2020-01-01"}</script>`
			checkReaderDate(t, reader.read(t, nil, false, true), tc.source, tc.day, tc.precision, tc.stamp)
		})
	}
	t.Run("warm and recovery", func(t *testing.T) {
		checkReaderDate(t, d.read(t, known, false, false), "", "", "", "")
		checkReaderDate(t, d.read(t, known, true, true), "jsonld.datePosted", "2026-11-28", "day", "2026-11-28T00:00:00Z")
	})
	t.Run("card and detail disagree", func(t *testing.T) {
		reader := d
		reader.list = strings.Replace(card, "<a ", `<a data-portal-published-at="2024-03-11" `, 1)
		checkReaderDate(t, reader.read(t, nil, false, true), "data-portal-published-at+reposted", "2024-03-11", "day", "2024-03-11T00:00:00Z")
	})
}
