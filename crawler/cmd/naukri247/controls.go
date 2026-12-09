package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func runControls(args []string) int {
	if len(args) != 0 {
		usage()
		return 2
	}
	cfg, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, "database connection failed")
		return 1
	}
	defer st.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := st.Migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "migrate failed")
		return 1
	}
	plan, err := st.PrepareControls(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "controls failed")
		return 1
	}
	fmt.Printf("controls expired=%d trimmed=%d\n", plan.Expired, plan.Trimmed)
	switch {
	case plan.Paused:
		fmt.Println("controls paused")
		return 0
	case plan.Deferred:
		fmt.Println("controls deferred")
		return 0
	case plan.Claim == nil:
		if plan.Rejected > 0 {
			fmt.Printf("controls rejected=%d\n", plan.Rejected)
		} else {
			fmt.Println("controls idle")
		}
		return 0
	}
	claim := plan.Claim
	finished := false
	defer func() {
		if finished {
			return
		}
		finCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = st.FinishControl(finCtx, claim.ID, "failed", "interrupted")
	}()
	if claim.Type == "graceful_stop" {
		if err := st.FinishControl(ctx, claim.ID, "done", "idle"); err != nil {
			fmt.Fprintln(os.Stderr, "controls failed")
			return 1
		}
		finished = true
		fmt.Printf("controls done id=%d type=graceful_stop detail=idle\n", claim.ID)
		return 0
	}
	paused, err := st.CrawlScheduledPaused(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "crawl pause check failed")
		return 1
	}
	live, err := st.CatalogLeaseLive(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "controls failed")
		return 1
	}
	if paused || live {
		if err := st.RequeueControl(ctx, claim.ID); err != nil {
			fmt.Fprintln(os.Stderr, "controls failed")
			return 1
		}
		finished = true
		if paused {
			fmt.Println("controls paused")
		} else {
			fmt.Println("controls deferred")
		}
		return 0
	}
	signer, err := cfg.CrawlerSigner()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	b := seed.Board{
		Company: claim.Board.Company, Domain: claim.Board.Domain, Platform: claim.Board.Platform,
		Token: claim.Board.Token, Tenant: claim.Board.Tenant, Site: claim.Board.Site, WD: claim.Board.WD,
		IndiaBased: claim.Board.India,
	}
	fmt.Printf("controls claimed id=%d type=retry_board platform=%s board=%s\n", claim.ID, b.Platform, b.Key())
	runCtx, cancel := context.WithTimeout(ctx, 40*time.Minute)
	defer cancel()
	sum, err := crawl.Run(runCtx, crawl.Options{
		Client: newClient(cfg, signer), Applier: st, Seeds: []seed.Board{b},
		Platform: b.Platform, Board: b.Key(), Limit: 1, Out: os.Stdout,
		WorkdayPages: cfg.WorkdayPageCap, SRPages: cfg.SRPageCap,
	})
	if err != nil {
		_ = st.FinishControl(context.WithoutCancel(ctx), claim.ID, "failed", "crawl_failed")
		finished = true
		fmt.Fprintln(os.Stderr, "controls failed")
		return 1
	}
	status, detail := controlOutcome(sum, runCtx.Err() != nil)
	if err := st.FinishControl(context.WithoutCancel(ctx), claim.ID, status, detail); err != nil {
		fmt.Fprintln(os.Stderr, "controls failed")
		return 1
	}
	finished = true
	fmt.Printf("controls %s id=%d detail=%s\n", status, claim.ID, detail)
	if status != "done" {
		return 1
	}
	return 0
}

func controlOutcome(sum crawl.Summary, interrupted bool) (string, string) {
	switch {
	case interrupted:
		return "failed", "interrupted"
	case sum.BoardsOK+sum.BoardsNotModified > 0 && sum.BoardsFailed == 0:
		return "done", ""
	case len(sum.Failures) > 0 && sum.Failures[0].Reason != "":
		return "failed", sum.Failures[0].Reason
	case sum.BoardsFailed > 0:
		return "failed", "crawl_failed"
	default:
		return "failed", "not_eligible"
	}
}
