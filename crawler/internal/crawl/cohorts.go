package crawl

import (
	"hash/fnv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/eightfold"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func selectScheduledCohorts(boards []seed.Board, started time.Time) []seed.Board {
	slot := uint32(started.UTC().Hour() / 8) // #nosec G115 -- bounded to 0, 1, or 2.
	selected := make([]seed.Board, 0, len(boards))
	for _, b := range boards {
		switch {
		case (b.Platform == platform.Workday || enterpriseBoard(b)) && workdayCohort(b) != slot:
			continue
		case b.Platform == platform.Eightfold && eightfoldCohort(b) != slot:
			continue
		}
		selected = append(selected, b)
	}
	return selected
}

func eightfoldCohort(b seed.Board) uint32 {
	if slot, ok := eightfold.SitemapSlot(b.Token); ok {
		return slot
	}
	company := b.Domain
	if company == "" {
		company = b.Site
	}
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(strings.ToLower(company)))
	return uint32(hash.Sum64() % 3) // #nosec G115 -- bounded to 0, 1, or 2.
}

func workdayCohort(b seed.Board) uint32 {
	// Registry domains also group companies that have multiple Workday sites.
	company := b.Domain
	if company == "" {
		company = b.Tenant
	}
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(strings.ToLower(company)))
	return hash.Sum32() % 3
}
