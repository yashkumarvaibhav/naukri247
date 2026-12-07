package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// PublishCoverageRoster replaces the public roster atomically from the complete
// configured seed list. Historical source records are independent of this roster.
func (s *Store) PublishCoverageRoster(ctx context.Context, seeds []seed.Board) error {
	if len(seeds) == 0 {
		return errors.New("coverage roster requires a seed list")
	}
	type board struct {
		Domain   string `json:"domain"`
		Company  string `json:"company"`
		Platform string `json:"platform"`
	}
	type identity struct {
		platform, token, tenant, site string
	}
	active := make([]board, 0, len(seeds))
	seen := make(map[identity]bool, len(seeds))
	for _, entry := range seeds {
		if entry.InactiveReason != "" {
			continue
		}
		key := identity{entry.Platform, entry.Token, entry.Tenant, entry.Site}
		if seen[key] {
			return errors.New("duplicate board in coverage roster")
		}
		seen[key] = true
		active = append(active, board{entry.Domain, entry.Company, entry.Platform})
	}
	data, err := json.Marshal(active)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO jobs.coverage_roster (boards, changed_at) VALUES ($1::jsonb, clock_timestamp())
		ON CONFLICT (singleton) DO UPDATE
		SET boards = EXCLUDED.boards, changed_at = clock_timestamp()
		WHERE jobs.coverage_roster.boards IS DISTINCT FROM EXCLUDED.boards`, data)
	return err
}
