package store

import (
	"bytes"
	"testing"
	"time"
)

func TestOldJobDays(t *testing.T) {
	s := writerFixture(t)
	requireWriterState(t, s, `
		WITH samples(precision, value, expected) AS (VALUES
		  ('year','2024','2024-12-31'),('month','2024-02','2024-02-29'),
		  ('week','2024-02-06','2024-02-06'),('day','2024-02-05','2024-02-05'))
		SELECT bool_and(jobs.latest_posting_day(NULL,'2026-01-01Z',
		  jsonb_build_object('kind','posted','source','test','precision',precision,'approximate',true,'date',value))=expected::date)
		AND count(*)=4 FROM samples`)
	requireWriterState(t, s, `
		SELECT jobs.latest_posting_day(NULL,'2020-01-01Z',NULL) IS NULL
		  AND jobs.latest_posting_day('2024-01-01Z','2023-01-01Z',NULL) IS NULL
		  AND jobs.latest_posting_day('2024-01-01Z','2024-02-01Z','{"kind":"first_seen"}') IS NULL
		  AND jobs.latest_posting_day(NULL,'2025-01-01Z',
		    '{"kind":"online_since","source":"test","precision":"day","date":"2024-03-01","approximate":true}')='2024-03-01'
		  AND jobs.latest_posting_day('2020-01-01Z','2024-01-01Z','{"source":"last_updated_at"}') IS NULL
		  AND NOT jobs.posting_is_old('2025-01-01','2026-01-01 18:29:59Z')
		  AND jobs.posting_is_old('2025-01-01','2026-01-01 18:30Z')`)
}

func TestOldJobLifecycle(t *testing.T) {
	s := writerFixture(t)
	ctx := t.Context()
	run := func(mode string, want int64) {
		t.Helper()
		n, err := s.SyncOldJobs(ctx, mode)
		if err != nil || n != want {
			t.Fatalf("%s changed %d, want %d: %v", mode, n, want, err)
		}
	}
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET title='Same',description='text',posted_at=NULL,date_fact=NULL WHERE id=2;
		UPDATE jobs.jobs SET title='Same',description='text' WHERE id=1;
		INSERT INTO jobs.publication_holds(job_id,batch_id,reason) VALUES(5,'review','review')`)
	requireWriterState(t, s, "SELECT count(*)=1 FROM jobs.published_openings")
	var preview bytes.Buffer
	if err := s.PreviewOldJobs(ctx, &preview, false); err != nil || preview.String() != "id\tday\tprecision\treason\n1\t2024-02-02\tunknown\thide: posted over a year ago\n" {
		t.Fatalf("preview %q: %v", preview.String(), err)
	}
	run("enable", 2)
	run("sync", 0)
	requireWriterState(t, s, `
		SELECT NOT EXISTS(SELECT FROM jobs.published_openings)
		  AND EXISTS(SELECT FROM jobs.published_jobs WHERE id=2)
		  AND NOT EXISTS(SELECT FROM jobs.published_jobs WHERE id=1)
		  AND NOT EXISTS(SELECT FROM jobs.published_job_dates WHERE id=1)
		  AND NOT EXISTS(SELECT FROM jobs.ready_matching WHERE id=1)
		  AND (SELECT count(*)=2 FROM jobs.publication_holds WHERE active AND job_id=5)`)
	// Simulate an interrupted crawl. A committed old-writer insert is hidden
	// even without the finish pass. A rolled-back correction cannot leak it.
	legacyInsert(t, s)
	cutoverExec(t, s, "BEGIN; UPDATE jobs.jobs SET posted_at=NULL WHERE id=9; ROLLBACK")
	requireWriterState(t, s, "SELECT NOT EXISTS(SELECT FROM jobs.published_jobs WHERE id=9)")
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at=now()-interval '1 day',first_seen_at=now(),
		date_fact='{"kind":"posted","precision":"instant"}' WHERE id IN (1,5)`)
	requireWriterState(t, s, `
		SELECT EXISTS(SELECT FROM jobs.published_jobs WHERE id=1)
		  AND EXISTS(SELECT FROM jobs.ready_matching WHERE id=1)
		  AND NOT EXISTS(SELECT FROM jobs.published_jobs WHERE id=5)
		  AND NOT EXISTS(SELECT FROM jobs.published_job_closures)`)
	run("disable", 1)
	run("sync", 0)
	requireWriterState(t, s, "SELECT count(*)=1 FROM jobs.published_jobs WHERE id IN (5,9)")
}

func measureOldJobs(t *testing.T, s *Store) {
	t.Helper()
	for _, mode := range []string{"enable", "sync", "disable"} {
		start := time.Now()
		n, err := s.SyncOldJobs(t.Context(), mode)
		elapsed := time.Since(start)
		t.Logf("old jobs %s changed=%d elapsed=%s", mode, n, elapsed)
		if err != nil || elapsed > time.Minute {
			t.Fatalf("age pass: %v elapsed %v", err, elapsed)
		}
	}
}
