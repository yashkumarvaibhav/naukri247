package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const MaxPublicationHoldBatch = 500

var holdBatchID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// HoldLabels are the publication labels a reviewer compares.
type HoldLabels struct {
	Domains    []string `json:"domains"`
	Subdomains []string `json:"subdomains"`
	Unsure     bool     `json:"tech_unsure"`
}

// HoldJob is one reviewed canonical job. Relabel is applied only when After
// is present, so apply does not recompute a decision the reviewer did not see.
type HoldJob struct {
	JobID   int64       `json:"job_id"`
	Action  string      `json:"action"`
	Reason  string      `json:"reason"`
	Relabel bool        `json:"relabel"`
	After   *HoldLabels `json:"after,omitempty"`
}

// HoldManifest is the reviewed batch. Plan fills After; apply writes it.
type HoldManifest struct {
	BatchID string    `json:"batch_id"`
	Jobs    []HoldJob `json:"jobs"`
}

// HoldPlanRow is one dry-run line: source ids and before/after labels.
type HoldPlanRow struct {
	JobID     int64      `json:"job_id"`
	SourceIDs []string   `json:"source_ids"`
	Reason    string     `json:"reason"`
	Action    string     `json:"action"`
	Relabel   bool       `json:"relabel"`
	Before    HoldLabels `json:"before"`
	After     HoldLabels `json:"after"`
	Missing   bool       `json:"missing"`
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
	Title, Department, Team string
	Labels                  HoldLabels
	Evidence                []byte
	Sources                 []string
}

// PlanPublicationHolds classifies the stored posting and reports the change.
// It does not write. Production use still needs a separate owner review.
func (s *Store) PlanPublicationHolds(ctx context.Context, m HoldManifest) (HoldPlan, error) {
	if err := validateManifest(m, false); err != nil {
		return HoldPlan{}, err
	}
	plan := HoldPlan{BatchID: m.BatchID, DryRun: true, Jobs: make([]HoldPlanRow, 0, len(m.Jobs))}
	for _, job := range m.Jobs {
		row, err := s.planOne(ctx, job)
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
		if job.Relabel {
			plan.Counts.Relabels++
		}
	}
	return plan, nil
}

func (s *Store) planOne(ctx context.Context, job HoldJob) (HoldPlanRow, error) {
	stored, ok, err := s.loadHeldJob(ctx, job.JobID)
	if err != nil {
		return HoldPlanRow{}, err
	}
	row := HoldPlanRow{
		JobID: job.JobID, Reason: job.Reason, Action: job.Action, Relabel: job.Relabel,
		SourceIDs: []string{},
	}
	if !ok {
		row.Missing = true
		return row, nil
	}
	row.SourceIDs = stored.Sources
	row.Before = stored.Labels
	text := gunzipText(stored.Evidence)
	d := filter.Classify(stored.Title, platform.JoinFields(stored.Department, stored.Team), text)
	row.After = HoldLabels{Domains: append([]string{}, d.Domains...), Subdomains: append([]string{}, d.Subdomains...), Unsure: d.Unsure}
	if row.After.Domains == nil {
		row.After.Domains = []string{}
	}
	if row.After.Subdomains == nil {
		row.After.Subdomains = []string{}
	}
	return row, nil
}

// ApplyPublicationHolds inserts active holds and optional reviewed labels.
// Rollback restores the labels captured here. Canonical ids and sources stay.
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
	var res HoldResult
	res.BatchID = m.BatchID
	for _, job := range m.Jobs {
		if job.Action != "hold" {
			return HoldResult{}, fmt.Errorf("job %d action must be hold", job.JobID)
		}
		n, relabeled, err := applyOneHold(ctx, tx, m.BatchID, job)
		if err != nil {
			return HoldResult{}, err
		}
		res.Applied += n
		if relabeled {
			res.Relabeled++
		}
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

// RollbackPublicationHolds releases one batch and restores labels captured at apply.
func (s *Store) RollbackPublicationHolds(ctx context.Context, batchID string) (HoldResult, error) {
	if !holdBatchID.MatchString(batchID) {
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
		SELECT job_id, before_domains, before_subdomains, before_unsure, before_role_evidence, relabel
		FROM jobs.publication_holds
		WHERE batch_id = $1 AND active
		ORDER BY job_id`, batchID)
	if err != nil {
		return HoldResult{}, err
	}
	type prior struct {
		id       int64
		labels   HoldLabels
		evidence []byte
		relabel  bool
	}
	var priors []prior
	for rows.Next() {
		var p prior
		if err := rows.Scan(&p.id, &p.labels.Domains, &p.labels.Subdomains, &p.labels.Unsure, &p.evidence, &p.relabel); err != nil {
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
		if p.relabel {
			if err := writeHoldLabels(ctx, tx, p.id, p.labels, p.evidence); err != nil {
				return HoldResult{}, err
			}
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE jobs.publication_holds
		SET active = false, released_at = now()
		WHERE batch_id = $1 AND active`, batchID)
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
	return HoldResult{BatchID: batchID, Released: int(tag.RowsAffected()), Revision: rev}, nil
}

func applyOneHold(ctx context.Context, tx pgx.Tx, batch string, job HoldJob) (int, bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM jobs.jobs WHERE id = $1)`, job.JobID).Scan(&exists); err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, fmt.Errorf("job %d is not in the catalog", job.JobID)
	}
	var other string
	err := tx.QueryRow(ctx, `
		SELECT batch_id FROM jobs.publication_holds
		WHERE job_id = $1 AND active`, job.JobID).Scan(&other)
	if err == nil && other != batch {
		return 0, false, fmt.Errorf("job %d already held by batch %s", job.JobID, other)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, err
	}
	if other == batch {
		return 0, false, nil
	}
	var before HoldLabels
	var evidence []byte
	if err := tx.QueryRow(ctx, `
		SELECT domains, subdomains, tech_unsure, details -> 'role_evidence'
		FROM jobs.jobs WHERE id = $1`, job.JobID).Scan(&before.Domains, &before.Subdomains, &before.Unsure, &evidence); err != nil {
		return 0, false, err
	}
	after := before
	relabel := false
	if job.Relabel {
		if job.After == nil {
			return 0, false, fmt.Errorf("job %d relabel requires reviewed after labels", job.JobID)
		}
		after = *job.After
		relabel = true
		raw, err := json.Marshal(filter.LegacyFlatEvidence(after.Subdomains))
		if err != nil {
			return 0, false, err
		}
		if len(after.Domains) == 0 {
			raw, err = json.Marshal(filter.RoleEvidence{
				Version: 1, Decision: "drop", Reason: job.Reason,
				EvidenceStrength: "contrary", LegacyFlat: false,
				Primary: []filter.RoleLabel{}, CoPrimary: []filter.RoleLabel{}, Secondary: []filter.RoleLabel{},
			})
			if err != nil {
				return 0, false, err
			}
		}
		if err := writeHoldLabels(ctx, tx, job.JobID, after, raw); err != nil {
			return 0, false, err
		}
	}
	if before.Domains == nil {
		before.Domains = []string{}
	}
	if before.Subdomains == nil {
		before.Subdomains = []string{}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs.publication_holds (
			job_id, reason, batch_id, active,
			before_domains, before_subdomains, before_unsure, before_role_evidence,
			after_domains, after_subdomains, after_unsure, relabel)
		VALUES ($1,$2,$3,true,$4,$5,$6,$7,$8,$9,$10,$11)`,
		job.JobID, job.Reason, batch,
		textSlice(before.Domains), textSlice(before.Subdomains), before.Unsure, evidence,
		textSlice(after.Domains), textSlice(after.Subdomains), after.Unsure, relabel)
	if err != nil {
		return 0, false, err
	}
	return 1, relabel, nil
}

func writeHoldLabels(ctx context.Context, tx pgx.Tx, jobID int64, labels HoldLabels, evidence []byte) error {
	if evidence == nil {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.jobs
			SET domains = $2, subdomains = $3, tech_unsure = $4,
			    details = COALESCE(details, '{}'::jsonb) - 'role_evidence',
			    updated_at = now()
			WHERE id = $1`, jobID, textSlice(labels.Domains), textSlice(labels.Subdomains), labels.Unsure); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.jobs
			SET domains = $2, subdomains = $3, tech_unsure = $4,
			    details = COALESCE(details, '{}'::jsonb) || jsonb_build_object('role_evidence', $5::jsonb),
			    updated_at = now()
			WHERE id = $1`, jobID, textSlice(labels.Domains), textSlice(labels.Subdomains), labels.Unsure, string(evidence)); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `UPDATE jobs.job_search SET subdomains = $2 WHERE job_id = $1`, jobID, textSlice(labels.Subdomains))
	return err
}

func bumpHoldRevision(ctx context.Context, tx pgx.Tx) (int64, error) {
	var rev int64
	err := tx.QueryRow(ctx, `
		UPDATE jobs.publication_hold_state
		SET revision = revision + 1, changed_at = now()
		WHERE singleton
		RETURNING revision`).Scan(&rev)
	return rev, err
}

func (s *Store) loadHeldJob(ctx context.Context, id int64) (heldJob, bool, error) {
	var job heldJob
	err := s.pool.QueryRow(ctx, `
		SELECT title, COALESCE(department, ''), COALESCE(team, ''),
		       domains, subdomains, tech_unsure, description
		FROM jobs.jobs WHERE id = $1`, id).Scan(
		&job.Title, &job.Department, &job.Team,
		&job.Labels.Domains, &job.Labels.Subdomains, &job.Labels.Unsure, &job.Evidence)
	if errors.Is(err, pgx.ErrNoRows) {
		return heldJob{}, false, nil
	}
	if err != nil {
		return heldJob{}, false, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT source_job_id FROM jobs.job_sources WHERE job_id = $1 ORDER BY source_job_id`, id)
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

func validateManifest(m HoldManifest, applying bool) error {
	if !holdBatchID.MatchString(m.BatchID) {
		return errors.New("invalid batch id")
	}
	if len(m.Jobs) == 0 || len(m.Jobs) > MaxPublicationHoldBatch {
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
		if job.Action != "hold" {
			return fmt.Errorf("job %d action must be hold", job.JobID)
		}
		if len(job.Reason) == 0 || len(job.Reason) > 500 {
			return fmt.Errorf("job %d needs a reason of at most 500 characters", job.JobID)
		}
		if applying && job.Relabel && job.After == nil {
			return fmt.Errorf("job %d relabel requires reviewed after labels", job.JobID)
		}
	}
	return nil
}
