package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// ReclassResult is the before/after picture of one tech recheck.
type ReclassResult struct {
	Before       []Count
	After        []Count
	Deleted      int
	UnsureBefore int
	UnsureAfter  int
	JobsBefore   int
	JobsAfter    int
}

// Format prints category counts and how many rows were deleted.
func (r ReclassResult) Format() string {
	var b strings.Builder
	writeCounts(&b, "before", r.Before)
	fmt.Fprintf(&b, "jobs_before=%d jobs_after=%d\n", r.JobsBefore, r.JobsAfter)
	fmt.Fprintf(&b, "deleted=%d\n", r.Deleted)
	writeCounts(&b, "after", r.After)
	fmt.Fprintf(&b, "before_unsure_pct=%s after_unsure_pct=%s\n", unsurePct(r.UnsureBefore, r.JobsBefore), unsurePct(r.UnsureAfter, r.JobsAfter))
	return b.String()
}

func unsurePct(unsure, total int) string {
	if total == 0 {
		return "0"
	}
	return fmt.Sprintf("%.1f", 100*float64(unsure)/float64(total))
}

const subdomainCounts = `
	SELECT subdomain, count(*)
	FROM jobs.jobs
	CROSS JOIN LATERAL unnest(
		CASE WHEN cardinality(subdomains) = 0 THEN ARRAY['(none)']::text[] ELSE subdomains END
	) AS subdomain
	GROUP BY 1 ORDER BY 2 DESC, 1`

// ReclassifyTech applies the current classifier to every open job, using the
// stored description when the title is unclear. Jobs that are now non-tech are
// deleted. There are no users yet, so nothing is written to expired_jobs.
func (s *Store) ReclassifyTech(ctx context.Context) (ReclassResult, error) {
	var res ReclassResult
	var err error
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE tech_unsure), count(*) FROM jobs.jobs`).Scan(&res.UnsureBefore, &res.JobsBefore); err != nil {
		return res, err
	}
	if res.Before, err = s.counts(ctx, subdomainCounts); err != nil {
		return res, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT id, title, department, team, tech_unsure, domains, subdomains, description FROM jobs.jobs`)
	if err != nil {
		return res, err
	}
	type jobRow struct {
		id         int64
		title      string
		department string
		team       string
		unsure     bool
		domains    []string
		subs       []string
		desc       []byte
	}
	var jobs []jobRow
	for rows.Next() {
		var row jobRow
		if err := rows.Scan(&row.id, &row.title, &row.department, &row.team, &row.unsure, &row.domains, &row.subs, &row.desc); err != nil {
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
		d := filter.ClassifyWithBoilerplate(row.title, platform.JoinFields(row.department, row.team), gunzipText(row.desc), nil)
		if d.NeedsJD || !d.Keep {
			deleteIDs = append(deleteIDs, row.id)
			continue
		}
		if sameStrings(d.Domains, row.domains) && sameStrings(d.Subdomains, row.subs) && d.Unsure == row.unsure {
			continue
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.jobs
			SET domains = $2, subdomains = $3, tech_unsure = $4, updated_at = now()
			WHERE id = $1`, row.id, textSlice(d.Domains), textSlice(d.Subdomains), d.Unsure); err != nil {
			return res, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_search SET subdomains = $2
			WHERE job_id = $1 AND subdomains IS DISTINCT FROM $2`, row.id, textSlice(d.Subdomains)); err != nil {
			return res, err
		}
	}
	if len(deleteIDs) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = ANY($1)`, deleteIDs); err != nil {
			return res, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	res.Deleted = len(deleteIDs)
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE tech_unsure), count(*) FROM jobs.jobs`).Scan(&res.UnsureAfter, &res.JobsAfter); err != nil {
		return res, err
	}
	res.After, err = s.counts(ctx, subdomainCounts)
	return res, err
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
