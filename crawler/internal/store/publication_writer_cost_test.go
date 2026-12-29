package store

import "testing"

// Exercise the exact SELECTs used inside the trigger. A Function Scan would
// hide a full catalogue pass even if its outer filter returned just one row.
func TestCutoverWriterCost(t *testing.T) {
	s, _ := cutover047(t)
	cutoverExec(t, s, `
		INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
			content_hash,description_hash,posted_at,first_seen_at,apply_url)
		SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x','2024-02-01 18:30Z','2024-05-01 18:30Z','https://cutover.test/jobs/'||i
		FROM generate_series(5,4100) i;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
			content_hash,source_posted_at,first_seen_at,last_seen_at)
		SELECT id,2,id::text,title,apply_url,content_hash,posted_at,first_seen_at,now()
		FROM jobs.jobs WHERE id>4`)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET source_posted_at='2024-03-01' WHERE job_id BETWEEN 5 AND 68;
		UPDATE jobs.jobs SET posted_at='2024-03-01' WHERE id BETWEEN 5 AND 68;
		ANALYZE jobs.jobs,jobs.job_sources,jobs.legacy_job_dates,jobs.legacy_source_dates`)
	requireWriterState(t, s, `SELECT count(*)=4100 AND count(DISTINCT id)=4100
		AND count(effective_posted_at)=1 AND min(id) FILTER (WHERE newness_eligible)=1
		FROM jobs.published_job_dates`)

	type node struct {
		Type     string  `json:"Node Type"`
		Relation string  `json:"Relation Name"`
		Rows     float64 `json:"Actual Rows"`
		Loops    int     `json:"Actual Loops"`
		Buffers  int     `json:"Shared Hit Blocks"`
		Plans    []node
	}
	for _, q := range []string{
		"SELECT * FROM jobs.legacy_source_candidates() WHERE owner_id=42",
		"SELECT * FROM jobs.legacy_job_candidates(false) WHERE job_id=42",
		"SELECT * FROM jobs.job_date_basis WHERE id=42",
	} {
		var plans []struct{ Plan node }
		if err := s.pool.QueryRow(t.Context(), "EXPLAIN (ANALYZE,BUFFERS,TIMING OFF,FORMAT JSON) "+q).
			Scan(&plans); err != nil || len(plans) != 1 || plans[0].Plan.Rows != 1 {
			t.Fatalf("%s: %v %v", q, plans, err)
		}
		var inspect func(node)
		inspect = func(n node) {
			if n.Loops > 0 && (n.Type == "Function Scan" || n.Type == "Seq Scan" &&
				(n.Relation == "jobs" || n.Relation == "job_sources" ||
					n.Relation == "legacy_source_dates" || n.Relation == "legacy_job_dates")) {
				t.Errorf("%s: unexpected %s on %s", q, n.Type, n.Relation)
			}
			for _, child := range n.Plans {
				inspect(child)
			}
		}
		inspect(plans[0].Plan)
		t.Logf("%s: %d shared hits", q, plans[0].Plan.Buffers)
	}
}

// The 400-job vector seed in TestCompanyLadderCost attaches titled links
// with URLs but no dates. Neither side can supply a stamp in that case.
// A zero-row INSERT still acquires RowExclusiveLock, so check the lock set
// inside the same transaction instead of relying on a noisy wall clock.
func TestCutoverUndatedWriterCost(t *testing.T) {
	s := writerFixture(t)
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
			content_hash,description_hash,apply_url)
		VALUES(1,'Undated','hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x','https://cutover.test/jobs/undated');
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,content_hash,last_seen_at)
		SELECT id,2,'undated',title,apply_url,content_hash,now() FROM jobs.jobs WHERE title='Undated'`); err != nil {
		t.Fatal(err)
	}
	var skipped bool
	err = tx.QueryRow(ctx, `SELECT NOT EXISTS (
		SELECT FROM pg_locks WHERE pid=pg_backend_pid() AND mode='RowExclusiveLock'
		AND relation IN ('jobs.legacy_job_dates'::regclass,'jobs.legacy_source_dates'::regclass)
	)`).Scan(&skipped)
	if err != nil || !skipped {
		t.Fatalf("undated attachment entered history writes: %v", err)
	}
	// A source-only stamp still needs its own exclusion. The first raw
	// canonical stamp must be guarded even if that source later goes blank.
	if _, err := tx.Exec(ctx, `
		UPDATE jobs.job_sources SET source_posted_at='2024-01-01' WHERE source_job_id='undated';
		UPDATE jobs.job_sources SET source_posted_at=NULL WHERE source_job_id='undated';
		UPDATE jobs.jobs SET posted_at='2024-02-01' WHERE title='Undated'`); err != nil {
		t.Fatal(err)
	}
	var guarded bool
	err = tx.QueryRow(ctx, `SELECT h.stamp='2024-01-01' AND h.fact->>'kind'='first_seen'
		AND s.source_posted_at IS NULL AND d.raw_posted_at='2024-02-01'
		AND d.date_kind='first_seen' AND d.effective_posted_at IS NULL
		AND NOT (d.posted_within_eligible OR d.freshness_eligible OR d.newness_eligible)
		FROM jobs.job_sources s JOIN jobs.legacy_source_dates h ON h.source_id=s.id
		JOIN jobs.published_job_dates d ON d.id=s.job_id WHERE s.source_job_id='undated'`).Scan(&guarded)
	if err != nil || !guarded {
		t.Fatalf("lost independent source or canonical exclusion: %v", err)
	}
}
