package store

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestOldJobDays(t *testing.T) {
	s := writerFixture(t)
	requireWriterState(t, s, `
		WITH samples(precision, value, expected) AS (VALUES
		  ('year','2024','2024-12-31'),('month','2024-02','2024-02-29'),
		  ('week','2024-02-06','2024-02-06'),('day','2024-02-05','2024-02-05'))
		SELECT bool_and(jobs.latest_posting_day(NULL,'2026-01-01Z',
		  jsonb_build_object('kind','posted','source','test','precision',precision,'approximate',true,'date',value)) IS NOT DISTINCT FROM expected::date)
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
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	run("enable", 2)
	checkBrowseIDs(t, s)
	// A clock-only transition is independent of source refresh. Simulate
	// the previous day's state by releasing just the automatic receipt.
	cutoverExec(t, s, `UPDATE jobs.publication_holds SET active=false,released_at=now()
		WHERE active AND batch_id='automatic-age' AND job_id=1`)
	run("sync", 1)
	revision := cutoverText(t, s, "SELECT revision::text FROM jobs.published_hold_revision")
	cutoverExec(t, s, "DELETE FROM jobs.schema_migrations WHERE version='052'")
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	run("sync", 0)
	if cutoverText(t, s, "SELECT revision::text FROM jobs.published_hold_revision") != revision {
		t.Fatal("a repeated pass changed the publication revision")
	}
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
	preview.Reset()
	if err := s.PreviewOldJobs(ctx, &preview, true); err != nil || preview.String() != "id\tday\tprecision\treason\n9\t2024-02-02\tunknown\treturn: age policy disabled\n" {
		t.Fatalf("rollback preview %q: %v", preview.String(), err)
	}
	run("disable", 1)
	checkBrowseIDs(t, s)
	run("sync", 0)
	requireWriterState(t, s, "SELECT count(*)=1 FROM jobs.published_jobs WHERE id IN (5,9)")
}

// Warm keyed public reads on a retained, rejected-date job. Medians keep
// service startup and runner scheduling out of the incremental measurement.
func ageReadCost(t *testing.T, s *Store) time.Duration {
	t.Helper()
	var samples []time.Duration
	for range 21 {
		start := time.Now()
		requireWriterState(t, s, `SELECT EXISTS(SELECT FROM jobs.published_jobs p
			JOIN jobs.published_job_dates d USING(id) WHERE p.id=2)
			AND EXISTS(SELECT FROM jobs.published_ready_matching_jobs WHERE id=2)`)
		samples = append(samples, time.Since(start))
	}
	slices.Sort(samples)
	return samples[len(samples)/2]
}

func measureOldJobs(t *testing.T, s *Store) {
	t.Helper()
	before := ageReadCost(t, s)
	for _, mode := range []string{"enable", "sync", "disable"} {
		start := time.Now()
		n, err := s.SyncOldJobs(t.Context(), mode)
		elapsed := time.Since(start)
		t.Logf("old jobs %s changed=%d elapsed=%s", mode, n, elapsed)
		if err != nil || elapsed > time.Minute {
			t.Fatalf("age pass: %v elapsed %v", err, elapsed)
		}
		if mode == "sync" {
			after := ageReadCost(t, s)
			t.Logf("old jobs keyed median before=%v after=%v delta=%v", before, after, after-before)
			if n != 0 || after-before > 5*time.Millisecond {
				t.Errorf("unchanged sweep changed=%d keyed delta=%v", n, after-before)
			}
		}
	}
}

func TestOldJobBoardCorrection(t *testing.T) {
	s := writerFixture(t)
	s.SetPreDeleteHook(nil)
	ctx := t.Context()
	if _, err := s.SyncOldJobs(ctx, "enable"); err != nil {
		t.Fatal(err)
	}
	company, board, err := s.EnsureBoard(ctx, "Age", "age.test", "lever", "age", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("age", "https://age.test/jobs/1", "age")
	p.ApplyNorm = p.ApplyURL
	apply := func(wantNew int) {
		t.Helper()
		res, err := s.ApplyBoard(ctx, ApplyInput{BoardID: board, CompanyID: company, Company: "Age", Platform: "lever", Postings: []Posting{p}})
		if err != nil || res.New != wantNew || res.Expired != 0 {
			t.Fatalf("board %+v: %v", res, err)
		}
	}
	old := time.Now().UTC().AddDate(0, 0, -367)
	p.PostedAt = &old
	p.DateFact = &platform.DateFact{Kind: "posted", Date: old.In(indiaDay).Format(time.DateOnly), Source: "lever.createdAt", Precision: "instant", Creation: true}
	apply(1)
	requireWriterState(t, s, `SELECT NOT EXISTS(SELECT FROM jobs.published_jobs WHERE company='Age')`)
	var id int64
	var seen time.Time
	if err := s.pool.QueryRow(ctx, "SELECT id,first_seen_at FROM jobs.jobs WHERE company_id=$1", company).Scan(&id, &seen); err != nil {
		t.Fatal(err)
	}
	newer := time.Now().UTC().AddDate(0, 0, -10)
	p.PostedAt = &newer
	p.DateFact = &platform.DateFact{Kind: "posted", Date: newer.In(indiaDay).Format(time.DateOnly), Source: "original.datePosted", Precision: "instant"}
	apply(0)
	apply(0)
	var visible bool
	err = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT FROM jobs.published_jobs p JOIN jobs.published_job_dates d USING(id)
		WHERE p.id=$1 AND d.first_seen_at=$2 AND d.effective_posted_at=$3)`, id, seen, newer).Scan(&visible)
	if err != nil || !visible {
		t.Fatalf("corrected job visible=%t: %v", visible, err)
	}
}
