package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

const MaxPublicationHoldBatch = 500

var holdBatchID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// HoldLabels are the publication labels a reviewer compares.
type HoldLabels struct {
	Domains         []string `json:"domains"`
	Subdomains      []string `json:"subdomains"`
	Unsure          bool     `json:"tech_unsure"`
	CountryCodes    []string `json:"country_codes"`
	RemoteScope     string   `json:"remote_scope"`
	LocationUnknown bool     `json:"location_unknown"`
	WorkMode        string   `json:"work_mode"`
	JobType         string   `json:"job_type"`
}

// HoldBasis is the listing state the reviewer approved. Apply rejects the
// batch before any write when the stored row no longer matches it.
type HoldBasis struct {
	Title             string     `json:"title"`
	Department        string     `json:"department"`
	DescriptionSHA256 string     `json:"description_sha256"`
	SourceIDs         []string   `json:"source_ids"`
	Labels            HoldLabels `json:"labels"`
}

// HoldJob is one reviewed canonical job. Apply writes After and Evidence only
// as reviewed; it does not recompute them.
type HoldJob struct {
	JobID    int64           `json:"job_id"`
	Action   string          `json:"action"`
	Reason   string          `json:"reason"`
	Relabel  bool            `json:"relabel"`
	After    *HoldLabels     `json:"after,omitempty"`
	Evidence json.RawMessage `json:"evidence,omitempty"`
	Basis    *HoldBasis      `json:"basis,omitempty"`
}

// HoldManifest is the reviewed batch. Plan fills After, Evidence and Basis.
type HoldManifest struct {
	BatchID string    `json:"batch_id"`
	Jobs    []HoldJob `json:"jobs"`
}

// HoldPlanRow is one dry-run line: source identity and before/after labels.
type HoldPlanRow struct {
	JobID               int64           `json:"job_id"`
	SourceIDs           []string        `json:"source_ids"`
	Reason              string          `json:"reason"`
	Action              string          `json:"action"`
	Relabel             bool            `json:"relabel"`
	Before              HoldLabels      `json:"before"`
	After               HoldLabels      `json:"after"`
	Evidence            json.RawMessage `json:"evidence,omitempty"`
	Basis               HoldBasis       `json:"basis"`
	Missing             bool            `json:"missing"`
	LocationWouldChange bool            `json:"location_would_change"`
}

// HoldCounts are the impact totals for a bounded batch.
type HoldCounts struct {
	Jobs     int `json:"jobs"`
	Holds    int `json:"holds"`
	Relabels int `json:"relabels"`
	Sources  int `json:"sources"`
	Missing  int `json:"missing"`
}

// HoldPlan is the dry-run manifest. It does not write.
type HoldPlan struct {
	BatchID string        `json:"batch_id"`
	DryRun  bool          `json:"dry_run"`
	Jobs    []HoldPlanRow `json:"jobs"`
	Counts  HoldCounts    `json:"counts"`
}

// HoldResult is an apply or rollback receipt.
type HoldResult struct {
	BatchID   string     `json:"batch_id"`
	Applied   int        `json:"applied"`
	Relabeled int        `json:"relabeled"`
	Released  int        `json:"released"`
	Revision  int64      `json:"revision"`
	Counts    HoldCounts `json:"counts"`
}

type heldJob struct {
	CompanyID               int64
	Title, Department, Team string
	Hash                    string
	Labels                  HoldLabels
	Evidence                []byte
	Cities                  []string
	Sources                 []string
}

// PlanPublicationHolds classifies the stored posting and reports the change.
// It does not write. Production use still needs a separate owner review.
func (s *Store) PlanPublicationHolds(ctx context.Context, m HoldManifest) (HoldPlan, error) {
	if err := validateManifest(m, false); err != nil {
		return HoldPlan{}, err
	}
	plan := HoldPlan{BatchID: m.BatchID, DryRun: true, Jobs: make([]HoldPlanRow, 0, len(m.Jobs))}
	cohorts := map[int64]jd.Boilerplate{}
	for _, job := range m.Jobs {
		row, err := s.planOne(ctx, job, cohorts)
		if err != nil {
			return HoldPlan{}, err
		}
		plan.Jobs = append(plan.Jobs, row)
		plan.Counts.Jobs++
		plan.Counts.Sources += len(row.SourceIDs)
		if row.Missing {
			plan.Counts.Missing++
			continue
		}
		if job.Action == "hold" {
			plan.Counts.Holds++
		}
		if job.Action == "relabel" || job.Relabel {
			plan.Counts.Relabels++
		}
	}
	return plan, nil
}

func (s *Store) planOne(ctx context.Context, job HoldJob, cohorts map[int64]jd.Boilerplate) (HoldPlanRow, error) {
	stored, ok, err := loadHeldJob(ctx, s.pool, job.JobID)
	if err != nil {
		return HoldPlanRow{}, err
	}
	row := HoldPlanRow{
		JobID: job.JobID, Reason: job.Reason, Action: job.Action, Relabel: job.Relabel || job.Action == "relabel",
		SourceIDs: []string{},
	}
	if !ok {
		row.Missing = true
		return row, nil
	}
	row.SourceIDs = stored.Sources
	row.Before = normalizeLabels(stored.Labels)
	boilerplate, loaded := cohorts[stored.CompanyID]
	if !loaded {
		byCompany, err := readEmployerBoilerplate(ctx, s.pool, stored.CompanyID, 0, nil)
		if err != nil {
			return HoldPlanRow{}, err
		}
		boilerplate = byCompany[stored.CompanyID]
		cohorts[stored.CompanyID] = boilerplate
	}
	d := classifyStored(stored.Title, stored.Department, stored.Team, stored.Cities, stored.Labels, stored.Evidence, boilerplate)
	raw, err := json.Marshal(d.Evidence())
	if err != nil {
		return HoldPlanRow{}, err
	}
	row.After = relabelLabels(row.Before, d)
	row.LocationWouldChange = !sameHoldLocation(row.Before, row.After)
	row.Evidence = raw
	row.Basis = HoldBasis{
		Title: stored.Title, Department: stored.Department, DescriptionSHA256: stored.Hash,
		SourceIDs: append([]string{}, stored.Sources...), Labels: row.Before,
	}
	return row, nil
}

// ApplyPublicationHolds writes holds or a visible relabel. A stale basis or an
// exact retry does not mutate. Canonical ids, sources and tracker rows stay.
func (s *Store) ApplyPublicationHolds(ctx context.Context, m HoldManifest) (HoldResult, error) {
	if err := validateManifest(m, true); err != nil {
		return HoldResult{}, err
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return HoldResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		return HoldResult{}, err
	}
	pending, visibleRelabels, err := preflightPublicationHolds(ctx, tx, m)
	if err != nil {
		return HoldResult{}, err
	}
	res := HoldResult{BatchID: m.BatchID}
	mutated := 0
	for _, job := range pending {
		if job.Action == "relabel" {
			if err := applyOneRelabel(ctx, tx, m.BatchID, job); err != nil {
				return HoldResult{}, err
			}
			res.Relabeled++
			mutated++
			continue
		}
		n, relabeled, err := applyOneHold(ctx, tx, m.BatchID, job)
		if err != nil {
			return HoldResult{}, err
		}
		res.Applied += n
		if relabeled {
			res.Relabeled++
		}
		mutated += n
	}
	// Check the actual view before committing as well, including effects
	// beyond the columns that this command writes.
	if err := requirePublishedRelabels(ctx, tx, visibleRelabels); err != nil {
		return HoldResult{}, err
	}
	if mutated == 0 {
		if err := tx.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state WHERE singleton`).Scan(&res.Revision); err != nil {
			return HoldResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return HoldResult{}, err
		}
		return res, nil
	}
	rev, err := bumpHoldRevision(ctx, tx)
	if err != nil {
		return HoldResult{}, err
	}
	res.Revision = rev
	if err := tx.Commit(ctx); err != nil {
		return HoldResult{}, err
	}
	return res, nil
}

// Validate the entire batch under the write lock before updating any rows.
func preflightPublicationHolds(ctx context.Context, tx pgx.Tx, m HoldManifest) ([]HoldJob, []int64, error) {
	var pending []HoldJob
	var visibleRelabels []int64
	for _, job := range m.Jobs {
		done, err := appliedAlready(ctx, tx, m.BatchID, job)
		if err != nil {
			return nil, nil, err
		}
		if done {
			if job.Action == "relabel" || job.Relabel {
				stored, _, err := currentLabels(ctx, tx, job.JobID)
				if err != nil {
					return nil, nil, err
				}
				if err := validateRelabelMetadata(job, stored); err != nil {
					return nil, nil, err
				}
			}
			continue
		}
		if err := basisMatches(ctx, tx, job); err != nil {
			return nil, nil, err
		}
		if job.Action == "relabel" {
			// With geography and all other eligibility inputs preserved,
			// the only changed publication predicate is the domain overlap.
			if !slices.Contains(job.After.Domains, filter.DomainSoftware) &&
				!slices.Contains(job.After.Domains, filter.DomainHardware) {
				return nil, nil, fmt.Errorf("job %d relabel would leave jobs.published_jobs: no publishable domain", job.JobID)
			}
			visibleRelabels = append(visibleRelabels, job.JobID)
		}
		pending = append(pending, job)
	}
	if err := requirePublishedRelabels(ctx, tx, visibleRelabels); err != nil {
		return nil, nil, err
	}
	return pending, visibleRelabels, nil
}

func requirePublishedRelabels(ctx context.Context, tx pgx.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	var missing int64
	err := tx.QueryRow(ctx, `
		SELECT proposed.id
		FROM unnest($1::bigint[]) AS proposed(id)
		WHERE NOT EXISTS (SELECT 1 FROM jobs.published_jobs AS published WHERE published.id = proposed.id)
		LIMIT 1`, ids).Scan(&missing)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("job %d relabel must remain in jobs.published_jobs", missing)
}

// RollbackPublicationHolds releases holds and restores labels captured at apply.
func (s *Store) RollbackPublicationHolds(ctx context.Context, batchID string) (HoldResult, error) {
	if batchID == "automatic-age" || batchID == "automatic-judge" || batchID == "automatic-career-text" || !holdBatchID.MatchString(batchID) {
		return HoldResult{}, errors.New("invalid batch id")
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return HoldResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		return HoldResult{}, err
	}
	rows, err := tx.Query(ctx, `
		SELECT job_id, before_domains, before_subdomains, before_unsure, before_role_evidence,
		       before_country_codes, before_remote_scope, before_location_unknown, before_work_mode, before_job_type,
		       relabel OR kind = 'relabel',
		       ROW(before_country_codes, before_remote_scope, before_location_unknown, before_work_mode, before_job_type)
		           IS DISTINCT FROM
		       ROW(after_country_codes, after_remote_scope, after_location_unknown, after_work_mode, after_job_type)
		FROM jobs.publication_holds
		WHERE batch_id = $1 AND ((kind = 'hold' AND active) OR (kind = 'relabel' AND restored_at IS NULL))
		ORDER BY job_id`, batchID)
	if err != nil {
		return HoldResult{}, err
	}
	type prior struct {
		id                   int64
		labels               HoldLabels
		evidence             []byte
		relabel              bool
		legacyMetadataChange bool
	}
	var priors []prior
	for rows.Next() {
		var p prior
		if err := rows.Scan(&p.id, &p.labels.Domains, &p.labels.Subdomains, &p.labels.Unsure, &p.evidence,
			&p.labels.CountryCodes, &p.labels.RemoteScope, &p.labels.LocationUnknown, &p.labels.WorkMode, &p.labels.JobType, &p.relabel, &p.legacyMetadataChange); err != nil {
			rows.Close()
			return HoldResult{}, err
		}
		priors = append(priors, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return HoldResult{}, err
	}
	if len(priors) == 0 {
		return HoldResult{}, errors.New("no active holds in that batch")
	}
	for _, p := range priors {
		if !p.relabel {
			continue
		}
		if err := writeHoldClassification(ctx, tx, p.id, p.labels, p.evidence); err != nil {
			return HoldResult{}, err
		}
		if p.legacyMetadataChange {
			if err := restoreLegacyHoldMetadata(ctx, tx, p.id, p.labels); err != nil {
				return HoldResult{}, err
			}
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.publication_holds
		SET active = false, released_at = now()
		WHERE batch_id = $1 AND kind = 'hold' AND active`, batchID)
	if err != nil {
		return HoldResult{}, err
	}
	relabelTag, err := tx.Exec(ctx, `
		UPDATE jobs.publication_holds
		SET restored_at = now()
		WHERE batch_id = $1 AND kind = 'relabel' AND restored_at IS NULL`, batchID)
	if err != nil {
		return HoldResult{}, err
	}
	rev, err := bumpHoldRevision(ctx, tx)
	if err != nil {
		return HoldResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return HoldResult{}, err
	}
	return HoldResult{BatchID: batchID, Released: int(tag.RowsAffected() + relabelTag.RowsAffected()), Revision: rev}, nil
}

func appliedAlready(ctx context.Context, tx pgx.Tx, batch string, job HoldJob) (bool, error) {
	if job.Action == "relabel" {
		var labels HoldLabels
		err := tx.QueryRow(ctx, `
			SELECT after_domains, after_subdomains, after_unsure, after_country_codes,
			       after_remote_scope, after_location_unknown, after_work_mode, after_job_type
			FROM jobs.publication_holds
			WHERE job_id = $1 AND batch_id = $2 AND kind = 'relabel' AND restored_at IS NULL`,
			job.JobID, batch).Scan(&labels.Domains, &labels.Subdomains, &labels.Unsure, &labels.CountryCodes,
			&labels.RemoteScope, &labels.LocationUnknown, &labels.WorkMode, &labels.JobType)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if job.After == nil || !labelsEqual(labels, *job.After) {
			return false, fmt.Errorf("job %d relabel batch already applied with different labels", job.JobID)
		}
		return true, nil
	}
	var other string
	err := tx.QueryRow(ctx, `
		SELECT batch_id FROM jobs.publication_holds
		WHERE job_id = $1 AND active AND batch_id NOT IN ('automatic-age','automatic-judge','automatic-career-text')`, job.JobID).Scan(&other)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if other != batch {
		return false, fmt.Errorf("job %d already held by batch %s", job.JobID, other)
	}
	return true, nil
}

func basisMatches(ctx context.Context, tx pgx.Tx, job HoldJob) error {
	if job.Basis == nil {
		return fmt.Errorf("job %d is missing the reviewed basis", job.JobID)
	}
	stored, ok, err := loadHeldJob(ctx, tx, job.JobID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("job %d is not in the catalog", job.JobID)
	}
	if stored.Title != job.Basis.Title || stored.Department != job.Basis.Department || stored.Hash != job.Basis.DescriptionSHA256 ||
		!sameSet(stored.Sources, job.Basis.SourceIDs) || !labelsEqual(stored.Labels, job.Basis.Labels) {
		return fmt.Errorf("job %d reviewed facts are stale", job.JobID)
	}
	if job.Action == "relabel" || job.Relabel {
		return validateRelabelMetadata(job, stored.Labels)
	}
	return nil
}

func applyOneRelabel(ctx context.Context, tx pgx.Tx, batch string, job HoldJob) error {
	before, evidence, err := currentLabels(ctx, tx, job.JobID)
	if err != nil {
		return err
	}
	if err := writeHoldClassification(ctx, tx, job.JobID, *job.After, job.Evidence); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs.publication_holds (
			job_id, reason, batch_id, active, released_at, kind, relabel,
			before_domains, before_subdomains, before_unsure, before_role_evidence,
			before_country_codes, before_remote_scope, before_location_unknown, before_work_mode, before_job_type,
			after_domains, after_subdomains, after_unsure, after_role_evidence,
			after_country_codes, after_remote_scope, after_location_unknown, after_work_mode, after_job_type)
		VALUES ($1,$2,$3,false,NULL,'relabel',true,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16::jsonb,$17,$18,$19,$20,$21)`,
		job.JobID, job.Reason, batch,
		textSlice(before.Domains), textSlice(before.Subdomains), before.Unsure, evidence,
		textSlice(before.CountryCodes), before.RemoteScope, before.LocationUnknown, before.WorkMode, before.JobType,
		textSlice(job.After.Domains), textSlice(job.After.Subdomains), job.After.Unsure, string(job.Evidence),
		textSlice(job.After.CountryCodes), job.After.RemoteScope, job.After.LocationUnknown, job.After.WorkMode, job.After.JobType)
	return err
}

func applyOneHold(ctx context.Context, tx pgx.Tx, batch string, job HoldJob) (int, bool, error) {
	before, evidence, err := currentLabels(ctx, tx, job.JobID)
	if err != nil {
		return 0, false, err
	}
	after := before
	relabel := false
	var raw []byte
	if job.Relabel {
		after = *job.After
		relabel = true
		raw = job.Evidence
		if err := writeHoldClassification(ctx, tx, job.JobID, after, raw); err != nil {
			return 0, false, err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs.publication_holds (
			job_id, reason, batch_id, active, kind, relabel,
			before_domains, before_subdomains, before_unsure, before_role_evidence,
			before_country_codes, before_remote_scope, before_location_unknown, before_work_mode, before_job_type,
			after_domains, after_subdomains, after_unsure, after_role_evidence,
			after_country_codes, after_remote_scope, after_location_unknown, after_work_mode, after_job_type)
		VALUES ($1,$2,$3,true,'hold',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)`,
		job.JobID, job.Reason, batch, relabel,
		textSlice(before.Domains), textSlice(before.Subdomains), before.Unsure, evidence,
		textSlice(before.CountryCodes), before.RemoteScope, before.LocationUnknown, before.WorkMode, before.JobType,
		textSlice(after.Domains), textSlice(after.Subdomains), after.Unsure, raw,
		textSlice(after.CountryCodes), after.RemoteScope, after.LocationUnknown, after.WorkMode, after.JobType)
	if err != nil {
		return 0, false, err
	}
	return 1, relabel, nil
}

func currentLabels(ctx context.Context, tx pgx.Tx, jobID int64) (HoldLabels, []byte, error) {
	var labels HoldLabels
	var evidence []byte
	err := tx.QueryRow(ctx, `
		SELECT domains, subdomains, tech_unsure, country_codes, remote_scope,
		       location_unknown, work_mode, job_type, details -> 'role_evidence'
		FROM jobs.jobs WHERE id = $1`, jobID).Scan(
		&labels.Domains, &labels.Subdomains, &labels.Unsure, &labels.CountryCodes, &labels.RemoteScope,
		&labels.LocationUnknown, &labels.WorkMode, &labels.JobType, &evidence)
	return normalizeLabels(labels), evidence, err
}

func writeHoldClassification(ctx context.Context, tx pgx.Tx, jobID int64, labels HoldLabels, evidence []byte) error {
	var raw *string
	if evidence != nil {
		value := string(evidence)
		raw = &value
	}
	if _, err := tx.Exec(ctx, `
		UPDATE jobs.jobs
		SET domains = $2, subdomains = $3, tech_unsure = $4,
		    details = CASE WHEN $5::jsonb IS NULL THEN COALESCE(details, '{}'::jsonb) - 'role_evidence'
		                   ELSE COALESCE(details, '{}'::jsonb) || jsonb_build_object('role_evidence', $5::jsonb) END
		WHERE id = $1`, jobID, textSlice(labels.Domains), textSlice(labels.Subdomains), labels.Unsure, raw); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE jobs.job_search SET subdomains = $2 WHERE job_id = $1`, jobID, textSlice(labels.Subdomains))
	return err
}

// Only receipts from the old writer can record changes to these fields.
func restoreLegacyHoldMetadata(ctx context.Context, tx pgx.Tx, jobID int64, labels HoldLabels) error {
	_, err := tx.Exec(ctx, `
		UPDATE jobs.jobs
		SET country_codes = $2, remote_scope = $3, location_unknown = $4, work_mode = $5, job_type = $6, updated_at = now()
		WHERE id = $1`, jobID, textSlice(labels.CountryCodes), labels.RemoteScope, labels.LocationUnknown, labels.WorkMode, labels.JobType)
	return err
}

const bumpHoldSQL = `
		UPDATE jobs.publication_hold_state
		SET revision = revision + 1, changed_at = now()
		WHERE singleton
		RETURNING revision`

func bumpHoldRevision(ctx context.Context, tx pgx.Tx) (int64, error) {
	var rev int64
	err := tx.QueryRow(ctx, bumpHoldSQL).Scan(&rev)
	return rev, err
}

type heldQuery interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func loadHeldJob(ctx context.Context, q heldQuery, id int64) (heldJob, bool, error) {
	var job heldJob
	err := q.QueryRow(ctx, `
		SELECT company_id, title, COALESCE(department, ''), COALESCE(team, ''),
		       domains, subdomains, tech_unsure, country_codes, COALESCE(remote_scope, ''),
		       location_unknown, COALESCE(work_mode, ''), COALESCE(job_type, ''),
		       CASE WHEN details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE locations END, description, encode(sha256(COALESCE(description, ''::bytea)), 'hex')
		FROM jobs.jobs WHERE id = $1`, id).Scan(
		&job.CompanyID, &job.Title, &job.Department, &job.Team,
		&job.Labels.Domains, &job.Labels.Subdomains, &job.Labels.Unsure, &job.Labels.CountryCodes, &job.Labels.RemoteScope,
		&job.Labels.LocationUnknown, &job.Labels.WorkMode, &job.Labels.JobType,
		&job.Cities, &job.Evidence, &job.Hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return heldJob{}, false, nil
	}
	if err != nil {
		return heldJob{}, false, err
	}
	job.Labels = normalizeLabels(job.Labels)
	rows, err := q.Query(ctx, `
		SELECT b.platform || ':' || s.source_job_id
		FROM jobs.job_sources AS s
		JOIN jobs.boards AS b ON b.id = s.board_id
		WHERE s.job_id = $1
		ORDER BY 1`, id)
	if err != nil {
		return heldJob{}, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var src string
		if err := rows.Scan(&src); err != nil {
			return heldJob{}, false, err
		}
		job.Sources = append(job.Sources, src)
	}
	if job.Sources == nil {
		job.Sources = []string{}
	}
	return job, true, rows.Err()
}

func normalizeLabels(labels HoldLabels) HoldLabels {
	labels.Domains = textSlice(labels.Domains)
	labels.Subdomains = textSlice(labels.Subdomains)
	labels.CountryCodes = textSlice(labels.CountryCodes)
	return labels
}

func relabelLabels(before HoldLabels, d filter.Decision) HoldLabels {
	before.Domains, before.Subdomains, before.Unsure = d.Domains, d.Subdomains, d.Unsure
	return normalizeLabels(before)
}

func sameHoldLocation(a, b HoldLabels) bool {
	return slices.Equal(a.CountryCodes, b.CountryCodes) && a.RemoteScope == b.RemoteScope &&
		a.LocationUnknown == b.LocationUnknown && a.WorkMode == b.WorkMode
}

func labelsEqual(a, b HoldLabels) bool {
	a, b = normalizeLabels(a), normalizeLabels(b)
	return sameSet(a.Domains, b.Domains) && sameSet(a.Subdomains, b.Subdomains) && a.Unsure == b.Unsure &&
		sameHoldLocation(a, b) && a.JobType == b.JobType
}

func validateRelabelMetadata(job HoldJob, stored HoldLabels) error {
	if !sameHoldLocation(*job.After, stored) {
		return fmt.Errorf("job %d relabel would change stored location", job.JobID)
	}
	if job.After.JobType != stored.JobType {
		return fmt.Errorf("job %d relabel would change stored job type", job.JobID)
	}
	return nil
}

func validateManifest(m HoldManifest, applying bool) error {
	if m.BatchID == "automatic-age" || m.BatchID == "automatic-judge" || m.BatchID == "automatic-career-text" || !holdBatchID.MatchString(m.BatchID) {
		return errors.New("invalid batch id")
	}
	if applying && len(m.Jobs) == 0 || len(m.Jobs) > MaxPublicationHoldBatch {
		return fmt.Errorf("batch must contain 1 to %d jobs", MaxPublicationHoldBatch)
	}
	seen := map[int64]struct{}{}
	for _, job := range m.Jobs {
		if job.JobID <= 0 {
			return errors.New("job id must be positive")
		}
		if _, ok := seen[job.JobID]; ok {
			return fmt.Errorf("duplicate job %d", job.JobID)
		}
		seen[job.JobID] = struct{}{}
		if job.Action != "hold" && job.Action != "relabel" {
			return fmt.Errorf("job %d action must be hold or relabel", job.JobID)
		}
		if len(job.Reason) == 0 || len(job.Reason) > 500 {
			return fmt.Errorf("job %d needs a reason of at most 500 characters", job.JobID)
		}
		relabel := job.Action == "relabel" || job.Relabel
		if applying && relabel && (job.After == nil || len(job.Evidence) == 0) {
			return fmt.Errorf("job %d relabel requires reviewed after labels and evidence", job.JobID)
		}
		if applying && job.Basis == nil {
			return fmt.Errorf("job %d is missing the reviewed basis", job.JobID)
		}
	}
	return nil
}
