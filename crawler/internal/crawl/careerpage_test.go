package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestCareerPageRefreshAndAdmission(t *testing.T) {
	var details, revision atomic.Int32
	var partial atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /blocked\n")
		case "/work":
			if partial.Load() {
				_, _ = io.WriteString(w, `<button rel="next">More jobs</button>`)
			}
			_, _ = fmt.Fprintf(w, `<a href="/jobs/1">Backend Engineer <span>Apply %d</span></a>`, revision.Load())
		case "/jobs/1":
			details.Add(1)
			_, _ = io.WriteString(w, "<p>Location: Pune</p>Requirements: Java and SQL. Apply now")
		case "/jobs":
			_, _ = io.WriteString(w, "<h2>Backend Engineer</h2><p>Location: Pune</p>Requirements: Java. Apply now<h2>Software Engineer</h2><p>Location: London, UK</p>Requirements: Go. Apply now<h2>Data Engineer</h2>Requirements: SQL. Apply now")
		case "/move":
			http.Redirect(w, r, "https://elsewhere.example/careers", http.StatusFound)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: "links", Token: "https://lilac.example/work", IndiaBased: false}
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	options := func() Options {
		return Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), Applier: fake, Out: io.Discard, Seeds: []seed.Board{b}, BaseURL: srv.URL, CountTech: true}
	}
	for i, want := range []int32{1, 1, 2} {
		if i == 2 {
			revision.Add(1)
		}
		sum, err := Run(context.Background(), options())
		if err != nil || sum.Kept != 1 || details.Load() != want {
			t.Fatalf("pass %d: %+v %v details %d", i, sum, err, details.Load())
		}
		p := fake.last.Postings[0]
		if i == 0 {
			fake.known[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, Title: p.Title, Locations: p.Locations, CountryCodes: p.CountryCodes, Domains: p.Domains, ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm}
		}
		if _, ok := fake.known[p.SourceJobID]; !ok {
			t.Fatal("job identity changed")
		}
	}
	partial.Store(true)
	fake.known = map[string]store.SourceInfo{}
	for pass := range 2 {
		sum, err := Run(context.Background(), options())
		if err != nil || sum.BoardsTruncated != 1 || len(fake.last.Postings) != 1 || len(fake.last.ConfirmedPartialIDs) != 1 || details.Load() != 3 {
			t.Fatalf("partial links pass %d: %+v details=%d err=%v", pass, sum, details.Load(), err)
		}
		p := fake.last.Postings[0]
		if fake.last.ConfirmedPartialIDs[0] != p.SourceJobID {
			t.Fatal("confirmed a different listing")
		}
		fake.known[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, Title: p.Title, Locations: p.Locations, CountryCodes: p.CountryCodes, Domains: p.Domains, ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm}
	}
	b.IndiaBased = true
	b.Site = "page"
	b.Token = "https://lilac.example/jobs"
	lines, err := Verify(context.Background(), options())
	if err != nil || len(lines) != 1 || lines[0].Tech != 1 || lines[0].Sample.OutsideIndia != 1 || lines[0].Sample.UnresolvedLocation != 1 {
		t.Fatal(lines, err)
	}
	for _, p := range []string{"blocked", "move"} {
		b.Token = "https://lilac.example/" + p
		if sum, err := Run(context.Background(), options()); err != nil || sum.BoardsFailed != 1 {
			t.Fatal(sum, err)
		}
	}
}
