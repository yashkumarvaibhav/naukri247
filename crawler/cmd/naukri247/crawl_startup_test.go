package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type fakeCrawlStore struct {
	crawl.Applier
	t              *testing.T
	ctx, signalCtx context.Context
	events         []string
	fail           string
	paused         bool
}

func (f *fakeCrawlStore) record(ctx context.Context, event string) error {
	want := f.ctx
	if event == "pause" {
		want = f.signalCtx
	}
	if ctx != want {
		f.t.Fatal("unexpected context for " + event)
	}
	f.events = append(f.events, event)
	if event == f.fail {
		return fmt.Errorf("PRIVATE_MARKER: %w", syscall.ECONNRESET)
	}
	return nil
}

func (f *fakeCrawlStore) Migrate(ctx context.Context) error   { return f.record(ctx, "migrate") }
func (f *fakeCrawlStore) Housekeep(ctx context.Context) error { return f.record(ctx, "housekeep") }
func (f *fakeCrawlStore) CrawlScheduledPaused(ctx context.Context) (bool, error) {
	return f.paused, f.record(ctx, "pause")
}
func (f *fakeCrawlStore) PublishCoverageRoster(ctx context.Context, _ []seed.Board) error {
	return f.record(ctx, "roster")
}
func (f *fakeCrawlStore) Close() { f.events = append(f.events, "close") }

func TestCrawlStartup(t *testing.T) {
	reset := store.PingFailure(syscall.ECONNRESET)
	auth := store.PingFailure(&pgconn.PgError{Code: "28P01", Message: "PRIVATE_MARKER"})
	cert := store.PingFailure(&tls.CertificateVerificationError{Err: errors.New("PRIVATE_MARKER")})
	const retry = "database connection retry stage=ping cause=connection_reset attempt=1\n"
	const recovered = retry + "database connection recovered attempt=2\n"
	const twice = "open wait open "
	const ready = "migrate housekeep pause roster work "
	for _, tc := range []struct {
		name                       string
		opt                        crawl.Options
		first, second              error
		fail, cancel               string
		paused, alternate, invalid bool
		status                     int
		events, log                string
	}{
		{name: "first success", events: "open " + ready + "ping close"},
		{name: "recovery", first: reset, events: twice + ready + "ping close", log: recovered},
		{name: "exhausted", first: reset, second: reset, status: 1, events: "open wait open",
			log: retry + "database connection failed stage=ping cause=connection_reset attempt=2\n"},
		{name: "second cause", first: reset, second: auth, status: 1, events: "open wait open",
			log: retry + "database connection failed stage=ping cause=authentication attempt=2\n"},
		{name: "auth", first: auth, status: 1, events: "open",
			log: "database connection failed stage=ping cause=authentication attempt=1\n"},
		{name: "certificate", first: cert, status: 1, events: "open",
			log: "database connection failed stage=ping cause=tls attempt=1\n"},
		{name: "unknown", first: errors.New("PRIVATE_MARKER"), status: 1, events: "open",
			log: "database connection failed stage=open cause=unknown attempt=1\n"},
		{name: "configuration", invalid: true, status: 1,
			log: "database connection failed stage=validate cause=configuration\n"},
		{name: "expired", cancel: "expired", status: 1,
			log: "database connection failed stage=open cause=deadline\n"},
		{name: "canceled on failure", cancel: "open", first: reset, status: 1, events: "open",
			log: "database connection failed stage=ping cause=canceled attempt=1\n"},
		{name: "canceled during delay", cancel: "wait", first: reset, status: 1, events: "open wait",
			log: retry + "database connection failed stage=retry_wait cause=canceled\n"},
		{name: "canceled on recovery", cancel: "second", first: reset, status: 1, events: twice + "close",
			log: retry + "database connection failed stage=open cause=canceled\n"},
		{name: "driver deadline", first: store.PingFailure(context.DeadlineExceeded), status: 1, events: "open",
			log: "database connection failed stage=ping cause=deadline attempt=1\n"},
		{name: "paused", first: reset, paused: true, events: twice + "migrate housekeep pause ping close", log: recovered},
		{name: "migration failure", first: reset, fail: "migrate", status: 1, events: twice + "migrate close",
			log: recovered + "migrate failed stage=migrate cause=connection_reset\n"},
		{name: "housekeep failure", fail: "housekeep", status: 1, events: "open migrate housekeep close",
			log: "housekeep failed stage=housekeep cause=connection_reset\n"},
		{name: "pause failure", fail: "pause", status: 1, events: "open migrate housekeep pause close",
			log: "crawl pause check failed stage=pause cause=connection_reset\n"},
		{name: "roster failure", fail: "roster", status: 1, events: "open migrate housekeep pause roster close",
			log: "coverage roster publish failed stage=roster cause=connection_reset\n"},
		{name: "work failure", first: reset, fail: "work", status: 1, events: twice + ready + "close", log: recovered},
		{name: "alternate seed", alternate: true, events: "open migrate housekeep pause work ping close"},
		{name: "scoped", opt: crawl.Options{Limit: 1}, first: reset, status: 1, events: "open",
			log: "database connection failed\n"},
		{name: "targeted", opt: crawl.Options{Board: "selected"}, events: "open migrate housekeep work ping close"},
		{name: "jsonl", opt: crawl.Options{JSONL: "output"}, invalid: true, events: "work ping"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			timeout := time.Hour
			if tc.cancel == "expired" {
				timeout = -time.Second
			}
			signalCtx := t.Context()
			ctx, cancel := context.WithTimeout(signalCtx, timeout)
			defer cancel()
			f := &fakeCrawlStore{t: t, ctx: ctx, signalCtx: signalCtx, fail: tc.fail, paused: tc.paused}
			// Parse only. Avoid pgx's machine-specific default socket directory.
			cfg := config.Config{SeedPath: "configured", DatabaseURL: "host=example.invalid sslmode=require"}
			if tc.invalid {
				cfg.DatabaseURL = "invalid PRIVATE_MARKER"
			}
			path := cfg.SeedPath
			if tc.alternate {
				path = "alternate"
			}
			var log strings.Builder
			attempts := 0
			s := crawlStartup{
				stderr: &log,
				open: func(ctx context.Context) (crawlStore, error) {
					attempts++
					if attempts > 2 {
						t.Fatal("third connection attempt")
					}
					if err := f.record(ctx, "open"); err != nil {
						t.Fatal("unexpected open")
					}
					if tc.cancel == "open" || tc.cancel == "second" && attempts == 2 {
						cancel()
					}
					if err := []error{tc.first, tc.second}[attempts-1]; err != nil {
						return nil, err
					}
					return f, nil
				},
				wait: func(ctx context.Context) {
					if err := f.record(ctx, "wait"); err != nil {
						t.Fatal("unexpected wait")
					}
					if tc.cancel == "wait" {
						cancel()
					}
				},
				work: func(opt crawl.Options) int {
					if opt.JSONL == "" && opt.Applier != f || opt.JSONL != "" && opt.Applier != nil {
						t.Fatal("wrong applier")
					}
					if f.record(ctx, "work") != nil {
						return 1
					}
					return 0
				},
				ping: func() { f.events = append(f.events, "ping") },
			}
			opt := tc.opt
			opt.ScheduledCohorts = scheduledCrawl(opt)
			status := s.run(ctx, signalCtx, cfg, path, opt)
			if got := strings.Join(f.events, " "); got != tc.events || status != tc.status {
				t.Fatalf("status %d events %q, want %d %q", status, got, tc.status, tc.events)
			}
			if log.String() != tc.log {
				t.Fatal("unexpected or unsanitized startup diagnostic")
			}
		})
	}
}

func TestScheduledCrawlScope(t *testing.T) {
	for _, opt := range []crawl.Options{
		{Platform: "selected"}, {Board: "selected"}, {Limit: 1}, {JSONL: "path"},
		{Decisions: "path"}, {RecoverPublicationDates: true},
	} {
		if scheduledCrawl(opt) {
			t.Fatal("scoped crawl selected for retry")
		}
	}
}

func TestWaitForDatabase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		waitForDatabase(t.Context())
		if time.Since(start) != 2*time.Second {
			t.Fatal("unexpected delay")
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()
		start = time.Now()
		waitForDatabase(ctx)
		if time.Since(start) != time.Millisecond || ctx.Err() != context.DeadlineExceeded {
			t.Fatal("delay did not stop at deadline")
		}
	})
}
