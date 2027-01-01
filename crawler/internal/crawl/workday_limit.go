package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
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
	skip               string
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

func workdayEmployer(b seed.Board) string {
	if b.Domain != "" {
		return strings.ToLower(b.Domain)
	}
	return strings.ToLower(b.Tenant)
}

type intakeStore interface {
	LoadWorkdayIntake(context.Context) (string, error)
	SaveWorkdayIntake(context.Context, string, string) error
}

type intakeState struct {
	Holds  map[string]time.Time
	Pause  time.Time
	Streak []string
}

// Only the serial Workday worker mutates this state, across both passes.
type workdayIntake struct {
	intakeState
	db      intakeStore
	raw     string
	now     func() time.Time
	err     error
	stopped bool
}

func (i *workdayIntake) load(ctx context.Context, a Applier) {
	i.Holds = map[string]time.Time{}
	if a == nil {
		return
	}
	var ok bool
	i.db, ok = a.(intakeStore)
	if !ok {
		i.err = errors.New("missing Workday intake store")
		return
	}
	i.raw, i.err = i.db.LoadWorkdayIntake(ctx)
	if i.err != nil || i.raw == "" {
		return
	}
	var state intakeState
	if json.Unmarshal([]byte(i.raw), &state) != nil || state.Holds == nil || len(state.Streak) > 3 {
		i.err = errors.New("invalid Workday intake state")
		return
	}
	i.intakeState = state
}

func (i *workdayIntake) hold(key string, now time.Time) string {
	switch {
	case i.err != nil:
		return "workday_storage"
	case len(i.Streak) >= 3:
		return "workday_review"
	case now.Before(i.Pause):
		return "workday_pause"
	case now.Before(i.Holds[key]):
		return "workday_hold"
	}
	return ""
}

func (i *workdayIntake) record(ctx context.Context, b seed.Board, w *workdayShare, r *boardResult) {
	if i.stopped || i.err != nil {
		return
	}
	key := workdayEmployer(b)
	now := i.now()
	if r.refusal != "" {
		i.stopped = true
		r.line += fmt.Sprintf(" employer=%q refusal=%s", b.Company, r.refusal)
		if r.refusal != "http_403" {
			i.Pause = now.Add(24 * time.Hour)
		} else if !w.unfinished {
			return
		}
		if w.unfinished {
			i.Holds[key] = now.Add(7 * 24 * time.Hour)
			if !slices.Contains(i.Streak, key) {
				i.Streak = append(i.Streak, key)
			}
		}
	} else if w.unfinished && r.completeRead && len(i.Streak) > 0 {
		i.Streak = nil
	} else {
		return
	}
	if i.db == nil {
		return
	}
	for k, until := range i.Holds {
		if !now.Before(until) {
			delete(i.Holds, k)
		}
	}
	data, err := json.Marshal(i.intakeState)
	if err == nil {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveRunTimeout)
		defer cancel()
		err = i.db.SaveWorkdayIntake(saveCtx, i.raw, string(data))
	}
	if err != nil {
		i.err = fmt.Errorf("save Workday intake: %w", err)
		r.line += " intake_save=failed"
		return
	}
	i.raw = string(data)
}

func (i *workdayIntake) shares(ctx context.Context, a Applier, boards []seed.Board) map[seed.Board]*workdayShare {
	if i.now == nil {
		i.now = time.Now
	}
	now := i.now()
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
	}
	if len(shares) == 0 {
		return shares
	}
	i.load(ctx, a)
	// Preserve order inside each group and on every other platform.
	sort.SliceStable(boards, func(x, y int) bool {
		a, b := shares[boards[x]], shares[boards[y]]
		return (a == nil || !a.unfinished) && b != nil && b.unfinished
	})
	for _, b := range boards {
		w := shares[b]
		if w == nil || w.err != nil || !w.unfinished {
			continue
		}
		key := workdayEmployer(b)
		w.skip = i.hold(key, now)
		if w.skip != "" {
			continue
		}
		g := groups[key]
		if g == nil {
			g = new(employer)
			groups[key] = g
			order = append(order, g)
		}
		if slices.Contains(g.sites, w) {
			continue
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
