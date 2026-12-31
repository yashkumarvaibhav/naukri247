package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

// ReclassifyTitleOnly includes hidden jobs. The general publication preview
// starts at published_jobs and therefore cannot see this cohort.
func (s *Store) ReclassifyTitleOnly(ctx context.Context, dry bool) (int, error) {
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead}
	if dry {
		opts.AccessMode = pgx.ReadOnly
	}
	tx, err := s.pool.BeginTx(ctx, opts)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
 SELECT id,title,coalesce(department,''),coalesce(team,''),description,
 CASE WHEN details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE locations END,
 country_codes,remote_scope,work_mode
 FROM jobs.jobs WHERE tech_unsure ORDER BY id`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type promotion struct {
		id       int64
		title    string
		decision filter.Decision
	}
	var changes []promotion
	for rows.Next() {
		var p promotion
		var dept, team string
		var body []byte
		var cities []string
		var labels HoldLabels
		if err := rows.Scan(&p.id, &p.title, &dept, &team, &body, &cities, &labels.CountryCodes, &labels.RemoteScope, &labels.WorkMode); err != nil {
			return 0, err
		}
		text, err := readDescription(body)
		if err != nil || !filter.EmptyDescription(p.title, text) || extract.ExplicitInternalOnly(p.title, text) {
			continue
		}
		p.decision = classifyStored(p.title, dept, team, cities, labels, body, nil)
		if p.decision.Reason == filter.MissingTitleReason {
			changes = append(changes, p)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if dry {
		return len(changes), nil
	}
	for _, p := range changes {
		d := p.decision
		evidence, err := json.Marshal(d.Evidence())
		if err != nil {
			return 0, err
		}
		if err := writeHoldClassification(ctx, tx, p.id, relabelLabels(HoldLabels{}, d), evidence); err != nil {
			return 0, err
		}
		// Keep future source reconciliation consistent without assigning the
		// canonical title's evidence to a differently titled duplicate.
		if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET scope_unsure=false,
 scope_domains=$3,scope_subdomains=$4,scope_evidence=$5::jsonb
 WHERE job_id=$1 AND source_title=$2 AND scope_decision='keep' AND scope_unsure`,
			p.id, p.title, d.Domains, d.Subdomains, string(evidence)); err != nil {
			return 0, err
		}
	}
	return len(changes), tx.Commit(ctx)
}
