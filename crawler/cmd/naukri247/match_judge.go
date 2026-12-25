package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/judge"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func runMatchJudge(args []string) int {
	fs := flag.NewFlagSet("match-judge", flag.ContinueOnError)
	var model judge.Model
	fs.StringVar(&model.Python, "python", "", "vLLM interpreter")
	fs.StringVar(&model.Adapter, "adapter", "", "pinned LoRA directory")
	if fs.Parse(args) != nil || fs.NArg() != 0 || model.Python == "" || model.Adapter == "" {
		fs.Usage()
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
	saved, err := st.RunJudge(ctx, &model, store.JudgeDaily)
	if errors.Is(err, store.ErrGPUBusy) {
		fmt.Println(store.ErrGPUBusy)
		return 0
	}
	fmt.Printf("match-judge saved=%d\n", saved)
	if err != nil {
		fmt.Fprintln(os.Stderr, "judge stopped; uncommitted work will retry")
		return 1
	}
	return 0
}
