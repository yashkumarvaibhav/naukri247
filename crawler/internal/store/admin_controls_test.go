package store_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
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

// adminControlsDDL is the AS-4 table. Migration 031 owns it; these tests create
// it themselves so a missing table stays the not-paused default.
const adminControlsDDL = `
CREATE TABLE jobs.admin_controls (
    key text PRIMARY KEY CHECK (key IN ('crawl_scheduled','digest_scheduled')),
    paused boolean NOT NULL DEFAULT false,
    reason text,
    changed_by bigint,
    changed_at timestamptz NOT NULL DEFAULT now()
)`

func TestCrawlControls(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := db.Exec(ctx, `DROP TABLE IF EXISTS jobs.admin_controls`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DROP TABLE IF EXISTS jobs.admin_controls`)
	})
	_, boardID, err := st.EnsureBoard(ctx, "Acme", "controls.example", platform.Ashby, "controls", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("missing table is not paused", func(t *testing.T) {
		clearControls(t, db)
		queueRetry(t, db, boardID, "queued", false)
		plan := prepare(t, st)
		if plan.Paused || plan.Deferred || plan.Claim == nil || plan.Claim.Board.Token != "controls" {
			t.Fatalf("plan=%+v claim=%+v", plan, plan.Claim)
		}
	})

	t.Run("pause expires stale and does not claim", func(t *testing.T) {
		if _, err := db.Exec(ctx, `DROP TABLE IF EXISTS jobs.admin_controls`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, adminControlsDDL); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO jobs.admin_controls (key, paused, reason)
			VALUES ('crawl_scheduled', true, 'maintenance')`); err != nil {
			t.Fatal(err)
		}
		clearControls(t, db)
		queueRetry(t, db, boardID, "queued", true)
		queueRetry(t, db, boardID, "queued", false)
		plan := prepare(t, st)
		if !plan.Paused || plan.Claim != nil || plan.Expired != 1 {
			t.Fatalf("plan=%+v", plan)
		}
		assertControlCounts(t, db, map[string]int{"expired": 1, "queued": 1})
		paused, err := st.CrawlScheduledPaused(ctx)
		if err != nil || !paused {
			t.Fatalf("paused=%v err=%v", paused, err)
		}
	})

	t.Run("stale request expires", func(t *testing.T) {
		if _, err := db.Exec(ctx, `UPDATE jobs.admin_controls SET paused = false WHERE key = 'crawl_scheduled'`); err != nil {
			t.Fatal(err)
		}
		clearControls(t, db)
		queueRetry(t, db, boardID, "queued", true)
		plan := prepare(t, st)
		if plan.Claim != nil || plan.Expired != 1 || plan.Paused {
			t.Fatalf("plan=%+v", plan)
		}
		assertControlCounts(t, db, map[string]int{"expired": 1})
	})

	t.Run("queue keeps the ten oldest", func(t *testing.T) {
		clearControls(t, db)
		for range 11 {
			queueRetry(t, db, boardID, "queued", false)
		}
		var oldest, newest int64
		if err := db.QueryRow(ctx, `SELECT min(id), max(id) FROM jobs.crawl_control_requests`).Scan(&oldest, &newest); err != nil {
			t.Fatal(err)
		}
		plan := prepare(t, st)
		if plan.Trimmed != 1 || plan.Claim == nil || plan.Claim.ID != oldest {
			t.Fatalf("plan=%+v oldest=%d", plan, oldest)
		}
		var failedID int64
		if err := db.QueryRow(ctx, `
			SELECT id FROM jobs.crawl_control_requests WHERE status = 'failed' AND detail = 'queue_limit'`).Scan(&failedID); err != nil || failedID != newest {
			t.Fatalf("trimmed id=%d want %d: %v", failedID, newest, err)
		}
		assertControlCounts(t, db, map[string]int{"failed": 1, "claimed": 1, "queued": 9})
	})

	t.Run("three retries today block the next", func(t *testing.T) {
		clearControls(t, db)
		for range 3 {
			queueRetry(t, db, boardID, "done", false)
		}
		if _, err := db.Exec(ctx, `
			UPDATE jobs.crawl_control_requests
			SET claimed_at = clock_timestamp(), finished_at = clock_timestamp()
			WHERE status = 'done'`); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		plan := prepare(t, st)
		if plan.Claim != nil || plan.Rejected != 1 {
			t.Fatalf("plan=%+v", plan)
		}
		assertControlCounts(t, db, map[string]int{"done": 3, "failed": 1})
		var detail string
		if err := db.QueryRow(ctx, `SELECT detail FROM jobs.crawl_control_requests WHERE status = 'failed'`).Scan(&detail); err != nil || detail != "retry_limit" {
			t.Fatalf("detail=%q: %v", detail, err)
		}
	})

	t.Run("yesterday does not count", func(t *testing.T) {
		clearControls(t, db)
		if _, err := db.Exec(ctx, `
			INSERT INTO jobs.crawl_control_requests
				(request_type, status, board_id, reason, claimed_at, finished_at)
			SELECT 'retry_board', 'done', $1, 'retry the board', yesterday, yesterday
			FROM generate_series(1, 3) AS _
			CROSS JOIN (
				SELECT (date_trunc('day', clock_timestamp() AT TIME ZONE 'Asia/Kolkata')
					AT TIME ZONE 'Asia/Kolkata') - interval '1 hour' AS yesterday
			) AS day`, boardID); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		plan := prepare(t, st)
		if plan.Claim == nil || plan.Rejected != 0 {
			t.Fatalf("plan=%+v", plan)
		}
	})

	t.Run("one claim across two passes", func(t *testing.T) {
		clearControls(t, db)
		queueRetry(t, db, boardID, "queued", false)
		var ready sync.WaitGroup
		ready.Add(2)
		start := make(chan struct{})
		var claims atomic.Int32
		errCh := make(chan error, 2)
		for range 2 {
			go func() {
				ready.Done()
				<-start
				plan, err := st.PrepareControls(ctx)
				if err != nil {
					errCh <- err
					return
				}
				if plan.Claim != nil {
					claims.Add(1)
				}
				errCh <- nil
			}()
		}
		ready.Wait()
		close(start)
		for range 2 {
			if err := <-errCh; err != nil {
				t.Fatal(err)
			}
		}
		if claims.Load() != 1 {
			t.Fatalf("claims=%d", claims.Load())
		}
	})

	t.Run("live lease defers", func(t *testing.T) {
		clearControls(t, db)
		if _, err := db.Exec(ctx, `
			INSERT INTO jobs.catalog_leases (run_id, expires_at)
			VALUES (gen_random_uuid(), clock_timestamp() + interval '5 minutes')`); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		live, err := st.CatalogLeaseLive(ctx)
		if err != nil || !live {
			t.Fatalf("live=%v err=%v", live, err)
		}
		plan := prepare(t, st)
		if !plan.Deferred || plan.Claim != nil {
			t.Fatalf("plan=%+v", plan)
		}
		assertControlCounts(t, db, map[string]int{"queued": 1})
		if _, err := db.Exec(ctx, `DELETE FROM jobs.catalog_leases`); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ineligible retry", func(t *testing.T) {
		clearControls(t, db)
		if _, err := db.Exec(ctx, `UPDATE jobs.boards SET enabled = false WHERE id = $1`, boardID); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		plan := prepare(t, st)
		if plan.Claim != nil || plan.Rejected != 1 {
			t.Fatalf("disabled plan=%+v", plan)
		}
		if _, err := db.Exec(ctx, `UPDATE jobs.boards SET enabled = true WHERE id = $1`, boardID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO jobs.board_quarantine (board_id, active, reason)
			VALUES ($1, true, 'quarantine this board')`, boardID); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		plan = prepare(t, st)
		if plan.Claim != nil || plan.Rejected != 1 {
			t.Fatalf("quarantine plan=%+v", plan)
		}
		if _, err := db.Exec(ctx, `DELETE FROM jobs.board_quarantine WHERE board_id = $1`, boardID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO jobs.staged_sources (company, domain, platform, token, evidence_url, reason)
			VALUES ('Acme', 'controls.example', 'ashby', 'controls', 'https://controls.example/jobs', 'proposed career site')`); err != nil {
			t.Fatal(err)
		}
		queueRetry(t, db, boardID, "queued", false)
		plan = prepare(t, st)
		if plan.Claim != nil || plan.Rejected != 1 {
			t.Fatalf("staged plan=%+v", plan)
		}
		var details int
		if err := db.QueryRow(ctx, `
			SELECT count(*) FROM jobs.crawl_control_requests
			WHERE status = 'failed' AND detail = 'not_eligible'`).Scan(&details); err != nil || details != 3 {
			t.Fatalf("not_eligible rows=%d: %v", details, err)
		}
		if _, err := db.Exec(ctx, `DELETE FROM jobs.staged_sources WHERE token = 'controls'`); err != nil {
			t.Fatal(err)
		}
	})
}

func TestRetryBoardWritesTheRun(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := db.Exec(ctx, `DROP TABLE IF EXISTS jobs.admin_controls`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DROP TABLE IF EXISTS jobs.admin_controls`)
	})
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			return
		}
		if r.URL.Path != "/posting-api/job-board/retryme" {
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jobs":[`+ashJob("retry-1", "https://jobs.ashbyhq.com/retryme/role")+`]}`)
	}))
	t.Cleanup(srv.Close)
	_, boardID, err := st.EnsureBoard(ctx, "Retry Co", "retry.example", platform.Ashby, "retryme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	queueRetry(t, db, boardID, "queued", false)
	plan := prepare(t, st)
	if plan.Claim == nil || plan.Claim.Type != "retry_board" || plan.Claim.Board.Token != "retryme" {
		t.Fatalf("plan=%+v", plan)
	}
	b := plan.Claim.Board
	sum, err := crawl.Run(ctx, crawl.Options{
		Client:  httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 1}),
		Applier: st, Out: io.Discard, BaseURL: srv.URL, Limit: 1, Platform: b.Platform, Board: b.Token,
		Seeds: []seed.Board{{Company: b.Company, Domain: b.Domain, Platform: b.Platform, Token: b.Token, IndiaBased: b.India}},
	})
	if err != nil || sum.BoardsOK != 1 || sum.BoardsFailed != 0 || sum.Partial || sum.Paused {
		t.Fatalf("sum=%s err=%v", sum.String(), err)
	}
	if err := st.FinishControl(ctx, plan.Claim.ID, "done", ""); err != nil {
		t.Fatal(err)
	}
	var partial bool
	var outcome, board string
	var created int
	if err := db.QueryRow(ctx, `
		SELECT r.partial, b.outcome, b.board, b.jobs_new
		FROM jobs.crawl_runs AS r
		JOIN jobs.crawl_run_boards AS b ON b.run_id = r.id`).Scan(&partial, &outcome, &board, &created); err != nil || partial || outcome != "ok" || board != "retryme" || created < 1 {
		t.Fatalf("partial=%v outcome=%s board=%s new=%d: %v", partial, outcome, board, created, err)
	}
	var status string
	var leases int
	if err := db.QueryRow(ctx, `SELECT status FROM jobs.crawl_control_requests WHERE id = $1`, plan.Claim.ID).Scan(&status); err != nil || status != "done" {
		t.Fatalf("status=%s: %v", status, err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM jobs.catalog_leases`).Scan(&leases); err != nil || leases != 0 {
		t.Fatalf("leases=%d: %v", leases, err)
	}
}

func clearControls(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	if _, err := db.Exec(context.Background(), `DELETE FROM jobs.crawl_control_requests`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `DELETE FROM jobs.catalog_leases`); err != nil {
		t.Fatal(err)
	}
}

func queueRetry(t *testing.T, db *pgxpool.Pool, boardID int64, status string, stale bool) {
	t.Helper()
	_, err := db.Exec(context.Background(), `
		INSERT INTO jobs.crawl_control_requests (request_type, status, board_id, reason, queued_at)
		VALUES (
			'retry_board', $2, $1, 'retry the board',
			CASE WHEN $3 THEN clock_timestamp() - interval '3 hours' ELSE clock_timestamp() END
		)`, boardID, status, stale)
	if err != nil {
		t.Fatal(err)
	}
}

func prepare(t *testing.T, st *store.Store) store.ControlPlan {
	t.Helper()
	plan, err := st.PrepareControls(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func assertControlCounts(t *testing.T, db *pgxpool.Pool, want map[string]int) {
	t.Helper()
	rows, err := db.Query(context.Background(), `SELECT status, count(*) FROM jobs.crawl_control_requests GROUP BY status`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			t.Fatal(err)
		}
		got[status] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("statuses=%v want %v", got, want)
	}
	for status, n := range want {
		if got[status] != n {
			t.Fatalf("statuses=%v want %v", got, want)
		}
	}
}
