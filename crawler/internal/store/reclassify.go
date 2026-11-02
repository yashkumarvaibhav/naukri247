package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

// ReclassResult is the before/after picture of one tech recheck.
type ReclassResult struct {
	Before  []Count
	After   []Count
	Deleted int
}

// Format prints category counts and how many rows were deleted.
func (r ReclassResult) Format() string {
	var b strings.Builder
	writeCounts(&b, "before", r.Before)
	fmt.Fprintf(&b, "deleted=%d\n", r.Deleted)
	writeCounts(&b, "after", r.After)
	fmt.Fprintf(&b, "before_unsure_pct=%s after_unsure_pct=%s\n", unsurePct(r.Before), unsurePct(r.After))
	return b.String()
}

func unsurePct(rows []Count) string {
	var total, unsure int
	for _, row := range rows {
		total += row.N
		if row.Label == filter.CatUnsure {
			unsure = row.N
		}
	}
	if total == 0 {
		return "0"
	}
	return fmt.Sprintf("%.1f", 100*float64(unsure)/float64(total))
}

// ReclassifyTech applies the current title rules to every open job.
// Department is not stored, so this pass uses the title only.
// Jobs that are now non-tech are deleted. There are no users yet, so nothing
// is written to expired_jobs and a later crawl can store the job again if the
// live posting still passes.
func (s *Store) ReclassifyTech(ctx context.Context) (ReclassResult, error) {
	var res ReclassResult
	var err error
	if res.Before, err = s.counts(ctx, `SELECT tech_category, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return res, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT id, title, tech_category, tech_unsure FROM jobs.jobs`)
	if err != nil {
		return res, err
	}
	type jobRow struct {
		id     int64
		title  string
		cat    string
		unsure bool
	}
	var jobs []jobRow
	for rows.Next() {
		var row jobRow
		if err := rows.Scan(&row.id, &row.title, &row.cat, &row.unsure); err != nil {
			rows.Close()
			return res, err
		}
		jobs = append(jobs, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return res, err
	}
	rows.Close()
	var deleteIDs []int64
	for _, row := range jobs {
		cat, keep, unsure := filter.ClassifyTech(row.title, "")
		if !keep {
			deleteIDs = append(deleteIDs, row.id)
			continue
		}
		if cat == row.cat && unsure == row.unsure {
			continue
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.jobs SET tech_category = $2, tech_unsure = $3, updated_at = now()
			WHERE id = $1`, row.id, cat, unsure); err != nil {
			return res, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_search SET tech_category = $2
			WHERE job_id = $1 AND tech_category IS DISTINCT FROM $2`, row.id, cat); err != nil {
			return res, err
		}
	}
	for _, id := range deleteIDs {
		if _, err := tx.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = $1`, id); err != nil {
			return res, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	res.Deleted = len(deleteIDs)
	res.After, err = s.counts(ctx, `SELECT tech_category, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`)
	return res, err
}
