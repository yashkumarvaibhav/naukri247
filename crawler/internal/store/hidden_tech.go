package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// HiddenTechPick contains public job data only.
type HiddenTechPick struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Company string   `json:"company"`
	Roles   []string `json:"roles"`
	Fields  []string `json:"fields"`
	Lead    float64  `json:"lead"`
}

func (s *Store) HiddenTechEnabled(ctx context.Context) (bool, error) {
	var on bool
	err := s.pool.QueryRow(ctx, "SELECT enabled FROM jobs.hidden_tech WHERE singleton").Scan(&on)
	return on, err
}

// PreviewHiddenTech reads both the ordinary gates and the resolver in one
// statement snapshot, independent of the switch. It takes no writer lock.
func (s *Store) PreviewHiddenTech(ctx context.Context) ([]HiddenTechPick, error) {
	rows, err := s.pool.Query(ctx, `
 SELECT p.id,p.title,p.company,h.labels,h.domains,h.lead
 FROM jobs.publication_candidates p
 JOIN jobs.hidden_tech_picks h ON h.id=p.id
 WHERE p.tech_unsure AND cardinality(h.domains)>0
 ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[HiddenTechPick])
}

// SetHiddenTech serializes with both crawls and prediction writes. Reannounce
// vectors on both transitions so the API need not wait for its daily reload.
func (s *Store) SetHiddenTech(ctx context.Context, enabled bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = lockJobWrites(ctx, tx); err != nil {
		return err
	}
	var old bool
	if err = tx.QueryRow(ctx, "SELECT enabled FROM jobs.hidden_tech WHERE singleton FOR UPDATE").Scan(&old); err != nil {
		return err
	}
	if old != enabled {
		if _, err = tx.Exec(ctx, "UPDATE jobs.hidden_tech SET enabled=$1 WHERE singleton", enabled); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE jobs.job_vectors v SET revision=nextval('jobs.job_vector_revision')
 FROM jobs.hidden_tech_picks h WHERE h.id=v.job_id`); err != nil {
			return err
		}
		if _, err = bumpHoldRevision(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
