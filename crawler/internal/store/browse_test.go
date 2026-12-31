package store

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestBrowseLostJournal(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 4)
	for _, damage := range []string{"DELETE FROM jobs.browse_dirty", "TRUNCATE jobs.browse_dirty"} {
		t.Run(damage, func(t *testing.T) {
			if _, err := s.pool.Exec(t.Context(), "SELECT jobs.prepare_browse(); UPDATE jobs.jobs SET title=title||' edited' WHERE id=1; "+damage); err != nil {
				t.Fatal(err)
			}
			requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
		})
	}
}

func TestBrowseCopyAndRollback(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 5)
	if _, err := s.pool.Exec(ctx, "SELECT jobs.prepare_browse()"); err != nil {
		t.Fatal(err)
	}
	for _, commit := range []bool{false, true} {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		n, err := tx.CopyFrom(ctx, pgx.Identifier{"jobs", "job_moderation"}, []string{"job_id", "hidden", "reason"},
			pgx.CopyFromRows([][]any{{int64(1), true, "hide during copy"}, {int64(2), true, "hide during copy"}}))
		if err != nil || n != 2 {
			t.Fatalf("copy %d: %v", n, err)
		}
		requireWriterState(t, s, "SELECT count(*)=5 FROM jobs.published_browse_order")
		want := "SELECT count(*)=5 FROM jobs.published_browse_order"
		if commit {
			err = tx.Commit(ctx)
			want = "SELECT array_agg(id ORDER BY id)=ARRAY[3,4,5]::bigint[] FROM jobs.published_browse_order"
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
		requireWriterState(t, s, want)
	}
}
