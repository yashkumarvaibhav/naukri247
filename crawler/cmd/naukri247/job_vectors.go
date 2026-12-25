package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/meaning"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/roles"
)

// runJobVectors does not take the crawl lock file: the scheduled script holds it while it runs.
func runJobVectors(args []string) int {
	fs := flag.NewFlagSet("job-vectors", flag.ContinueOnError)
	python := fs.String("python", "", "Python with torch and transformers")
	script := fs.String("script", "tools/meaning/embed.py", "model step, relative to the crawler folder")
	device := fs.String("device", "cpu", "cpu, or cuda for GPU 0")
	limit := fs.Int("limit", 0, "fill at most this many jobs, newest first (0: all)")
	check := fs.Bool("check", false, "only count published jobs with and without current vectors and role labels")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || *limit < 0 || *device != "cpu" && *device != "cuda" || *python == "" && !*check {
		fs.Usage()
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *check {
		counts, err := st.CountVectors(ctx, meaning.Model, meaning.Recipe)
		if err != nil {
			fmt.Fprintln(os.Stderr, "job-vectors check failed; is migration 040 applied?", err)
			return 1
		}
		table, err := roles.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		labeled, err := st.CountRoles(ctx, table.Version)
		if err != nil {
			fmt.Fprintln(os.Stderr, "role check failed; is migration 040 applied?", err)
			return 1
		}
		fmt.Printf("job-vectors check published=%d with_vector=%d missing_or_outdated=%d with_roles=%d without_roles=%d\n",
			counts.Published, counts.WithVector, counts.Published-counts.WithVector, labeled, counts.Published-labeled)
		return 0
	}
	began := time.Now()
	result, err := meaning.Run(ctx, st, meaning.Options{Python: *python, Script: *script, Device: *device, Limit: *limit})
	if errors.Is(err, meaning.ErrRunning) {
		fmt.Println(err)
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "job-vectors failed after saving %d of %d: %v\n", result.Saved, result.Pending, err)
		return 1
	}
	fmt.Printf("job-vectors pending=%d saved=%d published=%d with_vector=%d roles_written=%d seconds=%.0f\n",
		result.Pending, result.Saved, result.Counts.Published, result.Counts.WithVector, result.RolesWritten, time.Since(began).Seconds())
	if result.Partial {
		fmt.Println("job-vectors stopped at --limit, so the time of the last finished run stays as it was")
	}
	return 0
}
