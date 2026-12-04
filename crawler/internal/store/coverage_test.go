package store

import (
	"context"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestCoverageRosterFollowsTheConfiguredSeeds(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var rows, boards, workday int
	read := func() {
		t.Helper()
		err := s.pool.QueryRow(ctx, `
			SELECT count(*), coalesce(sum(boards), 0),
				coalesce(sum(boards) FILTER (WHERE platform = 'workday'), 0)
			FROM jobs.published_coverage_boards`).Scan(&rows, &boards, &workday)
		if err != nil {
			t.Fatal(err)
		}
	}
	read()
	if rows != 0 {
		t.Fatalf("unpublished roster has %d rows", rows)
	}
	if _, _, err := s.EnsureBoard(ctx, "Paused Co", "paused.example", "workday", "", "paused", "Careers", "wd1", false); err != nil {
		t.Fatal(err)
	}
	seeds, err := seed.Load("../../../data/seed_boards.csv")
	if err != nil {
		t.Fatal(err)
	}
	var activeBoards, activeWorkday int
	for _, entry := range seeds {
		if entry.InactiveReason != "" {
			continue
		}
		activeBoards++
		if entry.Platform == platform.Workday {
			activeWorkday++
		}
	}
	if err := s.PublishCoverageRoster(ctx, seeds); err != nil {
		t.Fatal(err)
	}
	read()
	if boards != activeBoards || workday != activeWorkday {
		t.Fatalf("configured roster has %d boards and %d Workday, want %d and %d", boards, workday, activeBoards, activeWorkday)
	}
	entries := []seed.Board{
		{Company: "Active Co", Domain: "active.example", Platform: "lever", Token: "active"},
		{Company: "Paused Co", Domain: "paused.example", Platform: "workday", Tenant: "paused", Site: "Careers", InactiveReason: "paused"},
	}
	if err := s.PublishCoverageRoster(ctx, entries); err != nil {
		t.Fatal(err)
	}
	read()
	if rows != 1 || boards != 1 || workday != 0 {
		t.Fatalf("replacement has %d rows, %d boards, %d Workday", rows, boards, workday)
	}
	var historical int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.boards WHERE platform = 'workday'").Scan(&historical); err != nil || historical != 1 {
		t.Fatalf("historical boards = %d, err = %v", historical, err)
	}
	entries[0].InactiveReason = "company_opt_out_2026-12-04"
	if err := s.PublishCoverageRoster(ctx, entries); err != nil {
		t.Fatal(err)
	}
	read()
	if rows != 1 || boards != 0 {
		t.Fatalf("empty published roster has %d rows and %d boards", rows, boards)
	}
}
