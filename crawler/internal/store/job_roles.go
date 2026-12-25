package store

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/roles"
)

// CheckVectorsAndRoles uses one snapshot for all the denominators, including
// during a crawl. A stored "none" uses the rules and has no replacement labels.
func (s *Store) CheckVectorsAndRoles(ctx context.Context, model, recipe string) (VectorCounts, int, error) {
	table, err := roles.Load()
	if err != nil {
		return VectorCounts{}, 0, err
	}
	var c VectorCounts
	var labeled int
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE current_vector),
		       count(*) FILTER (WHERE current_vector AND has_labels)
		FROM (
			SELECT `+currentVector+` AS current_vector,
			       r.labels IS NOT NULL AND r.table_version = $3 AS has_labels
			FROM jobs.published_matching_jobs p
			LEFT JOIN jobs.job_roles r ON r.job_id = p.id
		) coverage`, model, recipe, table.Version).Scan(&c.Published, &c.WithVector, &labeled)
	return c, labeled, err
}

type roleChange struct {
	id, revision int64
	xmin         string
	roles.Prediction
}

// RefreshRoles reads without holding up crawls. A concurrent job edit changes xmin,
// a replaced vector changes revision. Either defers that result to the next pass.
func (s *Store) RefreshRoles(ctx context.Context, model, recipe string) (int, error) {
	t, err := roles.Load()
	if err != nil {
		return 0, err
	}
	return s.refreshRoles(ctx, model, recipe, t)
}

func (s *Store) refreshRoles(ctx context.Context, model, recipe string, t *roles.Table) (int, error) {
	// Drive from the published IDs once. The one-row lateral lookup keeps
	// PostgreSQL from rescanning the publication view for each vector when
	// it underestimates the number of rows with matching text hashes.
	rows, err := s.pool.Query(ctx, `
		SELECT inputs.*
		FROM jobs.published_matching_jobs AS p
		CROSS JOIN LATERAL (
			SELECT j.id, v.revision, j.xmin::text, v.vector, j.title, j.subdomains,
			       ARRAY(SELECT jsonb_array_elements_text(a)
			             FROM (VALUES (j.details #> '{skills_required,value}'),
			                          (j.details #> '{skills_preferred,value}'),
			                          (j.details #> '{skills_duties,value}')) AS lists(a)
			             WHERE jsonb_typeof(a) = 'array'),
			       r.labels, coalesce(r.best, ''), coalesce(r.gap, 0), coalesce(r.table_version, '')
			FROM jobs.jobs AS j
			JOIN jobs.job_vectors AS v ON v.job_id = j.id
			LEFT JOIN jobs.job_roles AS r ON r.job_id = j.id
			WHERE j.id = p.id AND v.model = $1 AND v.recipe = $2 AND v.vector IS NOT NULL
			  AND v.text_hash = jobs.job_text_hash(j.title, j.description_hash)
			LIMIT 1
		) AS inputs`, model, recipe)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var changes []roleChange
	for rows.Next() {
		var c roleChange
		var vector []byte
		var title, version string
		var rules, skills []string
		var old roles.Prediction
		if err := rows.Scan(&c.id, &c.revision, &c.xmin, &vector, &title, &rules, &skills, &old.Labels, &old.Best, &old.Gap, &version); err != nil {
			return 0, err
		}
		p, err := t.Predict(vector, title, skills, rules)
		if err != nil {
			return 0, fmt.Errorf("job %d: %w", c.id, err)
		}
		if version != t.Version || old.Best != p.Best || old.Gap != p.Gap || !slices.Equal(old.Labels, p.Labels) {
			c.Prediction = p
			changes = append(changes, c)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(changes) == 0 {
		return 0, nil
	}
	written, err := s.saveRoles(ctx, t.Version, changes)
	if err == nil && written > 0 {
		_, err = s.pool.Exec(ctx, "ANALYZE jobs.job_roles")
	}
	return written, err
}

func (s *Store) saveRoles(ctx context.Context, version string, changes []roleChange) (int, error) {
	ids, revisions := make([]int64, len(changes)), make([]int64, len(changes))
	xmins, labels, best := make([]string, len(changes)), make([]string, len(changes)), make([]string, len(changes))
	gaps := make([]float64, len(changes))
	for i, c := range changes {
		ids[i], revisions[i], xmins[i] = c.id, c.revision, c.xmin
		labels[i], best[i], gaps[i] = strings.Join(c.Labels, ","), c.Best, c.Gap
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '60s'"); err != nil {
		return 0, err
	}
	if err := lockJobWrites(ctx, tx); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO jobs.job_roles AS r (job_id, labels, best, gap, table_version)
		SELECT j.id, string_to_array(nullif(n.labels, ''), ','), n.best, n.gap, $1
		FROM unnest($2::bigint[], $3::bigint[], $4::text[], $5::text[], $6::text[], $7::float8[])
		    AS n(id, revision, stamp, labels, best, gap)
		JOIN jobs.jobs j ON j.id = n.id AND j.xmin::text = n.stamp
		JOIN jobs.job_vectors v ON v.job_id = n.id AND v.revision = n.revision AND v.vector IS NOT NULL
		ON CONFLICT (job_id) DO UPDATE
		SET labels = excluded.labels, best = excluded.best,
		    gap = excluded.gap, table_version = excluded.table_version
		WHERE (r.labels, r.best, r.gap, r.table_version) IS DISTINCT FROM
		      (excluded.labels, excluded.best, excluded.gap, excluded.table_version)`,
		version, ids, revisions, xmins, labels, best, gaps)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
