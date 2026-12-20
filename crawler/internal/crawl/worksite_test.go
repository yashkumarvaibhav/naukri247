package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestWorkableMixedWorksiteRecheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		_, _ = io.WriteString(w, `{"jobs":[{"shortcode":"A","title":"Software Engineer (Saudi Arabia)",
			"locations":[{"city":"Chennai","countryCode":"IN"},{"city":"Al Khobar","countryCode":"SA"}],
			"description":"<p>Build APIs.</p><p>Willingness to work in Saudi Arabia and adapt to local work conditions.</p>"}]}`)
	}))
	defer srv.Close()
	fake := &fakeApply{known: map[string]store.SourceInfo{"A": {Stored: true, Domains: []string{"software_it"}}}}
	opt := Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Example", Domain: "example.test", Platform: "workable", Token: "example"}}}
	sum, err := Run(context.Background(), opt)
	if err != nil || sum.DropLocation != 1 || sum.DropTech != 0 || len(fake.postings) != 0 ||
		len(fake.last.ScopeUpdates) != 1 || !fake.last.ScopeUpdates[0].ReplaceGeography {
		t.Fatalf("summary=%+v updates=%+v err=%v", sum, fake.last.ScopeUpdates, err)
	}
	opt.CountTech = true
	lines, err := Verify(context.Background(), opt)
	if err != nil || len(lines) != 1 || lines[0].Tech != 0 || lines[0].Status != "empty" {
		t.Fatalf("verification=%+v err=%v", lines, err)
	}
}

func TestWorksiteRefreshUnchangedList(t *testing.T) {
	var body atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			return
		case strings.Contains(r.URL.Path, "/job/"):
			if body.Load() == "unavailable" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = fmt.Fprintf(w, `{"jobPostingInfo":{"jobDescription":%q,"location":"Bengaluru","country":{"descriptor":"India"}}}`, body.Load())
		default:
			_, _ = io.WriteString(w, `{"total":1,"jobPostings":[{"title":"Backend Engineer (Saudi Arabia)","externalPath":"/job/Bengaluru/Engineer_JR1","locationsText":"Bengaluru","bulletFields":["JR1"]}]}`)
		}
	}))
	defer srv.Close()
	known := map[string]store.SourceInfo{}
	for i, text := range []string{"Build APIs in India.", "The work location would be at Al Khobar, Saudi Arabia.", "unavailable", "Candidates must work in Saudi Arabia or India."} {
		body.Store(text)
		fake := &fakeApply{known: known}
		sum, err := Run(context.Background(), Options{
			Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Example", Domain: "example.test", Platform: "workday", Tenant: "example", Site: "Careers", WD: "wd5"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		switch i {
		case 1:
			if sum.DropLocation != 1 || len(fake.last.ScopeUpdates) != 1 || !fake.last.ScopeUpdates[0].ReplaceGeography {
				t.Fatalf("fresh requirement missed: %+v", sum)
			}
		case 2:
			if sum.BoardsTruncated != 1 || len(fake.last.ScopeUpdates) != 0 || len(fake.postings) != 0 {
				t.Fatalf("failed detail changed prior decision: %+v", sum)
			}
		default:
			if len(fake.postings) != 1 || fake.postings[0].Plain != text || fake.postings[0].ListSignature == "" {
				t.Fatalf("pass %d did not use current description: %+v", i, fake.postings)
			}
			row := fake.postings[0]
			known[row.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: row.ListSignature, Domains: row.Domains}
		}
	}
}

func TestWorksiteRemoteDetailProtectsIndia(t *testing.T) {
	const text = "This position requires working in Saudi Arabia."
	list := filter.Decide([]filter.Loc{{City: "Chennai", Country: "IN"}}, false)
	p := platform.Posting{Title: "Backend Engineer (Saudi Arabia)", Locations: []platform.Location{
		{City: "Chennai", Country: "IN"}, {Text: "Remote worldwide"},
	}}
	if confirmedWorksite(list, p, text) {
		t.Fatal("lost worldwide option added by detail")
	}
	p.Locations = p.Locations[:1]
	p.Workplace = "remote"
	if confirmedWorksite(list, p, text) {
		t.Fatal("lost structured remote workplace")
	}
	p.Workplace = "onsite"
	if !confirmedWorksite(list, p, text) {
		t.Fatal("missing confirmed requirement")
	}
}

func TestWorksiteHybridTitle(t *testing.T) {
	const required = "Candidates must work in Saudi Arabia."
	locs := []platform.Location{{City: "Chennai", Country: "IN"}, {City: "Al Khobar", Country: "SA"}}
	for _, tc := range []struct {
		title   string
		exclude bool
	}{
		{"Engineer (Hybrid) (Saudi Arabia)", false},
		{"Hybrid Cloud Engineer (Saudi Arabia)", true},
	} {
		p := platform.Posting{Title: tc.title, Locations: locs}
		list := filter.DecidePosting(p.Title, toLocs(p.Locations), false)
		if got := confirmedWorksite(list, p, required); got != tc.exclude {
			t.Errorf("%q: confirmed=%t, want %t", tc.title, got, tc.exclude)
		}
	}
}
