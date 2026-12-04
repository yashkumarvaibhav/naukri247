package store

import (
	"context"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func confirmFixtureJobs(t *testing.T, s *Store, companyID int64) {
	t.Helper()
	_, err := s.pool.Exec(context.Background(), `
		WITH board AS (
			INSERT INTO jobs.boards (company_id, platform, token) VALUES ($1, 'greenhouse', 'fixture') RETURNING id
		)
		INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, last_seen_at)
		SELECT job.id, board.id, job.id::text, job.content_hash, statement_timestamp()
		FROM jobs.jobs AS job CROSS JOIN board WHERE job.company_id = $1`, companyID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLastCheckedTracksCompletePassesAndNewestSource(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, gh, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	_, lever, err := s.EnsureBoard(ctx, "Acme", "acme.example", "lever", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	apply := func(board int64, platform string, partial, unchanged bool, p ...Posting) {
		t.Helper()
		_, err := s.ApplyBoard(ctx, ApplyInput{
			BoardID: board, CompanyID: company, Company: "Acme", Platform: platform,
			ETag: "fixture", Truncated: partial, NotModified: unchanged, Postings: p,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	visibility := func(want int) {
		t.Helper()
		var jobs, matching, stored int
		err := s.pool.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM jobs.published_jobs),
			       (SELECT count(*) FROM jobs.published_matching_jobs),
			       (SELECT count(*) FROM jobs.jobs)`).Scan(&jobs, &matching, &stored)
		if err != nil || jobs != want || matching != want || stored != 1 {
			t.Fatalf("published=%d matching=%d stored=%d want published=%d: %v", jobs, matching, stored, want, err)
		}
	}
	p := sample("g1", "https://acme.example/job", "req")
	apply(gh, "greenhouse", true, false, p)
	visibility(0)
	if etag, err := s.BoardETag(ctx, gh); err != nil || etag != "" {
		t.Fatalf("partial pass retained ETag %q: %v", etag, err)
	}
	apply(gh, "greenhouse", false, false, p)
	visibility(1)
	p.SourceJobID = "l1"
	apply(lever, "lever", false, false, p)
	_, err = s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_ok_at=now()-interval '8 days';
		UPDATE jobs.job_sources
		  SET last_seen_at=now()-interval '8 days' WHERE source_job_id='g1'`)
	if err != nil {
		t.Fatal(err)
	}
	var latest, leverCheck time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT last_checked_at FROM jobs.published_jobs),
		       (SELECT last_seen_at FROM jobs.job_sources WHERE source_job_id='l1')`).Scan(&latest, &leverCheck); err != nil || !latest.Equal(leverCheck) {
		t.Fatalf("published %v, newest %v: %v", latest, leverCheck, err)
	}
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '8 days'"); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkBoardFailure(ctx, gh, "http_503", "fixture"); err != nil {
		t.Fatal(err)
	}
	apply(lever, "lever", true, false, p)
	visibility(0)
	var recentBoards int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.boards WHERE last_ok_at > now()-interval '7 days'").Scan(&recentBoards); err != nil || recentBoards != 0 {
		t.Fatalf("failed or partial board became recent: %d, %v", recentBoards, err)
	}
	// The Greenhouse validator still represents a complete list; the failed pass
	// did not erase it. A 304 restores the existing canonical row.
	apply(gh, "greenhouse", false, true)
	visibility(1)
	var synced bool
	if err := s.pool.QueryRow(ctx, `
		SELECT b.last_ok_at = s.last_seen_at
		FROM jobs.boards b JOIN jobs.job_sources s ON b.id=s.board_id
		WHERE s.source_job_id='g1'`).Scan(&synced); err != nil || !synced {
		t.Fatalf("304 did not confirm the source and board together: %v", err)
	}
}

func TestLastCheckedBackfillIsReadOnlyThenPreservesLiveEvidence(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	apply := func() {
		t.Helper()
		_, err := s.ApplyBoard(ctx, ApplyInput{
			BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse",
			Postings: []Posting{sample("g1", "https://acme.example/job", "req")},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	apply()
	_, err = s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_ok_at=NULL;
		UPDATE jobs.job_sources SET last_seen_at=NULL, first_seen_at=now()-interval '10 days'`)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = s.EnsureBoard(ctx, "Acme", "acme.example", "workday", "", "unknown", "Careers", "wd1", true)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().AddDate(0, 0, -4).UTC().Truncate(time.Second)
	evidence := map[seed.ReportBoard]time.Time{{Platform: "greenhouse", Key: "acme"}: at}
	backfill := func(dry bool) []BackfillBoard {
		t.Helper()
		plan, err := s.BackfillLastChecked(ctx, evidence, dry)
		if err != nil || len(plan) != 2 {
			t.Fatalf("plan=%+v err=%v", plan, err)
		}
		return plan
	}
	if plan := backfill(true); !plan[0].LastOKAt.Equal(at) || plan[1].LastOKAt.Unix() != 0 {
		t.Fatalf("dry-run plan %+v", plan)
	}
	var last *time.Time
	if err := s.pool.QueryRow(ctx, "SELECT last_seen_at FROM jobs.job_sources").Scan(&last); err != nil || last != nil {
		t.Fatalf("dry run wrote source: %v, %v", last, err)
	}
	backfill(false)
	if err := s.pool.QueryRow(ctx, "SELECT last_checked_at FROM jobs.published_jobs").Scan(&last); err != nil || last == nil || !last.Equal(at) {
		t.Fatalf("backfill did not populate the view: %v, %v", last, err)
	}
	apply()
	if plan := backfill(false); plan[0].Evidence != "stored" || !plan[0].LastOKAt.After(at) {
		t.Fatalf("backfill reverted a live confirmation: %+v", plan)
	}
}
