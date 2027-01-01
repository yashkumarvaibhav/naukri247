package store

import (
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

func companyIndexScripts(t *testing.T) (string, string) {
	t.Helper()
	up, err := migrations.FS.ReadFile("058_company_index.sql")
	if err != nil {
		t.Fatal(err)
	}
	down, err := os.ReadFile("../../../ops/rollback-058.sql")
	if err != nil {
		t.Fatal(err)
	}
	return string(up), string(down)
}

func TestCompanyIndexMigration(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	up, down := companyIndexScripts(t)
	speed, rollbackSpeed := speedScripts(t)
	exec := func(sql string) { cutoverExec(t, s, sql) }
	check := func(sql string) { requireWriterState(t, s, sql) }
	const installed = `SELECT EXISTS (SELECT FROM jobs.schema_migrations WHERE version='058')
 AND pg_get_indexdef('jobs.jobs_company_id'::regclass)='CREATE INDEX jobs_company_id ON jobs.jobs USING hash (company_id)'`
	const absent = `SELECT NOT EXISTS (SELECT FROM jobs.schema_migrations WHERE version='058')
 AND to_regclass('jobs.jobs_company_id') IS NULL`
	in := vectorBoard(t, s, 4)
	rollbackWide(t, s)
	check(installed)
	exec(down)
	exec(down)
	check(absent)
	holder, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	if _, err := holder.Exec(ctx, "LOCK TABLE jobs.jobs IN ROW EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	_, err = s.pool.Exec(ctx, up)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "55P03" {
		t.Fatalf("expected lock timeout, got %v", err)
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	check(absent)

	// The 4aac3820 and 7321aa23 readers share the same public contracts.
	// Exercise both with their own views, including invalidation and rebuild.
	for _, base := range []string{"056", "057"} {
		if base == "056" {
			exec(rollbackSpeed)
		} else {
			exec(speed)
		}
		exec("SELECT jobs.prepare_browse()")
		checkBrowseIDs(t, s)
		exec(up)
		exec(up)
		check(installed)
		check("SELECT NOT complete FROM jobs.published_browse_status")
		var count int
		if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM ("+originalEmployerSQL+") cohort", in.CompanyID, in.BoardID, []string{"1"}).Scan(&count); err != nil || count != 3 {
			t.Fatalf("%s legacy cohort %d: %v", base, count, err)
		}
		exec("SELECT jobs.prepare_browse()")
		checkBrowseIDs(t, s)
		check("SELECT count(*)=4 FROM jobs.published_job_dates")
		exec(down)
		check(absent)
		check("SELECT NOT complete FROM jobs.published_browse_status")
		exec("SELECT jobs.prepare_browse()")
		checkBrowseIDs(t, s)
		t.Logf("company index install and rollback on %s passed", base)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	check(installed)
}
