package store

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// One Actions measurement only. Preserve successful measurements through the
// disposable PostgreSQL service output, since the store job isn't verbose.
func lookupEvidence(t *testing.T, s *Store, format string, args ...any) {
	t.Helper()
	msg := fmt.Sprintf(format, args...)
	t.Log(msg)
	if _, err := s.pool.Exec(t.Context(), "SELECT set_config('probe.lookup',$1,false)", msg); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `DO $$ BEGIN RAISE LOG 'LOOKUP %',current_setting('probe.lookup'); END $$`)
}

func explainLookup(t *testing.T, s *Store, label, query string) {
	t.Helper()
	rows, err := s.pool.Query(t.Context(), "EXPLAIN (ANALYZE,BUFFERS,TIMING OFF) "+query)
	if err != nil {
		t.Fatal(err)
	}
	var plan []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(line, "on jobs ") || strings.Contains(line, "on job_sources ") ||
			strings.Contains(line, "Index Cond:") || strings.Contains(line, "Rows Removed by Filter") ||
			strings.Contains(line, "Execution Time") || len(plan) < 2 {
			plan = append(plan, strings.TrimSpace(line))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	lookupEvidence(t, s, "PLAN %s %s", label, strings.Join(plan, " | "))
}

func TestLookupMeasurements(t *testing.T) {
	s := lookupFixture(t)
	cutoverExec(t, s, `RESET ROLE; LOAD 'auto_explain'; SET auto_explain.log_nested_statements=on;
		SET auto_explain.log_analyze=on; SET auto_explain.log_buffers=on;
		SET auto_explain.log_timing=off; SET ROLE naukri247_crawler`)
	body := cutoverText(t, s, matchingDefinition)
	_, wanted, ok := strings.Cut(body, "WITH wanted AS MATERIALIZED (")
	if !ok {
		t.Fatal("wanted CTE missing")
	}
	wanted, _, _ = strings.Cut(wanted, "), previous AS MATERIALIZED")
	prev := 400
	for _, size := range []int{400, 4000, 8000} {
		if size > 400 {
			// Grow the same heap without refreshing its zero-row statistics.
			cutoverExec(t, s, strings.Split(strings.Replace(lookupJobs, "(1,400)", fmt.Sprintf("(%d,%d)", prev+1, size), 1), ";")[0])
			for lo := prev + 1; lo <= size; lo += 400 {
				cutoverExec(t, s, fmt.Sprintf(`INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,
					content_hash,last_seen_at) SELECT id,1,id::text,content_hash,now() FROM jobs.jobs
					WHERE id BETWEEN %d AND %d`, lo, lo+399))
			}
		}
		prev = size
		stats := cutoverText(t, s, "SELECT reltuples||'/'||relpages FROM pg_class WHERE oid='jobs.jobs'::regclass")
		for _, n := range []int{1, 2, 20, 400} {
			sql := fmt.Sprintf("UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=%d", n)
			var us []int64
			for i := range 7 {
				if i == 6 && (n == 20 || n == 400) {
					cutoverExec(t, s, "RESET ROLE; SET auto_explain.log_min_duration=0; SET ROLE naukri247_crawler")
				}
				start := time.Now()
				cutoverExec(t, s, sql)
				us = append(us, time.Since(start).Microseconds())
			}
			cutoverExec(t, s, "RESET ROLE; SET auto_explain.log_min_duration=-1; SET ROLE naukri247_crawler")
			lookupEvidence(t, s, "bad stats=%s size=%d keys=%d us=%v", stats, size, n, us)
			if n == 1 || n == 400 {
				explainLookup(t, s, fmt.Sprintf("%d/%d", size, n),
					strings.ReplaceAll(wanted, "affected", fmt.Sprintf("(ARRAY(SELECT generate_series(1,%d)::bigint))", n)))
			}
		}
		if size == 400 {
			cutoverExec(t, s, "SET enable_nestloop=off")
			explainLookup(t, s, "check", compareMatching)
			explainLookup(t, s, "refill-input", "SELECT * FROM jobs.matching_expected")
			cutoverExec(t, s, "RESET enable_nestloop")
		}
	}
}

func TestLookupAnalyzed(t *testing.T) {
	s, _ := cutover047(t)
	ctx := t.Context()
	old := cutoverText(t, s, matchingDefinition)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	newDDL := cutoverText(t, s, matchingDefinition)
	if err := s.reset(ctx); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `
		INSERT INTO jobs.companies(name,domain) VALUES ('Lookup','lookup.test');
		INSERT INTO jobs.boards(company_id,platform,token,tenant,site) VALUES (1,'ashby','lookup','','');
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`)
	cutoverExec(t, s, strings.Replace(lookupJobs, "(1,400)", "(1,30000)", 1))
	// Wait for the service's own autoanalyze on committed synthetic rows.
	const stats = `SELECT (count(*)=3 AND bool_and(reltuples=30000))::text FROM pg_class
		WHERE oid IN ('jobs.jobs'::regclass,'jobs.job_sources'::regclass,'jobs.ready_matching'::regclass)`
	for range 100 {
		if cutoverText(t, s, stats) == "true" {
			break
		}
		time.Sleep(time.Second)
	}
	if cutoverText(t, s, stats) != "true" {
		t.Fatal("autoanalyze did not see 30000 committed rows on each table")
	}
	for _, n := range []int{1, 2, 20, 400} {
		sql := fmt.Sprintf("UPDATE jobs.jobs SET apply_by=apply_by+1 WHERE id<=%d", n)
		for _, v := range []int{43, 50, 50, 43} {
			ddl := old
			if v == 50 {
				ddl = newDDL
			}
			cutoverExec(t, s, ddl)
			var us []int64
			for i := range 15 {
				start := time.Now()
				cutoverExec(t, s, sql)
				if i >= 6 {
					us = append(us, time.Since(start).Microseconds())
				}
			}
			slices.Sort(us)
			lookupEvidence(t, s, "30000 keys=%d version=%d median=%d us=%v", n, v, us[4], us)
		}
	}
	cutoverExec(t, s, newDDL)
	if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
		t.Fatalf("30000 rows: %+v %v", d, err)
	}
}
