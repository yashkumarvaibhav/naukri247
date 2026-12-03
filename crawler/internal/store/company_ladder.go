package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

type ladderQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func (s *Store) LoadCompanyLadder(ctx context.Context, started time.Time) (*extract.CompanyLadder, error) {
	return loadCompanyLadder(ctx, s.pool, started)
}

func loadCompanyLadder(ctx context.Context, q ladderQuerier, started time.Time) (*extract.CompanyLadder, error) {
	rows, err := q.Query(ctx, `
		SELECT company_id, title, job_type, experience_min
		FROM jobs.jobs
		WHERE details @> '{"employer_numeric_experience":true}'
		  AND experience_min BETWEEN 0 AND 60`)
	if err != nil {
		return nil, fmt.Errorf("read company ladder evidence: %w", err)
	}
	defer rows.Close()
	ladder := extract.NewCompanyLadder(started)
	for rows.Next() {
		var companyID int64
		var title, jobType string
		var years int16
		if err := rows.Scan(&companyID, &title, &jobType, &years); err != nil {
			return nil, fmt.Errorf("scan company ladder evidence: %w", err)
		}
		ladder.Observe(companyID, title, jobType, int(years))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load company ladder evidence: %w", err)
	}
	return ladder, nil
}

func calibratePosting(p *Posting, ladder *extract.CompanyLadder, companyID int64, storedBody []byte, previous *extract.SuggestedExperience) error {
	if ladder == nil || p.ExtractionVersion == 0 {
		return nil
	}
	details, _, err := ladder.RefreshSuggestion(companyID, p.Title, p.JobType, p.Details,
		p.ExpMin != nil || p.ExpMax != nil, previous, func() (string, error) {
			if p.HasPlain {
				return p.Plain, nil
			}
			return readDescription(storedBody)
		})
	if err != nil {
		return err
	}
	p.Details = details
	return nil
}
