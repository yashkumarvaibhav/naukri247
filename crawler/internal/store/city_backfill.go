package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

// BackfillCities reads only the published archive. Commit at most 100 jobs
// per writer lock, rechecking eligibility inside each transaction.
func (s *Store) BackfillCities(ctx context.Context, apply bool) (map[string]int, error) {
	counts := map[string]int{}
	var last int64
	for {
		before := last
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if apply {
				if err := lockJobWrites(ctx, tx); err != nil {
					return err
				}
			}
			rows, err := tx.Query(ctx, `
 SELECT j.id,j.title,j.description,j.country_codes,j.location_unknown,
        (SELECT count(*)=1 AND bool_and(b.platform='careerpage')
         FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id WHERE s.job_id=j.id),
        ARRAY(SELECT raw_location FROM jobs.job_sources WHERE job_id=j.id AND raw_location<>'')
 FROM jobs.jobs j JOIN jobs.published_jobs p USING(id)
 WHERE j.id>$1 AND cardinality(j.locations)=0 AND j.remote_scope='' AND j.work_mode<>'remote'
 AND NOT EXISTS(SELECT FROM jobs.job_sources s WHERE s.job_id=j.id AND cardinality(s.source_locations)>0)
 ORDER BY j.id LIMIT 100`, last)
			if err != nil {
				return err
			}
			defer rows.Close()
			type fill struct {
				id     int64
				names  []string
				origin string
			}
			var changes []fill
			for rows.Next() {
				var p Posting
				var body []byte
				var raw []string
				if err := rows.Scan(&last, &p.Title, &body, &p.CountryCodes, &p.LocationUnknown, &p.careerPage, &raw); err != nil {
					return err
				}
				names, reason := displayLocations(p, body)
				// A prior reader may have saved a city that newer aliases
				// now recognize. Wait for real source fields to confirm it.
				if len(names) > 0 {
					for _, label := range raw {
						place := filter.Decide([]filter.Loc{{Text: label}}, true)
						if len(place.Cities) > 0 || place.RemoteScope != "" || !place.Keep {
							names, reason = nil, "source_pending"
							break
						}
					}
				}
				counts[reason]++
				if apply && len(names) > 0 {
					changes = append(changes, fill{last, names, reason})
				}
			}
			if err := rows.Err(); err != nil {
				return err
			}
			cache := map[string]int16{}
			var batch pgx.Batch
			for _, c := range changes {
				ids, err := cityIDs(ctx, tx, c.names, cache)
				if err != nil {
					return err
				}
				batch.Queue(`WITH changed AS (
 UPDATE jobs.jobs SET locations=$2,details=jsonb_set(details,'{city_source}',to_jsonb($3::text)),updated_at=now()
 WHERE id=$1 AND cardinality(locations)=0 RETURNING id)
 UPDATE jobs.job_search SET city_ids=$4 WHERE job_id IN (SELECT id FROM changed)`, c.id, c.names, c.origin, ids)
			}
			if batch.Len() == 0 {
				return nil
			}
			return tx.SendBatch(ctx, &batch).Close()
		})
		if err != nil {
			return nil, err
		}
		if last == before {
			return counts, nil
		}
	}
}
