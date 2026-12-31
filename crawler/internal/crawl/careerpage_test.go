package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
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

func TestCareerCardSecondPageStop(t *testing.T) {
	for _, tc := range []struct {
		reason      string
		code        int
		wantDetails int32
	}{
		{"challenged", 200, 2},
		{"http_403", 403, 2},
		{"http_429", 429, 2},
		{"robots", 0, 1},
		{"cancelled", 0, 2},
		{"retry_after_too_long", 503, 2},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var lists, details atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
					if tc.reason == "robots" {
						_, _ = io.WriteString(w, "User-agent: *\nDisallow: /jobs/2\n")
					}
				case "/work":
					lists.Add(1)
					for i, title := range []string{"Data Engineer", "Backend Engineer", "Software Engineer"} {
						_, _ = fmt.Fprintf(w, `<article><div><h3>%s</h3><p>Location: Pune</p><p>Full time</p><p>Maintain the bronze queue.</p></div><div><a href="/jobs/%d">Apply</a></div></article>`, title, i+1)
					}
				case "/jobs/1":
					details.Add(1)
					_, _ = io.WriteString(w, "<h1>Data Engineer</h1>")
				case "/jobs/2":
					details.Add(1)
					if tc.reason == "cancelled" {
						cancel()
						<-r.Context().Done()
						return
					}
					if tc.code == 0 {
						t.Error("requested disallowed page")
						return
					}
					w.Header().Set("Content-Type", "text/html")
					w.Header().Set("Retry-After", "99999")
					w.WriteHeader(tc.code)
					if tc.reason == "challenged" {
						_, _ = io.WriteString(w, "<html><title>Just a moment...</title></html>")
					}
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			fake := &fakeApply{}
			var out strings.Builder
			b := seed.Board{Company: "Violet Works", Domain: "violet.example", Platform: platform.CareerPage, Site: "page", Token: "https://violet.example/work", IndiaBased: true}
			sum, err := Run(ctx, Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), Applier: fake, Out: &out, Seeds: []seed.Board{b}, BaseURL: srv.URL})
			if err != nil || lists.Load() != 1 || details.Load() != tc.wantDetails || len(sum.Deferred429)+len(sum.DeferredRobots) != 0 {
				t.Fatalf("lists=%d details=%d err=%v output=%s", lists.Load(), details.Load(), err, out.String())
			}
			if tc.reason == "cancelled" {
				if fake.applied != 0 || sum.BoardsOK != 0 || sum.BoardsFailed != 1 || len(sum.Failures) != 1 || sum.Failures[0].Reason != "cancelled" || !strings.Contains(out.String(), "status=cancelled") {
					t.Fatalf("applied=%d failures=%v output=%s", fake.applied, sum.Failures, out.String())
				}
				return
			}
			if fake.applied != 1 || len(fake.failed) != 0 || sum.BoardsOK != 1 || sum.BoardsFailed != 0 ||
				sum.Seen != 3 || sum.New != 3 || !fake.run.CatalogRefresh || len(fake.run.Boards) != 1 ||
				fake.run.Boards[0].Outcome != "ok" || fake.run.Boards[0].New != 3 {
				t.Fatalf("listing changed: %s records=%v output=%s", sum.String(), fake.run.Boards, out.String())
			}
			wantFailures, wantChallenges := 1, 0
			if tc.reason == "robots" {
				wantFailures = 0
			}
			if tc.reason == "challenged" {
				wantChallenges = 1
			}
			if len(sum.Failures) != wantFailures || sum.Challenged != wantChallenges ||
				sum.Platforms[b.Platform].Challenged != wantChallenges ||
				!strings.Contains(out.String(), "detail_issue="+tc.reason) {
				t.Fatalf("%s failures=%v output=%s", sum.String(), sum.Failures, out.String())
			}
			if wantFailures == 1 && (sum.Failures[0].Reason != tc.reason ||
				!strings.Contains(sum.Failures[0].Note, "list read, job pages refused") ||
				!strings.Contains(out.String(), sum.Failures[0].Note)) {
				t.Fatalf("%s failures=%v output=%s", sum.String(), sum.Failures, out.String())
			}
		})
	}
}

func TestCardStopSharedWithLatePass(t *testing.T) {
	var details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /jobs/blocked\n")
		case "/work", "/later":
			id := "blocked"
			if r.URL.Path == "/later" {
				id = "open"
			}
			_, _ = fmt.Fprintf(w, `<article><h3>Data Engineer</h3><p>Location: Pune</p><p>Full time</p><a href="/jobs/%s">Apply</a></article>`, id)
		case "/jobs/open":
			details.Add(1)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	opt := Options{Client: httpclient.New(httpclient.Options{HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), careerDetails: new(sync.Map)}
	for i, domain := range []string{"violet.example", "violet.example", "iris.example"} {
		path := "/work"
		if i > 0 {
			opt.latePass = true
			path = "/later"
		}
		b := seed.Board{Company: domain, Domain: domain, Platform: platform.CareerPage, Site: "page", Token: "https://" + domain + path, IndiaBased: true}
		r := crawlOne(ctx, opt, b, nil)
		if !r.ok || r.retryErr != nil || details.Load() != []int32{0, 0, 1}[i] {
			t.Fatalf("pass %d: %s details=%d", i, r.line, details.Load())
		}
	}
}

func TestCardCooldownReport(t *testing.T) {
	b := seed.Board{Company: "Iris", Platform: platform.CareerPage, Token: "https://iris.example/work", Site: "page"}
	err := &httpclient.FamilyCooldownError{Family: "iris", Status: 429}
	failure, note := cardDetailReport(b, fmt.Errorf("second detail: %w", err))
	if failure.Reason != "iris_cooldown" || !strings.Contains(note, "detail_issue=iris_cooldown") {
		t.Fatal(failure, note)
	}
}

func TestCareerCardRequestTimeouts(t *testing.T) {
	for _, twice := range []bool{false, true} {
		t.Run(fmt.Sprintf("twice=%t", twice), func(t *testing.T) {
			titles := []string{"Data Engineer", "Backend Engineer", "Software Engineer"}
			var lists, details atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
					return
				case "/work":
					lists.Add(1)
					for i, title := range titles {
						_, _ = fmt.Fprintf(w, `<article><div><h3>%s</h3><p>Location: Pune</p><p>Full time</p><p>Maintain the bronze queue.</p></div><div><a href="/jobs/%d">Apply</a></div></article>`, title, i+1)
					}
				case "/jobs/1", "/jobs/2", "/jobs/3":
					details.Add(1)
					if r.URL.Path == "/jobs/2" || twice && r.URL.Path == "/jobs/1" {
						<-r.Context().Done()
						return
					}
					title := titles[0]
					if r.URL.Path == "/jobs/3" {
						title = titles[2]
					}
					_, _ = fmt.Fprintf(w, `<main><h1>%s</h1><p>Location: Mumbai</p><p>Experience: 4-6 years</p><p>Responsibilities: Build reliable payment systems and maintain Go services for %s.</p></main>`, title, title)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Timeout: 150 * time.Millisecond})
			b := seed.Board{Company: "Saffron Labs", Domain: "saffron.example", Platform: platform.CareerPage, Site: "page", Token: "https://saffron.example/work", IndiaBased: true}
			fake := &fakeApply{}
			var out strings.Builder
			sum, err := Run(context.Background(), Options{Client: client, Applier: fake, Out: &out, Seeds: []seed.Board{b}, BaseURL: srv.URL})
			want := int32(3)
			if twice {
				want = 2
			}
			if err != nil || lists.Load() != 1 || details.Load() != want || sum.BoardsOK != 1 || sum.BoardsTruncated != 0 ||
				sum.Challenged != 0 || len(sum.Failures) != 0 || len(fake.postings) != 3 || !fake.run.CatalogRefresh ||
				strings.Contains(out.String(), "detail_issue=timeout") != twice {
				t.Fatalf("lists=%d details=%d err=%v %s failures=%v output=%s", lists.Load(), details.Load(), err, sum.String(), sum.Failures, out.String())
			}
			for _, p := range fake.postings {
				wantDetail := !twice && p.Title != titles[1]
				if strings.Contains(p.Plain, "payment systems") != wantDetail || strings.Contains(p.Plain, "bronze queue") == wantDetail {
					t.Errorf("%s: want detail=%t got %q", p.Title, wantDetail, p.Plain)
				}
			}
		})
	}
}

type deferredCards struct{ fakeApply }

func (f *deferredCards) DetailWaiting(context.Context, int64) ([]string, error) {
	return f.last.DetailWaiting, nil
}

func TestCareerServerStopAndResume(t *testing.T) {
	var requests []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/work":
			for i := range 5 {
				_, _ = fmt.Fprintf(w, `<article><h3>Data Engineer %d</h3><p>Location: Pune</p><p>Requirements: Build data pipelines with SQL and Python.</p><a href="/jobs/%d">Apply</a></article>`, i, i)
			}
		default:
			mu.Lock()
			defer mu.Unlock()
			requests = append(requests, r.URL.Path)
			if len(requests) <= 3 {
				w.WriteHeader(522)
			}
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "Iris", Domain: "iris.example", Platform: platform.CareerPage, Site: "page", Token: "https://iris.example/work", IndiaBased: true}
	fake := new(deferredCards)
	for i := range 2 {
		var out strings.Builder
		sum, err := Run(context.Background(), Options{Client: httpclient.New(httpclient.Options{HostRPS: 1000, UserAgent: version.UserAgent}), Applier: fake, Out: &out, Seeds: []seed.Board{b}, BaseURL: srv.URL})
		if err != nil || sum.BoardsOK != 1 || sum.BoardsTruncated != 0 || len(sum.Failures) != 0 || sum.Challenged != 0 || strings.Contains(out.String(), "detail_issue=server") != (i == 0) || len(fake.last.DetailWaiting) != 2*(1-i) {
			t.Fatal(i, err, sum.String(), out.String(), fake.last.DetailWaiting)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(requests, ","); got != "/jobs/0,/jobs/1,/jobs/2,/jobs/3,/jobs/4,/jobs/0,/jobs/1,/jobs/2" {
		t.Fatal(got)
	}
}

func TestCareerJSONTextRefresh(t *testing.T) {
	var calls, revision atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprintln(w, "User-agent: *\nAllow: /")
		case "/api/jobs":
			fmt.Fprintf(w, `[{"id":"12","slug":"engineer","title":"Software Engineer","location":"Pune","department":"Engineering","version":%d}]`, revision.Load())
		case "/api/jobs/engineer":
			calls.Add(1)
			switch revision.Load() {
			case 0:
				fmt.Fprint(w, `{"id":"12","description":""}`)
			case 1:
				fmt.Fprint(w, `{"id":"12","description":"Build APIs in Go and SQL."}`)
			default:
				w.WriteHeader(403)
			}
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: "json", Token: "https://lilac.example/api/jobs", Tenant: "https://lilac.example/careers", IndiaBased: true}
	fake := &fakeApply{known: map[string]store.SourceInfo{"12": {Stored: true, DescriptionEmpty: true, Title: "Software Engineer"}}}
	for i, want := range []int32{1, 1, 2, 2, 3} {
		revision.Store(int32(i / 2))
		_, err := Run(context.Background(), Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), Applier: fake, Out: io.Discard, Seeds: []seed.Board{b}, BaseURL: srv.URL})
		if err != nil || calls.Load() != want || len(fake.last.PresentSourceIDs) != 1 || len(fake.last.ScopeUpdates) != 0 {
			t.Fatalf("pass %d calls %d err %v board %+v", i, calls.Load(), err, fake.last)
		}
		if i == 2 {
			if len(fake.last.Postings) != 1 || fake.last.Postings[0].Plain == "" {
				t.Fatal("missing refresh")
			}
			p := fake.last.Postings[0]
			fake.known["12"] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, Title: p.Title, Domains: p.Domains, ApplyURL: p.ApplyURL}
		}
		if i == 4 && len(fake.last.Postings) != 0 {
			t.Fatal("failed detail rewrote stored job")
		}
	}
}

func TestPartialJSONTitleConfirmation(t *testing.T) {
	const list = `[{"id":"new","title":"Software Engineer","location":"Pune","department":"Engineering"},
 {"id":"stored","title":"Backend Engineer","location":"Pune","department":"Engineering","applyUrl":"https://lilac.example/jobs/stored"},
 {"id":"unclear","title":"Associate","location":"Pune","department":"Engineering"},
 {"id":"warm-unclear","title":"Business Analyst","location":"Pune","department":"Engineering"},
 {"id":"foreign","title":"Software Engineer","location":"London, UK","department":"Engineering"},
 {"id":"new","title":"Software Engineer","location":"Pune","department":"Engineering"},
 {"navigation":"Other pages"}]`
	var broken atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprintln(w, "User-agent: *\nDisallow: /jobs/")
		case "/feed":
			if broken.Load() {
				fmt.Fprint(w, "{")
				return
			}
			fmt.Fprint(w, list)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: "json", Token: "https://lilac.example/feed", Tenant: "https://lilac.example/careers"}
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	for _, id := range []string{"stored", "warm-unclear", "foreign", "gone"} {
		fake.known[id] = store.SourceInfo{Stored: true, DescriptionEmpty: true, Title: "Software Engineer", Domains: []string{"software_it"}}
	}
	run := func() {
		_, _ = Run(context.Background(), Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000}), Applier: fake, Out: io.Discard, Seeds: []seed.Board{b}, BaseURL: srv.URL})
	}
	run()
	ids := fake.last.ConfirmedPartialIDs
	if !fake.last.Truncated || !slices.Contains(fake.last.PresentSourceIDs, "warm-unclear") || len(ids) != 2 || !slices.Contains(ids, "stored") || !slices.Contains(ids, "new") || slices.Contains(fake.last.PresentSourceIDs, "gone") || len(fake.last.ScopeUpdates) != 0 {
		t.Fatalf("partial confirmation %+v", fake.last)
	}
	broken.Store(true)
	run()
	if fake.applied != 1 {
		t.Fatalf("unreadable list applied %d times", fake.applied)
	}
}

func TestCareerPageStoredEmptyRefresh(t *testing.T) {
	for _, site := range []string{"page", "links"} {
		t.Run(site, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
					fmt.Fprintln(w, "User-agent: *\nAllow: /")
				case "/work":
					if site == "links" {
						fmt.Fprint(w, `<a href="/jobs/1">Backend Engineer <span>Apply</span></a>`)
						return
					}
					fmt.Fprint(w, `<article><h3>Backend Engineer</h3><p>Location: Pune</p><a href="/jobs/1">Apply</a></article>`)
				case "/jobs/1":
					calls.Add(1)
					fmt.Fprint(w, `<h1>Backend Engineer</h1><p>Location: Pune</p><p>Requirements: Build widgets and maintain backend services in Go and SQL.</p><button>Apply now</button>`)
				default:
					t.Errorf("unexpected %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: site, Token: "https://lilac.example/work", IndiaBased: true}
			fake := &fakeApply{known: map[string]store.SourceInfo{}}
			for pass, want := range []int32{1, 2, 2} {
				_, err := Run(context.Background(), Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), Applier: fake, Out: io.Discard, Seeds: []seed.Board{b}, BaseURL: srv.URL})
				if err != nil || calls.Load() != want || len(fake.last.Postings) != 1 {
					t.Fatalf("pass %d calls=%d err=%v board=%+v", pass, calls.Load(), err, fake.last)
				}
				p := fake.last.Postings[0]
				if pass < 2 && (!strings.Contains(p.Plain, "widgets") || p.ListSignature == "") {
					t.Fatalf("pass %d missing detail %+v", pass, p)
				}
				fake.known[p.SourceJobID] = store.SourceInfo{Stored: true, DescriptionEmpty: pass == 0, ListSignature: p.ListSignature, Title: p.Title, Domains: p.Domains, ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm, Locations: p.Locations, CountryCodes: p.CountryCodes}
			}
		})
	}
}
