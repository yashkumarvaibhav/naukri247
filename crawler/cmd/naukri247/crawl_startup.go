package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type crawlStore interface {
	crawl.Applier
	Migrate(context.Context) error
	Housekeep(context.Context) error
	CrawlScheduledPaused(context.Context) (bool, error)
	PublishCoverageRoster(context.Context, []seed.Board) error
	Close()
}

type crawlStartup struct {
	stderr io.Writer
	open   func(context.Context) (crawlStore, error)
	wait   func(context.Context)
	work   func(crawl.Options) int
	ping   func()
}

func scheduledCrawl(opt crawl.Options) bool {
	return opt.JSONL == "" && opt.Decisions == "" && !opt.RecoverPublicationDates &&
		opt.Platform == "" && opt.Board == "" && opt.Limit <= 0
}

func waitForDatabase(ctx context.Context) {
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// Only an initial open can repeat. Both attempts and the delay share the
// original run deadline. Open owns failed pools, run owns the successful one.
func (s crawlStartup) connect(ctx context.Context, scheduled bool) crawlStore {
	if !scheduled {
		st, err := s.open(ctx)
		if err != nil {
			fmt.Fprintln(s.stderr, "database connection failed")
			return nil
		}
		return st
	}
	for attempt := 1; attempt <= 2; attempt++ {
		beforeOpen := "open"
		if attempt == 2 {
			s.wait(ctx)
			beforeOpen = "retry_wait"
		}
		if err := ctx.Err(); err != nil {
			fmt.Fprintf(s.stderr, "database connection failed stage=%s cause=%s\n", beforeOpen, store.DatabaseCause(err))
			return nil
		}
		st, err := s.open(ctx)
		if err == nil {
			if ctx.Err() != nil {
				st.Close()
				fmt.Fprintf(s.stderr, "database connection failed stage=open cause=%s\n", store.DatabaseCause(ctx.Err()))
				return nil
			}
			if attempt == 2 {
				fmt.Fprintln(s.stderr, "database connection recovered attempt=2")
			}
			return st
		}
		stage, cause := "open", "unknown"
		failure, ok := err.(*store.OpenError)
		if ok {
			stage, cause = failure.Stage(), failure.Cause()
		}
		if ctx.Err() != nil {
			cause = store.DatabaseCause(ctx.Err())
		} else if attempt == 1 && ok && failure.Transient() {
			fmt.Fprintf(s.stderr, "database connection retry stage=%s cause=%s attempt=1\n", stage, cause)
			continue
		}
		fmt.Fprintf(s.stderr, "database connection failed stage=%s cause=%s attempt=%d\n", stage, cause, attempt)
		return nil
	}
	return nil
}

func (s crawlStartup) run(ctx, signalCtx context.Context, cfg config.Config, path string, opt crawl.Options) int {
	scheduled := opt.ScheduledCohorts
	fail := func(message, stage string, err error) int {
		if scheduled {
			fmt.Fprintf(s.stderr, "%s stage=%s cause=%s\n", message, stage, store.DatabaseCause(err))
		} else {
			fmt.Fprintln(s.stderr, message)
		}
		return 1
	}
	if opt.JSONL == "" {
		if err := cfg.RequireDatabase(); err != nil {
			if scheduled {
				fmt.Fprintln(s.stderr, "database connection failed stage=validate cause=configuration")
			} else {
				fmt.Fprintln(s.stderr, err)
			}
			return 1
		}
		st := s.connect(ctx, scheduled)
		if st == nil {
			return 1
		}
		defer st.Close()
		if err := st.Migrate(ctx); err != nil {
			return fail("migrate failed", "migrate", err)
		}
		if err := st.Housekeep(ctx); err != nil {
			return fail("housekeep failed", "housekeep", err)
		}
		if scheduled {
			paused, err := st.CrawlScheduledPaused(signalCtx)
			if err != nil {
				return fail("crawl pause check failed", "pause", err)
			}
			if paused {
				fmt.Println("crawl_scheduled paused")
				s.ping()
				return 0
			}
			// Alternate seeds must never replace the scheduled roster.
			seedFile, seedErr := filepath.Abs(path)
			configuredFile, configErr := filepath.Abs(cfg.SeedPath)
			if seedErr == nil && configErr == nil && seedFile == configuredFile {
				if err := st.PublishCoverageRoster(ctx, opt.Seeds); err != nil {
					return fail("coverage roster publish failed", "roster", err)
				}
			}
		}
		opt.Applier = st
	}
	status := s.work(opt)
	if status == 0 {
		s.ping()
	}
	return status
}
