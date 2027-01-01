package store

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWideMigrationLocks(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	up, _ := wideScripts(t)
	install058(t, s)
	// Stop partway down the view tree without locking jobs.jobs. The old
	// ALTER-first migration succeeds here: it only needs AccessShare on
	// this dependency. A recursive pre-lock must time out before the ALTER.
	reader, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Rollback(ctx) }()
	if _, err := reader.Exec(ctx, "SELECT FROM jobs.last_checked_backfill"); err != nil {
		t.Fatal(err)
	}
	_, err = s.pool.Exec(ctx, up)
	checkWideTimeout(t, err)
	if _, err := reader.Exec(ctx, "SELECT id FROM jobs.published_jobs WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if err := reader.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	checkWide058(t, s)
}

func checkWideTimeout(t *testing.T, err error) {
	t.Helper()
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "55P03" || pg.Message != "059 lock timeout before altering jobs.jobs" {
		t.Fatalf("expected clean pre-DDL lock timeout, got %v", err)
	}
}

func checkWide058(t *testing.T, s *Store) {
	t.Helper()
	requireWriterState(t, s, `SELECT max(version)='058' AND NOT EXISTS (
		SELECT FROM pg_attribute WHERE attrelid IN ('jobs.jobs'::regclass,'jobs.open_jobs'::regclass,
			'jobs.publication_candidates'::regclass,'jobs.published_jobs'::regclass)
		AND attname IN ('place_line','wide_city') AND NOT attisdropped)
		FROM jobs.schema_migrations`)
}

func TestWideConcurrentMigration(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	up, _ := wideScripts(t)
	// The normal store pool has only four connections. Give the four
	// readers and writer their own pool, separate from the migrator.
	work := []string{
		"SELECT id FROM jobs.published_jobs WHERE id=1",
		`SELECT complete FROM jobs.published_browse_status;
		 SELECT id FROM jobs.published_browse_order WHERE id=1;
		 SELECT group_id FROM jobs.published_browse_openings LIMIT 1;
		 SELECT group_id FROM jobs.published_openings LIMIT 1`,
		`SELECT id FROM jobs.published_job_dates WHERE id=1;
		 SELECT id FROM jobs.open_jobs WHERE id=1;
		 SELECT id FROM jobs.judge_candidates WHERE id=1`,
		`SELECT id FROM jobs.published_matching_jobs WHERE id=1;
		 SELECT id FROM jobs.matching_expected WHERE id=1;
		 SELECT id FROM jobs.published_ready_matching_jobs WHERE id=1`,
		"UPDATE jobs.jobs SET title=title WHERE id=1",
	}
	cfg := s.pool.Config()
	cfg.MaxConns = 5
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migrated := 0
	for round := 1; round <= 20; round++ {
		install058(t, s)
		cutoverExec(t, s, `INSERT INTO jobs.companies(name,domain) VALUES ('Cutover','cutover.test');
			INSERT INTO jobs.boards(company_id,platform,token,tenant,site) VALUES
			(1,'ashby','cutover','',''),(1,'greenhouse','cutover','',''),
			(1,'careerpage','https://cutover.test/api','https://cutover.test/jobs','json'),
			(1,'workday','','cutover','Careers')`)
		legacyInsert(t, s)
		cutoverExec(t, s, "SELECT jobs.prepare_browse()")
		var ready, done sync.WaitGroup
		ready.Add(len(work))
		done.Add(len(work))
		stop := make(chan struct{})
		for i, sql := range work {
			go func() {
				defer done.Done()
				conn, err := pool.Acquire(ctx)
				if err != nil {
					ready.Done()
					t.Error(err)
					return
				}
				defer conn.Release()
				for pass := 0; ; pass++ {
					tag, err := conn.Exec(ctx, sql)
					if pass == 0 {
						ready.Done()
					}
					if err != nil || (i == len(work)-1 && tag.RowsAffected() != 1) {
						t.Errorf("round %d client %d: %s %v", round, i, tag, err)
						return
					}
					select {
					case <-stop:
						return
					default:
						if pass > 0 {
							time.Sleep(time.Millisecond)
						}
					}
				}
			}()
		}
		ready.Wait()
		_, err := s.pool.Exec(ctx, up)
		close(stop)
		done.Wait()
		if err != nil {
			checkWideTimeout(t, err)
			checkWide058(t, s)
		} else {
			migrated++
			requireWriterState(t, s, `SELECT max(version)='059' AND EXISTS (
				SELECT FROM jobs.published_jobs p JOIN jobs.open_jobs j USING(id)
				WHERE p.id=1 AND p.place_line IS NULL AND j.wide_city IS NULL)
				FROM jobs.schema_migrations`)
		}
	}
	t.Logf("059 under load: %d committed, %d clean timeouts", migrated, 20-migrated)
}
