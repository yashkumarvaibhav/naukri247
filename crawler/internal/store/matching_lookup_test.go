package store

import (
	"fmt"
	"strings"
	"testing"
)

const lookupJobs = `
	INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
		content_hash,description_hash,apply_by,apply_url)
	SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
		'x','x',current_date+30,'https://lookup.test/jobs/'||i FROM generate_series(1,400) i;
	INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,
		content_hash,last_seen_at)
	SELECT id,1,id::text,title,apply_url,apply_url,content_hash,now()-interval '1 day'
	FROM jobs.jobs`

func lookupFixture(t *testing.T) *Store {
	t.Helper()
	s, admin := cutover047(t)
	ctx := t.Context()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.reset(ctx); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `
		ALTER TABLE jobs.jobs SET (autovacuum_enabled=false);
		INSERT INTO jobs.companies(name,domain) VALUES ('Lookup','lookup.test');
		INSERT INTO jobs.boards(company_id,platform,token,tenant,site) VALUES (1,'ashby','lookup','','');
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		SET statement_timeout='200ms'; SET transaction_timeout='35s'`)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, lookupJobs); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, admin, "ANALYZE jobs.jobs")
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT reltuples=0 AND relpages>=8
		FROM pg_class WHERE oid='jobs.jobs'::regclass`)
	requireWriterState(t, s, "SELECT count(*)=400 FROM jobs.ready_matching")
	return s
}

func TestMatchingLookupBatches(t *testing.T) {
	s := lookupFixture(t)
	ctx := t.Context()
	check := func() {
		t.Helper()
		d, err := s.CheckMatching(ctx, false)
		if err != nil || d.Total() != 0 || !d.Complete {
			t.Fatalf("projection differs: %+v %v", d, err)
		}
		requireWriterState(t, s, `SELECT count(*)=400 AND count(apply_by)=400 AND count(seen_until)=400
			FROM jobs.ready_matching`)
	}
	for _, n := range []int{1, 2, 20, 400} {
		cutoverExec(t, s, fmt.Sprintf("UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=%d", n))
		check()
	}
	cutoverExec(t, s, "UPDATE jobs.companies SET name='Renamed'")
	check()
	// Forward confirmation takes the deadline shortcut. A retreat must
	// re-evaluate eligibility and recompute the deadline for every ID.
	cutoverExec(t, s, "UPDATE jobs.job_sources SET last_seen_at=now()")
	check()
	cutoverExec(t, s, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day'")
	check()
	// Two new links produce repeated job IDs. Check the caller's local
	// mode before commit, when a missing restore would still be visible.
	cutoverExec(t, s, `SET LOCAL plan_cache_mode='force_generic_plan';
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		VALUES (1,1,'copy-a','x',now()),(1,1,'copy-b','x',now());
		DO $$ BEGIN
			IF current_setting('plan_cache_mode') <> 'force_generic_plan' THEN
				RAISE EXCEPTION 'matching refresh leaked the plan mode';
			END IF;
		END $$`)
	check()
	cutoverExec(t, s, "DELETE FROM jobs.ready_matching WHERE id=1")
	for _, apply := range []bool{false, true} {
		d, err := s.CheckMatching(ctx, apply)
		if err != nil || d != (MatchingDiff{Missing: 1}) {
			t.Fatalf("apply=%t: %+v %v", apply, d, err)
		}
	}
	check()
	// Reuse the writing session after the heap grows. No source means
	// the added jobs stay unpublished. Exercise the same 400 visible IDs.
	cutoverExec(t, s, `INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,
			subdomains,content_hash,description_hash,apply_by,apply_url)
		SELECT 1,'Unconfirmed '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x',current_date+30,'https://lookup.test/more/'||i FROM generate_series(1,3600) i`)
	cutoverExec(t, s, "UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=400")
	check()
	requireWriterState(t, s, `SELECT reltuples=0 AND relpages>=8
		FROM pg_class WHERE oid='jobs.jobs'::regclass`)
}

// Compare the keyed subquery in 050 against the same occupied heap
// after an empty statistics sample. The original 200ms gate runs separately.
func TestCompanyIndexMatchingPlan(t *testing.T) {
	s := lookupFixture(t)
	ctx := t.Context()
	up, down := companyIndexScripts(t)
	cutoverExec(t, s, `INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,
			subdomains,content_hash,description_hash,apply_by,apply_url)
		SELECT 1,'Unconfirmed '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x',current_date+30,'https://lookup.test/more/'||i FROM generate_series(1,3600) i`)

	for _, mode := range []struct{ name, ddl string }{{"installed", "SELECT 1"}, {"removed", down}, {"recreated", up}} {
		cutoverExec(t, s, mode.ddl)
		rows, err := s.pool.Query(ctx, `EXPLAIN (ANALYZE,BUFFERS,TIMING OFF)
 SELECT e.* FROM (SELECT DISTINCT id FROM unnest((SELECT ARRAY(SELECT generate_series(1,20)::bigint))) u(id)) k
 CROSS JOIN LATERAL (SELECT * FROM jobs.matching_expected WHERE id=k.id OFFSET 0) e`)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			if strings.Contains(line, "on jobs ") || strings.Contains(line, "Index Cond:") || strings.Contains(line, "Rows Removed") || strings.Contains(line, "Execution Time:") {
				t.Logf("%s %s", mode.name, line)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		_, err = s.pool.Exec(ctx, "UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=400")
		t.Logf("%s 400 keys: %v", mode.name, err)
	}
}
