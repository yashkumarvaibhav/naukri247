package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

const MaxReextractBatch = 500

type ReextractCounts struct {
	Jobs, EmployerYears, NumericYears, EarlyCareer, Suggested, None, Legacy01, UnmarkedYears int
	RequiredSkill, PreferredSkill, AnySkill, YearsOrSuggestion                               int
	Fresher, FresherWithTwoYearMin, FresherWithSeniorTitle                                   int
}

// Format produces one stable line for each side of a dry run.
func (c ReextractCounts) Format(phase string) string {
	return fmt.Sprintf(
		"%s jobs=%d years_employer_stated=%d years_employer_numeric=%d years_early_career=%d years_suggested=%d years_none=%d years_legacy_0_1=%d years_unmarked_other=%d years_or_suggestion=%d with_required_skills=%d with_preferred_skills=%d with_any_skill=%d fresher_friendly=%d fresher_friendly_min_2plus=%d fresher_friendly_senior_title=%d\n",
		phase, c.Jobs, c.EmployerYears, c.NumericYears, c.EarlyCareer, c.Suggested, c.None, c.Legacy01,
		c.UnmarkedYears, c.YearsOrSuggestion, c.RequiredSkill, c.PreferredSkill, c.AnySkill,
		c.Fresher, c.FresherWithTwoYearMin, c.FresherWithSeniorTitle,
	)
}

type ReextractResult struct {
	Scanned, Eligible, Updated int
	Before, After              ReextractCounts
}

type reextractFacts struct {
	Min, Max  *int16
	Fresher   bool
	Seniority string
	Details   []byte
}

type reextractRow struct {
	ID             int64
	Version        int
	Title, JobType string
	Description    []byte
	Published      bool
	reextractFacts
}

func reextractPosting(title, jobType string, description, details []byte) (reextractFacts, error) {
	text, err := readDescription(description)
	if err != nil {
		return reextractFacts{}, err
	}
	facts, err := extract.ExtractStoredCoverage(title, text, jobType, details)
	if err != nil {
		return reextractFacts{}, err
	}
	details, err = facts.CoverageDetails(details)
	if err != nil {
		return reextractFacts{}, err
	}
	low, high := facts.YearBounds()
	return reextractFacts{Min: low, Max: high, Fresher: facts.Fresher, Seniority: facts.Seniority, Details: details}, nil
}

// The crawler and the backfill take this transaction-scoped lock before
// reading a batch of canonical jobs that they may write.
func lockJobWrites(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(247, 13)`)
	return err
}

// Reextract previews the published feed from a single snapshot, or updates old
// archive rows in independent batches. Committed versions are the resume marker.
func (s *Store) Reextract(ctx context.Context, dryRun bool, batchSize int) (ReextractResult, error) {
	if batchSize < 1 || batchSize > MaxReextractBatch {
		return ReextractResult{}, fmt.Errorf("batch size must be between 1 and %d", MaxReextractBatch)
	}
	if dryRun {
		return s.previewReextract(ctx, batchSize)
	}
	if _, err := s.pool.Exec(ctx, `SELECT extraction_version FROM jobs.jobs LIMIT 0`); err != nil {
		return ReextractResult{}, fmt.Errorf("check extraction schema (migration 015): %w", err)
	}
	if err := s.SyncSkills(ctx); err != nil {
		return ReextractResult{}, err
	}
	var result ReextractResult
	var lastID int64
	for {
		nextID, n, err := s.writeReextractBatch(ctx, lastID, batchSize)
		if err != nil {
			return result, err
		}
		if n == 0 {
			return result, nil
		}
		lastID = nextID
		result.Scanned += n
		result.Eligible += n
		result.Updated += n
	}
}

func (s *Store) previewReextract(ctx context.Context, batchSize int) (ReextractResult, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return ReextractResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var result ReextractResult
	var lastID int64
	for {
		// Missing extraction_version is version zero, so preview works before
		// the migration. Only the write path requires the new column.
		rows, err := tx.Query(ctx, `
			SELECT j.id, COALESCE((to_jsonb(j)->>'extraction_version')::integer, 0),
			       j.title, j.job_type, j.description, j.details, j.fresher_friendly,
			       j.experience_min, j.experience_max,
			       EXISTS (SELECT 1 FROM jobs.published_jobs p WHERE p.id = j.id)
			FROM jobs.jobs j WHERE j.id > $1 ORDER BY j.id LIMIT $2`, lastID, batchSize)
		if err != nil {
			return result, err
		}
		batch, err := readReextractBatch(rows)
		if err != nil {
			return result, err
		}
		if len(batch) == 0 {
			return result, tx.Commit(ctx)
		}
		for _, row := range batch {
			lastID = row.ID
			result.Scanned++
			if row.Published {
				result.Before.count(row.Title, row.reextractFacts)
			}
			after := row.reextractFacts
			if row.Version < extract.Version {
				result.Eligible++
				after, err = reextractPosting(row.Title, row.JobType, row.Description, row.Details)
				if err != nil {
					return result, fmt.Errorf("re-extract job %d: %w", row.ID, err)
				}
			}
			if row.Published {
				result.After.count(row.Title, after)
			}
		}
	}
}

func (s *Store) writeReextractBatch(ctx context.Context, lastID int64, size int) (int64, int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return lastID, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		return lastID, 0, err
	}
	rows, err := tx.Query(ctx, `
		SELECT id, extraction_version, title, job_type, description, details, fresher_friendly,
		       experience_min, experience_max, false
		FROM jobs.jobs WHERE id > $1 AND extraction_version < $2 ORDER BY id LIMIT $3 FOR UPDATE`,
		lastID, extract.Version, size)
	if err != nil {
		return lastID, 0, err
	}
	batch, err := readReextractBatch(rows)
	if err != nil {
		return lastID, 0, err
	}
	for _, row := range batch {
		facts, err := reextractPosting(row.Title, row.JobType, row.Description, row.Details)
		if err != nil {
			return lastID, 0, fmt.Errorf("re-extract job %d: %w", row.ID, err)
		}
		if err := s.writeCoverage(ctx, tx, row.ID, facts); err != nil {
			return lastID, 0, fmt.Errorf("write extraction for job %d: %w", row.ID, err)
		}
		lastID = row.ID
	}
	if err := tx.Commit(ctx); err != nil {
		return lastID, 0, err
	}
	return lastID, len(batch), nil
}

func readReextractBatch(rows pgx.Rows) ([]reextractRow, error) {
	defer rows.Close()
	var batch []reextractRow
	for rows.Next() {
		var row reextractRow
		if err := rows.Scan(&row.ID, &row.Version, &row.Title, &row.JobType, &row.Description,
			&row.Details, &row.Fresher, &row.Min, &row.Max, &row.Published); err != nil {
			return nil, err
		}
		batch = append(batch, row)
	}
	return batch, rows.Err()
}

func (s *Store) writeCoverage(ctx context.Context, tx pgx.Tx, id int64, facts reextractFacts) error {
	names := extract.CoverageSkills(facts.Details)
	ids := s.skillIDs(names)
	if len(ids) != len(names) {
		return errors.New("missing canonical skill ID")
	}
	_, err := tx.Exec(ctx, `
		UPDATE jobs.jobs SET experience_min = $2, experience_max = $3,
			fresher_friendly = $4, seniority = $5, details = $6::jsonb, extraction_version = $7,
			updated_at = now()
		WHERE id = $1`, id, facts.Min, facts.Max, facts.Fresher, facts.Seniority, string(facts.Details), extract.Version)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.job_search SET experience_min = $2, experience_max = $3,
			fresher_friendly = $4, seniority = $5, skill_ids = $6
		WHERE job_id = $1`, id, facts.Min, facts.Max, facts.Fresher, facts.Seniority, ids)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("missing job search row")
	}
	return replaceSkills(ctx, tx, id, ids)
}

func (c *ReextractCounts) count(title string, facts reextractFacts) {
	var d struct {
		Numeric     bool                   `json:"employer_numeric_experience"`
		EarlyCareer struct{ Value string } `json:"employer_early_career_cue"`
		Suggested   struct {
			Label, Source, Confidence string
			Min                       *int `json:"min_years"`
			Max                       *int `json:"max_years"`
		} `json:"suggested_experience"`
		Required  struct{ Value []string } `json:"skills_required"`
		Preferred struct{ Value []string } `json:"skills_preferred"`
	}
	_ = json.Unmarshal(facts.Details, &d)
	c.Jobs++
	if facts.Fresher {
		c.Fresher++
		if facts.Min != nil && *facts.Min >= 2 {
			c.FresherWithTwoYearMin++
		}
		if extract.HasSeniorTitle(title) {
			c.FresherWithSeniorTitle++
		}
	}
	s := d.Suggested
	hasYears := facts.Min != nil || facts.Max != nil
	suggested := s.Label == extract.SuggestedExperienceLabel && s.Source == "title" &&
		s.Confidence == "medium" && s.Min != nil && s.Max != nil && *s.Min >= 0 && *s.Max <= 60 && *s.Min <= *s.Max
	switch {
	case hasYears && d.Numeric:
		c.EmployerYears++
		c.NumericYears++
	case hasYears && d.EarlyCareer.Value != "":
		c.EmployerYears++
		c.EarlyCareer++
	case facts.Min != nil && facts.Max != nil && *facts.Min == 0 && *facts.Max == 1:
		c.Legacy01++
	case hasYears:
		c.UnmarkedYears++
	case suggested:
		c.Suggested++
	default:
		c.None++
	}
	if hasYears || suggested {
		c.YearsOrSuggestion++
	}
	if len(d.Required.Value) > 0 {
		c.RequiredSkill++
	}
	if len(d.Preferred.Value) > 0 {
		c.PreferredSkill++
	}
	if len(d.Required.Value)+len(d.Preferred.Value) > 0 {
		c.AnySkill++
	}
}
