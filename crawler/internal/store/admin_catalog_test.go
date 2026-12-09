package store_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestNextCrawlRespectsModeration(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO jobs.staged_sources (company, domain, platform, token, evidence_url, reason)
		VALUES ('Staged Co', 'staged.example', 'ashby', 'staged', 'https://staged.example/jobs', 'proposed career site')`); err != nil {
		t.Fatal(err)
	}

	var phase atomic.Int32
	hits := map[string]*atomic.Int32{"open": {}, "held": {}, "staged": {}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/posting-api/job-board/") || r.URL.Query().Get("includeCompensation") != "true" {
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		token := strings.TrimPrefix(r.URL.Path, "/posting-api/job-board/")
		counter := hits[token]
		if counter == nil {
			t.Errorf("unknown board %s", token)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		counter.Add(1)
		if token == "staged" || (token == "held" && phase.Load() == 1) {
			t.Errorf("crawl fetched %s during phase %d", token, phase.Load())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if token == "held" {
			body := ashJob("held-1", "https://jobs.ashbyhq.com/held/role")
			if phase.Load() == 2 {
				body += "," + ashJob("keep-held", "https://jobs.ashbyhq.com/acme/keep")
			}
			_, _ = fmt.Fprintf(w, `{"jobs":[%s]}`, body)
			return
		}
		move := "https://jobs.ashbyhq.com/acme/move"
		if phase.Load() >= 1 {
			move = "https://jobs.ashbyhq.com/acme/move-2"
		}
		_, _ = fmt.Fprintf(w, `{"jobs":[%s,%s,%s]}`,
			ashJob("keep", "https://jobs.ashbyhq.com/acme/keep"),
			ashJob("move", move),
			ashJob("hide", "https://jobs.ashbyhq.com/acme/hide"))
	}))
	t.Cleanup(srv.Close)

	opt := crawl.Options{
		Client:  httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2}),
		Applier: st, Out: io.Discard, BaseURL: srv.URL,
		Seeds: []seed.Board{
			{Company: "Acme", Domain: "acme.example", Platform: platform.Ashby, Token: "open", IndiaBased: true},
			{Company: "Acme", Domain: "acme.example", Platform: platform.Ashby, Token: "held", IndiaBased: true},
			{Company: "Staged Co", Domain: "staged.example", Platform: platform.Ashby, Token: "staged", IndiaBased: true},
		},
	}
	run := func() crawl.Summary {
		t.Helper()
		got, err := crawl.Run(ctx, opt)
		if err != nil || got.BoardsFailed != 0 || got.Expired != 0 {
			t.Fatalf("crawl: %s failures=%+v err=%v", got.String(), got.Failures, err)
		}
		return got
	}
	if got := run(); got.BoardsOK != 2 || hits["staged"].Load() != 0 || hits["held"].Load() == 0 || hits["open"].Load() == 0 {
		t.Fatalf("first crawl %s hits open=%d held=%d staged=%d", got.String(), hits["open"].Load(), hits["held"].Load(), hits["staged"].Load())
	}
	ids := map[string]int64{}
	for _, source := range []string{"keep", "move", "hide", "held-1"} {
		ids[source] = sourceJob(t, db, source)
	}
	var published int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs`).Scan(&published); err != nil || published != 4 {
		t.Fatalf("published before moderation = %d: %v", published, err)
	}
	var keepURL, moveURL string
	if err := db.QueryRow(ctx, `SELECT apply_url FROM jobs.jobs WHERE id = $1`, ids["keep"]).Scan(&keepURL); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT apply_url FROM jobs.jobs WHERE id = $1`, ids["move"]).Scan(&moveURL); err != nil {
		t.Fatal(err)
	}
	var heldBoard int64
	if err := db.QueryRow(ctx, `SELECT id FROM jobs.boards WHERE token = 'held'`).Scan(&heldBoard); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO jobs.job_sources (
			job_id, board_id, source_job_id, requisition_id, apply_url, apply_url_norm, content_hash, list_signature)
		SELECT s.job_id, $1, 'keep-held', s.requisition_id, s.apply_url, s.apply_url_norm, s.content_hash, s.list_signature
		FROM jobs.job_sources AS s
		JOIN jobs.boards AS b ON b.id = s.board_id
		WHERE b.token = 'open' AND s.source_job_id = 'keep'`, heldBoard); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO jobs.job_moderation (job_id, hidden, reason)
		VALUES ($1, true, 'hide this listing')`, ids["hide"]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO jobs.apply_link_overrides (job_id, url, evidence_url, source_apply_url, reason)
		VALUES
			($1, 'https://jobs.ashbyhq.com/acme/keep-public', 'https://acme.example/jobs/keep', $3, 'replace the apply link'),
			($2, 'https://jobs.ashbyhq.com/acme/move-public', 'https://acme.example/jobs/move', $4, 'replace the apply link')`,
		ids["keep"], ids["move"], keepURL, moveURL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO jobs.board_quarantine (board_id, active, reason)
		VALUES ($1, true, 'quarantine this board')`, heldBoard); err != nil {
		t.Fatal(err)
	}

	phase.Store(1)
	heldHits := hits["held"].Load()
	if got := run(); got.BoardsOK != 1 || hits["held"].Load() != heldHits || hits["staged"].Load() != 0 {
		t.Fatalf("moderated crawl %s held hits %d -> %d staged=%d", got.String(), heldHits, hits["held"].Load(), hits["staged"].Load())
	}
	for source, id := range ids {
		if got := sourceJob(t, db, source); got != id {
			t.Fatalf("source %s job id %d became %d", source, id, got)
		}
	}
	assertSourcesRemain(t, db)
	assertNotPublic(t, db, ids["hide"], ids["held-1"])
	assertPublicURL(t, db, ids["keep"], "https://jobs.ashbyhq.com/acme/keep-public")
	assertPublicURL(t, db, ids["move"], "https://jobs.ashbyhq.com/acme/move-public")
	assertOverride(t, db, ids["keep"], false, "https://jobs.ashbyhq.com/acme/keep-public")
	assertOverride(t, db, ids["move"], true, "https://jobs.ashbyhq.com/acme/move-public")
	var jobMove, sourceMove string
	if err := db.QueryRow(ctx, `
		SELECT j.apply_url, s.apply_url
		FROM jobs.jobs AS j
		JOIN jobs.job_sources AS s ON s.job_id = j.id AND s.source_job_id = 'move'
		WHERE j.id = $1`, ids["move"]).Scan(&jobMove, &sourceMove); err != nil ||
		jobMove != "https://jobs.ashbyhq.com/acme/move-2" || sourceMove != jobMove {
		t.Fatalf("stored apply urls job=%q source=%q: %v", jobMove, sourceMove, err)
	}
	var misses, closures, stagedCompanies, stagedBoards int
	if err := db.QueryRow(ctx, `SELECT coalesce(max(missed_runs), -1) FROM jobs.job_sources`).Scan(&misses); err != nil || misses != 0 {
		t.Fatalf("missed_runs = %d: %v", misses, err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.job_closures WHERE id = ANY($1::bigint[])`,
		[]int64{ids["keep"], ids["move"], ids["hide"], ids["held-1"]}).Scan(&closures); err != nil || closures != 0 {
		t.Fatalf("closures = %d: %v", closures, err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.companies WHERE domain = 'staged.example'`).Scan(&stagedCompanies); err != nil || stagedCompanies != 0 {
		t.Fatalf("staged companies = %d: %v", stagedCompanies, err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.boards WHERE token = 'staged'`).Scan(&stagedBoards); err != nil || stagedBoards != 0 {
		t.Fatalf("staged boards = %d: %v", stagedBoards, err)
	}

	if _, err := db.Exec(ctx, `
		UPDATE jobs.job_moderation SET hidden = false, changed_at = clock_timestamp() WHERE job_id = $1`, ids["hide"]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		UPDATE jobs.board_quarantine
		SET active = false, released_at = clock_timestamp()
		WHERE board_id = $1`, heldBoard); err != nil {
		t.Fatal(err)
	}
	assertPublicURL(t, db, ids["hide"], "https://jobs.ashbyhq.com/acme/hide")
	assertPublicURL(t, db, ids["held-1"], "https://jobs.ashbyhq.com/held/role")

	phase.Store(2)
	if got := run(); got.BoardsOK != 2 || hits["held"].Load() <= heldHits || hits["staged"].Load() != 0 {
		t.Fatalf("released crawl %s held hits=%d staged=%d", got.String(), hits["held"].Load(), hits["staged"].Load())
	}
	for source, id := range ids {
		if got := sourceJob(t, db, source); got != id {
			t.Fatalf("after release, source %s job id %d became %d", source, id, got)
		}
	}
	if err := db.QueryRow(ctx, `SELECT coalesce(max(missed_runs), -1) FROM jobs.job_sources`).Scan(&misses); err != nil || misses != 0 {
		t.Fatalf("missed_runs after release = %d: %v", misses, err)
	}
	assertSourcesRemain(t, db)
	assertNoAPIGrants(t, db)
}

func ashJob(id, url string) string {
	return fmt.Sprintf(`{"id":%q,"title":"Backend Software Engineer","location":"Bengaluru, India","employmentType":"FullTime","descriptionPlain":"Build Go microservices and PostgreSQL APIs.","jobUrl":%q}`, id, url)
}

func sourceJob(t *testing.T, db *pgxpool.Pool, source string) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(context.Background(), `SELECT job_id FROM jobs.job_sources WHERE source_job_id = $1`, source).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func assertSourcesRemain(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	var n int
	if err := db.QueryRow(context.Background(), `
		SELECT count(*) FROM jobs.job_sources
		WHERE source_job_id IN ('keep', 'move', 'hide', 'held-1', 'keep-held')`).Scan(&n); err != nil || n != 5 {
		t.Fatalf("source rows = %d: %v", n, err)
	}
}

func assertNotPublic(t *testing.T, db *pgxpool.Pool, ids ...int64) {
	t.Helper()
	for _, id := range ids {
		var n int
		// The outage export reads jobs.published_jobs, the same view as Browse and detail.
		if err := db.QueryRow(context.Background(), `
			SELECT count(*) FROM (
				SELECT id, apply_url FROM jobs.published_jobs
			) AS exported
			WHERE id = $1`, id).Scan(&n); err != nil || n != 0 {
			t.Fatalf("published id %d count %d: %v", id, n, err)
		}
		if err := db.QueryRow(context.Background(), `SELECT count(*) FROM jobs.published_matching_jobs WHERE id = $1`, id).Scan(&n); err != nil || n != 0 {
			t.Fatalf("matching id %d count %d: %v", id, n, err)
		}
	}
}

func assertPublicURL(t *testing.T, db *pgxpool.Pool, id int64, url string) {
	t.Helper()
	var got string
	if err := db.QueryRow(context.Background(), `SELECT apply_url FROM jobs.published_jobs WHERE id = $1`, id).Scan(&got); err != nil || got != url {
		t.Fatalf("published %d apply_url = %q, want %q: %v", id, got, url, err)
	}
}

func assertOverride(t *testing.T, db *pgxpool.Pool, id int64, review bool, url string) {
	t.Helper()
	var gotURL string
	var gotReview bool
	if err := db.QueryRow(context.Background(), `
		SELECT url, needs_review FROM jobs.apply_link_overrides WHERE job_id = $1`, id).Scan(&gotURL, &gotReview); err != nil || gotURL != url || gotReview != review {
		t.Fatalf("override %d url=%q review=%v, want %q review=%v: %v", id, gotURL, gotReview, url, review, err)
	}
}

func assertNoAPIGrants(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.Exec(ctx, `
		DO $$ BEGIN
			IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF;
		END $$`); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{
		"jobs.job_moderation", "jobs.apply_link_overrides", "jobs.board_quarantine",
		"jobs.staged_sources", "jobs.crawl_run_boards", "jobs.crawl_control_requests",
	} {
		var allowed bool
		if err := db.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', $1, 'SELECT, INSERT, UPDATE, DELETE')`, table).Scan(&allowed); err != nil || allowed {
			t.Fatalf("%s api privilege = %v: %v", table, allowed, err)
		}
	}
}
