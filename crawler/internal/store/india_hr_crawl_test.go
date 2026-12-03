package store_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestIndiaHRBoardsPublishAndKeepJobsOnEmptyOrInvalidPortal(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	read, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = read.Close(context.Background()) })

	for _, tc := range []struct {
		board                        seed.Board
		fixture, path, empty         string
		applyURL, location           string
		experienceMin, experienceMax int
		kept                         int
	}{
		{
			board:   seed.Board{Company: "Fixture Keka", Domain: "fixture-keka.test", Platform: "keka", Token: "acme"},
			fixture: "../platform/keka/testdata/active.json",
			path:    "/careers/api/jobs/default/active", empty: "[]",
			applyURL: "https://acme.keka.com/careers/jobdetails/101", location: "Pune",
			experienceMin: 5, experienceMax: 7, kept: 4,
		},
		{
			board:    seed.Board{Company: "Fixture Zoho", Domain: "fixture-zoho.test", Platform: "zohorecruit", Token: "acme.zohorecruit.in", Site: "Careers"},
			fixture:  "../platform/zohorecruit/testdata/careers.html",
			path:     "/jobs/Careers",
			empty:    `<input type="hidden" id="pageJson" value='{"detail":{"section":{"data":[{"blocktype":"jobs"}]}}}'><input type="hidden" id="jobs" value="[]">`,
			applyURL: "https://acme.zohorecruit.in/jobs/Careers/900000000000001/Senior-Software-Engineer?source=CareerSite", location: "Bengaluru",
			experienceMin: 4, experienceMax: 6, kept: 3,
		},
	} {
		t.Run(tc.board.Platform, func(t *testing.T) {
			active, err := os.ReadFile(filepath.Clean(tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			var response atomic.Value
			response.Store(string(active))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("User-Agent") != version.UserAgent {
					t.Errorf("unexpected user agent %q", r.Header.Get("User-Agent"))
				}
				switch r.URL.Path {
				case "/robots.txt":
					_, _ = io.WriteString(w, "User-agent: *\nAllow: "+tc.path+"\nDisallow: /\n")
				case tc.path:
					_, _ = io.WriteString(w, response.Load().(string))
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()
			opt := crawl.Options{
				Client:  httpclient.New(httpclient.Options{UserAgent: version.UserAgent, RobotsCacheDir: t.TempDir()}),
				Applier: db, BaseURL: srv.URL, Out: io.Discard, Seeds: []seed.Board{tc.board}, Board: tc.board.Token,
			}
			run := func() crawl.Summary {
				t.Helper()
				summary, err := crawl.Run(ctx, opt)
				if err != nil {
					t.Fatal(err)
				}
				return summary
			}
			publishedID := func() int64 {
				t.Helper()
				var id int64
				var title, company string
				var locations, domains []string
				var minYears, maxYears int
				err := read.QueryRow(ctx, `
					SELECT id, title, company, locations, domains, experience_min, experience_max
					  FROM jobs.published_jobs WHERE apply_url = $1`, tc.applyURL).
					Scan(&id, &title, &company, &locations, &domains, &minYears, &maxYears)
				if err != nil || title != "Senior Software Engineer" || company != tc.board.Company ||
					!slices.Contains(locations, tc.location) || !slices.Contains(domains, "software_it") ||
					minYears != tc.experienceMin || maxYears != tc.experienceMax {
					t.Fatalf("published id=%d title=%q company=%q locations=%v domains=%v experience=%d–%d err=%v",
						id, title, company, locations, domains, minYears, maxYears, err)
				}
				return id
			}
			first := run()
			if first.BoardsOK != 1 || first.Kept != tc.kept || first.New != tc.kept || first.DropLocation != 1 || first.DropTech != 1 {
				t.Fatalf("first crawl %+v", first)
			}
			jobID := publishedID()
			if repeat := run(); repeat.BoardsOK != 1 || repeat.New != 0 || repeat.Updated != 0 || publishedID() != jobID {
				t.Fatalf("repeat crawl %+v", repeat)
			}
			for _, bad := range []struct{ body, reason string }{
				{tc.empty, "empty_portal"},
				{`<input type="hidden" id="pageJson" value='{"detail":{}}'><input type="hidden" id="jobs" value="[]">`, "invalid_portal"},
			} {
				response.Store(bad.body)
				for range 2 {
					sum := run()
					if sum.BoardsFailed != 1 || sum.BoardsOK != 0 || sum.Expired != 0 || sum.Failures[0].Reason != bad.reason {
						t.Fatalf("%s crawl %+v", bad.reason, sum)
					}
				}
				if publishedID() != jobID {
					t.Fatalf("job changed after %s responses", bad.reason)
				}
				var status string
				var sources, maxMissed int
				err := read.QueryRow(ctx, `
					SELECT b.last_status, count(s.source_job_id), COALESCE(max(s.missed_runs), 0)
					  FROM jobs.boards AS b LEFT JOIN jobs.job_sources AS s ON s.board_id = b.id
					 WHERE b.platform = $1 AND b.token = $2 AND b.site = $3 GROUP BY b.id`,
					tc.board.Platform, tc.board.Token, tc.board.Site).Scan(&status, &sources, &maxMissed)
				if err != nil || status != bad.reason || sources != tc.kept || maxMissed != 0 {
					t.Fatalf("status=%q sources=%d max misses=%d err=%v", status, sources, maxMissed, err)
				}
			}
		})
	}
}
