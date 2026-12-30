package crawl

import (
	"context"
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
		counter := new(atomic.Int64)
		if pass == 1 {
			counter.Store(careerpage.MaxDetails - 1)
		}
		opt.careerDetails.Store(b.Domain, counter)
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
