package store

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Run in the verbose Actions samples job. cutover047 enforces a disposable
// local service and performs all migration work as its restricted owner.
func measurePostingDateUpgrade(t *testing.T) {
	for _, size := range []int{30000, 100000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s, _ := cutover047(t)
			cutoverExec(t, s, fmt.Sprintf(`
				INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
					content_hash,description_hash,posted_at,first_seen_at,apply_url)
				SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
					'x','x','2024-02-01 18:30Z','2024-05-01 18:30Z','https://cutover.test/jobs/'||i
				FROM generate_series(5,%d) i;
				INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,
					content_hash,source_posted_at,first_seen_at,last_seen_at)
				SELECT id,(id-1)%%4+1,id::text,title,apply_url,apply_url,content_hash,posted_at,first_seen_at,now()
				FROM jobs.jobs WHERE id>4;
				INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
				SELECT id,subdomains,job_type,work_mode,false,(posted_at AT TIME ZONE 'UTC')::date
				FROM jobs.jobs WHERE id>4;
				ANALYZE jobs.jobs,jobs.job_sources,jobs.ready_matching,jobs.job_search`, size))
			requireWriterState(t, s, fmt.Sprintf(`SELECT count(*)=%d AND count(DISTINCT job_id)=%d
				FROM jobs.job_sources`, size, size))
			for _, file := range []string{"048_publication_dates.sql", "049_broad_confirmation.sql", "050_matching_lookup.sql", "051_identical_openings.sql", "052_old_jobs.sql"} {
				measureReleaseFile(t, s, size, file)
				checkCutoverDates(t, s, 1, "2024-02-01 18:30Z", "2024-02-02")
			}
			requireWriterState(t, s, fmt.Sprintf(`SELECT count(*)=%d AND count(effective_posted_at)=%d
				FROM jobs.published_job_dates`, size, size/4))
			if size == 100000 {
				measureClosingDay(t, s)
			}
			legacyInsert(t, s)
			checkCutoverDates(t, s, size+1, "2024-02-01 18:30Z", "2024-02-02")
			measureOldJobs(t, s)
		})
	}
}

func measureReleaseFile(t *testing.T, s *Store, size int, file string) {
	ctx := t.Context()
	body, err := migrations.FS.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Release()

	// Inspect locks immediately before rollback. Keep that round trip out
	// of the separate committed timing. Both passes use the unchanged file.
	tx, err := c.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := execSQL(ctx, c.Conn(), string(body)); err != nil {
		t.Fatal(err)
	}
	var locks string
	err = tx.QueryRow(ctx, `
		SELECT coalesce(string_agg(mode||'='||relname,',' ORDER BY mode,relname),'none')
		FROM pg_locks l JOIN pg_class c ON c.oid=l.relation
		WHERE pid=pg_backend_pid() AND granted AND relkind IN ('r','v','S')
		AND (relnamespace='jobs'::regnamespace OR mode<>'AccessShareLock')`).Scan(&locks)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	// Sample the real committing backend from another connection. Resolve
	// names before the DDL so the observer never waits on the locked tables.
	observer, err := s.pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Release()
	const inspect = `SELECT count(*) FROM pg_locks
		WHERE pid=$1 AND granted AND mode='AccessExclusiveLock' AND relation=ANY($2::oid[])`
	var targets []uint32
	if err := observer.QueryRow(ctx, `SELECT array_agg(oid) FROM pg_class WHERE
		relnamespace='jobs'::regnamespace AND relname IN ('jobs','job_sources','publication_candidates')`).Scan(&targets); err != nil {
		t.Fatal(err)
	}
	pid := int64(c.Conn().PgConn().PID())
	var count int
	if err := observer.QueryRow(ctx, inspect, pid, targets).Scan(&count); err != nil || count != 0 {
		t.Fatalf("before migration locks=%d err=%v", count, err)
	}
	done := make(chan time.Duration, 1)
	var executionErr error
	start := time.Now()
	go func() {
		executionErr = execSQL(ctx, c.Conn(), string(body))
		done <- time.Since(start)
	}()
	var ddl time.Duration
	var first, last time.Duration
	var peak int
	for {
		if err := observer.QueryRow(ctx, inspect, pid, targets).Scan(&count); err != nil {
			<-done
			t.Fatal(err)
		}
		if count > peak {
			peak = count
			first = time.Since(start)
		}
		if count > 0 && count == peak {
			last = time.Since(start)
		}
		select {
		case ddl = <-done:
			if executionErr != nil {
				t.Fatal(executionErr)
			}
			goto committed
		default:
			if peak > 0 && file[:3] == "048" {
				time.Sleep(time.Millisecond)
			}
		}
	}
committed:
	t.Logf("release jobs=%d version=%s exclusive_peak=%d first=%s last=%s", size, file[:3], peak, first, last)
	start = time.Now()
	if _, err := c.Exec(ctx, "INSERT INTO jobs.schema_migrations(version) VALUES ($1) ON CONFLICT DO NOTHING", file[:3]); err != nil {
		t.Fatal(err)
	}
	t.Logf("release jobs=%d version=%s ddl=%s marker=%s held=%s", size, file[:3], ddl, time.Since(start), locks)
}

// Alternate the original views and 054 on identical rows and a warm cache.
// Roll back DDL outside each timed interval. No network payload of job data.
func measureClosingDay(t *testing.T, s *Store) {
	ctx := t.Context()
	body, err := migrations.FS.ReadFile("054_closed_by_date.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(q string) {
		t.Helper()
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec("SET LOCAL jit=off; SET LOCAL max_parallel_workers_per_gather=0; SAVEPOINT baseline")
	for _, test := range []struct{ name, sql string }{
		{"count", "SELECT count(*) FROM jobs.published_jobs"},
		{"list", "SELECT p.id,p.title,p.company,d.date_value FROM jobs.published_jobs p JOIN jobs.published_job_dates d USING(id) ORDER BY d.date_value DESC,p.id DESC LIMIT 20"},
		{"reverse", "SELECT p.id,p.title,p.company,d.date_value FROM jobs.published_jobs p JOIN jobs.published_job_dates d USING(id) WHERE p.id>1000 ORDER BY d.date_value,p.id LIMIT 20"},
	} {
		var samples [2][]time.Duration
		for round := range 10 {
			for step := range 2 {
				version := (step + round) % 2
				exec("ROLLBACK TO baseline")
				if version == 1 {
					exec(string(body))
				}
				start := time.Now()
				exec(test.sql)
				elapsed := time.Since(start)
				if round > 0 {
					samples[version] = append(samples[version], elapsed)
				}
			}
		}
		slices.Sort(samples[0])
		slices.Sort(samples[1])
		before, after := samples[0][4], samples[1][4]
		t.Logf("closing 100000 %s median before=%s after=%s change=%.2f%%", test.name, before, after, 100*(float64(after)/float64(before)-1))
	}
}
