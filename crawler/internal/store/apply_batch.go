package store

import (
	"context"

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
		s.queueJob(&inserts, in.CompanyID, j, cities)
	}
	if err := tx.SendBatch(ctx, &inserts).Close(); err != nil {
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
