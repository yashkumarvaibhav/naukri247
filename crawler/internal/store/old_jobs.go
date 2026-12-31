package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
)

// SyncOldJobs serializes policy changes with board writes and hold review.
// The scheduled pass respects a persistent disable, including after restart.
func (s *Store) SyncOldJobs(ctx context.Context, mode string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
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
	switch mode {
	case "enable", "disable":
		if _, err := tx.Exec(ctx, `UPDATE jobs.publication_hold_state
			SET age_enabled=$1 WHERE singleton AND age_enabled<>$1`, mode == "enable"); err != nil {
			return 0, err
		}
	case "sync":
	default:
		return 0, errors.New("invalid age operation")
	}
	var changed int64
	if err := tx.QueryRow(ctx, "SELECT jobs.sync_posting_age(NULL)").Scan(&changed); err != nil {
		return 0, err
	}
	return changed, tx.Commit(ctx)
}

// PreviewOldJobs reports public changes only. For a release, use the
// pre-hold facts view and 049 confirmation / 040 role gates. Never remove a
// hold to simulate visibility, even in a transaction intended to roll back.
func (s *Store) PreviewOldJobs(ctx context.Context, out io.Writer, disable bool) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
		WITH public_ids AS MATERIALIZED (
			SELECT id FROM jobs.published_jobs
		), fact_ids AS MATERIALIZED (
			SELECT id FROM jobs.published_jobs_facts
		), changes AS MATERIALIZED (
			SELECT a.*, h.job_id IS NOT NULL AS returning_job
			FROM jobs.posting_age a LEFT JOIN jobs.publication_holds h
			  ON h.job_id=a.id AND h.active AND h.batch_id='automatic-age'
			WHERE (h.job_id IS NOT NULL) <> (NOT $1::boolean AND jobs.posting_is_old(latest,statement_timestamp()))
		)
		SELECT a.id,coalesce(a.latest::text,'unknown'),a.precision,
		       CASE WHEN NOT returning_job THEN 'hide: posted over a year ago'
		            WHEN $1 THEN 'return: age policy disabled'
		            ELSE 'return: no longer proven old' END
		FROM changes a JOIN jobs.jobs j ON j.id=a.id
		WHERE CASE WHEN NOT returning_job THEN a.id IN (SELECT id FROM public_ids)
		ELSE a.id IN (SELECT id FROM fact_ids)
		  AND NOT EXISTS (SELECT FROM jobs.publication_holds h WHERE h.job_id=a.id AND h.active
		                  AND h.batch_id<>'automatic-age')
		  AND (NOT j.tech_unsure OR a.id IN (SELECT id FROM jobs.hidden_tech_picks
		                                    WHERE (SELECT enabled FROM jobs.hidden_tech)))
		  AND (NOT EXISTS (SELECT FROM jobs.last_checked_backfill) OR EXISTS (
		       SELECT FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
		       WHERE s.job_id=a.id AND s.last_seen_at>=(((statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
		          - CASE WHEN b.platform='workday' THEN 14 ELSE 7 END)::timestamp AT TIME ZONE 'Asia/Kolkata')))
		END ORDER BY a.id`, disable)
	if err != nil {
		return err
	}
	defer rows.Close()
	var buf bytes.Buffer
	if _, err := fmt.Fprintln(&buf, "id\tday\tprecision\treason"); err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var day, precision, reason string
		if err := rows.Scan(&id, &day, &precision, &reason); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\n", id, day, precision, reason); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = buf.WriteTo(out)
	return err
}
