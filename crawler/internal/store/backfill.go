package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// BackfillBoard describes a board's effective timestamp after the backfill.
type BackfillBoard struct {
	seed.ReportBoard
	LastOKAt time.Time
	Evidence string
}

// BackfillLastChecked previews or seeds confirmation times from scheduled run
// evidence. A report certifies a board, so for sources we only infer a check for
// rows that already existed at the run start and have no outstanding miss.
func (s *Store) BackfillLastChecked(ctx context.Context, evidence map[seed.ReportBoard]time.Time, dryRun bool) ([]BackfillBoard, error) {
	opts := pgx.TxOptions{}
	if dryRun {
		opts.AccessMode = pgx.ReadOnly
	}
	var result []BackfillBoard
	err := pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
		if !dryRun {
			if err := lockJobWrites(ctx, tx); err != nil {
				return err
			}
		}
		type boardRow struct {
			ID       int64
			Ref      seed.ReportBoard
			LastOKAt *time.Time
		}
		rows, err := tx.Query(ctx, `
			SELECT id, platform, token, tenant, site, (to_jsonb(b)->>'last_ok_at')::timestamptz
			FROM jobs.boards AS b ORDER BY platform, token, tenant, site`)
		if err != nil {
			return err
		}
		boards, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (boardRow, error) {
			var entry boardRow
			var board seed.Board
			err := row.Scan(&entry.ID, &board.Platform, &board.Token, &board.Tenant, &board.Site, &entry.LastOKAt)
			entry.Ref = board.ReportBoard()
			return entry, err
		})
		if err != nil {
			return err
		}
		occurrences := make(map[seed.ReportBoard]int)
		for _, board := range boards {
			occurrences[board.Ref]++
		}
		epoch := time.Unix(0, 0).UTC()
		ids := make([]int64, 0, len(boards))
		times := make([]time.Time, 0, len(boards))
		for _, board := range boards {
			at, reason := epoch, "unknown"
			if report := evidence[board.Ref]; occurrences[board.Ref] == 1 && report.After(epoch) {
				at, reason = report, "report"
			}
			ids, times = append(ids, board.ID), append(times, at)
			if board.LastOKAt != nil && board.LastOKAt.After(at) {
				at, reason = board.LastOKAt.UTC(), "stored"
			}
			result = append(result, BackfillBoard{ReportBoard: board.Ref, LastOKAt: at, Evidence: reason})
		}
		if dryRun {
			return nil
		}

		// Hold job-write serialization so a live
		// pass cannot race the inference made from first_seen_at and missed_runs.
		const input = "unnest($1::bigint[], $2::timestamptz[]) AS plan(board_id, checked_at)"
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.boards AS b SET last_ok_at = plan.checked_at
			FROM `+input+`
			WHERE b.id = plan.board_id AND (b.last_ok_at IS NULL OR b.last_ok_at < plan.checked_at)`, ids, times); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_sources AS s
			SET last_seen_at = CASE WHEN s.missed_runs = 0 AND s.first_seen_at <= plan.checked_at
			                        THEN plan.checked_at ELSE 'epoch'::timestamptz END
			FROM `+input+`
			WHERE s.board_id = plan.board_id AND (
				s.last_seen_at IS NULL OR
				(s.last_seen_at = 'epoch'::timestamptz AND s.missed_runs = 0
				 AND s.first_seen_at <= plan.checked_at AND s.last_seen_at < plan.checked_at))`, ids, times); err != nil {
			return err
		}
		// Publish the age rule atomically with the evidence, including the
		// epoch fallback. Dry runs and failed writes leave the gate untouched.
		_, err = tx.Exec(ctx, `INSERT INTO jobs.last_checked_backfill DEFAULT VALUES ON CONFLICT DO NOTHING`)
		return err
	})
	return result, err
}
