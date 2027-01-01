package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

// BackfillWide uses the same writer as a board refresh, under the normal lock.
func (s *Store) BackfillWide(ctx context.Context, apply bool) (map[string]int, error) {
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
			return refreshWide(ctx, tx, 0, &last, counts, apply)
		})
		if err != nil || last == before {
			return counts, err
		}
	}
}

// Read all employer labels for a canonical job together. Leave a real source
// city alone. Only reverse a city if we still own the whole city array.
func refreshWide(ctx context.Context, tx pgx.Tx, board int64, last *int64, counts map[string]int, apply bool) error {
	const projection = `SELECT j.id,j.work_mode,j.description,coalesce(j.place_line,''),coalesce(j.wide_city,''),j.locations,
 ARRAY(SELECT raw_location FROM jobs.job_sources WHERE job_id=j.id AND raw_location<>'' ORDER BY id)
 FROM jobs.jobs j WHERE (cardinality(j.locations)=0 OR j.wide_city IS NOT NULL OR j.place_line IS NOT NULL) AND `
	var rows pgx.Rows
	var err error
	if board == 0 {
		rows, err = tx.Query(ctx, projection+`j.id>$1 AND j.id IN(SELECT id FROM jobs.published_jobs) ORDER BY j.id LIMIT 100`, *last)
	} else {
		rows, err = tx.Query(ctx, projection+`j.id IN(SELECT job_id FROM jobs.job_sources WHERE board_id=$1)`, board)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	type change struct {
		id         int64
		line, city string
		replace    bool
	}
	var changes []change
	for rows.Next() {
		var mode, previous, owned string
		var raw, locations []string
		var body []byte
		if err := rows.Scan(last, &mode, &body, &previous, &owned, &locations, &raw); err != nil {
			return err
		}
		c := change{id: *last}
		if len(locations) == 0 || len(locations) == 1 && locations[0] == owned {
			c.line, c.city = filter.WidePlace(raw, gunzipText(body), mode)
			c.replace = c.city != owned || c.city != "" && len(locations) == 0
		}
		if c.replace || c.line != previous || owned != c.city {
			if c.replace {
				counts["city"]++
			} else {
				counts["line"]++
			}
			if apply {
				changes = append(changes, c)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cache := map[string]int16{}
	var batch pgx.Batch
	for _, c := range changes {
		if !c.replace {
			batch.Queue("UPDATE jobs.jobs SET place_line=nullif($2,''),wide_city=NULL WHERE id=$1", c.id, c.line)
			continue
		}
		names := []string{}
		if c.city != "" {
			names = append(names, c.city)
		}
		ids, err := cityIDs(ctx, tx, names, cache)
		if err != nil {
			return err
		}
		batch.Queue(`WITH changed AS (UPDATE jobs.jobs SET locations=$2,place_line=nullif($3,''),wide_city=nullif($4,''),
 details=CASE WHEN $4='' THEN details-'city_source' ELSE details || '{"city_source":"text"}'::jsonb END
 WHERE id=$1 RETURNING id) UPDATE jobs.job_search SET city_ids=$5 WHERE job_id IN(SELECT id FROM changed)`, c.id, names, c.line, c.city, ids)
	}
	if batch.Len() == 0 {
		return nil
	}
	return tx.SendBatch(ctx, &batch).Close()
}
