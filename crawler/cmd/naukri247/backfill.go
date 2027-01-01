package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
	_ "time/tzdata" // Bundled IST data for the static crawler binary.

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
)

func runBackfillLastChecked(args []string) int {
	fs := flag.NewFlagSet("backfill-last-checked", flag.ContinueOnError)
	reports := fs.String("reports", "", "directory containing scheduled report-YYYYMMDD-HHMM.json files")
	legacy := fs.String("legacy-seeds", "", "directory containing seed-YYYYMMDD-HHMM.csv used by legacy runs")
	logs := fs.String("legacy-logs", "", "directory containing crawl-YYYYMMDD-HHMM.log for reports missing failure details")
	zone := fs.String("report-timezone", "Asia/Kolkata", "time zone used in scheduled report filenames")
	dryRun := fs.Bool("dry-run", false, "show the per-board plan without writes, including before migration 018")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *reports == "" {
		fs.Usage()
		return 2
	}
	location, err := time.LoadLocation(*zone)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid report time zone")
		return 2
	}
	evidence, err := crawl.ReportConfirmations(*reports, *legacy, *logs, location, time.Now(), os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer st.Close()
	plan, err := st.BackfillLastChecked(context.Background(), evidence, *dryRun)
	if err != nil {
		fmt.Fprintln(os.Stderr, "backfill failed; apply migration 018 first")
		return 1
	}
	count := map[string]int{}
	for _, board := range plan {
		count[board.Evidence]++
		fmt.Printf("platform=%s board=%q last_ok_at=%s evidence=%s\n",
			board.Platform, board.Key, board.LastOKAt.Format(time.RFC3339), board.Evidence)
	}
	fmt.Printf("dry_run=%t boards=%d report=%d stored=%d unknown=%d\n",
		*dryRun, len(plan), count["report"], count["stored"], count["unknown"])
	return 0
}

func runBackfillCities(args []string) int {
	fs := flag.NewFlagSet("backfill-cities", flag.ContinueOnError)
	wide := fs.Bool("wide", false, "refresh employer place lines and towns")
	countries := fs.Bool("preview-countries", false, "count possible country corrections without writing")
	apply := fs.Bool("apply", false, "write city names and search identifiers")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer st.Close()
	var counts map[string]int
	if *wide {
		counts, err = st.BackfillWide(context.Background(), *apply)
	} else if *countries {
		if *apply {
			return 2
		}
		counts, err = st.PreviewCountries(context.Background())
	} else {
		counts, err = st.BackfillCities(context.Background(), *apply)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("apply=%t counts=%v\n", *apply, counts)
	return 0
}
