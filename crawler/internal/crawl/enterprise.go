package crawl

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func enterpriseBoard(b seed.Board) bool {
	return enterprise.Supports(b.Platform)
}

// A domain can have multiple sites and a late retry within the same run.
type detailBudget struct {
	mu      sync.Mutex
	used    map[string]int
	retries map[string]int
}

func (d *detailBudget) take(b seed.Board) bool { return d.takeDetail(b, false) }
func (d *detailBudget) takeDetail(b seed.Board, retry bool) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.used == nil {
		d.used = map[string]int{}
	}
	key := strings.ToLower(b.Domain)
	if d.used[key] >= 300 {
		return false
	}
	if retry {
		if d.retries == nil {
			d.retries = map[string]int{}
		}
		if d.retries[key] >= 30 {
			return false
		}
		d.retries[key]++
	}
	d.used[key]++
	return true
}

const recheckLimit = 40

type recheckBudget struct {
	mu   sync.Mutex
	used map[string]int
}

func (r *recheckBudget) take(b seed.Board) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.used == nil {
		r.used = map[string]int{}
	}
	key := b.Platform + ":" + strings.ToLower(b.Domain)
	if r.used[key] >= recheckLimit {
		return false
	}
	r.used[key]++
	return true
}

type waitingStore interface {
	DetailWaiting(context.Context, int64) ([]string, error)
}

// Stable sort keeps publisher order within the current day's arrivals,
// while keeping waiting IDs ahead of arrivals only within their title group.
func waitingFirst(posts []platform.Posting, waiting []string) {
	order := make(map[string]int, len(waiting))
	for i, id := range waiting {
		order[id] = i - len(waiting)
	}
	sort.SliceStable(posts, func(i, j int) bool {
		if posts[i].SitemapPriority != posts[j].SitemapPriority {
			return posts[i].SitemapPriority < posts[j].SitemapPriority
		}
		a, b := order[posts[i].SourceJobID], order[posts[j].SourceJobID]
		if a != b {
			return a < b
		}
		return posts[i].SitemapPosition < posts[j].SitemapPosition
	})
}

// Preserve unseen IDs in place when the current list has holes.
func retainWaiting(previous, current []string, seen map[string]struct{}) []string {
	pending := make(map[string]bool, len(current))
	for _, id := range current {
		pending[id] = true
	}
	out := []string{}
	for _, id := range previous {
		if _, present := seen[id]; !present || pending[id] {
			out = append(out, id)
		}
		delete(pending, id)
	}
	for _, id := range current {
		if pending[id] {
			out = append(out, id)
		}
	}
	return out
}

// A company may publish on multiple sites in the same pass. Group by the
// actual shared budgets. Each participant signals when it has no more
// ordinary details, before it spends a slot on a stale location rejection.
func detailGroups(boards []seed.Board) []*sync.WaitGroup {
	groups := make([]*sync.WaitGroup, len(boards))
	byBudget := map[string][]int{}
	for i, b := range boards {
		domain := strings.ToLower(b.Domain)
		var key string
		switch {
		case enterpriseBoard(b):
			key = "enterprise:" + domain
		case b.Platform == platform.CareerPage && usesListSignatures(b):
			key = "careerpage:" + domain
		default:
			continue
		}
		byBudget[key] = append(byBudget[key], i)
	}
	for _, indexes := range byBudget {
		if len(indexes) < 2 {
			continue
		}
		group := new(sync.WaitGroup)
		group.Add(len(indexes))
		for _, i := range indexes {
			groups[i] = group
		}
	}
	return groups
}
