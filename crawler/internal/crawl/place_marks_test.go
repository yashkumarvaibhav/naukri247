package crawl

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

// Spend slots as a sibling site would, without accessing private counters.
func spendLinkDetails(t *testing.T, budget *careerpage.DetailBudget, count int) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/work":
			for i := range count {
				fmt.Fprintf(w, `<a href="/jobs/%d">Backend Engineer</a>`, i)
			}
		default:
			fmt.Fprint(w, `<h1>Backend Engineer</h1><p>Location: Pune</p>Requirements: Java and SQL. Apply now`)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(t.Context(), srv.URL)
	b := platform.Board{Token: "https://careers.fern.test/work", Site: "links"}
	r, err := (careerpage.Source{Budget: budget}).Fetch(ctx, sfTestClient(), b)
	if err != nil || r.Truncated || len(r.Postings) != count {
		t.Fatalf("spent %d/%d slots, truncated=%t err=%v", len(r.Postings), count, r.Truncated, err)
	}
}

// Old place decisions must not consume the last available read ahead
// of a new job, even if the new job is listed on a later page.
func TestLinkPlaceMarkBudget(t *testing.T) {
	var old, fresh, tech atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
			return
		case "/work":
			_, _ = io.WriteString(w, `<a href="/job/old">Software Engineer</a><a href="/job/tech">Backend Engineer</a><a rel="next" href="?page=2">Next</a>`)
		case "/work?page=2":
			_, _ = io.WriteString(w, `<a href="/job/new">Data Engineer</a>`)
		case "/job/old":
			old.Add(1)
			_, _ = io.WriteString(w, `<h1>Software Engineer</h1>Location: London, GB<br>Requirements: Go and SQL. Apply now`)
		case "/job/new":
			fresh.Add(1)
			_, _ = io.WriteString(w, `<h1>Data Engineer</h1>Location: Pune<br>Requirements: Python and SQL. Apply now`)
		case "/job/tech":
			tech.Add(1)
		default:
			t.Errorf("unexpected %s", r.URL.RequestURI())
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(t.Context(), srv.URL)
	b := seed.Board{Platform: platform.CareerPage, Token: "https://jobs.fern.test/work", Site: "links", Domain: "fern.test"}
	a := &fakeApply{}
	opt := Options{Applier: a, careerDetails: new(sync.Map), Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }})}
	pb := boardOf(b, opt)
	list, err := (careerpage.Source{Known: func(*platform.Posting) bool { return true }}).Fetch(ctx, opt.Client, pb)
	if err != nil || len(list.Postings) != 3 {
		t.Fatalf("list %+v %v", list, err)
	}
	legacy := "location:" + list.Postings[0].ListSignature
	other := list.Postings[1].ListSignature
	h := sourceHistory{excluded: map[string]bool{legacy: true, other: true}, sources: map[string]store.SourceInfo{}}
	for pass := 1; pass <= 3; pass++ {
		budget := new(careerpage.DetailBudget)
		if pass == 1 {
			spendLinkDetails(t, budget, careerpage.MaxDetails-1)
		}
		opt.careerDetails.Store(b.Domain, budget)
		r := finish(ctx, opt, b, nil, pb, 1, 2, h, nil)
		if !r.ok || r.truncated != (pass == 1) || old.Load() != int32(min(pass-1, 1)) || fresh.Load() != 1 || tech.Load() != 0 ||
			!slices.Contains(a.last.ListExcluded, legacy) || !slices.Contains(a.last.ListExcluded, other) {
			t.Fatalf("pass %d old=%d fresh=%d tech=%d marks=%v %s", pass, old.Load(), fresh.Load(), tech.Load(), a.last.ListExcluded, r.line)
		}
		h.excluded = map[string]bool{}
		for _, key := range a.last.ListExcluded {
			h.excluded[key] = true
		}
		for _, p := range a.last.Postings {
			// Like Store.touchSource, retain the proved signature on body reuse.
			if p.ListSignature == "" {
				p.ListSignature = h.sources[p.SourceJobID].ListSignature
			}
			h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, ApplyURL: p.ApplyURL, Locations: p.Locations, CountryCodes: p.CountryCodes}
		}
	}
}

type placeBudgetFixture struct{ enterpriseFixture }

func (f *placeBudgetFixture) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	r, err := f.enterpriseFixture.Fetch(ctx, c, b)
	r.Postings = r.Postings[:3]
	return r, err
}

func TestEnterprisePlaceMarkBudget(t *testing.T) {
	b := seed.Board{Platform: platform.SuccessFactors, Domain: "fern.test"}
	a := &fakeApply{}
	h := sourceHistory{excluded: map[string]bool{"location:sig0": true, "sig1": true}, waiting: []string{"0"}, sources: map[string]store.SourceInfo{
		"0": {Stored: true, GeoRejected: true, ListSignature: "sig0"},
	}}
	for pass := 1; pass <= 3; pass++ {
		f := &placeBudgetFixture{}
		f.partial = pass > 1
		opt := Options{Applier: a, budget: &detailBudget{used: map[string]int{b.Domain: 299}}}
		r := finish(t.Context(), opt, b, f, platform.Board{}, 1, 2, h, nil)
		want := [][]string{{"2"}, {"0"}, nil}[pass-1]
		if !r.ok || !slices.Equal(f.calls, want) || !slices.Contains(a.last.ListExcluded, "sig1") || slices.Contains(a.last.ListExcluded, "location:sig0") != (pass == 1) {
			t.Fatalf("pass %d reads=%v marks=%v %s", pass, f.calls, a.last.ListExcluded, r.line)
		}
		h.waiting = a.last.DetailWaiting
		h.excluded = map[string]bool{}
		for _, key := range a.last.ListExcluded {
			h.excluded[key] = true
		}
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature}
		}
	}
}

// Hold the second site's list until the first site has had a chance to
// request its old detail. Both sites share the same 300-read employer cap.
type twoSiteMarks struct {
	fakeApply
	early chan struct{}
}

func (a *twoSiteMarks) EnsureBoard(ctx context.Context, company, domain, kind, token, tenant, site, wd string, india bool) (int64, int64, error) {
	if kind == platform.BambooHR {
		select {
		case <-a.early:
		case <-time.After(500 * time.Millisecond):
		}
		return 1, 8, nil
	}
	return 1, 7, nil
}

func TestSharedPlaceMarkPriority(t *testing.T) {
	const address = "https://jobs.fern.test/job/Software-Engineer/101/"
	a := &twoSiteMarks{early: make(chan struct{})}
	a.excluded = []string{fmt.Sprintf("location:sf1:%x", sha256.Sum256([]byte(address)))}
	var order atomic.Int32
	var first, second atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			fmt.Fprintf(w, "<urlset><url><loc>%s</loc></url></urlset>", address)
		case "/job/Software-Engineer/101/":
			second.Store(order.Add(1))
			close(a.early)
			fmt.Fprint(w, `<h1>Software Engineer</h1><span itemprop="jobLocation">London, GB</span><div itemprop="description">Build Go APIs.</div>`)
		case "/careers/list":
			fmt.Fprint(w, `{"result":[{"id":202,"jobOpeningName":"Data Engineer","location":{"city":"Pune","country":"India"}}]}`)
		case "/careers/202/detail":
			first.Store(order.Add(1))
			fmt.Fprint(w, `{"result":{"jobOpening":{"description":"Design SQL data pipelines in Python."}}}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	boards := []seed.Board{
		{Company: "Fern", Domain: "fern.test", Platform: platform.SuccessFactors, Token: "jobs.fern.test"},
		{Company: "Fern", Domain: "fern.test", Platform: platform.BambooHR, Token: "fern.bamboohr.com"},
	}
	sum, err := Run(t.Context(), Options{Client: sfTestClient(), BaseURL: srv.URL, Applier: a, Seeds: boards, Out: io.Discard})
	if err != nil || sum.BoardsOK != 2 || first.Load() != 1 || second.Load() != 2 {
		t.Fatalf("new detail #%d old detail #%d %s %v", first.Load(), second.Load(), sum.String(), err)
	}
}

func TestPlacePriorityBeyondWorkerCount(t *testing.T) {
	for _, kind := range []string{platform.SuccessFactors, platform.CareerPage} {
		boards := make([]seed.Board, 65)
		for i := range boards {
			boards[i] = seed.Board{Platform: kind, Site: "links", Domain: "fern.test", Token: fmt.Sprint(i)}
		}
		var ordinary atomic.Int32
		results := runBoardPass(boards, func(b seed.Board, wait func()) boardOutcome {
			ordinary.Add(1)
			if b.Token != "64" { // The last board exits without any rechecks.
				if wait == nil {
					t.Error("missing shared detail group")
					return boardOutcome{}
				}
				wait()
				wait()
				if ordinary.Load() != 65 {
					t.Errorf("only %d ordinary queues ran", ordinary.Load())
				}
			}
			return boardOutcome{board: b}
		})
		timeout := time.After(10 * time.Second)
		for range boards {
			select {
			case <-results:
			case <-timeout:
				t.Fatal("waiting sites occupied the worker pool")
			}
		}
	}
}
