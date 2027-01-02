package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/eightfold"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func eightfoldMap(b seed.Board) bool {
	_, ok := eightfold.SitemapSlot(b.Token)
	return b.Platform == platform.Eightfold && ok
}

type eightfoldStore interface {
	LoadEightfoldIntake(context.Context) (string, error)
	SaveEightfoldIntake(context.Context, string, string) error
}

// Only the serial Eightfold worker reads or updates this marker. A successful
// observation clears the streak for that employer alone.
type eightfoldIntake struct {
	Pause    time.Time
	Refusals map[string]int
	raw      string
	db       eightfoldStore
	failed   bool
	stopped  bool
}

func (i *eightfoldIntake) run(ctx context.Context, opt Options, b seed.Board, enc *lockedJSON) boardResult {
	now := opt.workdayNow
	if now == nil {
		now = time.Now
	}
	key := strings.ToLower(b.Site)
	if i.Refusals == nil {
		i.Refusals = map[string]int{}
		if opt.Applier != nil {
			var ok bool
			i.db, ok = opt.Applier.(eightfoldStore)
			if !ok {
				i.failed = true
			} else {
				raw, err := i.db.LoadEightfoldIntake(ctx)
				i.raw = raw
				i.failed = err != nil || raw != "" && (json.Unmarshal([]byte(raw), i) != nil || i.Refusals == nil)
			}
		}
	}
	switch {
	case i.failed:
		return failedResult(b, "skipped", "eightfold_storage")
	case i.stopped || now().Before(i.Pause):
		return failedResult(b, "skipped", "eightfold_pause")
	case i.Refusals[key] >= 2:
		return failedResult(b, "skipped", "eightfold_review")
	}
	r := crawlOne(ctx, opt, b, enc)
	if reason, until := opt.Client.EightfoldStop(); reason != "" {
		i.stopped = true
		i.Pause = now().Add(24 * time.Hour)
		if until.After(i.Pause) {
			i.Pause = until
		}
		i.Refusals[key]++
		r.line += fmt.Sprintf(" employer=%q refusal=%s pause_until=%s refusals=%d", b.Company, reason, i.Pause.UTC().Format(time.RFC3339), i.Refusals[key])
	} else if r.ok && !r.truncated && i.Refusals[key] > 0 {
		delete(i.Refusals, key)
	} else {
		return r
	}
	if i.db != nil {
		data, err := json.Marshal(i)
		if err == nil {
			saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveRunTimeout)
			defer cancel()
			err = i.db.SaveEightfoldIntake(saveCtx, i.raw, string(data))
		}
		if err != nil {
			i.failed = true
			r.line += " eightfold_intake_save=failed"
			r.failure = failedResult(b, "error", "eightfold_storage").failure
			r.ok = false
		}
		i.raw = string(data)
	}
	return r
}
