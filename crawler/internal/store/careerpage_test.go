package store_test

import (
	"context"
	"io"
	"strings"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestCareerPageClosesOnlyComplete(t *testing.T) {
	const kept = "<h2>Backend Engineer</h2><p>Location: Pune</p>Requirements: Go and SQL. Apply now"
	const gone = "<h2>Software Engineer</h2><p>Location: Mumbai</p>You will develop Java APIs. Apply now"
	feeds := map[string]string{"full": kept + gone, "one": kept, "broken": "Loading..."}
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	mode := atomic.Value{}
	mode.Store("full")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			return
		}
		if r.URL.Path != "/work" {
			t.Errorf("request %s", r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, ok := feeds[mode.Load().(string)]
		if !ok {
			t.Errorf("mode %v", mode.Load())
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	opt := crawl.Options{
		Applier: st, Out: io.Discard, BaseURL: srv.URL,
		Seeds: []seed.Board{{
			Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage,
			Token: "https://careers.lilac.example/work", Site: "page",
		}},
	}
	run := func() crawl.Summary {
		t.Helper()
		opt.Client = httpclient.New(httpclient.Options{
			UserAgent: version.UserAgent, HostRPS: 1000, MaxRetries: 0,
			Sleep: func(context.Context, time.Duration) error { return nil },
		})
		summary, err := crawl.Run(ctx, opt)
		if err != nil {
			t.Fatal(err)
		}
		return summary
	}
	ids := func() []string {
		t.Helper()
		rows, err := db.Query(ctx, `SELECT source_job_id FROM jobs.job_sources ORDER BY source_job_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	first := run()
	if first.BoardsOK != 1 || first.Kept != 2 || first.New != 2 || first.Expired != 0 || first.DropLocation != 0 || first.DropTech != 0 {
		t.Fatalf("first %+v", first)
	}
	mode.Store("one")
	if a := run(); a.New != 0 || a.Expired != 0 {
		t.Fatal(a)
	}
	mode.Store("broken")
	if a := run(); a.BoardsFailed != 1 || len(ids()) != 2 {
		t.Fatal(a)
	}
	mode.Store("one")
	if a := run(); a.Expired != 1 || len(ids()) != 1 {
		t.Fatal(a)
	}
}

func TestOwnPageStoredPlaces(t *testing.T) {
	ctx := context.Background()
	st, _ := store.CrawlTestStore(t)
	b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage,
		Token: "https://careers.lilac.example/work", Site: "links"}
	company, board, err := st.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, "", b.Site, "", false)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		title, raw string
		reject     bool
	}{
		"uk":     {"Software Engineer", "Anywhere in UK", true},
		"world":  {"Backend Engineer", "Remote worldwide", false},
		"detail": {"Data Engineer", "London, UK", false},
		"many":   {"Frontend Engineer", "Berlin, Germany | Pune | London, UK", false},
		"cut":    {"Cloud Engineer", "London, UK | " + strings.Repeat("界", 2024) + " | Anywhere in UK", true},
		"old":    {"DevOps Engineer", "", false},
	}
	var list strings.Builder
	for key, tc := range cases {
		list.WriteString(`<a href="/jobs/` + key + `">` + tc.title + `</a>`)
	}
	var reads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/work":
			reads.Add(1)
			_, _ = io.WriteString(w, list.String())
		default:
			t.Errorf("unexpected detail %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000,
		Sleep: func(context.Context, time.Duration) error { return nil }})
	// Let the real reader supply IDs and signatures for synthetic historical rows.
	src := careerpage.Source{Known: func(*platform.Posting) bool { return true }}
	res, err := src.Fetch(platform.WithBaseURL(ctx, srv.URL), client, platform.Board{Token: b.Token, Site: b.Site})
	if err != nil || len(res.Postings) != len(cases) {
		t.Fatalf("fixture list %d: %v", len(res.Postings), err)
	}
	in := store.ApplyInput{CompanyID: company, BoardID: board, Company: b.Company, Platform: b.Platform,
		RawLocations: map[string]string{}}
	for _, p := range res.Postings {
		key := p.ApplyURL[strings.LastIndexByte(p.ApplyURL, '/')+1:]
		tc := cases[key]
		row := store.Posting{SourceJobID: p.SourceJobID, ListSignature: p.ListSignature, Title: p.Title,
			ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyURL, WorkMode: "remote", RemoteScope: "worldwide",
			JobType: "full-time", Plain: p.Title + " building services.", HasPlain: true,
			Domains: []string{"software_it"}, Subdomains: []string{"software_general"}}
		if key == "detail" {
			row.Locations, row.CountryCodes = []string{"Pune"}, []string{"IN"}
			row.WorkMode, row.RemoteScope = "hybrid", ""
		}
		if tc.raw != "" {
			in.RawLocations[p.SourceJobID] = tc.raw
		}
		in.Postings = append(in.Postings, row)
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	for pass := 1; pass <= 2; pass++ {
		sum, err := crawl.Run(ctx, crawl.Options{Applier: st, Out: io.Discard, BaseURL: srv.URL, Client: client, Seeds: []seed.Board{b}})
		if err != nil || sum.BoardsOK != 1 || sum.Kept != 4 || sum.DropLocation != 2 || int(reads.Load()) != pass+1 {
			t.Errorf("pass %d lists %d: %+v %v", pass, reads.Load(), sum, err)
		}
		known, err := st.KnownSources(ctx, board)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range in.Postings {
			key := row.ApplyURL[strings.LastIndexByte(row.ApplyURL, '/')+1:]
			tc, got := cases[key], known[row.SourceJobID]
			raw := []rune(tc.raw)
			if got.ListSignature != row.ListSignature || got.GeoRejected != tc.reject || got.RawLocation != string(raw[:min(len(raw), 2048)]) {
				t.Errorf("%s signature match %v rejected %v raw bytes %d", key, got.ListSignature == row.ListSignature, got.GeoRejected, len(got.RawLocation))
			}
			if key == "many" && (got.RemoteScope != "" || strings.Join(got.Locations, ",") != "Pune") {
				t.Errorf("offices %v scope %q", got.Locations, got.RemoteScope)
			}
			if key == "detail" && (strings.Join(got.Locations, ",") != "Pune" || !slices.Contains(got.CountryCodes, "IN") || !slices.Contains(got.CountryCodes, "GB") || got.WorkMode != "hybrid") {
				t.Errorf("detail %v %v %s", got.Locations, got.CountryCodes, got.WorkMode)
			}
		}
	}
}
