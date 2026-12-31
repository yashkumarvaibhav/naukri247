package store

import (
	"context"
	"slices"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// PreviewCountries counts candidate jobs only. Flattened list text does
// not retain enough field boundaries for a safe write or admission decision.
func (s *Store) PreviewCountries(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `
 SELECT j.id,b.platform,j.country_codes,s.scope_country_codes,s.source_locations,coalesce(s.raw_location,'')
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
 JOIN jobs.boards b ON b.id=s.board_id
 WHERE NOT ('IN'=ANY(j.country_codes)) OR b.platform='successfactors'
 OR NOT (s.scope_country_codes <@ j.country_codes)
 ORDER BY j.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	var last int64
	seen := map[string]bool{}
	for rows.Next() {
		var id int64
		var board, raw string
		var codes, source, cities []string
		if err := rows.Scan(&id, &board, &codes, &source, &cities, &raw); err != nil {
			return nil, err
		}
		if id != last {
			clear(seen)
			last = id
		}
		count := func(reason string) {
			if !seen[reason] {
				counts[reason]++
				seen[reason] = true
			}
		}
		if board == platform.SuccessFactors && slices.Contains(codes, "IN") && slices.ContainsFunc(codes, filter.IndiaRegionCode) {
			count("possible_state")
		}
		for _, code := range source {
			if !slices.Contains(codes, code) {
				count("missing_source_country")
			}
		}
		if slices.Contains(codes, "IN") {
			continue
		}
		if slices.ContainsFunc(cities, filter.HasIndiaCity) || slices.Contains(source, "IN") {
			count("missing_india")
			continue
		}
		for _, label := range strings.Split(raw, " | ") {
			loc := filter.Loc{Text: label}
			if board == platform.Workable || board == platform.Breezy {
				if fields := strings.Fields(label); len(fields) > 0 && fields[len(fields)-1] == "IN" {
					loc.Country = "IN"
				}
			}
			if slices.Contains(filter.Decide([]filter.Loc{loc}, false).CountryCodes, "IN") {
				count("missing_india")
				break
			}
		}
	}
	return counts, rows.Err()
}
