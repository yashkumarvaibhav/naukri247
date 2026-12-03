package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestCatalogStatusProjection proves migration 013: the writer stores an explicit
// refresh time, and the API login can read only that one timestamp.
func TestCatalogStatusProjection(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN
		IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	// Simulate an installation that has main's migrations (including 015) and
	// stored run summaries before migration 013 arrives. Give the test role,
	// created after testStore migrated, the existing grants from 009.
	if _, err := s.pool.Exec(ctx, `
		GRANT USAGE ON SCHEMA jobs TO naukri247_api;
		GRANT SELECT ON jobs.published_jobs TO naukri247_api;
		DROP VIEW jobs.catalog_status;
		ALTER TABLE jobs.crawl_runs DROP COLUMN catalog_refreshed_at;
		DELETE FROM jobs.schema_migrations WHERE version = '013';
		INSERT INTO jobs.crawl_runs (started_at, finished_at, boards_ok, jobs_new, error)
		VALUES (now() + interval '1 day', now() + interval '1 day', 138, 80, 'legacy activity')`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	older := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Microsecond)
	if err := s.SaveRun(ctx, RunRecord{Started: older, BoardsOK: 3, CatalogRefresh: true}); err != nil {
		t.Fatal(err)
	}
	// Later activity that must not move the public timestamp.
	if err := s.SaveRun(ctx, RunRecord{
		Started: time.Now().Add(-time.Minute), Platform: "greenhouse", Board: "secret-board",
		BoardsOK: 9, BoardsFailed: 1, New: 40, Notes: "partial", Err: "",
	}); err != nil {
		t.Fatal(err)
	}
	latest := time.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	if err := s.SaveRun(ctx, RunRecord{Started: latest, BoardsNotModified: 4, CatalogRefresh: true}); err != nil {
		t.Fatal(err)
	}

	var qualifying, ignored int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE catalog_refreshed_at IS NOT NULL),
		       count(*) FILTER (WHERE catalog_refreshed_at IS NULL)
		FROM jobs.crawl_runs`).Scan(&qualifying, &ignored); err != nil {
		t.Fatal(err)
	}
	if qualifying != 2 || ignored != 2 {
		t.Fatalf("qualifying=%d ignored=%d", qualifying, ignored)
	}
	var matched int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM jobs.crawl_runs
		WHERE catalog_refreshed_at IS NOT NULL AND catalog_refreshed_at = finished_at`).Scan(&matched); err != nil {
		t.Fatal(err)
	}
	if matched != 2 {
		t.Fatalf("refresh time matched finished_at on %d rows", matched)
	}

	var def string
	if err := s.pool.QueryRow(ctx, `SELECT pg_get_viewdef('jobs.catalog_status'::regclass, true)`).Scan(&def); err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(def)
	for _, forbidden := range []string{"board", "platform", "error", "notes", "company", "token", "last_status"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("view exposes %s: %s", forbidden, def)
		}
	}
	var columns int
	var column string
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*), min(column_name)
		FROM information_schema.columns
		WHERE table_schema = 'jobs' AND table_name = 'catalog_status'`).Scan(&columns, &column); err != nil {
		t.Fatal(err)
	}
	if columns != 1 || column != "refreshed_at" {
		t.Fatalf("columns=%d name=%s", columns, column)
	}

	var want time.Time
	if err := s.pool.QueryRow(ctx, `SELECT max(catalog_refreshed_at) FROM jobs.crawl_runs`).Scan(&want); err != nil {
		t.Fatal(err)
	}
	var newestFinish time.Time
	if err := s.pool.QueryRow(ctx, `SELECT max(finished_at) FROM jobs.crawl_runs`).Scan(&newestFinish); err != nil {
		t.Fatal(err)
	}
	if !want.Before(newestFinish) {
		t.Fatalf("explicit refresh %s is not older than latest activity %s", want, newestFinish)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var got *time.Time
	if err := tx.QueryRow(ctx, `SELECT refreshed_at FROM jobs.catalog_status`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.Equal(want) {
		t.Fatalf("api saw %v want %s", got, want)
	}
	for _, sql := range []string{
		`SELECT platform FROM jobs.crawl_runs LIMIT 1`,
		`SELECT board FROM jobs.crawl_runs LIMIT 1`,
		`SELECT error FROM jobs.crawl_runs LIMIT 1`,
		`SELECT notes FROM jobs.crawl_runs LIMIT 1`,
		`SELECT catalog_refreshed_at FROM jobs.crawl_runs LIMIT 1`,
		`INSERT INTO jobs.catalog_status (refreshed_at) VALUES (now())`,
	} {
		if _, err := tx.Exec(ctx, `SAVEPOINT probe`); err != nil {
			t.Fatal(err)
		}
		_, err := tx.Exec(ctx, sql)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || (pg.Code != "42501" && pg.Code != "55000") {
			t.Fatalf("%s: want permission denied, got %v", sql, err)
		}
		if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT probe`); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Fatal(err)
	}
}

func TestHousekeepPreservesLastCatalogRefresh(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	lastRefresh := time.Date(2000, 1, 2, 3, 0, 0, 0, time.UTC)
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.crawl_runs (started_at, finished_at, catalog_refreshed_at) VALUES
			($1::timestamptz - interval '1 day', $1::timestamptz - interval '1 day', $1::timestamptz - interval '1 day'),
			($1, $1, $1),
			($1::timestamptz + interval '1 day', $1::timestamptz + interval '1 day', NULL),
			(now(), now(), NULL)`, lastRefresh); err != nil {
		t.Fatal(err)
	}
	if err := s.Housekeep(ctx); err != nil {
		t.Fatal(err)
	}
	var got *time.Time
	var runs int
	if err := s.pool.QueryRow(ctx, `
		SELECT refreshed_at, (SELECT count(*) FROM jobs.crawl_runs) FROM jobs.catalog_status`).Scan(&got, &runs); err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.Equal(lastRefresh) || runs != 2 {
		t.Fatalf("refresh=%v want %s, runs=%d want 2", got, lastRefresh, runs)
	}
}
