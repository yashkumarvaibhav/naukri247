package store

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// The live upgrade can encounter a gap at 043 after both reader releases
// and after another writer has populated additional per-source facts.
func TestInstallReadyMatchingLast(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, ctx, s, slices.DeleteFunc(names, func(name string) bool {
		return strings.HasPrefix(name, "043_") || name[:3] > "044"
	}))
	t.Cleanup(func() {
		// Keep the simulated future migration out of the shared CI database.
		if _, err := s.pool.Exec(context.Background(), "DROP SCHEMA jobs CASCADE"); err != nil {
			t.Error(err)
		}
		if err := s.Migrate(context.Background()); err != nil {
			t.Error(err)
		}
	})
	if _, err := s.pool.Exec(ctx, `
		ALTER TABLE jobs.job_sources ADD COLUMN source_title text,
			ADD COLUMN source_posted_at timestamptz, ADD COLUMN source_locations text[];
		INSERT INTO jobs.schema_migrations(version) VALUES('045');
		INSERT INTO jobs.companies(name,domain) VALUES('Example','late-install.test');
		INSERT INTO jobs.boards(company_id,platform,token)
			SELECT 1,p,p FROM unnest('{oracle,successfactors,careerpage}'::text[]) p;
		INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,
				domains,subdomains,content_hash,description_hash,details)
			SELECT 1,platform,'hybrid','full-time','{IN}','{software_it}','{backend}',
				'','','{"skills_required":{"value":["SQL"]}}' FROM jobs.boards ORDER BY id;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at,
				source_title,source_posted_at,source_locations)
			SELECT id,id,id::text,'',now(),title||' source','2026-12-01 00:00Z','{Pune}'
			FROM jobs.jobs;
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`); err != nil {
		t.Fatal(err)
	}
	var gap bool
	if err := s.pool.QueryRow(ctx, `
		SELECT to_regclass('jobs.ready_matching') IS NULL AND
			(SELECT count(*) FROM jobs.schema_migrations WHERE version IN ('042','044','045'))=3
			AND (SELECT count(*) FROM jobs.published_matching_jobs)=3`).Scan(&gap); err != nil || !gap {
		t.Fatalf("wrong pre-043 fixture: %v", err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		var rows int
		err := s.pool.QueryRow(ctx, `
			SELECT count(*) FROM jobs.published_ready_matching_jobs r
			JOIN jobs.job_sources s ON s.job_id=r.id WHERE s.source_title=r.title||' source'
			AND s.source_posted_at='2026-12-01 00:00Z' AND s.source_locations='{Pune}'`).Scan(&rows)
		if err != nil || rows != 3 {
			t.Fatalf("preserved %d source records: %v", rows, err)
		}
		if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
			t.Fatalf("late installation: %+v %v", d, err)
		}
	}
	check()
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day'"); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestReadyConfirmationWritesOnlyChangedDeadlines(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	in := vectorBoard(t, s, 2)
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		UPDATE jobs.job_sources SET last_seen_at=((now() AT TIME ZONE 'Asia/Kolkata')::date
			- (job_id-1)::int)::timestamp AT TIME ZONE 'Asia/Kolkata'`); err != nil {
		t.Fatal(err)
	}
	stamps := func() []string {
		t.Helper()
		var v []string
		if err := s.pool.QueryRow(ctx, "SELECT array_agg(xmin::text ORDER BY id) FROM jobs.ready_matching").Scan(&v); err != nil || len(v) != 2 {
			t.Fatalf("stamps %v: %v", v, err)
		}
		return v
	}
	before := stamps()
	// Neither a crawler bookkeeping write nor a change to a private
	// source field should replace the published facts.
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET updated_at=clock_timestamp();
		UPDATE jobs.job_sources SET raw_location='India'`); err != nil {
		t.Fatal(err)
	}
	if current := stamps(); !slices.Equal(before, current) {
		t.Errorf("identical projection rewritten: %v -> %v", before, current)
	}
	in.NotModified, in.Postings = true, nil
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	after := stamps()
	if before[0] != after[0] || before[1] == after[1] {
		t.Fatalf("same-day row should stay and yesterday's row should change: %v -> %v", before, after)
	}
	if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
		t.Fatalf("after confirmation: %+v %v", d, err)
	}
}
