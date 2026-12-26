package store

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type classificationCounts struct {
	domains, subdomains, causes map[string]int
	jobs                        int
}

func newClassificationCounts() classificationCounts {
	return classificationCounts{domains: map[string]int{}, subdomains: map[string]int{}, causes: map[string]int{}}
}

func (c *classificationCounts) add(domains, subdomains []string, cause string) {
	c.jobs++
	countLabels(c.domains, domains)
	countLabels(c.subdomains, subdomains)
	c.causes[cause]++
}

func countLabels(counts map[string]int, labels []string) {
	if len(labels) == 0 {
		counts["(none)"]++
		return
	}
	for _, label := range labels {
		counts[label]++
	}
}

type ReclassPreview struct {
	before, after      classificationCounts
	Dropped, Relabeled int
	changes            []HoldJob
	locationChanges    map[int64]bool
}

func (p ReclassPreview) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "reclassify dry_run=true jobs_before=%d jobs_after=%d would_drop=%d would_relabel=%d\n",
		p.before.jobs, p.after.jobs, p.Dropped, p.Relabeled)
	writeComparison(&b, "domain", p.before.domains, p.after.domains)
	writeComparison(&b, "subdomain", p.before.subdomains, p.after.subdomains)
	writeComparison(&b, "cause", p.before.causes, p.after.causes)
	locationChanges := 0
	for _, job := range p.changes {
		if job.Action == "relabel" {
			changed := p.locationChanges[job.JobID]
			fmt.Fprintf(&b, "relabel job_id=%d location_would_change=%t\n", job.JobID, changed)
			if changed {
				locationChanges++
			}
		}
	}
	fmt.Fprintf(&b, "relabel_location_changes=%d\n", locationChanges)
	return b.String()
}

func writeComparison(b *strings.Builder, kind string, before, after map[string]int) {
	keys := make([]string, 0, len(before)+len(after))
	for label := range before {
		keys = append(keys, label)
	}
	for label := range after {
		if _, exists := before[label]; !exists {
			keys = append(keys, label)
		}
	}
	slices.Sort(keys)
	for _, label := range keys {
		fmt.Fprintf(b, "%s=%s before=%d after=%d\n", kind, label, before[label], after[label])
	}
}

// Manifests returns the plan input, split at the existing review batch limit.
func (p ReclassPreview) Manifests(started time.Time) []HoldManifest {
	prefix := started.UTC().Format("relevance-20060102T150405.000000000Z")
	var manifests []HoldManifest
	for start := 0; start < len(p.changes); start += MaxPublicationHoldBatch {
		end := min(start+MaxPublicationHoldBatch, len(p.changes))
		manifests = append(manifests, HoldManifest{
			BatchID: fmt.Sprintf("%s-%03d", prefix, len(manifests)+1),
			Jobs:    p.changes[start:end],
		})
	}
	if len(manifests) == 0 {
		manifests = append(manifests, HoldManifest{BatchID: prefix, Jobs: []HoldJob{}})
	}
	return manifests
}

type previewDecision struct {
	Decision   string   `json:"decision"`
	Reason     string   `json:"reason"`
	Domains    []string `json:"domains"`
	Subdomains []string `json:"subdomains"`
}

func previewLabels(keep, unsure bool, reason string, domains, subs []string) previewDecision {
	state := "keep"
	if !keep {
		state = "drop"
	} else if unsure {
		state = "unsure"
	}
	return previewDecision{state, reason, domains, subs}
}

// PublicationPreview streams every stored job, including unchanged and
// unpublished rows. Publication status is independent of the CR-6 decision.
func (s *Store) PublicationPreview(ctx context.Context, out io.Writer) error {
	_, err := s.previewReclassify(ctx, json.NewEncoder(out))
	return err
}

// PreviewReclassify reads the published catalog and employer cohorts from
// one snapshot. Plan files are produced by the command, outside the store.
func (s *Store) PreviewReclassify(ctx context.Context) (ReclassPreview, error) {
	return s.previewReclassify(ctx, nil)
}

func (s *Store) previewReclassify(ctx context.Context, export *json.Encoder) (ReclassPreview, error) {
	var p ReclassPreview
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return p, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	cohorts, err := readEmployerBoilerplate(ctx, tx, 0, 0, nil)
	if err != nil {
		return p, err
	}
	rows, err := tx.Query(ctx, `
		SELECT j.id, j.company_id, j.title, COALESCE(j.department, ''), COALESCE(j.team, ''),
		       j.domains, j.subdomains, j.tech_unsure, j.description,
		       j.locations, j.country_codes, j.remote_scope, j.location_unknown, j.work_mode, j.job_type,
		       COALESCE(NULLIF(j.details->'role_evidence'->>'reason', ''), 'legacy'), published.id IS NOT NULL
		FROM jobs.jobs AS j
		LEFT JOIN jobs.published_jobs AS published USING (id)
		WHERE $1 OR published.id IS NOT NULL
		ORDER BY j.id`, export != nil)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	p.before, p.after = newClassificationCounts(), newClassificationCounts()
	p.locationChanges = map[int64]bool{}
	for rows.Next() {
		var id, companyID int64
		var published bool
		var title, department, team, cause string
		var locations []string
		var labels HoldLabels
		var body []byte
		if err := rows.Scan(&id, &companyID, &title, &department, &team, &labels.Domains, &labels.Subdomains,
			&labels.Unsure, &body, &locations, &labels.CountryCodes, &labels.RemoteScope, &labels.LocationUnknown,
			&labels.WorkMode, &labels.JobType, &cause, &published); err != nil {
			return p, err
		}
		d := classifyStored(title, department, team, locations, labels, body, cohorts[companyID])
		if export != nil {
			row := struct {
				ID        int64           `json:"id"`
				Title     string          `json:"title"`
				Published bool            `json:"published"`
				Old       previewDecision `json:"old"`
				New       previewDecision `json:"new"`
			}{
				ID: id, Title: title, Published: published,
				Old: previewLabels(true, labels.Unsure, cause, labels.Domains, labels.Subdomains),
				New: previewLabels(d.Keep, d.Unsure, d.Reason, d.Domains, d.Subdomains),
			}
			if err := export.Encode(row); err != nil {
				return p, err
			}
			continue
		}
		p.before.add(labels.Domains, labels.Subdomains, cause)
		if !d.Keep {
			p.Dropped++
			p.after.causes["drop/"+d.Reason]++
			p.changes = append(p.changes, HoldJob{JobID: id, Action: "hold", Reason: d.Reason})
			continue
		}
		after := relabelLabels(labels, d)
		p.after.add(after.Domains, after.Subdomains, d.Reason)
		if !labelsEqual(labels, after) {
			p.Relabeled++
			p.locationChanges[id] = !sameHoldLocation(labels, after)
			p.changes = append(p.changes, HoldJob{JobID: id, Action: "relabel", Reason: d.Reason})
		}
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	return p, tx.Commit(ctx)
}

// readEmployerBoilerplate reads one company for a plan or all companies for
// the complete preview. Each canonical published job contributes once.
func readEmployerBoilerplate(ctx context.Context, q heldQuery, companyID, boardID int64, refreshedSourceIDs []string) (map[int64]jd.Boilerplate, error) {
	rows, err := q.Query(ctx, `
		SELECT j.company_id, j.description
		FROM jobs.published_jobs AS published
		JOIN jobs.jobs AS j USING (id)
		WHERE ($1::bigint = 0 OR j.company_id = $1) AND j.description IS NOT NULL
		AND ($2::bigint = 0 OR NOT EXISTS (
			SELECT 1 FROM jobs.job_sources AS s
			WHERE s.job_id = j.id AND s.board_id = $2 AND s.source_job_id = ANY($3::text[])
		))`, companyID, boardID, refreshedSourceIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cohorts := map[int64]jd.Boilerplate{}
	for rows.Next() {
		var id int64
		var body []byte
		if err := rows.Scan(&id, &body); err != nil {
			return nil, err
		}
		if cohorts[id] == nil {
			cohorts[id] = jd.Boilerplate{}
		}
		cohorts[id].Observe(gunzipText(body))
	}
	return cohorts, rows.Err()
}

// LoadEmployerBoilerplate indexes archived postings that do not have a
// refreshed description in this board pass. The caller observes new bodies.
func (s *Store) LoadEmployerBoilerplate(ctx context.Context, companyID, boardID int64, refreshedSourceIDs []string) (jd.Boilerplate, error) {
	cohorts, err := readEmployerBoilerplate(ctx, s.pool, companyID, boardID, refreshedSourceIDs)
	if err != nil {
		return nil, err
	}
	if cohort := cohorts[companyID]; cohort != nil {
		return cohort, nil
	}
	return jd.Boilerplate{}, nil
}

// Previous role evidence is provenance only. Legacy rows use the same inputs.
func classifyStored(title, department, team string, cities []string, labels HoldLabels, body []byte, boilerplate jd.Boilerplate) filter.Decision {
	text := gunzipText(body)
	place := filter.Place{WorkMode: labels.WorkMode, RemoteScope: labels.RemoteScope}
	noIndia := len(cities) == 0 && !slices.Contains(labels.CountryCodes, "IN")
	if noIndia && filter.ForeignWorksite(title) || filter.ConfirmedWorksite(place, title, text) {
		return filter.Decision{Reason: "foreign_worksite", DropReason: "foreign_worksite", EvidenceStrength: "strong"}
	}
	return filter.ClassifyWithBoilerplate(title, platform.JoinFields(department, team), text, boilerplate)
}
