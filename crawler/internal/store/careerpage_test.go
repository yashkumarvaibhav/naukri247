package store_test

import (
	"context"

	"io"
	"net/http"
	"net/http/httptest"

	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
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
