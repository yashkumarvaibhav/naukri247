package store

import (
	"fmt"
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

// Hold the same 400 visible rows fixed, add unrelated jobs in the same
// transaction and refresh the original employer without updating jobs.
func TestMatchingLookupGrowth(t *testing.T) {
	s, admin := cutover047(t)
	ctx := t.Context()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.reset(ctx); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `ALTER TABLE jobs.jobs SET (autovacuum_enabled=false);
		INSERT INTO jobs.companies(name,domain) VALUES ('Lookup','lookup.test'),('Other','other.test');
		INSERT INTO jobs.boards(company_id,platform,token) VALUES (1,'ashby','lookup'),(2,'ashby','other');
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		SET statement_timeout='200ms'; SET transaction_timeout='35s'`)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(query string) {
		t.Helper()
		if _, err := tx.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	exec(lookupJobs)
	cutoverExec(t, admin, "ANALYZE jobs.jobs")
	requireWriterState(t, admin, `SELECT reltuples=0 AND relpages>=8
		FROM pg_class WHERE oid='jobs.jobs'::regclass`)
	prev := 400
	for _, size := range []int{400, 4000, 8000, 16000} {
		for lo := prev + 1; lo <= size; lo += 400 {
			query := strings.Replace(lookupJobs, "(1,400)", fmt.Sprintf("(%d,%d)", lo, lo+399), 1)
			query = strings.Replace(query, "SELECT 1,", "SELECT 2,", 1)
			query = strings.Replace(query, "SELECT id,1,", "SELECT id,2,", 1)
			exec(query + fmt.Sprintf(" WHERE id BETWEEN %d AND %d", lo, lo+399))
		}
		prev = size
		var us []int64
		for range 9 {
			start := time.Now()
			exec("UPDATE jobs.companies SET name=name||'x' WHERE id=1")
			us = append(us, time.Since(start).Microseconds())
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT count(*)=$1 AND count(*) FILTER (WHERE company LIKE 'Lookup%')=400
			FROM jobs.ready_matching`, size).Scan(&ok); err != nil || !ok {
			t.Fatalf("%d: %v %v", size, ok, err)
		}
		lookupEvidence(t, admin, "fixed company size=%d keys=400 us=%v", size, us)
	}
}
