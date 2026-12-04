package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestPublishedJobsView proves migration 009: the API login sees open India /
// India-remote tech jobs through jobs.published_jobs and cannot read crawl tables or write the view.
// Migration 013's catalog_status grant is proved separately.
func TestPublishedJobsView(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	// CI runs as a superuser; the role is cluster-wide and harmless to keep.
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN
		IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DROP SCHEMA IF EXISTS jobs CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var companyID int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO jobs.companies (name, domain, india_based) VALUES ('Acme', 'acme.example', true) RETURNING id`).Scan(&companyID); err != nil {
		t.Fatal(err)
	}
	desc, hash := gzipText("First paragraph.\n\nSecond <b>paragraph</b>.")
	insert := func(title string, domains, codes []string, scope string, unknown bool) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO jobs.jobs (company_id, title, locations, country_codes, work_mode, remote_scope, location_unknown,
				job_type, posted_at, apply_url, description, description_hash, content_hash, domains)
			VALUES ($1, $2, '{}', $3, 'onsite', $4, $5, 'internship', now(), 'https://acme.example/apply', $6, $7, $7, $8)`,
			companyID, title, codes, scope, unknown, desc, hash, domains); err != nil {
			t.Fatal(err)
		}
	}
	insert("India intern", []string{"software_it"}, []string{"IN"}, "", false)
	insert("Remote APAC", []string{"hardware_electronics"}, []string{}, "apac", false)
	insert("India company, place unknown", []string{"software_it"}, []string{}, "", true)
	insert("US only", []string{"software_it"}, []string{"US"}, "", false)
	insert("Not tech", []string{}, []string{"IN"}, "", false)

	confirmFixtureJobs(t, s, companyID)

	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("published %d jobs, want 3", count)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var title, company string
	var gz []byte
	if err := tx.QueryRow(ctx, `SELECT title, company, description FROM jobs.published_jobs WHERE title = 'India intern'`).Scan(&title, &company, &gz); err != nil {
		t.Fatal(err)
	}
	if company != "Acme" || gunzipText(gz) != "First paragraph.\n\nSecond <b>paragraph</b>." {
		t.Fatalf("view row %q %q", company, gunzipText(gz))
	}
	denied := []string{
		`SELECT 1 FROM jobs.jobs LIMIT 1`,
		`SELECT 1 FROM jobs.companies LIMIT 1`,
		`SELECT 1 FROM jobs.job_sources LIMIT 1`,
		`SELECT 1 FROM jobs.crawl_runs LIMIT 1`,
		`INSERT INTO jobs.published_jobs (id) VALUES (1)`,
		`UPDATE jobs.published_jobs SET title = 'x'`,
		`DELETE FROM jobs.published_jobs`,
		`UPDATE jobs.jobs SET title = 'x'`,
		`DELETE FROM jobs.jobs`,
		`CREATE TABLE jobs.api_must_not_create (id integer)`,
	}
	for _, sql := range denied {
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
