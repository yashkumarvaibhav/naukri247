package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

type sourceScope struct {
	key        string
	decision   string
	domains    []string
	subdomains []string
	unsure     bool
	evidence   []byte
	countries  []string
	remote     string
	unknown    bool
	workMode   string
	geo        bool
}

type canonicalScope struct {
	domains    []string
	subdomains []string
	unsure     bool
	evidence   []byte
	countries  []string
	remote     string
	unknown    bool
	workMode   string
	replaceGeo bool
}

// applyScopeUpdates records each source decision, then rebuilds the canonical
// labels from every live source. One source cannot erase another source's keep,
// and an identical decision does not bump the publication revision.
func (s *Store) applyScopeUpdates(ctx context.Context, tx pgx.Tx, in ApplyInput) error {
	if len(in.ScopeUpdates) == 0 {
		return nil
	}
	// Even an unchanged decision participates in reconciliation. Resolve all
	// identities after moves and attachments, retaining the first input order.
	ids := make([]string, 0, len(in.ScopeUpdates))
	if err := sendGroups(ctx, tx, in.ScopeUpdates, func(b *pgx.Batch, u ScopeUpdate) {
		if u.SourceJobID != "" {
			ids = append(ids, u.SourceJobID)
			queueSourceScope(b, in.BoardID, u)
		}
	}); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT s.job_id FROM unnest($2::text[]) WITH ORDINALITY AS u(id,n)
JOIN jobs.job_sources s ON s.board_id=$1 AND s.source_job_id=u.id
GROUP BY s.job_id ORDER BY min(u.n)`, in.BoardID, ids)
	if err != nil {
		return err
	}
	jobs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil || len(jobs) == 0 {
		return err
	}
	links, current, err := remainingScopes(ctx, tx, jobs)
	if err != nil {
		return err
	}
	changed := false
	if err := sendGroups(ctx, tx, jobs, func(b *pgx.Batch, id int64) {
		if queueScopeChange(b, id, links[id], current[id]) {
			changed = true
		}
	}); err != nil || !changed {
		return err
	}
	_, err = bumpHoldRevision(ctx, tx)
	return err
}

func queueScopeChange(b *pgx.Batch, id int64, links []sourceScope, current canonicalScope) bool {
	desired, write := chooseCanonical(links, current)
	if !write || sameCanonical(current, desired) {
		return false
	}
	queueCanonical(b, id, desired)
	return true
}

func queueSourceScope(b *pgx.Batch, boardID int64, u ScopeUpdate) {
	decision := "keep"
	if len(u.Domains) == 0 {
		decision = "drop"
	}
	evidence := u.RoleEvidence
	if len(evidence) == 0 {
		evidence = []byte(`{}`)
	}

	b.Queue(`
		UPDATE jobs.job_sources
		SET scope_decision = $3,
		    scope_domains = $4,
		    scope_subdomains = $5,
		    scope_unsure = $6,
		    scope_evidence = $7::jsonb,
		    scope_country_codes = $8,
		    scope_remote_scope = $9,
		    scope_location_unknown = $10,
		    scope_work_mode = $11,
		    scope_geo = $12
		WHERE board_id = $1 AND source_job_id = $2
		  AND (
		    scope_decision IS DISTINCT FROM $3 OR scope_domains IS DISTINCT FROM $4
		    OR scope_subdomains IS DISTINCT FROM $5 OR scope_unsure IS DISTINCT FROM $6
		    OR scope_evidence IS DISTINCT FROM $7::jsonb OR scope_country_codes IS DISTINCT FROM $8
		    OR scope_remote_scope IS DISTINCT FROM $9 OR scope_location_unknown IS DISTINCT FROM $10
		    OR scope_work_mode IS DISTINCT FROM $11 OR scope_geo IS DISTINCT FROM $12
		  )`,
		boardID, u.SourceJobID, decision, textSlice(u.Domains), textSlice(u.Subdomains), u.Unsure, string(evidence),
		textSlice(u.CountryCodes), u.RemoteScope, u.LocationUnknown, u.WorkMode, u.ReplaceGeography)
}

func reconcileJob(ctx context.Context, tx pgx.Tx, jobID int64) (bool, error) {
	rows, err := tx.Query(ctx, `
		SELECT board_id, source_job_id, COALESCE(scope_decision, ''),
		       scope_domains, scope_subdomains, scope_unsure, scope_evidence,
		       scope_country_codes, scope_remote_scope, scope_location_unknown,
		       scope_work_mode, scope_geo
		FROM jobs.job_sources
		WHERE job_id = $1`, jobID)
	if err != nil {
		return false, err
	}
	var sources []sourceScope
	for rows.Next() {
		var boardID int64
		var s sourceScope
		if err := rows.Scan(&boardID, &s.key, &s.decision, &s.domains, &s.subdomains, &s.unsure, &s.evidence,
			&s.countries, &s.remote, &s.unknown, &s.workMode, &s.geo); err != nil {
			rows.Close()
			return false, err
		}
		s.key = fmt.Sprintf("%020d:%s", boardID, s.key)
		sources = append(sources, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	if len(sources) == 0 {
		return false, nil
	}
	var current canonicalScope
	var evidence []byte
	if err := tx.QueryRow(ctx, `
		SELECT domains, subdomains, tech_unsure, country_codes, remote_scope,
		       location_unknown, work_mode, details -> 'role_evidence'
		FROM jobs.jobs WHERE id = $1`, jobID).Scan(
		&current.domains, &current.subdomains, &current.unsure, &current.countries,
		&current.remote, &current.unknown, &current.workMode, &evidence); err != nil {
		return false, err
	}
	current.evidence = evidence
	desired, write := chooseCanonical(sources, current)
	if !write || sameCanonical(current, desired) {
		return false, nil
	}
	if err := writeCanonical(ctx, tx, jobID, desired); err != nil {
		return false, err
	}
	return true, nil
}

func chooseCanonical(sources []sourceScope, current canonicalScope) (canonicalScope, bool) {
	var explicit, legacy []sourceScope
	for _, s := range sources {
		if !sourceEligible(s) {
			continue
		}
		if s.decision == "" {
			legacy = append(legacy, s)
			continue
		}
		explicit = append(explicit, s)
	}
	pool := explicit
	if len(pool) == 0 {
		pool = legacy
	}
	if len(pool) == 0 {
		rejected := append([]sourceScope(nil), sources...)
		slices.SortFunc(rejected, func(a, b sourceScope) int { return strings.Compare(a.key, b.key) })
		s := rejected[0]
		return canonicalScope{
			domains: textSlice(s.domains), subdomains: textSlice(s.subdomains), unsure: s.unsure,
			evidence: s.evidence, countries: textSlice(s.countries), remote: s.remote,
			unknown: s.unknown, workMode: s.workMode, replaceGeo: s.geo,
		}, true
	}
	if pool[0].decision == "" && len(explicit) == 0 {
		return current, false
	}
	slices.SortFunc(pool, func(a, b sourceScope) int {
		if ra, rb := evidenceRank(a.evidence), evidenceRank(b.evidence); ra != rb {
			return rb - ra
		}
		return strings.Compare(a.key, b.key)
	})
	s := pool[0]
	return canonicalScope{
		domains: textSlice(s.domains), subdomains: textSlice(s.subdomains), unsure: s.unsure,
		evidence: s.evidence, countries: textSlice(s.countries), remote: s.remote,
		unknown: s.unknown, workMode: s.workMode, replaceGeo: s.geo,
	}, true
}

func sourceEligible(s sourceScope) bool {
	if s.decision == "drop" {
		return false
	}
	if s.decision == "" {
		return true
	}
	if s.geo && !indiaEligible(s) {
		return false
	}
	return true
}

func indiaEligible(s sourceScope) bool {
	if s.unknown || s.remote == "india" || s.remote == "apac" || s.remote == "worldwide" {
		return true
	}
	return slices.Contains(s.countries, "IN")
}

func evidenceRank(raw []byte) int {
	var doc struct {
		Strength string `json:"evidence_strength"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return 0
	}
	switch doc.Strength {
	case "strong":
		return 5
	case "corroborated":
		return 4
	case "supporting":
		return 3
	case "weak":
		return 2
	case "legacy":
		return 1
	default:
		return 0
	}
}

func sameCanonical(cur, next canonicalScope) bool {
	if !sameSet(cur.domains, next.domains) || !sameSet(cur.subdomains, next.subdomains) || cur.unsure != next.unsure {
		return false
	}
	if next.replaceGeo && (!sameSet(cur.countries, next.countries) || cur.remote != next.remote || cur.unknown != next.unknown || cur.workMode != next.workMode) {
		return false
	}
	return jsonEqual(cur.evidence, next.evidence)
}

func jsonEqual(a, b []byte) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) == 0 || string(a) == "null" {
		a = []byte(`{}`)
	}
	if len(b) == 0 || string(b) == "null" {
		b = []byte(`{}`)
	}
	var left, right any
	if json.Unmarshal(a, &left) != nil || json.Unmarshal(b, &right) != nil {
		return string(a) == string(b)
	}
	lb, lerr := json.Marshal(left)
	rb, rerr := json.Marshal(right)
	return lerr == nil && rerr == nil && string(lb) == string(rb)
}

func writeCanonical(ctx context.Context, tx pgx.Tx, jobID int64, next canonicalScope) error {
	var writes pgx.Batch
	queueCanonical(&writes, jobID, next)
	return tx.SendBatch(ctx, &writes).Close()
}

func queueCanonical(writes *pgx.Batch, jobID int64, next canonicalScope) {
	evidence := next.evidence
	if len(evidence) == 0 {
		evidence = []byte(`{}`)
	}
	writes.Queue(`
		UPDATE jobs.jobs
		SET domains = $2,
		    subdomains = $3,
		    tech_unsure = $4,
		    country_codes = CASE WHEN $5 THEN $6::text[] ELSE country_codes END,
		    remote_scope = CASE WHEN $5 THEN $7 ELSE remote_scope END,
		    location_unknown = CASE WHEN $5 THEN $8 ELSE location_unknown END,
		    work_mode = CASE WHEN $5 AND $9 <> '' THEN $9 ELSE work_mode END,
		    details = COALESCE(details, '{}'::jsonb) || jsonb_build_object('role_evidence', $10::jsonb),
		    updated_at = now()
		WHERE id = $1`,
		jobID, textSlice(next.domains), textSlice(next.subdomains), next.unsure, next.replaceGeo,
		textSlice(next.countries), next.remote, next.unknown, next.workMode, string(evidence))
	writes.Queue(`UPDATE jobs.job_search SET subdomains = $2 WHERE job_id = $1`, jobID, textSlice(next.subdomains))
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	left, right := append([]string(nil), a...), append([]string(nil), b...)
	slices.Sort(left)
	slices.Sort(right)
	return slices.Equal(left, right)
}

func scopeEvidence(details []byte) []byte {
	if len(details) == 0 {
		return []byte(`{}`)
	}
	var doc map[string]json.RawMessage
	if json.Unmarshal(details, &doc) != nil {
		return []byte(`{}`)
	}
	raw := doc["role_evidence"]
	if len(raw) == 0 || string(raw) == "null" {
		return []byte(`{}`)
	}
	return raw
}
