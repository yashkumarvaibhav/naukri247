package store

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Bound queued descriptions and argument lists. Keep individual statements:
// transition tables and row triggers see the same boundaries as serial writes.
const boardGroupSize = 128

type boardWrites struct {
	pgx.Batch
	count int
	known map[string]int16
}

func (w *boardWrites) flush(ctx context.Context, tx pgx.Tx) error {
	w.count = 0
	if w.Len() == 0 {
		return nil
	}
	err := tx.SendBatch(ctx, &w.Batch).Close()
	w.Batch = pgx.Batch{}
	return err
}

// Only populate the shared cache with names the serial update would have
// resolved. In particular an inferred city still goes through cityIDs.
func (w *boardWrites) rememberCities(ctx context.Context, tx pgx.Tx, cache map[string]int16, groups ...[]string) error {
	if w.known == nil {
		w.known = map[string]int16{}
		rows, err := tx.Query(ctx, "SELECT name,id FROM jobs.cities")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			var id int16
			if err := rows.Scan(&name, &id); err != nil {
				return err
			}
			w.known[name] = id
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	for _, names := range groups {
		for _, name := range names {
			if id, ok := w.known[name]; ok {
				cache[name] = id
			}
		}
	}
	return nil
}

type jobFields struct {
	locations, codes, domains, subs []string
	unsure, unknown                 bool
	remote, origin                  string
}

const jobFieldsSQL = `j.locations,j.country_codes,j.domains,j.subdomains,j.tech_unsure,j.remote_scope,j.location_unknown,coalesce(j.details->>'city_source','')`

// A pending job has no ID yet. Drain before a possible same-board match,
// so findDup uses real IDs and can read the newly stored description.
type pendingJob struct {
	key    identity
	p      Posting
	id     int64
	sum    []byte
	locs   []string
	skills []int32
}

type newJobs []*pendingJob

func (jobs newJobs) mayMatch(board int64, p Posting) bool {
	a := identify(board, 0, p)
	for _, j := range jobs {
		b := j.key
		if a.title == b.title && (a.strong(b) || p.HasPlain && len(p.Plain) >= 120 && (a.req == "" || b.req == "" || a.req == b.req)) {
			return true
		}
	}
	return false
}

// The second batch uses IDs returned in input order by the first. No
// synthetic IDs or sequence reservations enter the duplicate catalog.
func (s *Store) insertJobs(ctx context.Context, tx pgx.Tx, in ApplyInput, c *catalog, cities cityWrites, jobs newJobs) error {
	if len(jobs) == 0 {
		return nil
	}
	var inserts, links pgx.Batch
	for _, j := range jobs {
		s.insertJob(&inserts, in.CompanyID, j, cities)
	}
	if err := tx.SendBatch(ctx, &inserts).Close(); err != nil {
		return err
	}
	groups := make([][]string, len(jobs))
	for i, j := range jobs {
		groups[i] = j.locs
	}
	if err := primeCities(ctx, tx, cities.ids, groups); err != nil {
		return err
	}
	for _, j := range jobs {
		queueSource(&links, in.BoardID, j.id, j.p, j.sum)
		queueSkills(&links, j.id, j.skills)
		if err := queueSearch(ctx, tx, &links, j.id, j.p, j.locs, j.skills, cities.ids); err != nil {
			return err
		}
		if move, ok := c.moved[j.p.SourceJobID]; ok {
			links.Queue("UPDATE jobs.jobs SET first_seen_at=$2 WHERE id=$1", j.id, move.first)
		}
	}
	if err := tx.SendBatch(ctx, &links).Close(); err != nil {
		return err
	}
	for _, j := range jobs {
		c.add(identify(in.BoardID, j.id, j.p))
	}
	return nil
}

// Fingerprints cannot be added by this observation until expiration.
func blockedSources(ctx context.Context, tx pgx.Tx, in ApplyInput, existing map[string]existingSource, first map[string]int) (map[string]bool, error) {
	var ids, reqs []string
	var hashes [][]byte
	for id, i := range first {
		if _, ok := existing[id]; ok || id == "" {
			continue
		}
		p := in.Postings[i]
		ids = append(ids, id)
		reqs = append(reqs, p.RequisitionID)
		hashes = append(hashes, applyHash(p.ApplyNorm))
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `
SELECT p.id FROM unnest($3::text[],$4::text[],$5::bytea[]) p(id,req,hash)
WHERE EXISTS (SELECT FROM jobs.expired_jobs e
 WHERE e.company_name=$1 AND e.expired_at>now()-interval '90 days'
 AND ((e.platform=$2 AND e.source_job_id=p.id)
   OR (p.req<>'' AND e.requisition_id=p.req)
   OR (p.hash IS NOT NULL AND e.apply_url_hash=p.hash)))`, in.Company, in.Platform, ids, reqs, hashes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	blocked := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		blocked[id] = true
	}
	return blocked, rows.Err()
}

// Keep explicit lock order and one transition table per mutation, even for
// deletes whose AFTER triggers can still consult a sibling on the same job.
func sendGroups[T any](ctx context.Context, tx pgx.Tx, items []T, queue func(*pgx.Batch, T)) error {
	for group := range slices.Chunk(items, boardGroupSize) {
		var b pgx.Batch
		for _, item := range group {
			queue(&b, item)
		}
		if b.Len() != 0 {
			if err := tx.SendBatch(ctx, &b).Close(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Read remaining links and the current scope together after all departures.
// An absent key means the canonical row now needs a snapshot and deletion.
func remainingScopes(ctx context.Context, tx pgx.Tx, ids []int64) (map[int64][]sourceScope, map[int64]canonicalScope, error) {
	rows, err := tx.Query(ctx, `SELECT s.job_id,s.board_id,s.source_job_id,coalesce(s.scope_decision,''),
 s.scope_domains,s.scope_subdomains,s.scope_unsure,s.scope_evidence,
 s.scope_country_codes,s.scope_remote_scope,s.scope_location_unknown,s.scope_work_mode,s.scope_geo,
 j.domains,j.subdomains,j.tech_unsure,j.country_codes,j.remote_scope,j.location_unknown,j.work_mode,j.details->'role_evidence'
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id WHERE s.job_id=ANY($1)`, ids)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	links := map[int64][]sourceScope{}
	current := map[int64]canonicalScope{}
	for rows.Next() {
		var id, board int64
		var s sourceScope
		var c canonicalScope
		if err := rows.Scan(&id, &board, &s.key, &s.decision, &s.domains, &s.subdomains, &s.unsure, &s.evidence, &s.countries, &s.remote, &s.unknown, &s.workMode, &s.geo,
			&c.domains, &c.subdomains, &c.unsure, &c.countries, &c.remote, &c.unknown, &c.workMode, &c.evidence); err != nil {
			return nil, nil, err
		}
		s.key = fmt.Sprintf("%020d:%s", board, s.key)
		links[id] = append(links[id], s)
		current[id] = c
	}
	return links, current, rows.Err()
}

// List-only city fills happen after repairs and may see a different canonical
// row from the board snapshot. Take all requested locks in ascending order.
func listCityFields(ctx context.Context, tx pgx.Tx, in ApplyInput, existing map[string]existingSource) (map[int64]jobFields, error) {
	var ids []int64
	for id, names := range in.ListCities {
		if ex, ok := existing[id]; ok && len(ex.SourceLocations) == 0 && len(names) > 0 {
			ids = append(ids, ex.JobID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT id,locations,coalesce(details->>'city_source','') FROM jobs.jobs
WHERE id=ANY($1) ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]jobFields{}
	for rows.Next() {
		var id int64
		var fields jobFields
		if err := rows.Scan(&id, &fields.locations, &fields.origin); err != nil {
			return nil, err
		}
		out[id] = fields
	}
	return out, rows.Err()
}

// Keep dictionary identity allocation in first-use order, including the
// sequence advances on conflicts. A second statement sees conflicting rows.
func primeCities(ctx context.Context, tx pgx.Tx, cache map[string]int16, groups [][]string) error {
	var names []string
	seen := map[string]bool{}
	for _, group := range groups {
		for _, raw := range group {
			name := strings.TrimSpace(raw)
			if _, ok := cache[name]; !ok && name != "" && !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	if len(names) < 2 {
		return nil
	}
	if err := sendGroups(ctx, tx, names, func(b *pgx.Batch, name string) {
		b.Queue("INSERT INTO jobs.cities (name) VALUES ($1) ON CONFLICT (name) DO NOTHING", name)
	}); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, "SELECT name,id FROM jobs.cities WHERE name=ANY($1)", names)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var id int16
		if err := rows.Scan(&name, &id); err != nil {
			return err
		}
		cache[name] = id
	}
	return rows.Err()
}
