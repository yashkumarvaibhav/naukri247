package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/config"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

var verifyMu sync.Mutex

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "second-judge":
		os.Exit(runSecondJudge(os.Args[2:]))
	case "old-jobs":
		os.Exit(runOldJobs(os.Args[2:]))
	case "date-check":
		os.Exit(runDateCheck(os.Args[2:]))
	case "publication-dates":
		os.Exit(runPublicationDates(os.Args[2:]))
	case "prepare-browse":
		os.Exit(runPrepareBrowse(os.Args[2:]))
	case "check-matching":
		os.Exit(runCheckMatching(os.Args[2:]))
	case "migrate":
		os.Exit(runMigrate())
	case "crawl":
		os.Exit(runCrawl(os.Args[2:]))
	case "backfill-cities":
		os.Exit(runBackfillCities(os.Args[2:]))
	case "backfill-last-checked":
		os.Exit(runBackfillLastChecked(os.Args[2:]))
	case "web-bot-auth":
		os.Exit(runWebBotAuth(os.Args[2:]))
	case "stats":
		os.Exit(runStats())
	case "reextract":
		os.Exit(runReextract(os.Args[2:]))
	case "reclassify":
		os.Exit(runReclassify(os.Args[2:]))
	case "publication-holds":
		os.Exit(runPublicationHolds(os.Args[2:]))
	case "seeds":
		os.Exit(runSeeds(os.Args[2:]))
	case "controls":
		os.Exit(runControls(os.Args[2:]))
	case "folded-jobs":
		os.Exit(runFoldedJobs(os.Args[2:]))
	case "hidden-tech":
		os.Exit(runHiddenTech(os.Args[2:]))
	case "match-judge":
		os.Exit(runMatchJudge(os.Args[2:]))
	case "job-vectors":
		os.Exit(runJobVectors(os.Args[2:]))
	case "-h", "--help", "help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `naukri247 %s
  naukri247 second-judge preview|enable|disable
  naukri247 old-jobs preview|preview-disable|enable|disable
  naukri247 date-check --state FILE [--report FILE]
  naukri247 publication-dates --board-id N [--after-source-id N] [--limit 1..40] [--partial-json] [--apply [--review TOKEN]]
  naukri247 migrate
  naukri247 prepare-browse
  naukri247 check-matching [--apply]
  naukri247 crawl [--platform P] [--board T] [--limit N] [--jsonl PATH] [--seed PATH] [--decisions PATH] [--recover-publication-dates]
  naukri247 stats
  naukri247 web-bot-auth public-key|probe [--key-file PATH]
  naukri247 backfill-cities [--apply | --preview-countries]
  naukri247 backfill-last-checked --reports DIR [--legacy-seeds DIR] [--legacy-logs DIR] [--report-timezone ZONE] [--dry-run]
  naukri247 reclassify [--dry-run --manifest-out PATH] | --title-only [--dry-run]
  naukri247 publication-holds plan|apply|rollback --manifest PATH | --batch ID
  naukri247 reextract [--dry-run [--calibration-report]] [--batch-size N]
  naukri247 seeds verify [--seed PATH] [--keep PATH] [--report PATH] [--count-tech] [--checkpoint PATH]
  naukri247 controls
  naukri247 folded-jobs --dry-run
  naukri247 hidden-tech status|on|off|preview [--out PATH]
  naukri247 match-judge --python PATH --adapter DIR
  naukri247 match-judge --url HTTPS_BASE --state DIR [--daily-runs N]
  naukri247 job-vectors --python PATH [--device cpu|cuda] [--limit N] | --check

`, version.Version)
}

// The five-minute scheduler can call this independently of the crawl.
func runPrepareBrowse(args []string) int {
	if len(args) != 0 {
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, "database connection failed")
		return 1
	}
	defer st.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	built, err := st.PrepareBrowse(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "browse preparation failed")
		return 1
	}
	fmt.Printf("browse prepared=%t\n", built)
	return 0
}

func runCheckMatching(args []string) int {
	fs := flag.NewFlagSet("check-matching", flag.ContinueOnError)
	apply := fs.Bool("apply", false, "rebuild and verify the projection if incomplete or different")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, "database connection failed")
		return 1
	}
	defer st.Close()
	return checkMatching(context.Background(), st, *apply)
}

func checkMatching(ctx context.Context, st *store.Store, apply bool) int {
	diff, err := st.CheckMatching(ctx, apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "matching check failed")
		return 1
	}
	dirty := diff.Total() != 0 || !diff.Complete
	fmt.Printf("matching differences=%d missing=%d extra=%d dates=%d facts=%d complete=%t repaired=%t\n",
		diff.Total(), diff.Missing, diff.Extra, diff.Dates, diff.Facts, diff.Complete, dirty && apply)
	if dirty && !apply {
		return 1
	}
	if apply {
		built, err := st.PrepareBrowse(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "browse preparation failed, list will check freshness")
		} else {
			fmt.Printf("browse prepared=%t\n", built)
		}
	}
	return 0
}

func runMigrate() int {
	cfg, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	_ = cfg
	if err := st.Migrate(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "migrate failed")
		return 1
	}
	fmt.Println("migrated schema jobs")
	return 0
}

func runStats() int {
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	stats, err := st.Stats(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "stats failed")
		return 1
	}
	fmt.Print(stats.Format())
	return 0
}

func runReextract(args []string) int {
	fs := flag.NewFlagSet("reextract", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "preview coverage without writes, including before migration")
	calibrationReport := fs.Bool("calibration-report", false, "compare held-out company and global bands (requires --dry-run)")
	batchSize := fs.Int("batch-size", 100, "jobs per batch (1–500)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || *batchSize < 1 || *batchSize > store.MaxReextractBatch {
		fs.Usage()
		return 2
	}
	if *calibrationReport && !*dryRun {
		fmt.Fprintln(os.Stderr, "--calibration-report requires --dry-run")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	result, err := st.Reextract(ctx, *dryRun, *calibrationReport, *batchSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reextract failed after %d committed jobs: %v\n", result.Updated, err)
		return 1
	}
	fmt.Printf("reextract version=%d dry_run=%t scanned=%d eligible=%d updated=%d\n",
		extract.Version, *dryRun, result.Scanned, result.Eligible, result.Updated)
	if *dryRun {
		fmt.Print(result.Before.Format("before"), result.After.Format("after"), result.FormatYearChanges(), result.FormatSkillChanges())
	}
	if *calibrationReport {
		fmt.Print(result.FormatCalibration())
	}
	return 0
}

func runReclassify(args []string) int {
	fs := flag.NewFlagSet("reclassify", flag.ContinueOnError)
	titleOnly := fs.Bool("title-only", false, "only promote unsure jobs with empty descriptions")
	dryRun := fs.Bool("dry-run", false, "preview classification changes")
	manifestOut := fs.String("manifest-out", "", "path for the publication-holds plan input")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *titleOnly && (*manifestOut != "" || fs.NArg() != 0) {
		return 2
	}
	if !*titleOnly && (fs.NArg() != 0 || *dryRun != (*manifestOut != "")) {
		fmt.Fprintln(os.Stderr, "--dry-run and --manifest-out PATH must be used together")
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
	if *titleOnly {
		n, err := st.ReclassifyTitleOnly(ctx, *dryRun)
		if err != nil {
			fmt.Fprintln(os.Stderr, "title-only reclassify failed")
			return 1
		}
		fmt.Printf("title-only dry-run=%t promotions=%d\n", *dryRun, n)
		return 0
	}
	if *dryRun {
		preview, err := st.PreviewReclassify(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "reclassify preview failed:", err)
			return 1
		}
		if err := writeReclassifyManifests(*manifestOut, preview.Manifests(time.Now()), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "write reclassify manifests:", err)
			return 1
		}
		fmt.Print(preview.Format())
		return 0
	}
	if err := st.Migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "migrate failed")
		return 1
	}
	res, err := st.ReclassifyTech(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reclassify failed")
		return 1
	}
	fmt.Print(res.Format())
	return 0
}

func runPublicationHolds(args []string) int {
	if len(args) < 1 {
		usage()
		return 2
	}
	fs := flag.NewFlagSet("publication-holds", flag.ContinueOnError)
	manifestPath := fs.String("manifest", "", "reviewed JSON manifest")
	batch := fs.String("batch", "", "batch id to roll back")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	ctx := context.Background()
	switch args[0] {
	case "plan":
		m, err := readHoldManifest(*manifestPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "manifest unreadable")
			return 1
		}
		plan, err := st.PlanPublicationHolds(ctx, m)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 1
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(plan); err != nil {
			return 1
		}
	case "apply":
		m, err := readHoldManifest(*manifestPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "manifest unreadable")
			return 1
		}
		res, err := st.ApplyPublicationHolds(ctx, m)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 1
		}
		fmt.Printf("publication_holds apply batch=%s applied=%d relabeled=%d revision=%d\n", res.BatchID, res.Applied, res.Relabeled, res.Revision)
	case "rollback":
		res, err := st.RollbackPublicationHolds(ctx, *batch)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 1
		}
		fmt.Printf("publication_holds rollback batch=%s released=%d revision=%d\n", res.BatchID, res.Released, res.Revision)
	default:
		usage()
		return 2
	}
	return 0
}

func readHoldManifest(path string) (store.HoldManifest, error) {
	if path == "" {
		return store.HoldManifest{}, errors.New("manifest required")
	}
	raw, err := os.ReadFile(path) // #nosec G304 -- path is the operator's --manifest flag.
	if err != nil {
		return store.HoldManifest{}, err
	}
	var m store.HoldManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return store.HoldManifest{}, err
	}
	return m, nil
}

func runCrawl(args []string) int {
	fs := flag.NewFlagSet("crawl", flag.ContinueOnError)
	platformName := fs.String("platform", "", "greenhouse, lever, ashby, smartrecruiters, workday, workable, jsonld, keka, zohorecruit, oracle, successfactors, eightfold, phenom, freshteam, recruitee, teamtailor, or careerpage")
	careerPages := fs.Int("career-pages", 100, "career page limit per run (JSON-LD cap 200, Freshteam cap 40, Teamtailor cap 50)")
	board := fs.String("board", "", "token, tenant, or company")
	limit := fs.Int("limit", 0, "max boards")
	jsonl := fs.String("jsonl", "", "write kept postings to this file and skip the database")
	decisions := fs.String("decisions", "", "csv of every India posting, kept or dropped")
	recoverDates := fs.Bool("recover-publication-dates", false, "read detail pages for stored Freshteam and Zoho listings that have no publication date")
	seedPath := fs.String("seed", "", "seed csv")
	report := fs.String("report", "", "write crawl summary and HTTP host metrics as JSON")
	var checkLimit int
	fs.Func("workday-check-limit", "positive per-run Workday request limit for a files-only sample", func(raw string) error {
		n, err := strconv.Atoi(raw)
		if checkLimit != 0 || err != nil || n <= 0 || strings.Trim(raw, "0123456789") != "" {
			return errors.New("specify one positive decimal limit")
		}
		checkLimit = n
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return 2
	}
	opt := crawl.Options{
		Platform: strings.ToLower(*platformName), Board: *board, Limit: *limit, JSONL: *jsonl,
		Decisions: *decisions, RecoverPublicationDates: *recoverDates, CareerPages: *careerPages,
	}
	for _, arg := range fs.Args() {
		name, _, _ := strings.Cut(arg, "=")
		if checkLimit != 0 || strings.TrimLeft(name, "-") == "workday-check-limit" {
			fmt.Fprintln(os.Stderr, "unexpected arguments for Workday check")
			return 2
		}
	}
	if checkLimit != 0 {
		if strings.TrimSpace(opt.JSONL) == "" || strings.TrimSpace(*report) == "" || (opt.Platform != "" && opt.Platform != "workday") || !distinctOutputs(opt.JSONL, opt.Decisions, *report) {
			fmt.Fprintln(os.Stderr, "Workday sample requires distinct --jsonl and --report files and Workday only")
			return 2
		}
		opt.WorkdayCheckLimit = checkLimit
	}
	opt.ScheduledCohorts = scheduledCrawl(opt)
	signalCtx := context.Background()
	if checkLimit != 0 {
		var stop context.CancelFunc
		signalCtx, stop = signal.NotifyContext(signalCtx, os.Interrupt, syscall.SIGTERM)
		defer stop()
	}
	startupFailure := func() int {
		if checkLimit == 0 {
			return 1
		}
		reason := "error"
		if signalCtx.Err() != nil {
			reason = "cancelled"
		}
		sum := crawl.Summary{Partial: true, WorkdayCheck: &httpclient.WorkdayCheck{Limit: checkLimit, StopReason: reason}}
		return writeCrawlResult(signalCtx, sum, errors.New("check startup failed"), *report, os.Stdout)
	}
	cfg, err := config.Load()
	if err != nil {
		if opt.ScheduledCohorts {
			fmt.Fprintln(os.Stderr, "crawl startup failed stage=config cause=configuration")
		} else {
			fmt.Fprintln(os.Stderr, err.Error())
		}
		return startupFailure()
	}
	signer, err := cfg.CrawlerSigner()
	if err != nil {
		if opt.ScheduledCohorts {
			fmt.Fprintln(os.Stderr, "crawl startup failed stage=signer cause=configuration")
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return startupFailure()
	}
	path := cfg.SeedPath
	if *seedPath != "" {
		path = *seedPath
	}
	boards, err := seed.Load(path)
	if err != nil {
		if opt.ScheduledCohorts {
			fmt.Fprintln(os.Stderr, "cannot read seed list stage=seed cause=input")
		} else {
			fmt.Fprintln(os.Stderr, "cannot read seed list")
		}
		return startupFailure()
	}
	if checkLimit == 0 {
		var stop context.CancelFunc
		signalCtx, stop = signal.NotifyContext(signalCtx, os.Interrupt, syscall.SIGTERM)
		defer stop()
	}
	// Leave room for the summary, filesystem output and shutdown before cron's 5h limit.
	ctx, cancel := context.WithTimeout(signalCtx, 4*time.Hour+45*time.Minute)
	defer cancel()
	opt.Seeds = boards
	opt.WorkdayPages, opt.SRPages = cfg.WorkdayPageCap, cfg.SRPageCap
	if checkLimit != 0 {
		opt.Client = newClient(cfg, signer)
		return finishCrawl(ctx, opt, *report)
	}
	startup := crawlStartup{
		stderr: os.Stderr,
		open: func(ctx context.Context) (crawlStore, error) {
			return store.Open(ctx, cfg.DatabaseURL)
		},
		wait: waitForDatabase,
		work: func(opt crawl.Options) int {
			opt.Client = newClient(cfg, signer)
			status := finishCrawl(ctx, opt, *report)
			if opt.ScheduledCohorts && ctx.Err() == nil {
				st, ok := opt.Applier.(*store.Store)
				if !ok || checkMatching(ctx, st, true) != 0 {
					return 1
				}
			}
			return status
		},
		ping: func() { ping(cfg.HealthchecksURL, signer) },
	}
	return startup.run(ctx, signalCtx, cfg, path, opt)
}

func distinctOutputs(paths ...string) bool {
	for i, path := range paths {
		if path == "" {
			continue
		}
		info, err := os.Stat(path) // #nosec G703 -- operator output path
		for _, other := range paths[:i] {
			if other == "" {
				continue
			}
			abs, err1 := filepath.Abs(path)
			prevPath, err2 := filepath.Abs(other)
			if err1 != nil || err2 != nil || abs == prevPath {
				return false
			}
			if prev, e := os.Stat(other); err == nil && e == nil && os.SameFile(info, prev) {
				return false
			} // #nosec G703 -- operator output path
		}
	}
	return true
}

func finishCrawl(ctx context.Context, opt crawl.Options, report string) int {
	sum, err := crawl.Run(ctx, opt)
	return writeCrawlResult(ctx, sum, err, report, os.Stdout)
}

func writeCrawlResult(ctx context.Context, sum crawl.Summary, runErr error, report string, out io.Writer) int {
	if check := sum.WorkdayCheck; check != nil {
		if ctx.Err() != nil && check.StopReason == "complete" {
			check.StopReason = "cancelled"
		}
		fmt.Fprintf(out, "Workday sample attempts=%d limit=%d stop=%s\n", check.Attempts, check.Limit, check.StopReason)
		if report == "" {
			fmt.Fprintln(os.Stderr, "missing Workday check report path")
			return 1
		}
	} else if runErr != nil && !errors.Is(runErr, crawl.ErrAgeSweep) {
		fmt.Fprintln(os.Stderr, "crawl failed")
		return 1
	}
	fmt.Fprintln(out, sum.String())
	for _, failed := range sum.Failures {
		fmt.Fprintf(out, "failed platform=%s board=%q company=%q reason=%s\n", failed.Platform, crawl.LogBoardKey(failed.Board), failed.Company, failed.Reason)
	}
	if report != "" {
		data, err := json.MarshalIndent(sum, "", "  ")
		if err != nil {
			return 1
		}
		if err := os.WriteFile(report, data, 0600); err != nil { // #nosec G703 -- explicit operator report path.
			fmt.Fprintln(os.Stderr, "cannot write crawl report")
			return 1
		}
	}
	for _, name := range sum.Truncated {
		fmt.Fprintf(out, "truncated %s\n", name)
	}
	for _, f := range sum.Robots {
		fmt.Fprintf(out, "robots host=%s status=%d disallow_all=%v crawl_delay=%s cache_hit=%t cache_error=%t error=%s\n", f.Host, f.Status, f.DisallowAll, f.CrawlDelay, f.CacheHit, f.CacheError, f.Error)
	}
	fmt.Fprintf(out, "drop_location=%d drop_tech=%d\n", sum.DropLocation, sum.DropTech)
	if ctx.Err() != nil {
		fmt.Fprintln(os.Stderr, "crawl interrupted:", ctx.Err())
		return 1
	}
	if runErr != nil || (sum.WorkdayCheck != nil && sum.WorkdayCheck.StopReason != "complete") {
		return 1
	}
	return 0
}

func runSeeds(args []string) int {
	if len(args) == 0 || args[0] != "verify" {
		usage()
		return 2
	}
	fs := flag.NewFlagSet("seeds verify", flag.ContinueOnError)
	seedPath := fs.String("seed", "", "seed csv")
	keep := fs.String("keep", "", "export quality-screened candidates for discovery review (requires --count-tech)")
	careerPages := fs.Int("career-pages", 100, "career page limit per run (JSON-LD cap 200, Freshteam cap 40, Teamtailor cap 50)")
	report := fs.String("report", "", "write every verification result as JSON")
	httpReport := fs.String("http-report", "", "write verification HTTP status counts by host as JSON")
	countTech := fs.Bool("count-tech", false, "count all confirmed India tech jobs by employment type")
	checkpoint := fs.String("checkpoint", "", "append completed verification results as JSONL")
	workers := fs.Int("workers", 8, "concurrent board verification tasks (maximum 32)")
	platformName := fs.String("platform", "", "only this platform")
	limit := fs.Int("limit", 0, "max boards")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *keep != "" && !*countTech {
		fmt.Fprintln(os.Stderr, "--keep requires --count-tech. Witness verification cannot qualify a board.")
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	signer, err := cfg.CrawlerSigner()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	path := cfg.SeedPath
	if *seedPath != "" {
		path = *seedPath
	}
	boards, err := seed.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read seed list")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var progress *json.Encoder
	if *checkpoint != "" {
		f, openErr := os.OpenFile(*checkpoint, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600) // #nosec G304 G703 -- explicit operator checkpoint filename.
		if openErr != nil {
			fmt.Fprintln(os.Stderr, "cannot open verification checkpoint")
			return 1
		}
		defer f.Close()
		progress = json.NewEncoder(f)
	}
	var checkpointErr error
	client := newClient(cfg, signer)
	lines, err := crawl.Verify(ctx, crawl.Options{
		Client: client, Seeds: boards,
		Platform: strings.ToLower(*platformName), Limit: *limit,
		WorkdayPages: cfg.WorkdayPageCap, SRPages: cfg.SRPageCap,
		CareerPages: *careerPages, CountTech: *countTech, VerifyWorkers: *workers,
		OnVerify: func(line crawl.VerifyLine) {
			verifyMu.Lock()
			defer verifyMu.Unlock()
			if ctx.Err() != nil {
				return
			}
			if progress != nil {
				if checkpointErr = progress.Encode(line); checkpointErr != nil {
					stop()
					return
				}
			}
			techField, quality := "tech_witness", ""
			if s := line.Sample; s != nil {
				techField = "india_tech"
				reason := line.AdmissionReason(time.Now())
				if reason == "" {
					reason = "quality_pass"
				}
				quality = fmt.Sprintf(" distinct=%d duplicates=%d outside_india=%d unresolved_location=%d india_unsure=%d india_other=%d complete=%v admission=%s",
					s.Distinct, s.Duplicates, s.OutsideIndia, s.UnresolvedLocation, s.Unsure, s.Other, s.Complete, reason)
			}
			fmt.Printf("%s %s %s india=%d %s=%d total=%d truncated=%v%s %s\n", line.Status, line.Board.Platform, line.Board.Key(), line.India, techField, line.Tech, line.Total, line.Truncated, quality, line.Detail)
		},
	})
	if checkpointErr != nil {
		fmt.Fprintln(os.Stderr, "cannot write verification checkpoint")
		return 1
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "verify failed")
		return 1
	}
	var ok, dead, empty, robots int
	for _, line := range lines {
		switch line.Status {
		case "ok":
			ok++
		case "empty":
			empty++
		case "robots", "robots_unavailable":
			robots++
		default:
			dead++
		}
	}
	fmt.Printf("verify ok=%d empty=%d dead=%d robots=%d\n", ok, empty, dead, robots)
	if *httpReport != "" {
		data, err := json.MarshalIndent(client.Metrics(), "", "  ")
		if err != nil {
			return 1
		}
		if err := os.WriteFile(*httpReport, data, 0600); err != nil { // #nosec G703 -- explicit operator report path.
			return 1
		}
	}
	if *report != "" {
		data, err := json.MarshalIndent(lines, "", "  ")
		if err != nil {
			return 1
		}
		if err := os.WriteFile(*report, data, 0600); err != nil { // #nosec G703 -- explicit operator report path.
			fmt.Fprintln(os.Stderr, "cannot write verification report")
			return 1
		}
	}
	if *keep != "" {
		kept := screenedCandidates(lines, time.Now())
		if err := seed.Write(*keep, kept); err != nil {
			fmt.Fprintln(os.Stderr, "cannot write kept boards")
			return 1
		}
		fmt.Printf("wrote %d candidates for discovery identity and budget checks\n", len(kept))
	}
	return 0
}

// --keep exports a candidate list. It has no seed baseline or runtime budget
// and cannot replace the discovery promotion step.
func screenedCandidates(lines []crawl.VerifyLine, now time.Time) []seed.Board {
	counts := map[seed.ReportBoard]int{}
	key := func(b seed.Board) seed.ReportBoard {
		k := b.ReportBoard()
		k.Key = strings.ToLower(k.Key)
		return k
	}
	for _, line := range lines {
		counts[key(line.Board)]++
	}
	var kept []seed.Board
	for _, line := range lines {
		if counts[key(line.Board)] == 1 && line.AdmissionReason(now) == "" {
			kept = append(kept, line.Board)
		}
	}
	return kept
}

func openDB() (config.Config, *store.Store, error) {
	return openDBContext(context.Background())
}

func openDBContext(ctx context.Context) (config.Config, *store.Store, error) {
	cfg, err := config.Load()
	if err != nil {
		return cfg, nil, err
	}
	if err := cfg.RequireDatabase(); err != nil {
		return cfg, nil, err
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	return cfg, st, err
}

func newClient(cfg config.Config, signer *httpclient.WebBotAuth) *httpclient.Client {
	return httpclient.New(httpclient.Options{
		UserAgent:         version.UserAgent,
		GlobalConcurrency: cfg.GlobalConcurrency,
		HostConcurrency:   cfg.HostConcurrency,
		HostRPS:           cfg.HostRPS,
		Timeout:           time.Duration(cfg.HTTPTimeoutSec) * time.Second,
		MaxRetries:        cfg.MaxRetries,
		RetryAfterMax:     time.Duration(cfg.RetryAfterMaxSec) * time.Second,
		WorkdayGap:        time.Duration(cfg.WorkdayGapMillis) * time.Millisecond,
		EightfoldGap:      time.Duration(cfg.EightfoldGapMillis) * time.Millisecond,
		RobotsCacheDir:    cfg.RobotsCacheDir,
		WebBotAuth:        signer,
	})
}

func ping(rawURL string, signer *httpclient.WebBotAuth) {
	if rawURL == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil) // #nosec G107 -- optional healthchecks URL from the environment, never logged.
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthchecks ping failed")
		return
	}
	req.Header.Set("User-Agent", version.UserAgent)
	client := http.DefaultClient
	if signer != nil {
		wire := http.DefaultTransport.(*http.Transport).Clone()
		wire.DisableKeepAlives = true
		client = &http.Client{Transport: signer.Transport(wire)}
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthchecks ping failed")
		return
	}
	if err := resp.Body.Close(); err != nil || resp.StatusCode >= 300 {
		fmt.Fprintln(os.Stderr, "healthchecks ping failed")
	}
}

func runFoldedJobs(args []string) int {
	if len(args) != 1 || args[0] != "--dry-run" {
		usage()
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, st, err := openDBContext(ctx)
	if err == nil {
		defer st.Close()
		enc := json.NewEncoder(os.Stdout)
		err = st.FoldedJobs(ctx, func(r store.FoldedCompany) error { return enc.Encode(r) })
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func runPublicationDates(args []string) int {
	fs := flag.NewFlagSet("publication-dates", flag.ContinueOnError)
	id := fs.Int64("board-id", 0, "one enabled board ID in the active seed roster")
	after := fs.Int64("after-source-id", 0, "exclusive job_sources.id cursor")
	limit := fs.Int("limit", 20, "source rows (1 to 40)")
	apply := fs.Bool("apply", false, "commit eligible dates only (default preview)")
	stored := fs.Bool("stored-only", false, "use only retained job text, no network reader")
	partial := fs.Bool("partial-json", false, "review exact legacy evidence on incomplete careerpage JSON lists only")
	review := fs.String("review", "", "partial JSON preview token, required with --partial-json --apply")
	undo := fs.Int64("undo-batch", 0, "restore one applied board batch (requires --apply)")

	if fs.Parse(args) != nil || fs.NArg() != 0 || *id <= 0 || *after < 0 || *limit < 1 || *limit > 40 || *undo < 0 || *undo > 0 && (!*apply || *stored || *after != 0) ||
		*partial && (*stored || *undo != 0 || !crawl.ValidJSONReview(*apply, *review)) || !*partial && *review != "" {
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cfg, st, err := openDBContext(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database unavailable")
		return 1
	}
	defer st.Close()
	if *undo > 0 {
		n, err := st.UndoPublication(ctx, *id, *undo)
		if err != nil {
			fmt.Fprintln(os.Stderr, "undo failed, check original batch and current dates")
			return 1
		}
		if err := json.NewEncoder(os.Stdout).Encode(map[string]int{"restored": n}); err != nil {
			return 1
		}
		return 0
	}
	roster, err := seed.Load(cfg.SeedPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed unavailable")
		return 1
	}
	b, err := st.PublicationBoard(ctx, *id, roster)
	if err != nil {
		fmt.Fprintln(os.Stderr, "board unavailable")
		return 1
	}
	var rows []store.PublicationRow
	var token string
	if *stored {
		rows, err = st.StoredPublication(ctx, b, *id, *after, *limit, *apply)
	} else {
		signer, signErr := cfg.CrawlerSigner()
		if signErr != nil {
			fmt.Fprintln(os.Stderr, "signing configuration unavailable")
			return 1
		}
		opt := crawl.Options{Client: newClient(cfg, signer), CareerPages: 100}
		if *partial {
			rows, token, err = crawl.PartialJSONPublication(ctx, st, opt, b, *id, *after, *limit, *apply, *review)
		} else {
			rows, err = crawl.PublicationBatch(ctx, st, opt, b, *id, *after, *limit, *apply)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "publication batch failed, retain previous cursor")
		return 1
	}
	counts := store.CountPublication(b.Platform, rows)
	if !*apply {
		counts.Review = token
	}
	if err := json.NewEncoder(os.Stderr).Encode(counts); err != nil {
		return 1
	}
	if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
		return 1
	}
	return 0
}

func runDateCheck(args []string) int {
	// Leave room for executable mappings, stacks and non-Go allocations.
	prior := debug.SetMemoryLimit(-1)
	if prior > 120<<20 {
		debug.SetMemoryLimit(120 << 20)
		defer debug.SetMemoryLimit(prior)
	}
	fs := flag.NewFlagSet("date-check", flag.ContinueOnError)
	state := fs.String("state", "", "compressed baseline")
	report := fs.String("report", "", "full JSON report")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *state == "" {
		fmt.Fprintln(os.Stderr, "usage: naukri247 date-check --state FILE [--report FILE]")
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, s, err := openDBContext(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "date-check: database connection failed")
		return 1
	}
	defer s.Close()
	summary, dirty, err := s.DateCheck(ctx, *state, *report)
	if err != nil {
		fmt.Fprintln(os.Stderr, "date-check:", err)
		return 1
	}
	fmt.Println(summary)
	if dirty {
		return 3
	}
	return 0
}

func runSecondJudge(args []string) int {
	if len(args) != 1 {
		usage()
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, s, err := openDBContext(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "second-judge: database connection failed")
		return 1
	}
	defer s.Close()
	switch args[0] {
	case "preview":
		err = s.PreviewSecondJudge(ctx, os.Stdout)
	case "enable", "disable":
		var n int64
		n, err = s.SetSecondJudge(ctx, args[0] == "enable")
		if err == nil {
			fmt.Printf("second-judge %s changed=%d\n", args[0], n)
		}
	default:
		usage()
		return 2
	}
	if err != nil {
		if strings.HasPrefix(args[0], "preview") {
			fmt.Fprintln(os.Stderr, "second-judge preview:", previewFailure(err))
			return 1
		}
		fmt.Fprintln(os.Stderr, "second-judge: operation failed")
		return 1
	}
	return 0
}

func runOldJobs(args []string) int {
	if len(args) != 1 {
		usage()
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, s, err := openDBContext(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "old-jobs: database connection failed")
		return 1
	}
	defer s.Close()
	switch args[0] {
	case "preview", "preview-disable":
		err = s.PreviewOldJobs(ctx, os.Stdout, args[0] == "preview-disable")
	case "enable", "disable":
		var n int64
		n, err = s.SyncOldJobs(ctx, args[0])
		if err == nil {
			fmt.Printf("old-jobs %s changed=%d\n", args[0], n)
		}
	default:
		usage()
		return 2
	}
	if err != nil {
		if strings.HasPrefix(args[0], "preview") {
			fmt.Fprintln(os.Stderr, "old-jobs preview:", previewFailure(err))
			return 1
		}
		fmt.Fprintln(os.Stderr, "old-jobs: operation failed")
		return 1
	}
	return 0
}

// Keep database messages and row contents out of CLI diagnostics.
func previewFailure(err error) string {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	case errors.Is(err, context.Canceled):
		return "request canceled"
	case errors.As(err, &pgErr):
		if pgErr.Code == "57014" {
			return "database query canceled or timed out"
		}
		return "database query failed (SQLSTATE " + pgErr.Code + ")"
	default:
		return "could not read or write the complete preview"
	}
}
