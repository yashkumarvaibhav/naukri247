package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/judge"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func judgeOptions(args []string) store.JudgeModel {
	fs := flag.NewFlagSet("match-judge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	base := fs.String("url", "", "HTTPS judge base URL")
	dir := fs.String("state", "", "persistent state directory")
	limit := fs.Int("daily-runs", 12, "remote starts per UTC day")
	var model judge.Model
	fs.StringVar(&model.Python, "python", "", "vLLM interpreter")
	fs.StringVar(&model.Adapter, "adapter", "", "pinned LoRA directory")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return nil
	}
	if *base != "" {
		local := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "python" || f.Name == "adapter" {
				local = true
			}
		})
		if local {
			return nil
		}
		remote, err := judge.NewRemote(*base, *dir, *limit)
		if err != nil {
			return nil
		}
		return remote
	}
	if fs.NFlag() != 2 || model.Python == "" || model.Adapter == "" {
		return nil
	}
	return &model
}

func runMatchJudge(args []string) int {
	model := judgeOptions(args)
	if model == nil {
		fmt.Fprintln(os.Stderr, "match-judge requires --python PATH --adapter DIR or --url HTTPS_BASE --state DIR [--daily-runs N] and Modal environment credentials")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, store.JudgeRunLimit)
	defer cancel()
	_, st, err := openDBContext(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "judge database unavailable")
		return 1
	}
	defer st.Close()
	saved, err := st.RunJudge(ctx, model, store.JudgeDaily)
	if errors.Is(err, store.ErrGPUBusy) {
		fmt.Println(store.ErrGPUBusy)
		return 0
	}
	if err != nil {
		var status judge.Status
		switch {
		case errors.As(err, &status):
			fmt.Fprintln(os.Stderr, status)
		case errors.Is(err, judge.ErrPaused), errors.Is(err, judge.ErrDaily), errors.Is(err, judge.ErrState):
			fmt.Fprintln(os.Stderr, err)
		default:
			fmt.Fprintln(os.Stderr, "judge stopped; uncommitted work will retry")
		}
		return 1
	}
	fmt.Printf("match-judge saved=%d\n", saved)
	return 0
}
