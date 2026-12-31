package store

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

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
		       count(*) FILTER (WHERE current_vector AND has_labels), count(job_level)
		FROM (
			SELECT `+currentVector+` AS current_vector, p.job_level,
			       r.labels IS NOT NULL AND r.table_version = $3 AS has_labels
			FROM jobs.published_matching_jobs p
			LEFT JOIN jobs.job_roles r ON r.job_id = p.id
		) coverage`, model, recipe, table.Version).Scan(&c.Published, &c.WithVector, &labeled, &c.WithLevel)
	return c, labeled, err
}

type roleChange struct {
	id, revision int64
	xmin         string
	level        float64
	body         *float64
	roles.Prediction
}

// Only the stored lead gets a tolerance. The scorer already gives missing
// text a lead of -1 and a winning none a nonpositive lead.
func storedRoleLead(unsureText *string, old, lead float64) float64 {
	if unsureText != nil && old >= 0.2 && lead >= 0.15 && lead < 0.2 {
		return 0.2
	}
	return lead
}

// RefreshRoles reads without holding up crawls. A concurrent job edit changes xmin,
// a replaced vector changes revision. Either defers that result to the next pass.
func (s *Store) RefreshRoles(ctx context.Context, model, recipe string) (int, error) {
	t, err := roles.Load()
	if err != nil {
		return 0, err
	}
	written, err := s.refreshRoles(ctx, model, recipe, t)
	if err != nil {
		return written, err
	}
	// Record both counts in one snapshot, including on a no-change pass. A
	// failed refresh must leave the previous level measurement intact.
	_, err = s.pool.Exec(ctx, `
		INSERT INTO jobs.job_vector_state AS state
		    (model, recipe, published_jobs, jobs_with_vector, levels_finished_at, level_published_jobs, jobs_with_level)
		SELECT $1, $2, 0, 0, clock_timestamp(), count(*), count(job_level)
		FROM jobs.published_matching_jobs
		ON CONFLICT (singleton) DO UPDATE
		SET levels_finished_at = EXCLUDED.levels_finished_at,
		    level_published_jobs = EXCLUDED.level_published_jobs, jobs_with_level = EXCLUDED.jobs_with_level
		WHERE state.model = $1 AND state.recipe = $2`, model, recipe)
	return written, err
}

func (s *Store) refreshRoles(ctx context.Context, model, recipe string, t *roles.Table) (int, error) {
	levels, err := roles.LoadLevels()
	if err != nil {
		return 0, err
	}
	// Drive from the eligible IDs once. The one-row lateral lookup keeps
	// PostgreSQL from rescanning the publication view for each vector when
	// it underestimates the number of rows with matching text hashes.
	rows, err := s.pool.Query(ctx, `
		SELECT CASE WHEN p.experience_min BETWEEN 0 AND 60 AND
		              (p.employer_numeric_experience OR p.experience_min <> 0 OR p.experience_max IS DISTINCT FROM 1)
		            THEN p.experience_min END, p.seniority, inputs.*
		FROM (
			SELECT id,experience_min,experience_max,employer_numeric_experience,seniority,tech_unsure,apply_by
			FROM jobs.publication_candidates
			UNION ALL
			-- Judge holds exclude their jobs from publication_candidates. Keep
			-- evaluating them so a new fit can release them without a toggle.
			SELECT f.id,f.experience_min,f.experience_max,f.employer_numeric_experience,j.seniority,j.tech_unsure,j.apply_by
			FROM jobs.publication_holds h JOIN jobs.jobs j ON j.id=h.job_id
			JOIN jobs.published_jobs_facts f ON f.id=h.job_id
			WHERE h.active AND h.batch_id='automatic-judge'
		) AS p
		CROSS JOIN LATERAL (
			SELECT j.id, v.revision, j.xmin::text, v.vector, j.title, j.subdomains,
			       CASE WHEN j.tech_unsure THEN j.description END, j.tech_unsure,
			       ARRAY(SELECT jsonb_array_elements_text(a)
			             FROM (VALUES (j.details #> '{skills_required,value}'),
			                          (j.details #> '{skills_preferred,value}'),
			                          (j.details #> '{skills_duties,value}')) AS lists(a)
			             WHERE jsonb_typeof(a) = 'array'),
			       r.labels, coalesce(r.best, ''), coalesce(r.gap, 0), coalesce(r.table_version, ''), coalesce(r.job_level, -1), coalesce(r.lead, '-Infinity')
			FROM jobs.jobs AS j
			JOIN jobs.job_vectors AS v ON v.job_id = j.id
			LEFT JOIN jobs.job_roles AS r ON r.job_id = j.id
			WHERE j.id = p.id AND v.model = $1 AND v.recipe = $2 AND v.vector IS NOT NULL
			  AND v.text_hash = jobs.job_text_hash(j.title, j.description_hash)
			LIMIT 1
		) AS inputs
		WHERE p.apply_by IS NULL OR p.apply_by >= (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date
		ORDER BY p.tech_unsure`, model, recipe)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	// Process bounded batches on at most two cores. Only this goroutine reads
	// pgx rows and collects changes. Neither worker touches the other half.
	type input struct {
		change    roleChange
		features  *roles.Features
		rules     []string
		years     *int
		seniority *string
		old       roles.Prediction
		version   string
		oldLevel  float64
	}
	predict := func(batch []input) {
		for i := range batch {
			r := &batch[i]
			r.change.Prediction = t.Predict(r.features, r.rules)
			r.change.level = levels.Predict(r.features, r.years, r.seniority)
		}
	}
	var changes []roleChange
	candidates := make(map[int64]int)
	batch := make([]input, 0, 256)
	for {
		batch = batch[:0]
		for len(batch) < cap(batch) && rows.Next() {
			var r input
			var title string
			var skills []string
			var vector, packed []byte
			var unsure bool
			c := &r.change
			if err := rows.Scan(&r.years, &r.seniority, &c.id, &c.revision, &c.xmin, &vector, &title, &r.rules, &packed, &unsure, &skills,
				&r.old.Labels, &r.old.Best, &r.old.Gap, &r.version, &r.oldLevel, &r.old.Lead); err != nil {
				return 0, err
			}
			r.features, err = roles.Prepare(vector, title, skills)
			if err != nil {
				return 0, fmt.Errorf("job %d: %w", c.id, err)
			}
			if unsure {
				// A missing or corrupt description gives no technical evidence.
				text := gunzipText(packed)
				r.features.UnsureText = &text
			}
			batch = append(batch, r)
		}
		if err := rows.Err(); err != nil {
			return 0, err
		}
		if len(batch) == 0 {
			break
		}
		mid := len(batch) / 2
		var wg sync.WaitGroup
		wg.Go(func() { predict(batch[:mid]) })
		predict(batch[mid:])
		wg.Wait()
		for _, r := range batch {
			c := r.change
			c.Lead = storedRoleLead(r.features.UnsureText, r.old.Lead, c.Lead)
			if r.oldLevel != c.level || r.version != t.Version || r.old.Best != c.Best || r.old.Gap != c.Gap || r.old.Lead != c.Lead || !slices.Equal(r.old.Labels, c.Labels) {
				if r.features.UnsureText == nil && c.Best == "none" && c.Lead <= -0.39 {
					candidates[c.id] = len(changes)
				}
				changes = append(changes, c)
			}
		}
	}
	if len(changes) == 0 {
		return 0, nil
	}
	// Read descriptions only for changed ordinary predictions that can
	// reach a retention line. saveRoles rechecks xmin and vector revision.
	if len(candidates) > 0 {
		if err := s.judgeBodies(ctx, t, candidates, changes); err != nil {
			return 0, err
		}
	}
	written, err := s.saveRoles(ctx, t.Version, changes)
	if err == nil && written > 0 {
		_, err = s.pool.Exec(ctx, "ANALYZE jobs.job_roles")
	}
	return written, err
}

func (s *Store) judgeBodies(ctx context.Context, t *roles.Table, candidates map[int64]int, changes []roleChange) error {
	ids := make([]int64, 0, len(candidates))
	for id := range candidates {
		ids = append(ids, id)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT j.id,j.description,v.vector FROM jobs.jobs j JOIN jobs.job_vectors v ON v.job_id=j.id
		WHERE j.id=ANY($1) AND v.vector IS NOT NULL AND v.text_chars>=200`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var packed, vector []byte
		if err := rows.Scan(&id, &packed, &vector); err != nil {
			return err
		}
		text, err := readDescription(packed)
		if err != nil || strings.TrimSpace(text) == "" {
			continue
		}
		job, err := roles.Prepare(vector, "", nil)
		if err != nil {
			return err
		}
		body := t.JudgeLead(job, text)
		changes[candidates[id]].body = &body
	}
	return rows.Err()
}

func (s *Store) saveRoles(ctx context.Context, version string, changes []roleChange) (int, error) {
	ids, revisions := make([]int64, len(changes)), make([]int64, len(changes))
	xmins, labels, best := make([]string, len(changes)), make([]string, len(changes)), make([]string, len(changes))
	gaps, levels := make([]float64, len(changes)), make([]float64, len(changes))
	leads := make([]float64, len(changes))
	bodies := make([]*float64, len(changes))
	for i, c := range changes {
		leads[i] = c.Lead
		bodies[i] = c.body
		levels[i] = c.level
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
		INSERT INTO jobs.job_roles AS r (job_id, labels, best, gap, table_version, job_level, lead, judge_body)
		SELECT j.id, string_to_array(nullif(n.labels, ''), ','), n.best, n.gap, $1, n.level, n.lead, n.body
		FROM unnest($2::bigint[], $3::bigint[], $4::text[], $5::text[], $6::text[], $7::float8[], $8::float8[], $9::float8[], $10::float8[])
		    AS n(id, revision, stamp, labels, best, gap, level, lead, body)
		JOIN jobs.jobs j ON j.id = n.id AND j.xmin::text = n.stamp
		JOIN jobs.job_vectors v ON v.job_id = n.id AND v.revision = n.revision AND v.vector IS NOT NULL
		ON CONFLICT (job_id) DO UPDATE
		SET labels = excluded.labels, best = excluded.best,
		    gap = excluded.gap, table_version = excluded.table_version, job_level = excluded.job_level, lead = excluded.lead, judge_body = excluded.judge_body
		WHERE (r.labels, r.best, r.gap, r.table_version, r.job_level, r.lead, r.judge_body) IS DISTINCT FROM
		      (excluded.labels, excluded.best, excluded.gap, excluded.table_version, excluded.job_level, excluded.lead, excluded.judge_body)`,
		version, ids, revisions, xmins, labels, best, gaps, levels, leads, bodies)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() > 0 {
		// A previously hidden vector may already be behind the API's cursor.
		_, err := tx.Exec(ctx, `
			UPDATE jobs.job_vectors v SET revision = nextval('jobs.job_vector_revision')
			FROM jobs.jobs j WHERE v.job_id=j.id AND j.tech_unsure AND v.job_id=ANY($1)
			  AND (SELECT enabled FROM jobs.hidden_tech)`, ids)
		if err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
