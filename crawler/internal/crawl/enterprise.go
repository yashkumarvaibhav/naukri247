package crawl

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func enterpriseBoard(b seed.Board) bool {
	return b.Platform == platform.Oracle || b.Platform == platform.SuccessFactors
}

// A domain can have multiple sites and a late retry within the same run.
type detailBudget struct {
	mu   sync.Mutex
	used map[string]int
}

func (d *detailBudget) take(b seed.Board) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.used == nil {
		d.used = map[string]int{}
	}
	key := strings.ToLower(b.Domain)
	if d.used[key] >= 300 {
		return false
	}
	d.used[key]++
	return true
}

type waitingStore interface {
	DetailWaiting(context.Context, int64) ([]string, error)
}

// Stable sort keeps publisher order within the current day's arrivals.
func waitingFirst(posts []platform.Posting, waiting []string) {
	if len(waiting) == 0 {
		return
	}
	order := make(map[string]int, len(waiting))
	for i, id := range waiting {
		order[id] = i - len(waiting)
	}
	sort.SliceStable(posts, func(i, j int) bool { return order[posts[i].SourceJobID] < order[posts[j].SourceJobID] })
}
