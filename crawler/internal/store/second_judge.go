package store

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// SetSecondJudge changes the switch and reconciles existing predictions atomically.
func (s *Store) SetSecondJudge(ctx context.Context, enabled bool) (int64, error) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, "UPDATE jobs.publication_hold_state SET judge_enabled=$1 WHERE singleton", enabled); err != nil {
		return 0, err
	}
	var changed int64
	if err := tx.QueryRow(ctx, "SELECT jobs.sync_judge(NULL)").Scan(&changed); err != nil {
		return 0, err
	}
	return changed, tx.Commit(ctx)
}

// PreviewSecondJudge lists only newly suppressed public jobs in one snapshot.
func (s *Store) PreviewSecondJudge(ctx context.Context, out io.Writer) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
		SELECT p.id,p.title,p.company,c.reason,c.lead FROM jobs.published_jobs p
		JOIN jobs.judge_candidates c ON c.id=p.id WHERE c.entering ORDER BY p.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	w := csv.NewWriter(out)
	w.Comma = '\t'
	if err := w.Write([]string{"id", "title", "employer", "reason", "lead"}); err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var title, employer, reason string
		var lead float64
		if err := rows.Scan(&id, &title, &employer, &reason, &lead); err != nil {
			return err
		}
		if err := w.Write([]string{strconv.FormatInt(id, 10), title, employer, reason, strconv.FormatFloat(lead, 'g', -1, 64)}); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}
