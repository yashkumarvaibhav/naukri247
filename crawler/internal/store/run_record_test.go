package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestSaveRunStoresAllBoardRows(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	record := RunRecord{
		Started: time.Now().Add(-time.Minute), CatalogRefresh: true,
		BoardsOK: 400, BoardsNotModified: 400, BoardsFailed: 400,
	}
	for i := range 1200 {
		b := RunBoard{
			Company: fmt.Sprintf("Company %04d", i), Platform: "greenhouse", Board: fmt.Sprintf("board-%04d", i),
		}
		switch i % 3 {
		case 0:
			b.Outcome = "ok"
			b.New, b.Updated, b.Closed = i+1, i+2, i+3
		case 1:
			b.Outcome = "not_modified"
		case 2:
			b.Outcome = "failed"
			b.Reason = "rate_limited"
		}
		record.Boards = append(record.Boards, b)
	}
	want := record.Boards
	record.Boards = append(record.Boards, RunBoard{Board: "skipped", Outcome: "skipped"})
	if err := s.SaveRun(ctx, record); err != nil {
		t.Fatal(err)
	}

	var id int64
	var ok, notModified, failed int
	var refreshed bool
	if err := s.pool.QueryRow(ctx, `
		SELECT id, boards_ok, boards_not_modified, boards_failed,
		       catalog_refreshed_at IS NOT NULL AND catalog_refreshed_at = finished_at
		FROM jobs.crawl_runs`).Scan(&id, &ok, &notModified, &failed, &refreshed); err != nil {
		t.Fatal(err)
	}
	if ok != record.BoardsOK || notModified != record.BoardsNotModified || failed != record.BoardsFailed || !refreshed {
		t.Fatalf("run summary has ok=%d not_modified=%d failed=%d refreshed=%t", ok, notModified, failed, refreshed)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT company, platform, board, outcome, reason, jobs_new, jobs_updated, jobs_closed
		FROM jobs.crawl_run_boards WHERE run_id = $1 ORDER BY board`, id)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowToStructByPos[RunBoard])
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("saved %d board rows, want %d", len(got), len(want))
	}
	for i, b := range got {
		if b != want[i] {
			t.Fatalf("board row %d = %+v, want %+v", i, b, want[i])
		}
	}
}

func TestSaveRunRollsBackOnBoardWriteFailure(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	// PostgreSQL text rejects the NUL byte in the second row.
	err := s.SaveRun(ctx, RunRecord{
		Started: time.Now(), CatalogRefresh: true,
		Boards: []RunBoard{
			{Platform: "greenhouse", Board: "valid", Outcome: "ok"},
			{Platform: "greenhouse", Board: "invalid", Outcome: "failed", Reason: "bad\x00reason"},
		},
	})
	if err == nil {
		t.Fatal("SaveRun accepted an invalid board row")
	}
	var runs, boards int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.crawl_runs),
		(SELECT count(*) FROM jobs.crawl_run_boards)`).Scan(&runs, &boards); err != nil {
		t.Fatal(err)
	}
	if runs != 0 || boards != 0 {
		t.Fatalf("failed save left %d run rows and %d board rows", runs, boards)
	}
}
