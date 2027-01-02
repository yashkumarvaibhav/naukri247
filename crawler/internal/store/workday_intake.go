package store

import (
	"context"
	"errors"
)

// Keep one marker on the oldest board of each family, even on a filtered crawl.
// Compare the previous marker under the row lock so stale writers fail.
func (s *Store) LoadWorkdayIntake(ctx context.Context) (string, error) {
	return s.loadIntake(ctx, "workday")
}
func (s *Store) LoadEightfoldIntake(ctx context.Context) (string, error) {
	return s.loadIntake(ctx, "eightfold")
}
func (s *Store) loadIntake(ctx context.Context, family string) (string, error) {
	var state string
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT substr(k, length(($1::text||'-intake:'))+1)
			FROM unnest(workday_excluded) k WHERE k LIKE ($1::text||'-intake:%')), '')
		FROM jobs.boards WHERE platform=$1 ORDER BY id LIMIT 1`, family).Scan(&state)
	return state, err
}

func (s *Store) SaveWorkdayIntake(ctx context.Context, before, after string) error {
	return s.saveIntake(ctx, "workday", before, after)
}
func (s *Store) SaveEightfoldIntake(ctx context.Context, before, after string) error {
	return s.saveIntake(ctx, "eightfold", before, after)
}
func (s *Store) saveIntake(ctx context.Context, family, before, after string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs.boards SET workday_excluded =
			array_append(array_remove(workday_excluded, ($3::text||'-intake:') || $1), ($3::text||'-intake:') || $2)
		WHERE id=(SELECT min(id) FROM jobs.boards WHERE platform=$3)
		AND COALESCE((SELECT substr(k, length(($3::text||'-intake:'))+1)
			FROM unnest(workday_excluded) k WHERE k LIKE ($3::text||'-intake:%')), '')=$1`, before, after, family)
	if err == nil && tag.RowsAffected() != 1 {
		return errors.New(family + " intake state changed")
	}
	return err
}
