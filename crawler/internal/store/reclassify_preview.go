package store

import (
	"context"
	"fmt"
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

// PreviewReclassify reads the published catalog and employer cohorts from
// one snapshot. Plan files are produced by the command, outside the store.
func (s *Store) PreviewReclassify(ctx context.Context) (ReclassPreview, error) {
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
		       CASE WHEN j.details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE j.locations END, j.country_codes, j.remote_scope, j.location_unknown, j.work_mode, j.job_type,
		       COALESCE(NULLIF(j.details->'role_evidence'->>'reason', ''), 'legacy')
		FROM jobs.published_jobs AS published
		JOIN jobs.jobs AS j USING (id)
		ORDER BY j.id`)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	p.before, p.after = newClassificationCounts(), newClassificationCounts()
	p.locationChanges = map[int64]bool{}
	for rows.Next() {
		var id, companyID int64
		var title, department, team, cause string
		var locations []string
		var labels HoldLabels
		var body []byte
		if err := rows.Scan(&id, &companyID, &title, &department, &team, &labels.Domains, &labels.Subdomains,
			&labels.Unsure, &body, &locations, &labels.CountryCodes, &labels.RemoteScope, &labels.LocationUnknown,
			&labels.WorkMode, &labels.JobType, &cause); err != nil {
			return p, err
		}
		d := classifyStored(title, department, team, locations, labels, body, cohorts[companyID])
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

const excludeRefreshed = `
		AND ($2::bigint = 0 OR NOT EXISTS (
			SELECT 1 FROM jobs.job_sources AS s
			WHERE s.job_id = j.id AND s.board_id = $2 AND s.source_job_id = ANY($3::text[])
		))`

const allEmployerDescriptions = `
		SELECT j.company_id, j.description
		FROM jobs.published_jobs AS published
		JOIN jobs.jobs AS j USING (id)
		WHERE ($1::bigint = 0 OR j.company_id = $1) AND j.description IS NOT NULL` + excludeRefreshed

// Bind the canonical ID inside the security barrier. LIMIT keeps this a
// parameterized lookup even when pgx reuses a generic plan. The job owns
// the company, even if the board has since changed hands.
const companyDescriptions = `
		SELECT j.company_id, j.description
		FROM jobs.jobs AS j
		CROSS JOIN LATERAL (
			SELECT id FROM jobs.published_jobs WHERE id = j.id LIMIT 1
		) AS published
		WHERE j.company_id = $1 AND j.description IS NOT NULL` + excludeRefreshed

// readEmployerBoilerplate reads one company for a plan or all companies for
// the complete preview. Each canonical published job contributes once.
func readEmployerBoilerplate(ctx context.Context, q heldQuery, companyID, boardID int64, refreshedSourceIDs []string) (map[int64]jd.Boilerplate, error) {
	sql := companyDescriptions
	if companyID == 0 {
		sql = allEmployerDescriptions
	}
	rows, err := q.Query(ctx, sql, companyID, boardID, refreshedSourceIDs)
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
