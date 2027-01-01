package store

import (
	"context"
	"errors"
)

// Keep one marker on the oldest Workday board, even on a filtered crawl.
// Compare the previous marker under the row lock so stale writers fail.
func (s *Store) LoadWorkdayIntake(ctx context.Context) (string, error) {
	var state string
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT substr(k, length('workday-intake:')+1)
			FROM unnest(workday_excluded) k WHERE k LIKE 'workday-intake:%'), '')
		FROM jobs.boards WHERE platform='workday' ORDER BY id LIMIT 1`).Scan(&state)
	return state, err
}

func (s *Store) SaveWorkdayIntake(ctx context.Context, before, after string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE jobs.boards SET workday_excluded =
			array_append(array_remove(workday_excluded, 'workday-intake:' || $1), 'workday-intake:' || $2)
		WHERE id=(SELECT min(id) FROM jobs.boards WHERE platform='workday')
		AND COALESCE((SELECT substr(k, length('workday-intake:')+1)
			FROM unnest(workday_excluded) k WHERE k LIKE 'workday-intake:%'), '')=$1`, before, after)
	if err == nil && tag.RowsAffected() != 1 {
		return errors.New("workday intake state changed")
	}
	return err
}
