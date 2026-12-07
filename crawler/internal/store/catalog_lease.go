package store

import (
	"context"
	"errors"
	"time"
)

// StartCatalogLease inserts one expiring row for this run and drops leases that
// have already expired. It does not touch another run's live row.
func (s *Store) StartCatalogLease(ctx context.Context, runID string, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("catalog lease ttl must be positive")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM jobs.catalog_leases WHERE expires_at <= clock_timestamp()`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO jobs.catalog_leases (run_id, expires_at)
		VALUES ($1, clock_timestamp() + make_interval(secs => $2))`, runID, ttl.Seconds()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// BeatCatalogLease extends this run's row and deletes other runs' expired rows.
// A missing row is not reinserted: finish, expiry cleanup, or a crash stays off.
func (s *Store) BeatCatalogLease(ctx context.Context, runID string, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("catalog lease ttl must be positive")
	}
	_, err := s.pool.Exec(ctx, `
		WITH expired AS (
			DELETE FROM jobs.catalog_leases
			WHERE expires_at <= clock_timestamp() AND run_id <> $1
		)
		UPDATE jobs.catalog_leases
		SET expires_at = clock_timestamp() + make_interval(secs => $2)
		WHERE run_id = $1`, runID, ttl.Seconds())
	return err
}

// FinishCatalogLease deletes only this run's row.
func (s *Store) FinishCatalogLease(ctx context.Context, runID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM jobs.catalog_leases WHERE run_id = $1`, runID)
	return err
}
