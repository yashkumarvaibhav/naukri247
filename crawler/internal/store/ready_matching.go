package store

import (
	"context"
	"fmt"
)

// MatchingDiff counts each public ID once. Never log the underlying job values.
type MatchingDiff struct {
	Missing, Extra, Dates, Facts int
	Complete                     bool
}

func (d MatchingDiff) Total() int {
	return d.Missing + d.Extra + d.Dates + d.Facts
}

// Compare the typed projection and both future deadlines in one statement.
// Ignore naturally expired backing rows. The view already excludes them.
const compareMatching = `
	SELECT count(*) FILTER (WHERE r.id IS NULL),
	       count(*) FILTER (WHERE p.id IS NULL),
	       count(*) FILTER (WHERE p.id IS NOT NULL AND r.id IS NOT NULL AND dates),
	       count(*) FILTER (WHERE p.id IS NOT NULL AND r.id IS NOT NULL AND NOT dates),
	       (SELECT complete FROM jobs.published_matching_status)
	FROM jobs.matching_expected p FULL JOIN jobs.matching_current r USING(id)
	CROSS JOIN LATERAL (SELECT (p.apply_by,p.seen_until)
		IS DISTINCT FROM (r.apply_by,r.seen_until) AS dates) flags
	WHERE p IS DISTINCT FROM r`

// CheckMatching reports the pre-repair totals. An apply cannot publish a
// partial repair or overwrite a newer crawl. Readers see the last commit.
func (s *Store) CheckMatching(ctx context.Context, apply bool) (MatchingDiff, error) {
	var d MatchingDiff
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return d, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if apply {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(247,43)"); err != nil {
			return d, err
		}
	}
	// Both reads cover the entire catalogue. A statistics sample during the
	// first uncommitted load can cost a repeated full scan as one row. Prefer
	// hash/merge joins for this transaction, retaining required lateral loops.
	if _, err := tx.Exec(ctx, "SET LOCAL enable_nestloop = off"); err != nil {
		return d, err
	}
	check := func(out *MatchingDiff) error {
		return tx.QueryRow(ctx, compareMatching).Scan(
			&out.Missing, &out.Extra, &out.Dates, &out.Facts, &out.Complete)
	}
	if err := check(&d); err != nil {
		return d, err
	}
	if apply && (d.Total() != 0 || !d.Complete) {
		if _, err := tx.Exec(ctx, `
			DELETE FROM jobs.ready_matching;
			INSERT INTO jobs.ready_matching SELECT * FROM jobs.matching_expected;
			INSERT INTO jobs.matching_state(complete) VALUES(true)
			ON CONFLICT(singleton) DO UPDATE SET complete=true;
			ANALYZE jobs.ready_matching`); err != nil {
			return d, err
		}
		var after MatchingDiff
		if err := check(&after); err != nil {
			return d, err
		}
		if after.Total() != 0 || !after.Complete {
			return d, fmt.Errorf("matching repair still differs on %d jobs", after.Total())
		}
	}
	return d, tx.Commit(ctx)
}

// PrepareBrowse runs independently or after the scheduled check releases its writer
// lock. Older databases have no builder. An unsuccessful build leaves the
// ordinary query available and must not turn a successful crawl into a failure.
func (s *Store) PrepareBrowse(ctx context.Context) (bool, error) {
	var installed, built bool
	if err := s.pool.QueryRow(ctx, "SELECT to_regprocedure('jobs.prepare_browse()') IS NOT NULL").Scan(&installed); err != nil || !installed {
		return false, err
	}
	err := s.pool.QueryRow(ctx, "SELECT jobs.prepare_browse()").Scan(&built)
	return built, err
}
