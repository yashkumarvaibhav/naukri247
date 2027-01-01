package crawl

import (
	"context"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// touchBoard writes rules_version only on a complete list. Since an
// otherwise complete list may now defer details, persist an exception in
// the same transaction until a full list drains the first-read queue.
// Its value orders boards by last service, including across restarts.
const unfinishedPrefix = "workday-initial:"

type workdayShare struct {
	companyID, boardID int64
	history            sourceHistory
	err                error
	unfinished         bool
	last               int64
	slots              int
}

func workdayLimit() int {
	n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("WORKDAY_NEW_DETAILS_PER_CRAWL")))
	if err != nil || n < 0 || n > 10000 {
		return 500
	}
	return n
}

func (w *workdayShare) classify() {
	w.unfinished = w.history.rules == ""
	for key := range w.history.excluded {
		if v, ok := strings.CutPrefix(key, unfinishedPrefix); ok {
			w.unfinished = true
			w.last, _ = strconv.ParseInt(v, 10, 64)
		}
	}
}

// Load just the board metadata before sharing slots. KnownSources and
// waiting IDs are still read one board at a time by the serial worker.
func (w *workdayShare) load(ctx context.Context, a Applier, b seed.Board) error {
	if a == nil {
		return nil
	}
	var err error
	w.companyID, w.boardID, err = a.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, b.Tenant, b.Site, b.WD, b.IndiaBased)
	if err != nil {
		return err
	}
	_, w.history.rules, err = a.BoardETag(ctx, w.boardID)
	if err != nil {
		return err
	}
	keys, err := a.ListExclusions(ctx, w.boardID)
	if err != nil {
		return err
	}
	w.history.excluded = make(map[string]bool, len(keys))
	for _, key := range keys {
		w.history.excluded[key] = true
	}
	return nil
}

func workdayShares(ctx context.Context, a Applier, boards []seed.Board) map[seed.Board]*workdayShare {
	shares := map[seed.Board]*workdayShare{}
	type employer struct {
		sites []*workdayShare
		last  int64
	}
	groups := map[string]*employer{}
	var order []*employer
	for _, b := range boards {
		if b.Platform != platform.Workday || shares[b] != nil {
			continue
		}
		w := new(workdayShare)
		shares[b] = w
		w.err = w.load(ctx, a, b)
		w.classify()
		if w.err != nil || !w.unfinished {
			continue
		}
		key := strings.ToLower(b.Domain)
		if key == "" {
			key = b.Tenant
		}
		g := groups[key]
		if g == nil {
			g = new(employer)
			groups[key] = g
			order = append(order, g)
		}
		g.sites = append(g.sites, w)
		g.last = max(g.last, w.last)
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].last < order[j].last })
	limit := workdayLimit()
	for i, g := range order {
		sort.SliceStable(g.sites, func(i, j int) bool { return g.sites[i].last < g.sites[j].last })
		for j := i; j < limit; j += len(order) {
			g.sites[(j/len(order))%len(g.sites)].slots++
		}
	}
	return shares
}

// Both passes use the same worker and the same reservations. A failed
// attempt spends a page. No late pass can replenish its allocation.
func (w *workdayShare) take() bool {
	if !w.unfinished {
		return true
	}
	if w.slots == 0 {
		return false
	}
	w.slots--
	w.last = time.Now().UnixNano()
	return true
}
