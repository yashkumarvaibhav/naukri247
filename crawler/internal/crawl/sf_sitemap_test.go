package crawl

import (
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func sfTestClient() *httpclient.Client {
	return httpclient.New(httpclient.Options{
		UserAgent: version.UserAgent, GlobalConcurrency: 2, HostConcurrency: 2,
		HostRPS: 1000, MaxRetries: 3, EightfoldGap: time.Millisecond, EnterpriseGap: time.Nanosecond,
	})
}

// sfMemApplier simulates persistent board state across multiple crawl runs without Postgres.
type sfMemApplier struct {
	mu       sync.Mutex
	excluded []string
	waiting  []string
	sources  map[string]sfMemSource
	ladder   *extract.CompanyLadder
	expired  []string
	applied  []store.ApplyInput
}

type sfMemSource struct {
	info   store.SourceInfo
	missed int
}

func newSFMemApplier() *sfMemApplier {
	return &sfMemApplier{sources: map[string]sfMemSource{}}
}

func (m *sfMemApplier) LoadCompanyLadder(_ context.Context, started time.Time) (*extract.CompanyLadder, error) {
	if m.ladder == nil {
		m.ladder = extract.NewCompanyLadder(started)
	}
	return m.ladder, nil
}

func (m *sfMemApplier) LoadEmployerBoilerplate(context.Context, int64, int64, []string) (jd.Boilerplate, error) {
	return jd.Boilerplate{}, nil
}

func (m *sfMemApplier) EnsureBoard(context.Context, string, string, string, string, string, string, string, bool) (int64, int64, error) {
	return 1, 7, nil
}

func (m *sfMemApplier) BoardETag(context.Context, int64) (string, string, error) {
	return "", filter.RulesVersion, nil
}

func (m *sfMemApplier) KnownSources(context.Context, int64) (map[string]store.SourceInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]store.SourceInfo, len(m.sources))
	for id, s := range m.sources {
		out[id] = s.info
	}
	return out, nil
}

func (m *sfMemApplier) DetailWaiting(context.Context, int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.waiting...), nil
}

func (m *sfMemApplier) ListExclusions(context.Context, int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.excluded...), nil
}

func (m *sfMemApplier) ApplyBoard(_ context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.applied = append(m.applied, in)
	if in.DetailWaiting != nil {
		m.waiting = append([]string(nil), in.DetailWaiting...)
	}
	if in.ListExcluded != nil {
		m.excluded = append([]string(nil), in.ListExcluded...)
	}
	var res store.ApplyResult
	present := map[string]bool{}
	for _, id := range in.PresentSourceIDs {
		present[id] = true
	}
	for _, p := range in.Postings {
		present[p.SourceJobID] = true
		info := store.SourceInfo{
			Stored:        true,
			ListSignature: p.ListSignature,
			Title:         p.Title,
			JobType:       p.JobType,
			Domains:       p.Domains,
			Subdomains:    p.Subdomains,
			Locations:     p.Locations,
			CountryCodes:  p.CountryCodes,
			WorkMode:      p.WorkMode,
			RemoteScope:   p.RemoteScope,
			RequisitionID: p.RequisitionID,
			ApplyURL:      p.ApplyURL,
			ApplyNorm:     p.ApplyNorm,
		}
		if _, ok := m.sources[p.SourceJobID]; ok {
			res.Updated++
		} else {
			res.New++
		}
		m.sources[p.SourceJobID] = sfMemSource{info: info}
	}
	if !in.Truncated {
		for id, s := range m.sources {
			if present[id] {
				if s.missed != 0 {
					s.missed = 0
					m.sources[id] = s
				}
				continue
			}
			s.missed++
			if s.missed >= 2 {
				delete(m.sources, id)
				m.expired = append(m.expired, id)
				res.Expired++
			} else {
				m.sources[id] = s
			}
		}
	}
	return res, nil
}

func (m *sfMemApplier) MarkBoardFailure(context.Context, int64, string, string) error { return nil }
func (m *sfMemApplier) NoteBoardEffort(context.Context, int64, time.Duration, int) error {
	return nil
}
func (m *sfMemApplier) SaveRun(context.Context, store.RunRecord) error { return nil }

func TestSFSitemap6000AddressesMultiRun(t *testing.T) {
	// 6,000-address sitemap:
	// - 500 India tech Tier 1 (1..500)
	// - 200 placeless sure-tech Tier 2 (501..700)
	// - 5,300 Chinese / foreign (701..6000)
	var xmlBuf strings.Builder
	xmlBuf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&xmlBuf, `<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer-MH-411001/%d/</loc><lastmod>2026-12-20</lastmod></url>`, i)
	}
	for i := 501; i <= 700; i++ {
		fmt.Fprintf(&xmlBuf, `<url><loc>https://jobs.fable.test/TataPowerDelhi/job/Backend-Developer/%d/</loc><lastmod>2026-12-20</lastmod></url>`, i)
	}
	for i := 701; i <= 6000; i++ {
		fmt.Fprintf(&xmlBuf, `<url><loc>https://jobs.fable.test/job/Shanghai-Engineer-200000/%d/</loc><lastmod>2026-12-20</lastmod></url>`, i)
	}
	xmlBuf.WriteString(`</urlset>`)
	sitemapData := []byte(xmlBuf.String())

	var detailCalls atomic.Int64
	var mu sync.Mutex
	var pageLog []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/services/") {
			t.Fatalf("forbidden /services/ requested: %s", r.URL.Path)
		}
		switch {
		case r.URL.Path == "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /services/\n"))
		case r.URL.Path == "/search/":
			_, _ = w.Write([]byte("<html></html>"))
		case r.URL.Path == "/sitemap.xml":
			_, _ = w.Write(sitemapData)
		case strings.Contains(r.URL.Path, "/job/"):
			detailCalls.Add(1)
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			id := parts[len(parts)-1]
			mu.Lock()
			pageLog = append(pageLog, id)
			mu.Unlock()
			_, _ = fmt.Fprintf(w, `<html><body><h1><span itemprop="title">Software Engineer %s</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span class="joblayouttoken-label">Request ID:</span><span>REQ-%s</span><span itemprop="description">Build Go and PostgreSQL services.</span></body></html>`, id, id)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	mem := newSFMemApplier()
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}

	runPass := func() ([]string, Summary) {
		detailCalls.Store(0)
		mu.Lock()
		pageLog = nil
		mu.Unlock()
		sum, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL})
		if err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), pageLog...), sum
	}

	// Run 1: 0 stored -> 300 Tier 1 pages fetched (1..300), 400 waiting.
	log1, sum1 := runPass()
	if sum1.BoardsOK != 1 || len(log1) != 300 || len(mem.sources) != 300 || len(mem.waiting) != 400 {
		t.Fatalf("run1 calls=%d ok=%d stored=%d waiting=%d", len(log1), sum1.BoardsOK, len(mem.sources), len(mem.waiting))
	}
	for _, id := range log1 {
		if n, err := strconv.Atoi(id); err == nil && n > 500 {
			t.Fatalf("run1 fetched Tier 2 placeless before Tier 1 exhausted: %s", id)
		}
	}

	// Run 2: 40 stored open jobs re-checked + 260 waiting fetched (200 remaining Tier 1 + 60 Tier 2) = 300 pages.
	log2, _ := runPass()
	if len(log2) != 300 || len(mem.sources) != 560 || len(mem.waiting) != 140 {
		t.Fatalf("run2 calls=%d stored=%d waiting=%d", len(log2), len(mem.sources), len(mem.waiting))
	}

	// Run 3: 40 stored open jobs re-checked (oldest unchecked: from 41..80) + 140 remaining Tier 2 fetched = 180 pages.
	log3, _ := runPass()
	if len(log3) != 180 || len(mem.sources) != 700 || len(mem.waiting) != 0 {
		t.Fatalf("run3 calls=%d stored=%d waiting=%d", len(log3), len(mem.sources), len(mem.waiting))
	}

	// Run 4: all 700 stored, 0 new -> checks exactly 40 stored open jobs, longest unchecked first.
	log4, _ := runPass()
	if len(log4) != 40 {
		t.Fatalf("run4 expected 40 rechecks, got %d", len(log4))
	}
}

func TestSFSitemapForeignPageIndianAddress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case "/search/":
			_, _ = w.Write([]byte("<html></html>"))
		case "/sitemap.xml":
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://jobs.fable.test/job/Bangalore-Software-Engineer/301/</loc></url></urlset>`))
		case "/job/Bangalore-Software-Engineer/301/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>Germany - Berlin</span><span itemprop="description">Build Go APIs in Berlin.</span></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	mem := newSFMemApplier()
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}
	sum, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL})
	if err != nil || sum.BoardsOK != 1 || sum.Kept != 0 || sum.DropLocation != 1 || len(mem.sources) != 0 {
		t.Fatalf("err=%v sum=%+v stored=%d", err, sum, len(mem.sources))
	}
}

func TestSFSitemapGonePageTwoMisses(t *testing.T) {
	var mode atomic.Int32 // 0=open, 1=gone (404, redirect, unavailable text)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case "/search/":
			_, _ = w.Write([]byte("<html></html>"))
		case "/sitemap.xml":
			if mode.Load() == 1 {
				// 405 disappears from the sitemap; 401..403 remain in the sitemap.
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
					<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer/401/</loc></url>
					<url><loc>https://jobs.fable.test/job/Pune-Backend-Developer/402/</loc></url>
					<url><loc>https://jobs.fable.test/job/Pune-Platform-Engineer/403/</loc></url>
					<url><loc>https://jobs.fable.test/job/Pune-Cloud-Engineer/404/</loc></url>
				</urlset>`))
				return
			}
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
				<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer/401/</loc></url>
				<url><loc>https://jobs.fable.test/job/Pune-Backend-Developer/402/</loc></url>
				<url><loc>https://jobs.fable.test/job/Pune-Platform-Engineer/403/</loc></url>
				<url><loc>https://jobs.fable.test/job/Pune-Cloud-Engineer/404/</loc></url>
				<url><loc>https://jobs.fable.test/job/Pune-Data-Engineer/405/</loc></url>
			</urlset>`))
		case "/job/Pune-Software-Engineer/401/":
			if mode.Load() == 1 {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs.</span></body></html>`))
		case "/job/Pune-Backend-Developer/402/":
			if mode.Load() == 1 {
				http.Redirect(w, r, "/job/Pune-Cloud-Engineer/404/", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Backend Developer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs.</span></body></html>`))
		case "/job/Pune-Platform-Engineer/403/":
			if mode.Load() == 1 {
				_, _ = w.Write([]byte(`<html><body><div>This job is no longer available.</div></body></html>`))
				return
			}
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Platform Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs.</span></body></html>`))
		case "/job/Pune-Cloud-Engineer/404/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Cloud Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs.</span></body></html>`))
		case "/job/Pune-Data-Engineer/405/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Data Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go pipelines.</span></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	mem := newSFMemApplier()
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}

	run := func() Summary {
		sum, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL})
		if err != nil {
			t.Fatal(err)
		}
		return sum
	}

	// Run 1: all 5 stored
	if s := run(); s.New != 5 || len(mem.sources) != 5 {
		t.Fatalf("run1: %+v sources=%d", s, len(mem.sources))
	}

	// Run 2: 401, 403 and 405 get one miss. The different-title redirect for 402 waits.
	mode.Store(1)
	if s := run(); s.Expired != 0 || len(mem.sources) != 5 {
		t.Fatalf("run2 expected 0 expired, got %+v", s)
	}

	// Run 3: Only confirmed misses expire. The mismatch stays present alongside 404.
	if s := run(); s.Expired != 3 || len(mem.sources) != 2 {
		t.Fatalf("run3 expected 3 expired, got %+v sources=%d", s, len(mem.sources))
	}
	if job, ok := mem.sources["402"]; !ok || job.missed != 0 || len(mem.waiting) != 1 || mem.waiting[0] != "402" {
		t.Fatalf("mismatched redirect should wait without a miss: stored=%t misses=%d queue=%v", ok, job.missed, mem.waiting)
	}
	if _, ok := mem.sources["404"]; !ok {
		t.Fatalf("expected 404 to stay open, sources=%+v", mem.sources)
	}
}

func TestSFSitemapHalfMissingClosesNothing(t *testing.T) {
	var halfMissing atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case r.URL.Path == "/search/":
			_, _ = w.Write([]byte("<html></html>"))
		case r.URL.Path == "/sitemap.xml":
			n := 10
			if halfMissing.Load() {
				n = 4
			}
			var buf strings.Builder
			buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
			for i := 1; i <= n; i++ {
				fmt.Fprintf(&buf, `<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer/%d/</loc></url>`, i)
			}
			buf.WriteString(`</urlset>`)
			_, _ = w.Write([]byte(buf.String()))
		case strings.Contains(r.URL.Path, "/job/"):
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs.</span></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	mem := newSFMemApplier()
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}

	if s, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL}); err != nil || s.New != 10 {
		t.Fatalf("run1: %+v err=%v", s, err)
	}
	halfMissing.Store(true)
	for run := 2; run <= 3; run++ {
		s, err := Run(context.Background(), Options{Client: sfTestClient(), Applier: mem, Seeds: []seed.Board{b}, BaseURL: srv.URL})
		if err != nil || s.BoardsTruncated != 1 || s.Expired != 0 || len(mem.sources) != 10 {
			t.Fatalf("run%d expected truncated & 0 expired, got %+v err=%v sources=%d", run, s, err, len(mem.sources))
		}
	}
}

func TestSFSitemapVerifyCountTech(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
		case "/search/":
			_, _ = w.Write([]byte("<html></html>"))
		case "/sitemap.xml":
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
				<url><loc>https://jobs.fable.test/job/Pune-Software-Engineer/1/</loc></url>
				<url><loc>https://jobs.fable.test/job/Bangalore-Software-Engineer/2/</loc></url>
				<url><loc>https://jobs.fable.test/job/Shanghai-Engineer-200000/3/</loc></url>
			</urlset>`))
		case "/job/Pune-Software-Engineer/1/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span class="joblayouttoken-label">Contract Type:</span><span>Permanent</span><span itemprop="description">Build Go APIs and PostgreSQL backends.</span></body></html>`))
		case "/job/Bangalore-Software-Engineer/2/":
			_, _ = w.Write([]byte(`<html><body><h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>Germany - Munich</span><span itemprop="description">Build Go APIs in Munich.</span></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}
	lines, err := Verify(context.Background(), Options{Client: sfTestClient(), BaseURL: srv.URL, CountTech: true, Seeds: []seed.Board{b}})
	if err != nil || len(lines) != 1 {
		t.Fatalf("err=%v lines=%+v", err, lines)
	}
	got := lines[0]
	if got.Status != "ok" || got.India != 1 || got.Tech != 1 || got.Sample == nil || !got.Sample.Complete {
		t.Fatalf("unexpected verify line: %+v sample=%+v", got, got.Sample)
	}
}

func TestSFSitemapTitleOnlyWaiting(t *testing.T) {
	var day atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			fmt.Fprint(w, "<urlset>")
			add := func(title string, id int) {
				fmt.Fprintf(w, "<url><loc>https://jobs.fable.test/job/%s/%d/</loc></url>", title, id)
			}
			if day.Load() == 2 {
				add("Principal-Engineer", 303)
				add("Pune-Principal-Engineer", 304)
				add("Software-Engineer", 305)
			}
			add("Principal-Engineer", 301)
			add("Principal-Engineer", 302)
			for i := 1; i <= 300; i++ {
				add("Software-Engineer", i)
			}
			fmt.Fprint(w, "</urlset>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	b := seed.Board{Domain: "fable.test", Token: "jobs.fable.test"}
	stored := map[string]string{}
	var waiting []string
	for d := 1; d <= 2; d++ {
		day.Store(int32(d))
		res, err := enterprise.Source(platform.SuccessFactors).Fetch(ctx, sfTestClient(), platform.Board{Token: b.Token})
		if err != nil {
			t.Fatal(err)
		}
		waitingFirst(res.Postings, waiting)
		var budget detailBudget
		var fetched, pending []string
		for _, p := range res.Postings {
			id := p.SourceJobID
			if stored[id] == p.ListSignature {
				continue
			}
			if budget.take(b) {
				stored[id] = p.ListSignature
				fetched = append(fetched, id)
			} else {
				pending = append(pending, id)
			}
		}
		if d == 1 && (len(fetched) != 300 || strings.Join(pending, ",") != "301,302") {
			t.Fatalf("day one fetched=%d waiting=%v", len(fetched), pending)
		}
		if d == 2 && strings.Join(fetched, ",") != "305,304,301,302,303" {
			t.Fatalf("day two %v", fetched)
		}
		waiting = pending
	}
}

func TestSFFeedSwitch(t *testing.T) {
	const link = "https://jobs.fable.test/job/Pune-Software-Engineer/71/"
	const feed = `<rss xmlns:g="http://base.google.com/ns/1.0"><channel><item><title>Software Engineer (Pune, IN)</title><link>` + link + `?src=rss</link><g:location>Pune, IN</g:location><description><![CDATA[&lt;p&gt;Build Go APIs and PostgreSQL backends.&lt;/p&gt;]]></description></item></channel></rss>`
	var doc atomic.Value
	doc.Store("<urlset><url><loc>" + link + "</loc></url></urlset>")
	var details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			w.Header().Set("Content-Encoding", "gzip")
			z := gzip.NewWriter(w)
			fmt.Fprint(z, doc.Load().(string))
			if err := z.Close(); err != nil {
				t.Error(err)
			}
		case "/job/Pune-Software-Engineer/71/":
			details.Add(1)
			fmt.Fprint(w, `<h1><span itemprop="title">Software Engineer</span></h1><span class="joblayouttoken-label">Job Location:</span><span>India - Pune</span><span itemprop="description">Build Go APIs and PostgreSQL backends.</span>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	mem := newSFMemApplier()
	opt := Options{Client: sfTestClient(), Applier: mem, BaseURL: srv.URL, Seeds: []seed.Board{{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: "jobs.fable.test"}}}
	run := func(writes int) {
		t.Helper()
		sum, err := Run(context.Background(), opt)
		if err != nil || sum.BoardsOK != 1 || len(mem.sources) != 1 || mem.sources["71"].info.ApplyURL != link || len(mem.expired) != 0 || details.Load() != 1 || len(mem.applied[len(mem.applied)-1].Postings) != writes {
			t.Fatalf("err=%v summary=%+v details=%d writes wanted=%d", err, sum, details.Load(), writes)
		}
	}
	run(1)
	doc.Store(feed)
	opt.CountTech = true
	lines, err := Verify(context.Background(), opt)
	if err != nil || len(lines) != 1 || lines[0].Tech != 1 || lines[0].India != 1 || lines[0].Sample == nil || !lines[0].Sample.Complete {
		t.Fatalf("%v %+v", err, lines)
	}
	opt.CountTech = false
	run(1)
	run(0)
	doc.Store(strings.Replace(feed, "Build", "Design", 1))
	run(1)
	doc.Store(feed + "<broken>")
	for range 2 {
		before := len(mem.applied)
		if _, err := Run(context.Background(), opt); err != nil || len(mem.applied) != before+1 || !mem.applied[before].Truncated {
			t.Fatalf("malformed feed did not yield an incomplete observation: %v", err)
		}
	}
	if len(mem.sources) != 1 || mem.sources["71"].missed != 0 || details.Load() != 1 {
		t.Fatal("partial feed lost a job or opened a page")
	}
}
