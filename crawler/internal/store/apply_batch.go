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
