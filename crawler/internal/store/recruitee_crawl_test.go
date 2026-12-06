package store_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

// A complete company document publishes India and worldwide tech roles and can
// close a role that the document itself marks closed or draft. An incomplete
// document, including trailing markup, a second root, an unknown offer status,
// an empty shell, an unauthorized response, a challenge, or a rate limit,
// leaves the stored rows and their absence counts in place.
func TestRecruiteeCrawlClosesOnlyACompleteDocument(t *testing.T) {
	body, err := os.ReadFile("../platform/recruitee/testdata/offers.xml")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	mode := atomic.Value{}
	mode.Store("full")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /api/offers.xml\nDisallow: /\n")
			return
		}
		if r.URL.Path != "/api/offers.xml" {
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch mode.Load() {
		case "full":
			_, _ = w.Write(body)
		case "closed":
			_, _ = w.Write([]byte(strings.Replace(string(body), "<status>published</status>", "<status>closed</status>", 1)))
		case "unauthorized":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "unauthorized")
		case "limited":
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, "slow down")
		case "challenge":
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "<html><head><title>Just a moment...</title></head><body>cf-chl-</body></html>")
		case "truncated":
			_, _ = io.WriteString(w, `<offers><offer><id>5100670</id>`)
		case "empty":
			_, _ = io.WriteString(w, `<offers type="array"></offers>`)
		case "draft":
			_, _ = w.Write([]byte(strings.Replace(string(body), "<status>published</status>", "<status>draft</status>", 1)))
		case "unknown":
			_, _ = w.Write([]byte(strings.Replace(string(body), "<status>published</status>", "<status>archived</status>", 1)))
		case "trailing":
			_, _ = w.Write(append(append([]byte(nil), body...), []byte(" trailing")...))
		case "second-root":
			_, _ = w.Write(append(append([]byte(nil), body...), []byte("<offers></offers>")...))
		case "foreign":
			_, _ = w.Write([]byte(strings.ReplaceAll(string(body), "https://acme.recruitee.com/", "https://other.recruitee.com/")))
		default:
			t.Errorf("mode %v", mode.Load())
		}
	}))
	t.Cleanup(srv.Close)
	opt := crawl.Options{
		Applier: st, Out: io.Discard, BaseURL: srv.URL,
		Seeds: []seed.Board{{
			Company: "Acme Labs", Domain: "acme.example", Platform: platform.Recruitee, Token: "acme.recruitee.com",
		}},
	}
	run := func() crawl.Summary {
		t.Helper()
		// A refused career response stops that host on the client for the rest
		// of the process. Each crawl is a new client, as a later scheduled run is.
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
	if first.BoardsOK != 1 || first.Kept != 3 || first.New != 3 || first.Expired != 0 || first.DropLocation != 2 || first.DropTech != 1 {
		t.Fatalf("first %+v", first)
	}
	if got := ids(); len(got) != 3 || got[0] != "5000001" || got[1] != "5100670" || got[2] != "5849789" {
		t.Fatalf("stored %v", got)
	}
	var posted time.Time
	var apply, modeName string
	if err := db.QueryRow(ctx, `
		SELECT j.apply_url, j.work_mode, j.posted_at
		FROM jobs.job_sources s JOIN jobs.jobs j ON j.id = s.job_id
		WHERE s.source_job_id = '5100670'`).Scan(&apply, &modeName, &posted); err != nil {
		t.Fatal(err)
	}
	if apply != "https://acme.recruitee.com/o/software-engineer" || modeName != "onsite" || !posted.Equal(time.Date(2026, 10, 15, 11, 29, 55, 0, time.UTC)) {
		t.Fatalf("stored row %s %s %s", apply, modeName, posted)
	}

	missed := func(id string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	mode.Store("closed")
	closed := run()
	if closed.BoardsOK != 1 || closed.Expired != 0 || closed.New != 0 || missed("5100670") != 1 || missed("5849789") != 0 {
		t.Fatalf("first absence %+v missed closed=%d kept=%d", closed, missed("5100670"), missed("5849789"))
	}
	var confirmed time.Time
	if err := db.QueryRow(ctx, `SELECT last_ok_at FROM jobs.boards`).Scan(&confirmed); err != nil {
		t.Fatal(err)
	}

	for _, bad := range []struct{ mode, reason string }{
		{"unauthorized", "http_401"},
		{"limited", "http_429"},
		{"challenge", "challenged"},
		{"truncated", "invalid_portal"},
		{"empty", "invalid_portal"},
		{"unknown", "invalid_portal"},
		{"trailing", "invalid_portal"},
		{"second-root", "invalid_portal"},
		{"foreign", "invalid_portal"},
	} {
		mode.Store(bad.mode)
		sum := run()
		reason := ""
		if len(sum.Failures) > 0 {
			reason = sum.Failures[0].Reason
		}
		if sum.BoardsFailed != 1 || sum.BoardsOK != 0 || sum.Expired != 0 || sum.New != 0 || reason != bad.reason {
			t.Fatalf("%s reason=%s %+v", bad.mode, reason, sum)
		}
		if got := ids(); len(got) != 3 || missed("5100670") != 1 || missed("5849789") != 0 {
			t.Fatalf("%s stored %v misses=%d", bad.mode, got, missed("5100670"))
		}
		var still time.Time
		if err := db.QueryRow(ctx, `SELECT last_ok_at FROM jobs.boards`).Scan(&still); err != nil {
			t.Fatal(err)
		}
		if !still.Equal(confirmed) {
			t.Fatalf("%s moved last_ok_at from %s to %s", bad.mode, confirmed, still)
		}
	}
	mode.Store("draft")
	second := run()
	if second.BoardsOK != 1 || second.Expired != 1 || second.New != 0 {
		t.Fatalf("second absence %+v", second)
	}
	if got := ids(); len(got) != 2 || got[0] != "5000001" || got[1] != "5849789" {
		t.Fatalf("after two absences %v", got)
	}
}
