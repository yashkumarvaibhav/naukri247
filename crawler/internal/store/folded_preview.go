package store

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
)

// FoldedCompany counts sources, including those still in the two-miss window.
// Unknown source titles are never presented as independently observed facts.
type FoldedCompany struct {
	Company   string   `json:"company"`
	Entries   int      `json:"entries"`
	Today     int      `json:"jobs_today"`
	After     int      `json:"jobs_after"`
	Titles    []string `json:"titles_today"`
	Projected []string `json:"titles_after"`
	Unknown   int      `json:"unknown_source_titles"`
}

func (r *FoldedCompany) project(group []storedEntry) {
	r.Entries += len(group)
	r.Today++
	r.Titles = append(r.Titles, group[0].canonical)
	for _, e := range group {
		if e.label == "" && len(group) > 1 {
			r.Unknown++
		}
	}
	groups := partition(group)
	for _, part := range groups {
		g := part[0]
		title := g.label
		if title == "" {
			title = g.canonical
		}
		r.Projected = append(r.Projected, title)
	}
	r.After += len(groups)
}

// FoldedJobs streams one company at a time, even before migration 045.
// The projection assumes the stored sources remain present on the next crawl.
func (s *Store) FoldedJobs(ctx context.Context, emit func(FoldedCompany) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var migrated, hasDates bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM jobs.schema_migrations WHERE version='045'),EXISTS(SELECT FROM jobs.schema_migrations WHERE version='048')").Scan(&migrated, &hasDates); err != nil {
		return err
	}
	const legacy = `SELECT j.company_id,c.name,j.id,j.title,j.apply_url,s.board_id,s.source_job_id,
 ''::text,s.requisition_id,s.apply_url,s.apply_url_norm,CASE WHEN j.details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE j.locations END,NULL::timestamptz,NULL::jsonb,s.first_seen_at,s.missed_runs>0
 FROM jobs.jobs j JOIN jobs.companies c ON c.id=j.company_id JOIN jobs.job_sources s ON s.job_id=j.id `
	const order = " ORDER BY c.name,j.company_id,j.id,s.first_seen_at,s.id"
	var rows pgx.Rows
	if migrated {
		query := entrySQL
		if !hasDates {
			query = strings.Replace(strings.TrimSuffix(query, legacySourceJoin), "coalesce(s.date_fact,ls.fact)", "NULL::jsonb", 1)
		}
		rows, err = tx.Query(ctx, query+order)
	} else {
		rows, err = tx.Query(ctx, legacy+order)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	var report FoldedCompany
	var company int64
	var group []storedEntry
	for rows.Next() {
		id, name, e, err := readEntry(rows)
		if err != nil {
			return err
		}
		if len(group) > 0 && e.job != group[0].job {
			report.project(group)
			group = group[:0]
			if company != id {
				if err := emit(report); err != nil {
					return err
				}
				report = FoldedCompany{}
			}
		}
		company, report.Company = id, name
		group = append(group, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(group) > 0 {
		report.project(group)
		return emit(report)
	}
	return nil
}
