package enterprise

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestPagesChangingTotal(t *testing.T) {
	t.Run("548_547_547_one_less_complete", func(t *testing.T) {
		calls := 0
		res, err := pages(200, 10, func(offset int) (page, error) {
			calls++
			total := 547
			if offset == 0 {
				total = 548
			}
			end := min(offset+200, 547)
			var rows []platform.Posting
			for i := offset; i < end; i++ {
				rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(i + 1), Title: "Engineer"})
			}
			return page{total: total, rows: rows}, nil
		})
		if err != nil || res.Truncated || len(res.Postings) != 547 || res.ListedTotal == nil || *res.ListedTotal != 547 {
			t.Fatalf("calls=%d err=%v truncated=%v len=%d total=%v", calls, err, res.Truncated, len(res.Postings), res.ListedTotal)
		}
	})

	t.Run("548_547_547_with_548_seen_incomplete", func(t *testing.T) {
		res, err := pages(200, 10, func(offset int) (page, error) {
			if offset == 0 {
				var rows []platform.Posting
				for i := range 200 {
					rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(i + 1), Title: "Engineer"})
				}
				return page{total: 548, rows: rows}, nil
			}
			var rows []platform.Posting
			for i := offset; i < min(offset+200, 548); i++ {
				rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(i + 1), Title: "Engineer"})
			}
			return page{total: 547, rows: rows}, nil
		})
		if err != nil || !res.Truncated || len(res.Postings) != 548 || res.ListedTotal == nil || *res.ListedTotal != 547 {
			t.Fatalf("err=%v truncated=%v len=%d total=%v", err, res.Truncated, len(res.Postings), res.ListedTotal)
		}
	})

	t.Run("total_going_up", func(t *testing.T) {
		res, err := pages(25, 10, func(offset int) (page, error) {
			total := 26
			if offset >= 25 {
				total = 51
			}
			var rows []platform.Posting
			for i := offset; i < min(offset+25, total); i++ {
				rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(i + 1), Title: "Developer"})
			}
			return page{total: total, rows: rows}, nil
		})
		if err != nil || res.Truncated || len(res.Postings) != 51 || res.ListedTotal == nil || *res.ListedTotal != 51 {
			t.Fatalf("err=%v truncated=%v len=%d total=%v", err, res.Truncated, len(res.Postings), res.ListedTotal)
		}
	})

	t.Run("list_row_changed_between_pages", func(t *testing.T) {
		calls := 0
		res, err := pages(2, 10, func(offset int) (page, error) {
			calls++
			if offset == 0 {
				return page{total: 3, rows: []platform.Posting{
					{SourceJobID: "1", Title: "Old Title", ListSignature: "sig-old"},
					{SourceJobID: "2", Title: "Two", ListSignature: "sig-2"},
				}}, nil
			}
			return page{total: 3, rows: []platform.Posting{
				{SourceJobID: "1", Title: "New Title", ListSignature: "sig-new"},
				{SourceJobID: "3", Title: "Three", ListSignature: "sig-3"},
			}}, nil
		})
		if err != nil || res.Truncated || len(res.Postings) != 3 || res.Postings[0].Title != "New Title" || res.Postings[0].ListSignature != "sig-new" {
			t.Fatalf("err=%v truncated=%v postings=%+v", err, res.Truncated, res.Postings)
		}
	})

	t.Run("unreadable_page_still_errors", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := pages(10, 10, func(offset int) (page, error) {
			if offset == 10 {
				return page{}, boom
			}
			var rows []platform.Posting
			for i := range 10 {
				rows = append(rows, platform.Posting{SourceJobID: fmt.Sprint(i + 1), Title: "Dev"})
			}
			return page{total: 20, rows: rows}, nil
		})
		if !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})
}

func TestSuccessFactorsRobotsForbidsServices(t *testing.T) {
	var hitServices atomic.Bool
	var hitSitemap atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/services/") {
			hitServices.Store(true)
			http.Error(w, "forbidden path", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /services/\n"))
		case "/search/":
			_, _ = w.Write([]byte("<html><body><div id='spa'></div></body></html>"))
		case "/sitemap.xml":
			hitSitemap.Store(true)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://jobs.fable.test/job/Pune-Software-Engineer-MH-411001/101/</loc><lastmod>2026-12-20</lastmod></url></urlset>`))
		case "/job/Pune-Software-Engineer-MH-411001/101/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Platform Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span class="joblayouttoken-label">Request ID:</span><span>REQ-101</span><span itemprop="description">Build Go services.</span></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := httpclient.New(httpclient.Options{UserAgent: "naukri247-bot/test", HostRPS: 100, EnterpriseGap: time.Nanosecond, MaxRetries: 0, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	b := platform.Board{Token: "jobs.fable.test"}
	res, err := (Source(platform.SuccessFactors)).Fetch(ctx, c, b)
	if err != nil || !hitSitemap.Load() || hitServices.Load() || len(res.Postings) != 1 {
		t.Fatalf("err=%v sitemap=%v services=%v postings=%d", err, hitSitemap.Load(), hitServices.Load(), len(res.Postings))
	}
	p := res.Postings[0]
	if err := (Source(platform.SuccessFactors)).Detail(ctx, c, b, &p); err != nil {
		t.Fatal(err)
	}
	if p.Title != "Platform Engineer" || p.RequisitionID != "REQ-101" || len(p.Locations) == 0 {
		t.Fatalf("unexpected posting: %+v", p)
	}
}

func TestSitemapAddressTriageChinesePostcodeAndBrand(t *testing.T) {
	urls := []string{
		"https://jobs.fable.test/job/SHANGHAI-Paste-Engineer-200000/101/",
		"https://jobs.fable.test/job/Software-Engineer-200000/102/",
		"https://jobs.fable.test/job/Suzhou-Backend-Developer-215000/103/",
		"https://jobs.fable.test/job/Chengdu-Software-Engineer-KA-200000/104/",
		"https://jobs.fable.test/job/Kalyan-Software-Engineer-MH-421301/105/",
		"https://jobs.fable.test/TataPowerDelhi/job/Software-Engineer/106/",
		"https://jobs.fable.test/TataPowerDelhi/job/Consultant/107/",
		"https://jobs.fable.test/TataPowerDelhi/job/Mumbai-Developer-IND/108/",
		"https://jobs.fable.test/job/Pune-HR-Business-Partner-MH/109/",
		"https://other.fable.test/job/Pune-Software-Engineer/110/",
	}
	var xmlBuf strings.Builder
	xmlBuf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, u := range urls {
		fmt.Fprintf(&xmlBuf, `<url><loc>%s</loc><lastmod>2026-12-20</lastmod></url>`, u)
	}
	xmlBuf.WriteString(`</urlset>`)

	res, err := list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, search) {
			return []byte("<html></html>"), nil
		}
		if strings.HasSuffix(u, "/sitemap.xml") {
			return []byte(xmlBuf.String()), nil
		}
		return nil, errInvalid
	})
	if err != nil || res.Truncated {
		t.Fatalf("err=%v truncated=%v", err, res.Truncated)
	}
	// Expected kept candidates: Tier 1 (105, 108) before Tier 2 (106).
	// 101..104 are Chinese postcodes (and 104 KA+200000 mismatch), 107 is placeless ambiguous,
	// 109 is non-tech, 110 is off-host.
	if len(res.Postings) != 3 {
		t.Fatalf("got %d postings: %+v", len(res.Postings), res.Postings)
	}
	if res.Postings[0].SourceJobID != "105" || res.Postings[1].SourceJobID != "108" || res.Postings[2].SourceJobID != "106" {
		t.Fatalf("order/ids mismatch: %+v", res.Postings)
	}
	// Title and locations must not be copied from the address.
	for _, p := range res.Postings {
		if p.Title != "" || len(p.Locations) != 0 {
			t.Fatalf("leaked address fields into posting: %+v", p)
		}
	}
}

func TestSitemapHalfMissingAndLimits(t *testing.T) {
	makeXML := func(n int) []byte {
		var b strings.Builder
		b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
		for i := range n {
			fmt.Fprintf(&b, `<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer/%d/</loc></url>`, i+1)
		}
		b.WriteString(`</urlset>`)
		return []byte(b.String())
	}

	// Half missing: 100 -> 40
	res, err := list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test", PrevSitemapCount: 100}, func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, search) {
			return []byte("<html></html>"), nil
		}
		return makeXML(40), nil
	})
	if err != nil || !res.Truncated {
		t.Fatalf("expected truncated on >50%% drop, got err=%v truncated=%v", err, res.Truncated)
	}

	// Empty sitemap
	res, err = list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, search) {
			return []byte("<html></html>"), nil
		}
		return makeXML(0), nil
	})
	if err != nil || !res.Truncated {
		t.Fatalf("expected truncated on empty sitemap, got err=%v truncated=%v", err, res.Truncated)
	}

	// Broken XML
	res, err = list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, search) {
			return []byte("<html></html>"), nil
		}
		return []byte("<urlset><url><loc>broken"), nil
	})
	if err == nil && !res.Truncated {
		t.Fatal("expected error or truncated on broken xml")
	}

	// Sitemap index with 11 files exceeds limit of 10
	var idx strings.Builder
	idx.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for i := range 11 {
		fmt.Fprintf(&idx, `<sitemap><loc>https://jobs.fable.test/sitemap-%d.xml</loc></sitemap>`, i)
	}
	idx.WriteString(`</sitemapindex>`)
	res, err = list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
		if strings.HasSuffix(u, search) {
			return []byte("<html></html>"), nil
		}
		if strings.HasSuffix(u, "/sitemap.xml") {
			return []byte(idx.String()), nil
		}
		return makeXML(1), nil
	})
	if err == nil && !res.Truncated {
		t.Fatal("expected error on >10 sitemap index files")
	}
}

func TestInspectSitemapFolder(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"index.json": `[
			{"file":"00.xml","url":"https://jobs.fable.test/sitemap.xml"},
			{"file":"01.html","url":"https://jobs.fable.test/TataPowerDelhi/job/Delhi-Software-Engineer/701/"}
		]`,
		"00.xml": `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
			<url><loc>https://jobs.fable.test/TataPowerDelhi/job/Delhi-Software-Engineer/701/</loc><lastmod>2026-12-20</lastmod></url>
			<url><loc>https://jobs.fable.test/job/SHANGHAI-Software-Engineer-200000/702/</loc><lastmod>2026-12-20</lastmod></url>
		</urlset>`,
		"01.html": `<html><body><h1><span itemprop="title">Backend Go Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - New Delhi</span><span class="joblayouttoken-label">Posting Start Date:</span><span lang="en-US">12/2/26</span><span class="joblayouttoken-label">Request ID:</span><span>REQ-701</span><span itemprop="description">Build distributed Go APIs.</span></body></html>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var rows, summary bytes.Buffer
	if err := Inspect(platform.SuccessFactors, dir, &rows, &summary); err != nil {
		t.Fatal(err)
	}
	var row struct {
		platform.Posting
		India, Complete bool
	}
	if err := json.Unmarshal(rows.Bytes(), &row); err != nil {
		t.Fatalf("unmarshal %q: %v", rows.String(), err)
	}
	if !row.Complete || !row.India || row.SourceJobID != "701" || row.RequisitionID != "REQ-701" || row.Title != "Backend Go Engineer" || row.PostedAt == nil {
		t.Fatalf("unexpected inspect row: %+v summary=%s", row, summary.String())
	}
}

func TestSitemapTitleOnly(t *testing.T) {
	for _, tc := range []struct {
		size, cities int
		extra        bool
	}{{300, 0, true}, {300, 60, false}, {20, 0, false}, {200, 1, true}, {200, 2, false}, {199, 0, false}} {
		t.Run(fmt.Sprintf("%d-%d", tc.size, tc.cities), func(t *testing.T) {
			var doc strings.Builder
			doc.WriteString("<urlset>")
			titles := []string{
				"Principal-Engineer", "Software-Engineer", "Hunter", "Talent-Acquisition-Lead",
				"Administrator-Microsoft-365-Administration", "Backend-Developer",
				"SeniorEngineer-Microsoft-Windows", "Sr-Administrator-(Support-&amp;-Operations)",
				"Recruiter", "Hunter-Leader", "Recruitment-Analyst",
			}
			for i := range tc.size {
				title := "Mechanical-Engineer"
				if i < len(titles) {
					title = titles[i]
				}
				if i >= tc.size-tc.cities {
					title = "New-York-Software-Engineer"
				}
				fmt.Fprintf(&doc, "<url><loc>https://jobs.fable.test/job/%s/%d/</loc></url>", title, i+1)
			}
			doc.WriteString("</urlset>")
			got, err := successFactorsSitemap(platform.Board{Token: "jobs.fable.test"}, func(string, []byte) ([]byte, error) { return []byte(doc.String()), nil })
			if err != nil || got.Truncated || len(got.PresentIDs) != tc.size || got.SitemapCount != tc.size {
				t.Fatalf("presence=%d err=%v", len(got.PresentIDs), err)
			}
			want := []string{"2", "6"}
			if tc.extra {
				want = append(want, "1", "5", "7", "8")
			}
			var ids []string
			for _, p := range got.Postings {
				ids = append(ids, p.SourceJobID)
			}
			if !slices.Equal(ids, want) {
				t.Fatalf("got %d IDs %v, want %v", len(ids), ids[:min(10, len(ids))], want)
			}
		})
	}
}

const feedStart = `<rss version="2.0" xmlns:g="http://base.google.com/ns/1.0"><channel><title>Fable</title>`
const feedEnd = "</channel></rss>"

func feedItem(id, place string) string {
	return fmt.Sprintf(`<item><title>Software Engineer (Go) (%s)</title>
<description><![CDATA[&lt;p&gt;Build APIs &amp;amp; tools.&lt;/p&gt;]]></description>
<link>https://jobs.fable.test/cloud/job/Software-Engineer/%s/?utm_medium=rss&amp;source=test</link>
<guid>other</guid><g:id>999</g:id><g:expiration_date>2027-01-01</g:expiration_date><g:location>%s</g:location></item>`, place, id, place)
}

func TestSFFeed(t *testing.T) {
	read := func(doc string, prev int) platform.Result {
		t.Helper()
		res, err := successFactorsSitemap(platform.Board{Token: "jobs.fable.test", PrevSitemapCount: prev}, func(string, []byte) ([]byte, error) { return []byte(doc), nil })
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	one := feedItem("71", "Pune, Maharashtra, IN, 411 013")
	doc := feedStart + one + feedItem("72", "Hebron, Indiana, US, 46341") + feedItem("73", "Beech Grove, IN, US, 46107") + feedItem("74", "Berlin, DE, 10115") + feedItem("75", "Hyderabad, IN, 500 008") + feedItem("76", "Bangalore, KA, IN, 560066") + feedEnd
	got := read(doc, 12)
	if got.Truncated || got.SitemapCount != 6 || len(got.Postings) != 3 {
		t.Fatalf("%+v", got)
	}
	for i, id := range []string{"71", "75", "76"} {
		p := got.Postings[i]
		if p.NeedsDetail || p.Title != "Software Engineer (Go)" || p.SourceJobID != id || p.ApplyURL != "https://jobs.fable.test/cloud/job/Software-Engineer/"+id+"/" || p.PostedAt != nil || p.DescriptionHTML != "<p>Build APIs &amp; tools.</p>" || len(p.Locations) != 1 || p.Locations[0].Country != "IN" || p.ListSignature == "" {
			t.Fatalf("%+v", p)
		}
	}
	if !read(doc, 13).Truncated {
		t.Fatal("lost more than half")
	}
	for _, word := range []string{"Pune", "Build", "Go"} {
		if read(strings.ReplaceAll(doc, word, "Other"), 0).Postings[0].ListSignature == got.Postings[0].ListSignature {
			t.Errorf("unchanged signature after editing %s", word)
		}
	}
	for _, bad := range []string{feedStart + feedEnd, feedStart + one + "<item><title>cut", doc + "<extra/>", feedStart + one + "</rss>", strings.Replace(doc, "jobs.fable.test", "elsewhere.test", 1)} {
		if !read(bad, 0).Truncated {
			t.Error("accepted incomplete feed")
		}
	}
}

func TestSFFeedInspect(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{"index.json": `[{"file":"00.xml","url":"https://jobs.fable.test/sitemap.xml"}]`, "00.xml": feedStart + feedItem("71", "Pune, IN") + feedEnd} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var rows, summary bytes.Buffer
	if err := Inspect(platform.SuccessFactors, dir, &rows, &summary); err != nil || !strings.Contains(rows.String(), "Build APIs") || !strings.Contains(summary.String(), `"details_missing":0`) || !strings.Contains(summary.String(), `"complete":true`) {
		t.Fatalf("%v %s %s", err, rows.String(), summary.String())
	}
}

func TestSFFeedLimit(t *testing.T) {
	doc := feedStart + feedItem("71", "Pune, IN") + feedEnd
	for _, size := range []int{25 << 20, 25<<20 + 1} {
		data := []byte(doc + strings.Repeat(" ", size-len(doc)))
		res, err := successFactorsSitemap(platform.Board{Token: "jobs.fable.test"}, func(string, []byte) ([]byte, error) { return data, nil })
		if err != nil || res.Truncated != (size > 25<<20) {
			t.Fatalf("size=%d err=%v incomplete=%v", size, err, res.Truncated)
		}
	}
}
