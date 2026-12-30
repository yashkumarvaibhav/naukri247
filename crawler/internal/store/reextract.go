package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
)

const MaxReextractBatch = 500

type ReextractCounts struct {
	Jobs, EmployerYears, NumericYears, EarlyCareer, Suggested, None, Legacy01, UnmarkedYears int
	RequiredSkill, PreferredSkill, AnySkill, YearsOrSuggestion                               int
	Fresher, FresherWithTwoYearMin, FresherWithSeniorTitle                                   int
	skillJobs                                                                                [len(auditedSkills)]int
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
	Scanned, Eligible, Updated                        int
	Before, After                                     ReextractCounts
	gained, lost                                      skillChanges
	NoSkillToSome, NoSkillToSomeRule2                 int
	NoSkillToSomeRule4                                int
	YearsGained, YearsLost, YearsRaised, YearsLowered int
	Calibration                                       []extract.CohortCalibration
	SuggestionsChanged                                int
	LadderDuration                                    time.Duration
}

func (r *ReextractResult) countNoSkillToSome(before, after map[string]bool, afterDetails []byte) {
	if len(before) > 0 || len(after) == 0 {
		return
	}
	r.NoSkillToSome++
	var d struct {
		Required struct {
			Source string `json:"source"`
		} `json:"skills_required"`
	}
	_ = json.Unmarshal(afterDetails, &d)
	if d.Required.Source == "duties" {
		r.NoSkillToSomeRule4++
	} else {
		r.NoSkillToSomeRule2++
	}
}

// Compare published filter bounds, including legacy rows without provenance.
// An upper limit alone is evidence but supplies no minimum to compare.
func (r *ReextractResult) countYearChange(before, after reextractFacts) {
	had := before.Min != nil || before.Max != nil
	has := after.Min != nil || after.Max != nil
	switch {
	case !had && has:
		r.YearsGained++
	case had && !has:
		r.YearsLost++
	case before.Min != nil && after.Min != nil:
		if *before.Min < *after.Min {
			r.YearsRaised++
		} else if *before.Min > *after.Min {
			r.YearsLowered++
		}
	}
}

func (r ReextractResult) FormatYearChanges() string {
	return fmt.Sprintf("years_gained=%d years_lost=%d years_raised=%d years_lowered=%d\n",
		r.YearsGained, r.YearsLost, r.YearsRaised, r.YearsLowered)
}

type skillChanges struct {
	jobs   int
	counts map[string]int
}

// Compare each published job separately. Renames count on both sides, and
// a change of qualification band alone does not add or remove a skill.
func (c *skillChanges) record(side, other map[string]bool) {
	changed := false
	for name := range side {
		if other[name] {
			continue
		}
		if c.counts == nil {
			c.counts = make(map[string]int)
		}
		c.counts[name]++
		changed = true
	}
	if changed {
		c.jobs++
	}
}

func (c skillChanges) writeTop(out *strings.Builder, label string) {
	names := slices.Sorted(maps.Keys(c.counts))
	slices.SortStableFunc(names, func(a, b string) int { return c.counts[b] - c.counts[a] })
	for _, name := range names[:min(20, len(names))] {
		fmt.Fprintf(out, "%s=%q jobs=%d\n", label, name, c.counts[name])
	}
}

// FormatSkillChanges reports how many published jobs carry each audited
// skill on either side of the dry run. Required and preferred count once.
func (r ReextractResult) FormatSkillChanges() string {
	var out strings.Builder
	fmt.Fprintf(&out, "jobs_gaining_skills=%d jobs_losing_skills=%d jobs_no_skill_to_some=%d no_skill_to_some_rule2=%d no_skill_to_some_rule4=%d\n",
		r.gained.jobs, r.lost.jobs, r.NoSkillToSome, r.NoSkillToSomeRule2, r.NoSkillToSomeRule4)
	r.gained.writeTop(&out, "gained")
	r.lost.writeTop(&out, "lost")
	for i, name := range auditedSkills {
		fmt.Fprintf(&out, "skill=%q before_jobs=%d after_jobs=%d\n", name, r.Before.skillJobs[i], r.After.skillJobs[i])
	}
	return out.String()
}

var auditedSkills = [...]string{
	"Assembly", "C", "CDC", "Datasets", "Electron", "Express", "Go", "Hypothesis",
	"Lean", "Linear", "Metal", "R", "Retention", "Specify", "Spring", "Teams", "Transformers", "Understand",
}

func (r ReextractResult) FormatCalibration() string {
	var out strings.Builder
	fmt.Fprintf(&out, "calibration ladder_ms=%.3f suggestions_changed=%d\n",
		float64(r.LadderDuration)/float64(time.Millisecond), r.SuggestionsChanged)
	for _, m := range r.Calibration {
		fmt.Fprintf(&out, "calibration cohort=%s stated=%d%s%s%s\n", m.Cohort, m.Stated,
			formatPrediction("company", m.Company), formatPrediction("global", m.Global),
			formatPrediction("global_on_company", m.GlobalOnCompany))
	}
	return out.String()
}

func formatPrediction(label string, m extract.PredictionMetrics) string {
	coverage, width := "NA", "NA"
	if m.Predicted > 0 {
		coverage = fmt.Sprintf("%.1f%%", 100*float64(m.Covered)/float64(m.Predicted))
		width = fmt.Sprintf("%.2f", float64(m.TotalWidth)/float64(m.Predicted))
	}
	return fmt.Sprintf(" %s_predicted=%d %s_covered=%d %s_coverage=%s %s_mean_width=%s",
		label, m.Predicted, label, m.Covered, label, coverage, label, width)
}

type reextractFacts struct {
	ApplyBy      *time.Time
	UpdatedTitle string
	Min, Max     *int16
	Fresher      bool
	Seniority    string
	Details      []byte
}

type reextractRow struct {
	PostedAt       *time.Time
	Shared         bool
	ID, CompanyID  int64
	Version        int
	Title, JobType string
	Description    []byte
	Published      bool
	reextractFacts
}

func (row reextractRow) refresh(ladder *extract.CompanyLadder) (facts reextractFacts, changed bool, err error) {
	facts = row.reextractFacts
	if row.Version > extract.Version {
		return facts, false, nil
	}
	legacy := row.Version < extract.Version
	if legacy {
		row.Title = normalize.StoredTitle(row.Title, row.Version)
		facts, err = reextractPosting(row.Title, row.JobType, row.Description, row.Details, row.PostedAt, row.ApplyBy, row.Shared)
		if err != nil {
			return facts, false, err
		}
	}
	facts.Details, changed, err = ladder.RefreshSuggestion(row.CompanyID, row.Title, row.JobType, facts.Details,
		facts.Min != nil || facts.Max != nil, extract.StoredSuggestion(row.Details),
		func() (string, error) { return readDescription(row.Description) })
	return facts, legacy || changed, err
}

func reextractPosting(title, jobType string, description, details []byte, posted, current *time.Time, keepClosing bool) (reextractFacts, error) {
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
	deadline, details, err := extract.StoredClosing(text, details, posted, current, keepClosing)
	if err != nil {
		return reextractFacts{}, err
	}
	low, high := facts.YearBounds()
	return reextractFacts{ApplyBy: deadline, UpdatedTitle: title, Min: low, Max: high, Fresher: facts.Fresher, Seniority: facts.Seniority, Details: details}, nil
}

// The crawler and the backfill take this transaction-scoped lock before
// reading a batch of canonical jobs that they may write.
func lockJobWrites(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(247, 13)`)
	return err
}

// Reextract previews the feed from a single snapshot, or refreshes the archive
// in independent batches. Every batch uses the ladder loaded at run start.
func (s *Store) Reextract(ctx context.Context, dryRun, calibrationReport bool, batchSize int) (ReextractResult, error) {
	if batchSize < 1 || batchSize > MaxReextractBatch {
		return ReextractResult{}, fmt.Errorf("batch size must be between 1 and %d", MaxReextractBatch)
	}
	if calibrationReport && !dryRun {
		return ReextractResult{}, errors.New("calibration report requires a dry run")
	}
	started := time.Now()
	if dryRun {
		return s.previewReextract(ctx, started, batchSize, calibrationReport)
	}
	ladder, err := s.LoadCompanyLadder(ctx, started)
	if err != nil {
		return ReextractResult{}, err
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
		nextID, scanned, updated, err := s.writeReextractBatch(ctx, lastID, batchSize, ladder)
		if err != nil {
			return result, err
		}
		if scanned == 0 {
			return result, nil
		}
		lastID = nextID
		result.Scanned += scanned
		result.Eligible += updated
		result.Updated += updated
	}
}

func (s *Store) previewReextract(ctx context.Context, started time.Time, batchSize int, calibrationReport bool) (ReextractResult, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return ReextractResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var result ReextractResult
	loading := time.Now()
	ladder, err := loadCompanyLadder(ctx, tx, started)
	if err != nil {
		return result, err
	}
	result.LadderDuration = time.Since(loading)
	if calibrationReport {
		result.Calibration = ladder.LeaveOneOut()
	}
	var lastID int64
	for {
		// Missing extraction_version is version zero, so preview works before
		// the migration. Only the write path requires the new column.
		rows, err := tx.Query(ctx, `
			SELECT j.id, j.company_id, COALESCE((to_jsonb(j)->>'extraction_version')::integer, 0),
			       j.title, j.job_type, j.description, j.details, j.fresher_friendly,
			       j.experience_min, j.experience_max, j.posted_at, j.apply_by,
			       EXISTS (SELECT 1 FROM jobs.job_sources src WHERE src.job_id=j.id AND src.apply_url_norm=''),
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
			after, changed, err := row.refresh(ladder)
			if err != nil {
				return result, fmt.Errorf("re-extract job %d: %w", row.ID, err)
			}
			if changed {
				result.Eligible++
				if calibrationReport && !extract.EqualSuggestions(extract.StoredSuggestion(row.Details), extract.StoredSuggestion(after.Details)) {
					result.SuggestionsChanged++
				}
			}
			if row.Published {
				beforeNames := result.Before.count(row.Title, row.reextractFacts)
				afterNames := result.After.count(row.Title, after)
				result.gained.record(afterNames, beforeNames)
				result.lost.record(beforeNames, afterNames)
				result.countNoSkillToSome(beforeNames, afterNames, after.Details)
				result.countYearChange(row.reextractFacts, after)
			}
		}
	}
}

func (s *Store) writeReextractBatch(ctx context.Context, lastID int64, size int, ladder *extract.CompanyLadder) (int64, int, int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return lastID, 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		return lastID, 0, 0, err
	}
	rows, err := tx.Query(ctx, `
		SELECT id, company_id, extraction_version, title, job_type, description, details, fresher_friendly,
		       experience_min, experience_max, posted_at, apply_by,
		       EXISTS (SELECT 1 FROM jobs.job_sources src WHERE src.job_id=j.id AND src.apply_url_norm=''), false
		FROM jobs.jobs j WHERE id > $1 AND extraction_version <= $2 ORDER BY id LIMIT $3 FOR UPDATE`,
		lastID, extract.Version, size)
	if err != nil {
		return lastID, 0, 0, err
	}
	batch, err := readReextractBatch(rows)
	if err != nil {
		return lastID, 0, 0, err
	}
	var writes pgx.Batch
	changedRows := make(map[int64]reextractRow)
	refreshed := make(map[int64]reextractFacts)
	for _, row := range batch {
		lastID = row.ID
		facts, changed, err := row.refresh(ladder)
		if err != nil {
			return lastID, 0, 0, fmt.Errorf("re-extract job %d: %w", row.ID, err)
		}
		if !changed {
			continue
		}
		changedRows[row.ID], refreshed[row.ID] = row, facts
	}
	if len(refreshed) > 0 {
		hashes, err := verifiedHashes(ctx, tx, changedRows)
		if err != nil {
			return lastID, 0, 0, err
		}
		for _, row := range batch {
			facts, ok := refreshed[row.ID]
			if !ok {
				continue
			}
			if row.Version < extract.Version {
				if err := s.queueCoverage(&writes, row.ID, facts, hashes[row.ID]); err != nil {
					return lastID, 0, 0, fmt.Errorf("write extraction for job %d: %w", row.ID, err)
				}
			} else {
				sum := hashes[row.ID].refresh(&writes, row.ID, facts, nil)
				writes.Queue(`UPDATE jobs.jobs SET details = $2::jsonb, content_hash = COALESCE($3, content_hash)
					WHERE id = $1`, row.ID, string(facts.Details), sum)
			}
		}
		if err := tx.SendBatch(ctx, &writes).Close(); err != nil {
			return lastID, 0, 0, fmt.Errorf("write extraction batch through job %d: %w", lastID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return lastID, 0, 0, err
	}
	return lastID, len(batch), len(refreshed), nil
}

func readReextractBatch(rows pgx.Rows) ([]reextractRow, error) {
	defer rows.Close()
	var batch []reextractRow
	for rows.Next() {
		var row reextractRow
		if err := rows.Scan(&row.ID, &row.CompanyID, &row.Version, &row.Title, &row.JobType, &row.Description,
			&row.Details, &row.Fresher, &row.Min, &row.Max, &row.PostedAt, &row.ApplyBy, &row.Shared, &row.Published); err != nil {
			return nil, err
		}
		batch = append(batch, row)
	}
	return batch, rows.Err()
}

func (s *Store) writeCoverage(ctx context.Context, tx pgx.Tx, id int64, facts reextractFacts) error {
	var writes pgx.Batch
	if err := s.queueCoverage(&writes, id, facts, hashInput{}); err != nil {
		return err
	}
	return tx.SendBatch(ctx, &writes).Close()
}

func (s *Store) queueCoverage(writes *pgx.Batch, id int64, facts reextractFacts, hash hashInput) error {
	names := extract.CoverageSkills(facts.Details)
	ids := s.skillIDs(names)
	if len(ids) != len(names) {
		return errors.New("missing canonical skill ID")
	}
	sum := hash.refresh(writes, id, facts, ids)
	writes.Queue(`
		UPDATE jobs.jobs SET experience_min = $2, experience_max = $3,
			fresher_friendly = $4, seniority = $5, details = $6::jsonb, extraction_version = $7,
			apply_by = $10, title = $9, content_hash = COALESCE($8, content_hash), updated_at = now()
		WHERE id = $1`, id, facts.Min, facts.Max, facts.Fresher, facts.Seniority, string(facts.Details), extract.Version, sum, facts.UpdatedTitle, facts.ApplyBy)
	writes.Queue(`
		UPDATE jobs.job_search SET experience_min = $2, experience_max = $3,
			fresher_friendly = $4, seniority = $5, skill_ids = $6, apply_by = $7
		WHERE job_id = $1`, id, facts.Min, facts.Max, facts.Fresher, facts.Seniority, ids, facts.ApplyBy).Exec(func(tag pgconn.CommandTag) error {
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("missing job search row for job %d", id)
		}
		return nil
	})
	queueSkills(writes, id, ids)
	return nil
}

func (c *ReextractCounts) count(title string, facts reextractFacts) map[string]bool {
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
	names := map[string]bool{}
	for _, name := range append(d.Required.Value, d.Preferred.Value...) {
		names[name] = true
	}
	for i, name := range auditedSkills {
		if names[name] {
			c.skillJobs[i]++
		}
	}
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
	return names
}
