package store

import (
	"fmt"
	"strings"
	"testing"
	"time"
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
	for _, query := range []string{
		"SELECT * FROM jobs.matching_expected WHERE id=ANY('{1,2}'::bigint[])",
		compareMatching,
		"INSERT INTO jobs.ready_matching SELECT * FROM jobs.matching_expected",
	} {
		rows, err := s.pool.Query(ctx, "EXPLAIN (COSTS OFF) "+query)
		if err != nil {
			t.Fatal(err)
		}
		var plan []string
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(line, "Scan on jobs ") || strings.Contains(line, "Join Filter:") {
				plan = append(plan, strings.TrimSpace(line))
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		t.Logf("%.25s %v", strings.TrimSpace(query), plan)
	}
	probe := func(sql string) {
		start := time.Now()
		_, err := s.pool.Exec(ctx, sql)
		t.Logf("%.75s %s %v", strings.TrimSpace(sql), time.Since(start), err)
		if err != nil {
			t.Fail()
		}
	}
	for _, n := range []int{1, 2, 20, 400} {
		probe(fmt.Sprintf("UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=%d", n))
	}
	probe("UPDATE jobs.companies SET name='Renamed'")
	probe("UPDATE jobs.job_sources SET last_seen_at=now()")
	probe("UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day'")
	probe(compareMatching)
	probe("DELETE FROM jobs.ready_matching; INSERT INTO jobs.ready_matching SELECT * FROM jobs.matching_expected")
}
