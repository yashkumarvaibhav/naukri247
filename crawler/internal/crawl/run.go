// Package crawl runs one polite pass over the seed list and stores what it keeps.
package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/ashby"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/eightfold"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/freshteam"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/greenhouse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/keka"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/lever"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/phenom"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/recruitee"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/smartrecruiters"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/teamtailor"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/workable"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/workday"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/zohorecruit"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Leave room for database work over the ~115 ms India-to-Azure round trip.
const saveRunTimeout = 60 * time.Second

// Bound both the queue and total elapsed time added by a network outage.
// Existing robots and rate-limit retries keep the original run deadline.
const (
	maxTransportRetries = 64
	transportWindow     = 2 * time.Minute
)

// Applier is the jobs schema. A nil applier means JSONL-only, with no database writes.
type Applier interface {
	LoadCompanyLadder(context.Context, time.Time) (*extract.CompanyLadder, error)
	LoadEmployerBoilerplate(ctx context.Context, companyID, boardID int64, refreshedSourceIDs []string) (jd.Boilerplate, error)
	EnsureBoard(ctx context.Context, company, domain, platform, token, tenant, site, wd string, india bool) (int64, int64, error)
	BoardETag(ctx context.Context, boardID int64) (string, string, error)
	KnownSources(ctx context.Context, boardID int64) (map[string]store.SourceInfo, error)
	ListExclusions(ctx context.Context, boardID int64) ([]string, error)
	ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error)
	MarkBoardFailure(ctx context.Context, boardID int64, status, msg string) error
	NoteBoardEffort(ctx context.Context, boardID int64, duration time.Duration, requests int) error
	SaveRun(ctx context.Context, r store.RunRecord) error
}

// Options is one crawl or verify invocation.
type Options struct {
	transportRetries    *atomic.Int64
	beforePlaceRechecks func() // release the worker while sibling boards finish new details

	careerDetails *sync.Map // company domain -> *careerpage.DetailBudget, shared across boards and retries
	Client        *httpclient.Client
	Applier       Applier
	Seeds         []seed.Board
	Platform      string
	Board         string
	Limit         int
	JSONL         string
	Decisions     string
	// RecoverPublicationDates is an explicit bounded pass. It omits
	// If-None-Match and may read one detail page for an already stored
	// Freshteam or Zoho listing whose publication date is null. A normal
	// crawl does not add that request.
	RecoverPublicationDates bool
	BaseURL                 string
	WorkdayPages            int
	SRPages                 int
	CareerPages             int
	Out                     io.Writer
	// OnVerify, when set, is called as each seed board finishes.
	OnVerify func(VerifyLine)
	// LeaseInterval overrides the production heartbeat gap in tests.
	// Zero uses CatalogLeaseBeat. A value at or above the lease TTL is ignored.
	LeaseInterval time.Duration
	// CountTech reports every confirmed India tech posting and its job type.
	CountTech        bool
	VerifyWorkers    int
	ScheduledCohorts bool
	workdayShares    map[seed.Board]*workdayShare
	workdayNow       func() time.Time
	budget           *detailBudget
	recheck          *recheckBudget
	decLog           *decisionLog
	latePass         bool
	ladder           *extract.CompanyLadder
}

// Summary is the line printed at the end of a crawl.
type Summary struct {
	BoardsOK          int
	BoardsNotModified int
	BoardsFailed      int
	Challenged        int
	Failures          []BoardFailure
	Deferred429       []BoardFailure
	DeferredRobots    []BoardFailure
	DeferredTransport []BoardFailure
	Platforms         map[string]PlatformSummary
	Seen              int
	Kept              int
	New               int
	Updated           int
	Merged            int
	Expired           int
	DropLocation      int
	DropTech          int
	EmptyJDAttachment int
	DecisionRows      int
	Bytes             int64
	Duration          time.Duration
	BoardsTruncated   int
	Truncated         []string
	Robots            []httpclient.Finding
	HTTP              map[string]httpclient.HostMetrics
	BoardEffort       []BoardEffort
	// WorkdayCurl is the curl program's version line when Workday ran (D-100).
	WorkdayCurl       string `json:",omitempty"`
	WebBotAuthSigning bool
	// Paused is a scheduled run that honored crawl_scheduled and did not fetch.
	Paused bool `json:",omitempty"`
	// Partial is a graceful stop after in-flight boards finished.
	Partial bool `json:",omitempty"`
}

type PlatformSummary struct {
	Scheduled, OK, NotModified, Failed, Truncated           int
	Deferred429, LateRetried, LateRecovered                 int
	DeferredRobots, RobotsRetried, RobotsRecovered          int
	DeferredTransport, TransportRetried, TransportRecovered int
	Challenged                                              int
}

func (s Summary) String() string {
	return fmt.Sprintf("boards_ok=%d boards_304=%d boards_failed=%d boards_truncated=%d seen=%d kept=%d new=%d updated=%d merged=%d expired=%d bytes=%d duration=%s empty_jd_attachment=%d decisions=%d web_bot_auth_signing=%t challenged=%d",
		s.BoardsOK, s.BoardsNotModified, s.BoardsFailed, s.BoardsTruncated, s.Seen, s.Kept, s.New, s.Updated, s.Merged, s.Expired, s.Bytes, s.Duration.Round(time.Second), s.EmptyJDAttachment, s.DecisionRows, s.WebBotAuthSigning, s.Challenged)
}

// BoardFailure reports a failed board or a refused optional detail read.
type BoardFailure struct {
	Company  string
	Platform string
	Board    string
	Reason   string
	Note     string `json:",omitempty"`
}

// LogBoardKey omits query and user information from URL-based board labels.
// The structured receipt needs the original key for roster matching.
func LogBoardKey(key string) string {
	if !strings.Contains(key, "://") {
		return key
	}
	u, err := url.Parse(key)
	if err != nil {
		return "[invalid URL]"
	}
	u.User, u.RawQuery, u.ForceQuery, u.Fragment = nil, "", false, ""
	return u.String()
}

type BoardEffort struct {
	Platform, Board string
	Requests        int
	Duration        time.Duration
	ListedTotal     *int     `json:",omitempty"`
	EmptyList       bool     `json:",omitempty"`
	DetailIssues    []string `json:",omitempty"`
}

type boardResult struct {
	ok, notModified               bool
	completeRead                  bool
	refusal                       string
	failure                       BoardFailure
	detailFailure                 BoardFailure
	truncated                     bool
	name                          string
	seen, kept, dropLoc, dropTech int
	listedTotal                   *int
	emptyList                     bool
	detailIssues                  []string
	new, updated, expired, merged int
	line                          string
	retryAt                       time.Time
	retryErr                      error
	retryRobots                   string
	listTransport                 bool
	requests                      int
	duration                      time.Duration
	failedBoardID                 int64
	failureStatus, failureMessage string
	emptyJDAttachment             int
	stopped                       bool
}

type boardOutcome struct {
	board seed.Board
	boardResult
	lateAttempted bool
}

func (p *PlatformSummary) countLate(out io.Writer, r boardOutcome, first boardResult) {
	recovered := (r.ok && !r.truncated) || r.notModified
	if first.listTransport {
		p.DeferredTransport++
		if r.lateAttempted {
			p.TransportRetried++
			label := r.board.Platform + "/" + LogBoardKey(first.failure.Board)
			fmt.Fprintf(out, "%s status=retried_transport reason=%s\n", label, first.failureStatus)
			if recovered {
				p.TransportRecovered++
				fmt.Fprintf(out, "%s status=recovered_transport reason=%s\n", label, first.failureStatus)
			}
		}
		return
	}
	category := first.retryRobots
	if category == "" {
		p.Deferred429++
		if r.lateAttempted {
			p.LateRetried++
			if recovered {
				p.LateRecovered++
			}
		}
		return
	}
	p.DeferredRobots++
	if !r.lateAttempted {
		return
	}
	p.RobotsRetried++
	label := r.board.Platform + "/" + LogBoardKey(boardKey(r.board))
	fmt.Fprintf(out, "%s status=retried_robots robots_failure=%s\n", label, category)
	if recovered {
		p.RobotsRecovered++
		fmt.Fprintf(out, "%s status=recovered_robots robots_failure=%s\n", label, category)
	}
}

// ErrAgeSweep means the crawl completed and its summary can still be reported.
var ErrAgeSweep = errors.New("posting age sweep failed")

// Run fetches every selected board, keeps India tech jobs, and stores them.
func Run(ctx context.Context, opt Options) (Summary, error) {
	opt.transportRetries = new(atomic.Int64)
	opt.careerDetails = new(sync.Map)
	if opt.Out == nil {
		opt.Out = os.Stdout
	}
	started := time.Now()
	opt.budget = &detailBudget{}
	opt.recheck = &recheckBudget{}
	boards := selectBoards(opt.Seeds, opt.Platform, opt.Board, opt.Limit)
	if opt.ScheduledCohorts {
		paused, err := scheduledPaused(ctx, opt)
		if err != nil {
			return Summary{}, err
		}
		if paused {
			fmt.Fprintln(opt.Out, "crawl_scheduled paused")
			return Summary{Paused: true, Duration: time.Since(started)}, nil
		}
		boards = selectScheduledCohorts(boards, started)
	}
	boards, err := omitBlocked(ctx, opt, boards)
	if err != nil {
		return Summary{}, err
	}
	if len(boards) > 0 && opt.Applier != nil {
		var err error
		opt.ladder, err = opt.Applier.LoadCompanyLadder(ctx, started)
		if err != nil {
			return Summary{}, err
		}
	}
	if opt.Decisions != "" {
		log, err := newDecisionLog(opt.Decisions)
		if err != nil {
			return Summary{}, err
		}
		opt.decLog = log
		defer func() {
			if err := log.Close(); err != nil {
				fmt.Fprintf(opt.Out, "decisions file: %v\n", err)
			}
		}()
	}
	var enc *lockedJSON
	if opt.JSONL != "" {
		f, err := os.Create(opt.JSONL) // #nosec G304 G703 -- path is the --jsonl flag.
		if err != nil {
			return Summary{}, err
		}
		defer f.Close()
		enc = &lockedJSON{enc: json.NewEncoder(f)}
	}
	if opt.BaseURL != "" {
		ctx = platform.WithBaseURL(ctx, opt.BaseURL)
	}
	n := len(boards)
	if n == 0 {
		return Summary{Duration: time.Since(started)}, nil
	}
	// The lease covers this process only. A schedule slot, an empty pass, and a
	// file-only verify never reach here with a catalog writer.
	var stopID atomic.Int64
	var stopMu sync.Mutex
	endLease := beginCatalogLease(ctx, opt)
	defer endLease()
	defer finishGracefulStop(ctx, opt, &stopID)
	sum := Summary{Platforms: make(map[string]PlatformSummary)}
	var recorded []store.RunBoard
	stopNow := func() bool {
		if !watchesStop(opt) {
			return false
		}
		stopMu.Lock()
		defer stopMu.Unlock()
		if stopID.Load() != 0 {
			return true
		}
		claimer, ok := opt.Applier.(interface {
			ClaimGracefulStop(context.Context) (int64, bool, error)
		})
		if !ok {
			return false
		}
		id, claimed, err := claimer.ClaimGracefulStop(ctx)
		if err != nil {
			fmt.Fprintln(opt.Out, "graceful stop check failed")
			return false
		}
		if !claimed {
			return false
		}
		stopID.Store(id)
		return true
	}
	deferred := make(map[seed.Board]boardResult)
	count := func(r boardOutcome, late bool) {
		platform := sum.Platforms[r.board.Platform]
		platform.Scheduled++
		if late {
			first := deferred[r.board]
			platform.countLate(opt.Out, r, first)
			// Use the run context even if the shorter transport window
			// expired. A skipped retry still owes the first failure mark.
			if r.failureStatus != "" {
				recordFailure(ctx, opt, first.failedBoardID, r.failureStatus, r.failureMessage)
			}
		}
		fmt.Fprintln(opt.Out, r.line)
		if r.ok {
			sum.BoardsOK++
			platform.OK++
		}
		if r.notModified {
			sum.BoardsNotModified++
			platform.NotModified++
		}
		// A refused optional page belongs in diagnostics. Only a failed
		// listing counts against completed boards and stored run totals.
		failure := r.failure
		if failure.Reason != "" {
			sum.BoardsFailed++
			platform.Failed++
		} else {
			failure = r.detailFailure
		}
		if failure.Reason != "" {
			sum.Failures = append(sum.Failures, failure)
		}
		if failure.Reason == "challenged" {
			sum.Challenged++
			platform.Challenged++
		}
		sum.BoardEffort = append(sum.BoardEffort, BoardEffort{
			Platform: r.board.Platform, Board: boardKey(r.board), Requests: r.requests, Duration: r.duration, ListedTotal: r.listedTotal,
			EmptyList: r.emptyList, DetailIssues: r.detailIssues,
		})
		sum.Seen += r.seen
		sum.Kept += r.kept
		sum.New += r.new
		sum.Updated += r.updated
		sum.Merged += r.merged
		sum.Expired += r.expired
		sum.EmptyJDAttachment += r.emptyJDAttachment
		sum.DropLocation += r.dropLoc
		sum.DropTech += r.dropTech
		if r.truncated {
			sum.BoardsTruncated++
			platform.Truncated++
			sum.Truncated = append(sum.Truncated, r.name)
		}
		sum.Platforms[r.board.Platform] = platform
		recorded = append(recorded, boardRecord(r))
	}
	intake := workdayIntake{now: opt.workdayNow}
	opt.workdayShares = intake.shares(ctx, opt.Applier, boards)
	var ef eightfoldIntake
	var lateBoards []seed.Board
	for r := range runBoardPass(boards, func(b seed.Board, wait func()) boardOutcome {
		opt := opt
		opt.beforePlaceRechecks = wait
		if stopNow() {
			return boardOutcome{board: b, boardResult: boardResult{
				stopped: true,
				line:    fmt.Sprintf("%s status=stopped", boardLabel(b)),
			}}
		}
		if b.Platform == platform.Eightfold {
			return boardOutcome{board: b, boardResult: ef.run(ctx, opt, b, enc)}
		}
		w := opt.workdayShares[b]
		if w != nil && w.unfinished && (w.skip != "" || intake.err != nil) {
			reason := w.skip
			if intake.err != nil {
				reason = "workday_storage"
			}
			return boardOutcome{board: b, boardResult: failedResult(b, "skipped", reason)}
		}
		result := crawlOne(ctx, opt, b, enc)
		if w != nil {
			intake.record(ctx, b, w, &result)
		}
		return boardOutcome{board: b, boardResult: result}
	}) {
		if r.stopped {
			sum.Partial = true
			fmt.Fprintln(opt.Out, r.line)
			continue
		}
		if r.retryErr != nil {
			if r.listTransport {
				fmt.Fprintf(opt.Out, "%s/%s status=deferred_transport reason=%s\n", r.board.Platform, LogBoardKey(r.failure.Board), r.failure.Reason)
				sum.DeferredTransport = append(sum.DeferredTransport, r.failure)
			} else if r.retryRobots != "" {
				fmt.Fprintf(opt.Out, "%s/%s status=deferred_robots reason=%s robots_failure=%s\n", r.board.Platform, LogBoardKey(r.failure.Board), r.failure.Reason, r.retryRobots)
				sum.DeferredRobots = append(sum.DeferredRobots, r.failure)
			} else {
				fmt.Fprintf(opt.Out, "%s/%s status=deferred_429 reason=%s\n", r.board.Platform, LogBoardKey(r.board.Key()), r.failure.Reason)
				sum.Deferred429 = append(sum.Deferred429, r.failure)
			}
			deferred[r.board] = r.boardResult
			lateBoards = append(lateBoards, r.board)
			continue
		}
		count(r, false)
	}
	if stopID.Load() != 0 {
		sum.Partial = true
		for _, b := range lateBoards {
			count(boardOutcome{board: b, boardResult: deferred[b]}, true)
		}
	} else if len(lateBoards) > 0 {
		opt.latePass = true
		opt.Client.RecheckLateRobots()
		transportCtx, cancel := context.WithTimeout(ctx, transportWindow)
		defer cancel()
		for r := range runBoardPass(lateBoards, func(b seed.Board, wait func()) boardOutcome {
			opt := opt
			opt.beforePlaceRechecks = wait
			first := deferred[b]
			if err := opt.Client.RetryChallenge(first.retryErr); err != nil {
				result := failBoard(ctx, opt, first.failedBoardID, b, err)
				result.requests, result.duration = first.requests, first.duration
				return boardOutcome{board: b, boardResult: result}
			}
			attemptCtx := ctx
			if first.listTransport {
				attemptCtx = transportCtx
			}
			if !opt.Client.WaitForLateRetry(attemptCtx, first.retryAt) || stopNow() || attemptCtx.Err() != nil {
				return boardOutcome{board: b, boardResult: first}
			}
			if w := opt.workdayShares[b]; w != nil && w.unfinished && intake.err != nil {
				return boardOutcome{board: b, boardResult: first}
			}
			result := crawlOne(attemptCtx, opt, b, enc)
			if w := opt.workdayShares[b]; w != nil {
				intake.record(ctx, b, w, &result)
			}
			// A shared robots result can settle a board without a wire request of its own.
			lateAttempted := first.retryRobots != "" || result.requests > 0
			result.requests += first.requests
			result.duration += first.duration
			return boardOutcome{board: b, boardResult: result, lateAttempted: lateAttempted}
		}) {
			count(r, true)
		}
	}
	sort.Slice(sum.Failures, func(i, j int) bool {
		a, b := sum.Failures[i], sum.Failures[j]
		return a.Platform+"/"+a.Board < b.Platform+"/"+b.Board
	})
	sort.Slice(sum.Deferred429, func(i, j int) bool {
		a, b := sum.Deferred429[i], sum.Deferred429[j]
		return a.Platform+"/"+a.Board < b.Platform+"/"+b.Board
	})
	sort.Slice(sum.DeferredRobots, func(i, j int) bool {
		a, b := sum.DeferredRobots[i], sum.DeferredRobots[j]
		return a.Platform+"/"+a.Board < b.Platform+"/"+b.Board
	})
	sort.Slice(sum.DeferredTransport, func(i, j int) bool {
		a, b := sum.DeferredTransport[i], sum.DeferredTransport[j]
		return a.Platform+"/"+a.Board < b.Platform+"/"+b.Board
	})
	sort.Strings(sum.Truncated)
	sort.Slice(sum.BoardEffort, func(i, j int) bool {
		a, b := sum.BoardEffort[i], sum.BoardEffort[j]
		return a.Platform+"/"+a.Board < b.Platform+"/"+b.Board
	})
	sum.Duration = time.Since(started)
	if opt.decLog != nil {
		sum.DecisionRows = opt.decLog.N()
	}
	if opt.Client != nil {
		sum.Bytes = opt.Client.BytesDownloaded()
		sum.Robots = opt.Client.Findings()
		sum.HTTP = opt.Client.Metrics()
		sum.WorkdayCurl = opt.Client.CurlVersion()
		sum.WebBotAuthSigning = opt.Client.WebBotAuthEnabled()
		sort.Slice(sum.Robots, func(i, j int) bool { return sum.Robots[i].Host < sum.Robots[j].Host })
	}
	if stopID.Load() != 0 {
		sum.Partial = true
	}
	if opt.Applier != nil {
		notes := fmt.Sprintf("empty_jd_attachment=%d decisions=%d", sum.EmptyJDAttachment, sum.DecisionRows)
		if sum.Partial {
			notes += " partial=graceful_stop"
		}
		record := store.RunRecord{
			Started: started, Seen: sum.Seen, Kept: sum.Kept,
			BoardsOK: sum.BoardsOK, BoardsNotModified: sum.BoardsNotModified, BoardsFailed: sum.BoardsFailed,
			New: sum.New, Updated: sum.Updated, Expired: sum.Expired, Bytes: sum.Bytes,
			DropLocation: sum.DropLocation, DropTech: sum.DropTech, Duration: sum.Duration,
			Notes:          notes,
			CatalogRefresh: ctx.Err() == nil && !sum.Partial && catalogRefresh(opt, n, sum),
			Partial:        sum.Partial,
			Boards:         recorded,
		}
		// Freeze the crawl result before maintenance. Keep the sweep before
		// publication of catalog freshness, but always save the completed run.
		var sweepErr error
		if st, ok := opt.Applier.(interface {
			SyncOldJobs(context.Context, string) (int64, error)
		}); ok && ctx.Err() == nil {
			changed, err := st.SyncOldJobs(ctx, "sync")
			if err != nil {
				fmt.Fprintln(opt.Out, "posting age sweep failed. Check migration 052 and database availability. The next crawl will retry.")
				sweepErr = ErrAgeSweep
			} else {
				fmt.Fprintf(opt.Out, "old-jobs changed=%d\n", changed)
			}
		}
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveRunTimeout)
		defer cancel()
		if err := opt.Applier.SaveRun(saveCtx, record); err != nil {
			err = fmt.Errorf("save crawl run: %w", err)
			fmt.Fprintln(opt.Out, err)
			return sum, errors.Join(err, sweepErr, intake.err)
		}
		return sum, errors.Join(sweepErr, intake.err)
	}
	return sum, nil
}

func watchesStop(opt Options) bool {
	return opt.Platform == "" && opt.Board == "" && opt.Limit <= 0
}

func finishGracefulStop(ctx context.Context, opt Options, stopID *atomic.Int64) {
	id := stopID.Load()
	if id == 0 || opt.Applier == nil {
		return
	}
	finisher, ok := opt.Applier.(interface {
		FinishControl(context.Context, int64, string, string) error
	})
	if !ok {
		return
	}
	finCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = finisher.FinishControl(finCtx, id, "done", "partial")
}

func scheduledPaused(ctx context.Context, opt Options) (bool, error) {
	reader, ok := opt.Applier.(interface {
		CrawlScheduledPaused(context.Context) (bool, error)
	})
	if !ok || opt.Applier == nil {
		return false, nil
	}
	return reader.CrawlScheduledPaused(ctx)
}

func omitBlocked(ctx context.Context, opt Options, boards []seed.Board) ([]seed.Board, error) {
	if len(boards) == 0 {
		return boards, nil
	}
	single, hasSingle := opt.Applier.(interface {
		BoardCrawlBlock(context.Context, string, string, string, string) (string, error)
	})
	var reasons []string
	if bulk, ok := opt.Applier.(interface {
		BoardCrawlBlocks(context.Context, []seed.Board) ([]string, error)
	}); ok {
		var err error
		reasons, err = bulk.BoardCrawlBlocks(ctx, boards)
		if err != nil {
			return nil, err
		}
		if len(reasons) != len(boards) {
			return nil, fmt.Errorf("got %d block reasons for %d boards", len(reasons), len(boards))
		}
	} else if !hasSingle {
		return boards, nil
	}
	out := make([]seed.Board, 0, len(boards))
	for i, b := range boards {
		var reason string
		if reasons != nil {
			reason = reasons[i]
		} else {
			var err error
			reason, err = single.BoardCrawlBlock(ctx, b.Platform, b.Token, b.Tenant, b.Site)
			if err != nil {
				return nil, err
			}
		}
		if reason != "" {
			fmt.Fprintf(opt.Out, "%s status=skipped reason=%s\n", boardLabel(b), reason)
			continue
		}
		out = append(out, b)
	}
	return out, nil
}

func boardRecord(r boardOutcome) store.RunBoard {
	rec := store.RunBoard{
		Company: r.board.Company, Platform: r.board.Platform, Board: boardKey(r.board),
		Outcome: "ok", New: r.new, Updated: r.updated, Closed: r.expired,
	}
	if r.failure.Reason != "" {
		rec.Outcome = "failed"
		rec.Reason = r.failure.Reason
		rec.New, rec.Updated, rec.Closed = 0, 0, 0
	} else if r.notModified {
		rec.Outcome = "not_modified"
	}
	if r.truncated && rec.Reason == "" {
		rec.Reason = "truncated"
	}
	return rec
}

func runBoardPass(boards []seed.Board, run func(seed.Board, func()) boardOutcome) <-chan boardOutcome {
	regular, workday, keka, zoho, eightfold := splitBoards(boards)
	results := make(chan boardOutcome, len(boards))
	var wg sync.WaitGroup
	start := func(queue []seed.Board, workers int) {
		jobs := make(chan seed.Board, len(queue))
		for _, board := range queue {
			jobs <- board
		}
		close(jobs)
		for range min(len(queue), workers) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for board := range jobs {
					results <- run(board, nil)
				}
			}()
		}
	}
	// A waiting board must not occupy the worker that a sibling needs.
	// Keep 32 active workers even when more than 32 sites share a budget.
	wg.Go(func() {
		slots := make(chan struct{}, 32)
		groups := detailGroups(regular)
		for i, board := range regular {
			slots <- struct{}{}
			wg.Go(func() {
				defer func() { <-slots }()
				var wait func()
				if group := groups[i]; group != nil {
					done := sync.OnceFunc(group.Done)
					defer done() // includes early exits, errors and empty lists
					wait = sync.OnceFunc(func() {
						done()
						<-slots
						group.Wait()
						slots <- struct{}{}
					})
				}
				results <- run(board, wait)
			})
		}
	})
	start(workday, 1)
	start(keka, 1)
	start(zoho, 1)
	start(eightfold, 1)
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

func splitBoards(boards []seed.Board) (regular, workday, keka, zoho, eightfold []seed.Board) {
	for _, b := range boards {
		switch b.Platform {
		case platform.Workday:
			workday = append(workday, b)
		case platform.Keka:
			keka = append(keka, b)
		case platform.ZohoRecruit:
			zoho = append(zoho, b)
		case platform.Eightfold:
			eightfold = append(eightfold, b)
		default:
			regular = append(regular, b)
		}
	}
	return regular, workday, keka, zoho, eightfold
}

func selectBoards(all []seed.Board, platformName, board string, limit int) []seed.Board {
	var out []seed.Board
	for _, b := range all {
		if b.InactiveReason != "" {
			continue
		}
		if platformName != "" && b.Platform != platformName {
			continue
		}
		if board != "" && !strings.EqualFold(b.Key(), board) && !strings.EqualFold(b.Company, board) {
			continue
		}
		out = append(out, b)
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func connector(name string) (platform.Source, bool) {
	if enterprise.Supports(name) {
		return enterprise.Source(name), true
	}
	switch name {
	case platform.Greenhouse:
		return greenhouse.Source{}, true
	case platform.Lever:
		return lever.Source{}, true
	case platform.Ashby:
		return ashby.Source{}, true
	case platform.SmartRecruiters:
		return smartrecruiters.Source{}, true
	case platform.Workday:
		return workday.Source{}, true
	case platform.Workable:
		return workable.Source{}, true
	case platform.CareerPage:
		return careerpage.Source{}, true
	case platform.JSONLD:
		return jsonld.Source{}, true
	case platform.Eightfold:
		return eightfold.Source{}, true
	case platform.Phenom:
		return phenom.Source{}, true
	case platform.Freshteam:
		return freshteam.Source{}, true
	case platform.Recruitee:
		return recruitee.Source{}, true
	case platform.Teamtailor:
		return teamtailor.Source{}, true
	case platform.Keka:
		return keka.Source{}, true
	case platform.ZohoRecruit:
		return zohorecruit.Source{}, true
	default:
		return nil, false
	}
}

type lockedJSON struct {
	mu  sync.Mutex
	enc *json.Encoder
}

func (e *lockedJSON) write(v any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	_ = e.enc.Encode(v)
}

func crawlOne(ctx context.Context, opt Options, b seed.Board, enc *lockedJSON) (result boardResult) {
	if err := ctx.Err(); err != nil {
		return failBoard(ctx, opt, 0, b, err)
	}
	started := time.Now()
	var reqs atomic.Int64
	ctx = httpclient.WithRequestCount(ctx, &reqs)
	var boardID int64
	defer func() {
		result.requests, result.duration = int(reqs.Load()), time.Since(started)
		if opt.Applier != nil && boardID != 0 {
			_ = opt.Applier.NoteBoardEffort(ctx, boardID, result.duration, result.requests)
		}
	}()
	src, ok := connector(b.Platform)
	if !ok {
		return failedResult(b, "invalid_platform", "invalid_platform")
	}
	var companyID int64
	var history sourceHistory
	if w := opt.workdayShares[b]; w != nil && opt.Applier != nil {
		boardID = w.boardID
		if w.err != nil {
			return failBoard(ctx, opt, boardID, b, w.err)
		}
		history = w.history
		var err error
		if q, ok := opt.Applier.(waitingStore); ok {
			history.waiting, err = q.DetailWaiting(ctx, boardID)
			if err != nil {
				return failBoard(ctx, opt, boardID, b, err)
			}
		}
		history.sources, err = opt.Applier.KnownSources(ctx, boardID)
		if err != nil {
			return failBoard(ctx, opt, boardID, b, err)
		}
		return finish(ctx, opt, b, src, boardOf(b, opt), w.companyID, boardID, history, enc)
	}
	if opt.Applier != nil {
		var err error
		companyID, boardID, err = opt.Applier.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, b.Tenant, b.Site, b.WD, b.IndiaBased)
		if err != nil {
			return failBoard(ctx, opt, 0, b, fmt.Errorf("ensure board: %w", err))
		}
		etag, rulesVersion, err := opt.Applier.BoardETag(ctx, boardID)
		if err != nil {
			return failBoard(ctx, opt, boardID, b, fmt.Errorf("read etag: %w", err))
		}
		if enterpriseBoard(b) || b.Platform == platform.CareerPage || b.Platform == platform.ZohoRecruit || b.Platform == platform.Workday {
			history.rules = rulesVersion
		}
		history.sources, err = opt.Applier.KnownSources(ctx, boardID)
		if err != nil {
			return failBoard(ctx, opt, boardID, b, fmt.Errorf("known sources: %w", err))
		}
		if queue, ok := opt.Applier.(waitingStore); ok && (enterpriseBoard(b) || eightfoldMap(b) || b.Platform == platform.Phenom || b.Platform == platform.CareerPage && usesListSignatures(b)) {
			history.waiting, err = queue.DetailWaiting(ctx, boardID)
			if err != nil {
				return failBoard(ctx, opt, boardID, b, err)
			}
		}
		if usesListSignatures(b) || b.Platform == platform.ZohoRecruit {
			signatures, err := opt.Applier.ListExclusions(ctx, boardID)
			if err != nil {
				return failBoard(ctx, opt, boardID, b, fmt.Errorf("list exclusions: %w", err))
			}
			history.excluded = make(map[string]bool, len(signatures))
			for _, signature := range signatures {
				history.excluded[signature] = true
			}
		}
		pb := boardOf(b, opt)
		if b.Platform == platform.SuccessFactors || eightfoldMap(b) {
			withPrevSitemapCount(&pb, history.excluded)
		}
		// A decisions file has to see every current posting, and a publication-date
		// recovery has to see a full list, so those runs do not send If-None-Match.
		// A 304 board would contribute no rows.
		if rulesVersion == filter.RulesVersion && opt.Decisions == "" && !opt.RecoverPublicationDates {
			pb.ETag = etag
		}
		return finish(ctx, opt, b, src, pb, companyID, boardID, history, enc)
	}
	return finish(ctx, opt, b, src, boardOf(b, opt), 0, 0, history, enc)
}

func boardOf(b seed.Board, opt Options) platform.Board {
	pb := platform.Board{Token: b.Token, Tenant: b.Tenant, Site: b.Site, WD: b.WD}
	switch b.Platform {
	case platform.Workday:
		pb.PageCap = opt.WorkdayPages
	case platform.SmartRecruiters:
		pb.PageCap = opt.SRPages
	case platform.JSONLD, platform.Freshteam, platform.Teamtailor, platform.CareerPage:
		pb.PageCap = opt.CareerPages
	}
	return pb
}

func baseSig(sig string) string {
	base, _, _ := strings.Cut(sig, "@")
	return base
}

func sigCheckStamp(sig string) int64 {
	_, raw, ok := strings.Cut(sig, "@")
	if !ok {
		return 0
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func withPrevSitemapCount(pb *platform.Board, excluded map[string]bool) {
	for sig := range excluded {
		if raw, ok := strings.CutPrefix(sig, "sf-sitemap-count:"); ok {
			if n, err := strconv.Atoi(raw); err == nil && n > pb.PrevSitemapCount {
				pb.PrevSitemapCount = n
			}
		}
	}
}

var errDetailLimit = errors.New("enterprise detail limit reached")
var errEmptyPortal = errors.New("empty careers portal")

type sourceHistory struct {
	rules    string
	waiting  []string
	sources  map[string]store.SourceInfo
	excluded map[string]bool
}

// Retain the exact legacy key for rollback. The companion belongs to
// this signature, independent of whether the board ever finishes a list.
const placeVersionPrefix = "location-rules:" + filter.RulesVersion + ":"

func (h sourceHistory) recheckPlace(sig string) bool {
	return sig != "" && h.excluded["location:"+sig] && !h.excluded[placeVersionPrefix+sig] && !h.excluded[sig]
}

// publicationDateNeedsDetail reports that this list record cannot carry the
// publication date. Only an explicit recovery pass may fetch the detail for
// that reason. A normal crawl keeps the pre-02c-15 detail conditions.
func publicationDateNeedsDetail(platformName string, p platform.Posting) bool {
	switch platformName {
	case platform.Freshteam:
		return true
	case platform.ZohoRecruit:
		return p.PostedAt == nil
	default:
		return false
	}
}

func usesListSignatures(b seed.Board) bool {
	if enterpriseBoard(b) {
		return true
	}
	switch b.Platform {
	case platform.CareerPage:
		return b.Site == "links" || b.Site == "page" || b.Site == "json" || b.Site == platform.Avature
	case platform.Workday, platform.Eightfold, platform.Phenom, platform.Freshteam:
		return true
	case platform.JSONLD:
		return b.Site == platform.RadancySite || b.Site == platform.ParadoxSite
	default:
		return false
	}
}

// ownPagePlaces prefers the intact list over the bounded database copy.
// A derived remote scope is a fallback, never another independent offer.
func ownPagePlaces(list []platform.Location, info store.SourceInfo) []platform.Location {
	if len(list) == 0 {
		raw := info.RawLocation
		if utf8.RuneCountInString(raw) >= 2048 {
			// PostgreSQL left() counts characters. Only a separator proves
			// the preceding office was stored in full.
			if i := strings.LastIndex(raw, " | "); i >= 0 {
				raw = raw[:i]
			} else {
				raw = ""
			}
		}
		for _, part := range strings.Split(raw, " | ") {
			if text := strings.TrimSpace(part); text != "" {
				list = append(list, platform.Location{Text: text})
			}
		}
		if len(list) == 0 && strings.TrimSpace(info.RawLocation) == "" && info.RemoteScope != "" {
			list = append(list, platform.Location{Text: "Remote " + info.RemoteScope})
		}
	}
	// The detail may be the only evidence of an Indian worksite.
	if len(info.Locations) > 0 {
		// Do not turn a locality already resolved from this list into
		// independent city evidence on the next observation.
		listed := filter.Decide(toLocs(list), false).Cities
		for _, city := range info.Locations {
			if !slices.Contains(listed, city) {
				list = append(list, platform.Location{Text: city})
			}
		}
	}
	for _, country := range info.CountryCodes {
		list = append(list, platform.Location{Country: country})
	}
	return list
}

// Keep one detail budget per employer even across a late retry. Verification
// has no durable history and must prove the jobs it counts from scratch.
func (opt Options) pageBudget(b seed.Board) *careerpage.DetailBudget {
	if opt.careerDetails == nil {
		return new(careerpage.DetailBudget)
	}
	budget, _ := opt.careerDetails.LoadOrStore(strings.ToLower(b.Domain), new(careerpage.DetailBudget))
	return budget.(*careerpage.DetailBudget)
}

func (opt Options) ownPage(b seed.Board, history sourceHistory) careerpage.Source {
	restore := func(p *platform.Posting, info store.SourceInfo) {
		p.Locations = ownPagePlaces(p.Locations, info)
		p.Workplace = info.WorkMode
		p.ApplyURL = info.ApplyURL
		p.SharedApply = info.ApplyNorm == ""
	}
	source := careerpage.Source{
		BeforeRechecks: opt.beforePlaceRechecks,
		Known: func(p *platform.Posting) bool {
			if p.ListSignature == "" || history.recheckPlace(p.ListSignature) {
				return false
			}
			info, ok := history.sources[p.SourceJobID]
			// A stored signature proves which page was read. It cannot
			// supply a missing body when the detail has since gained one.
			if ok && info.Stored && info.ListSignature == p.ListSignature && !info.DescriptionEmpty {
				restore(p, info)
				return true
			}
			return history.excluded[p.ListSignature] || history.excluded["location:"+p.ListSignature]
		},
		Retain: func(p *platform.Posting) bool {
			info, ok := history.sources[p.SourceJobID]
			if !ok || !info.Stored || info.ApplyNorm == "" || info.ListSignature == "" {
				return false
			}
			restore(p, info)
			return true
		},
	}
	if b.Site == "page" {
		for id, info := range history.sources {
			source.Remember(id, info.ApplyNorm)
		}
	}
	if opt.careerDetails != nil {
		source.Budget = opt.pageBudget(b)
	}
	return source
}

// A partial JSON collection proves presence for an identified vacancy
// with a decisive title. Department-only guesses and weak titles still
// require text. This never authorizes absence or changes the decision.
func confirmedJSONTitle(p platform.Posting, d filter.Decision) bool {
	return p.SourceJobID != "" && p.Title != "" && d.Keep && !d.NeedsJD && !d.Unsure && !d.Weak && d.Stage == filter.StageTitle
}

// Only a completed empty observation may resolve an ambiguous listing.
func confirmedEmptyJSON(p platform.Posting, listing, observed filter.Decision) bool {
	return confirmedJSONTitle(p, observed) && (confirmedJSONTitle(p, listing) || observed.Reason == filter.MissingTitleReason)
}

func finish(ctx context.Context, opt Options, b seed.Board, src platform.Source, pb platform.Board, companyID, boardID int64, history sourceHistory, enc *lockedJSON) (result boardResult) {
	label := boardLabel(b)
	ownJSON := b.Platform == platform.CareerPage && b.Site == "json"
	ownLinks := b.Platform == platform.CareerPage && !ownJSON && usesListSignatures(b)
	var emptyText []string
	var detailIssues []string
	noteDetail := func(issue string) {
		if issue != "" && !slices.Contains(detailIssues, issue) {
			detailIssues = append(detailIssues, issue)
		}
	}
	var waiting []string
	cardRechecks := map[string]string{}
	pendingMarks := map[string]bool{}
	if ownLinks || ownJSON {
		reader := opt.ownPage(b, history)
		reader.Retry = history.retry
		if reader.Budget == nil {
			reader.Budget = new(careerpage.DetailBudget)
		}
		reader.Recheck = func(id, sig string) bool {
			if !history.recheckPlace(sig) {
				return false
			}
			if b.Site == "page" {
				// The resulting card can carry the other signature (inline
				// or direct), or none at all if the request was deferred.
				cardRechecks[id] = sig
			}
			return true
		}
		if ownJSON {
			reader.Eligible = func(p platform.Posting) bool {
				if !postingPlace(b, p).Keep {
					return false
				}
				d := filter.ClassifyListing(p.Title, platform.JoinFields(p.Department, p.Team))
				return d.Keep || d.NeedsJD
			}
			reader.EmptyText = func(sig string) { emptyText = append(emptyText, "json-empty:"+sig) }
			reader.Known = func(p *platform.Posting) bool {
				sig := p.ListSignature
				if history.excluded["json-empty:"+sig] {
					reader.EmptyText(sig)
					p.ListSignature = ""
					return true
				}
				info := history.sources[p.SourceJobID]
				return history.excluded[sig] || info.Stored && !info.DescriptionEmpty && info.ListSignature == sig
			}
		}
		known := reader.Known
		reader.Known = func(p *platform.Posting) bool {
			if history.refresh(p.SourceJobID, p.ListSignature) {
				if b.Site != "links" {
					pendingMarks[p.SourceJobID] = true
				}
				return false
			}
			return known(p)
		}
		waiting = []string{}
		reader.Waiting = history.waiting
		reader.Defer = func(id string) { waiting = append(waiting, id) }
		if b.Site == "page" || ownJSON {
			reader.NoteDetail = noteDetail
		}
		src = reader
	}
	defer func() {
		result.detailIssues = detailIssues
		// A single optional timeout is a detail observation. Only
		// cardDetailReport announces the two-timeout stop on the board line.
		issues := detailIssues
		if ownLinks && b.Site == "page" && slices.Contains(issues, "timeout") {
			issues = slices.DeleteFunc(slices.Clone(issues), func(issue string) bool { return issue == "timeout" })
		}
		if len(issues) > 0 {
			result.line += " detail_issue=" + strings.Join(issues, ",")
		}
	}()
	res, err := src.Fetch(ctx, opt.Client, pb)
	if err != nil {
		if errors.Is(err, platform.ErrDetailRead) {
			noteDetail(httpclient.JobTransportCategory(err))
			return failBoard(ctx, opt, boardID, b, err)
		}
		return failAttempt(ctx, opt, boardID, b, err, true)
	}
	if res.NotModified {
		applied := store.ApplyResult{}
		if opt.Applier != nil {
			var aerr error
			applied, aerr = opt.Applier.ApplyBoard(ctx, store.ApplyInput{
				BoardID: boardID, CompanyID: companyID, Company: b.Company, Platform: b.Platform,
				ETag: res.ETag, NotModified: true,
			})
			if aerr != nil {
				return failBoard(ctx, opt, boardID, b, fmt.Errorf("apply: %w", aerr))
			}
		}
		return boardResult{notModified: true, expired: applied.Expired, line: fmt.Sprintf("%s status=304 expired=%d", label, applied.Expired)}
	}
	// These portals can return an empty shell without confirming the board's
	// vacancies. Keep the last successful observation in that case.
	// Recruitee rejects an empty offers shell in the reader. A Teamtailor
	// channel with a title and no items is a complete list, so it is not here.
	if len(res.Postings) == 0 && (b.Platform == platform.Keka || b.Platform == platform.ZohoRecruit || b.Platform == platform.Freshteam) {
		return failBoard(ctx, opt, boardID, b, errEmptyPortal)
	}
	var kept []store.Posting
	var excluded []string
	var confirmedPartialIDs []string
	// Generic discovery can reach an orphan detail via a sitemap or a related
	// link. Only the dedicated JSON-LD list readers prove current membership.
	listed := b.Platform != platform.JSONLD || usesListSignatures(b)
	confirmStored := func(id string, info store.SourceInfo) {
		if listed && info.Stored && !info.DescriptionEmpty && !info.GeoRejected {
			confirmedPartialIDs = append(confirmedPartialIDs, id)
		}
	}
	efMap := eightfoldMap(b)
	if efMap {
		pb.AllowDetail = opt.pageBudget(b).Take
	}
	limited := enterpriseBoard(b)
	wd := b.Platform == platform.Workday
	listIncomplete := res.Truncated
	var workdayFailed []string
	share := opt.workdayShares[b]
	if wd && share == nil {
		share = &workdayShare{history: history, slots: workdayLimit()}
		share.classify()
	}
	queueDetails := efMap || limited || b.Platform == platform.Phenom || wd
	if queueDetails {
		waiting = []string{}
		// Reviewed Eightfold maps already rank all IDs together by lastmod.
		if !efMap {
			waitingFirst(res.Postings, history.waiting)
		}
	}
	bounded := limited || b.Platform == platform.ZohoRecruit
	if bounded && opt.budget == nil {
		opt.budget = &detailBudget{}
	}
	if limited && opt.recheck == nil {
		opt.recheck = &recheckBudget{}
	}
	sitemapMode := b.Platform == platform.SuccessFactors && res.SitemapCount > 0
	recheckSet := map[string]bool{}
	if sitemapMode && len(history.sources) > 0 {
		type candidate struct {
			idx    int
			missed int
			stamp  int64
			id     string
		}
		var pool []candidate
		for i, p := range res.Postings {
			info, ok := history.sources[p.SourceJobID]
			if !ok || !info.Stored || info.GeoRejected {
				continue
			}
			if history.excluded[p.ListSignature] || history.excluded["location:"+p.ListSignature] {
				continue
			}
			if baseSig(info.ListSignature) != p.ListSignature {
				continue
			}
			pool = append(pool, candidate{idx: i, missed: info.Missed, stamp: sigCheckStamp(info.ListSignature), id: p.SourceJobID})
		}
		sort.SliceStable(pool, func(i, j int) bool {
			if (pool[i].missed > 0) != (pool[j].missed > 0) {
				return pool[i].missed > 0
			}
			if pool[i].stamp != pool[j].stamp {
				return pool[i].stamp < pool[j].stamp
			}
			return pool[i].id < pool[j].id
		})
		for _, c := range pool {
			if !opt.recheck.take(b) {
				break
			}
			recheckSet[c.id] = true
		}
		if len(recheckSet) > 0 {
			reordered := make([]platform.Posting, 0, len(res.Postings))
			for _, p := range res.Postings {
				if recheckSet[p.SourceJobID] {
					reordered = append(reordered, p)
				}
			}
			for _, p := range res.Postings {
				if !recheckSet[p.SourceJobID] {
					reordered = append(reordered, p)
				}
			}
			res.Postings = reordered
		}
	}
	careerList := efMap || ownLinks || limited || b.Platform == platform.JSONLD && usesListSignatures(b)
	// Preserve the ordinary queue order, including the existing live sitemap
	// checks. Old place marks use only what remains of the detail budget.
	if careerList && !efMap && !ownLinks && len(history.excluded) != 0 {
		sort.SliceStable(res.Postings, func(i, j int) bool {
			return !history.recheckPlace(res.Postings[i].ListSignature) && history.recheckPlace(res.Postings[j].ListSignature)
		})
	}
	if usesListSignatures(b) || b.Platform == platform.ZohoRecruit {
		excluded = append([]string{}, emptyText...)
	}
	// On partial lists carry unseen exclusions, but never put a superseded
	// location decision back after a successful detail.
	resolvedPlaces := map[string]bool{}
	markPlace := func(sig string) {
		if sig != "" {
			excluded = append(excluded, "location:"+sig, placeVersionPrefix+sig)
		}
	}
	var decisionRows [][]string
	attachments := 0
	noteAttachment := func(plain, html string) {
		if ok, _ := jd.EmptyWithAttachment(plain, html); ok {
			attachments++
		}
	}
	writeDecision := func(p platform.Posting, d filter.Decision, plain string) {
		if opt.decLog != nil {
			decisionRows = append(decisionRows, decisionRow(b.Company, b.Platform, p, d, plain))
		}
	}
	defer func() {
		// A retry starts the board from its first page. Keep diagnostics from
		// the final attempt so an interrupted detail loop cannot duplicate rows.
		if result.retryErr != nil || !result.retryAt.IsZero() || result.failure.Reason == "challenged" || result.failure.Reason == "workday_challenge_stop" {
			return
		}
		result.emptyJDAttachment = attachments
		opt.decLog.Write(decisionRows)
		if enc != nil {
			for _, row := range kept {
				enc.write(fileEvidence(b, row))
			}
		}
	}()
	var dropLoc, dropTech int
	seenSrc := map[string]struct{}{}
	var present []string
	presentSet := map[string]bool{}
	for _, id := range res.PresentIDs {
		if id != "" {
			presentSet[id] = true
		}
	}
	rawLocations := make(map[string]string)
	listCities := make(map[string][]string)
	var scopeUpdates []store.ScopeUpdate
	notePresent := func(id string) {
		if id != "" {
			if len(res.PresentIDs) > 0 {
				presentSet[id] = true
			} else {
				present = append(present, id)
			}
		}
	}
	remember := func(id string, d filter.Decision, geo bool) {
		info, ok := history.sources[id]
		if !ok {
			return
		}
		if u, ok := scopeUpdate(info, id, d, geo); ok {
			scopeUpdates = append(scopeUpdates, u)
		}
	}
	type pendingPosting struct {
		posting       platform.Posting
		place         filter.Place
		plain         string
		initial       filter.Decision
		hasPlain      bool
		wantText      bool
		listSignature string
	}
	var pending []pendingPosting
	var refreshedSourceIDs []string
	for i := range res.Postings {
		p := res.Postings[i]
		if p.SourceJobID != "" {
			if _, dup := seenSrc[p.SourceJobID]; dup {
				continue
			}
			seenSrc[p.SourceJobID] = struct{}{}
			notePresent(p.SourceJobID)
			var parts []string
			for _, loc := range p.Locations {
				// Preserve both pieces for ownPagePlaces. Flattening an explicit
				// worldwide label into its office makes it country-limited on reuse.
				if ownLinks && filter.RemoteOfficeLabel(loc.Text) {
					if office := platform.JoinFields(loc.City, loc.Region, loc.Country); office != "" {
						parts = append(parts, loc.Text, office)
						continue
					}
				}
				parts = append(parts, platform.JoinFields(loc.Text, loc.City, loc.Region, loc.Country))
			}
			// Never write reconstructed places back as employer wording.
			if !efMap && b.Platform != platform.Radancy && !(ownLinks && p.NeedsDetail) {
				rawLocations[p.SourceJobID] = strings.Join(parts, " | ")
			}
		}
		if history.retry(p.SourceJobID) {
			pendingMarks[p.SourceJobID] = true
		}
		if p.Closed {
			if p.ListSignature != "" {
				pendingMarks[p.SourceJobID] = true
			}
			remember(p.SourceJobID, filter.Decision{Reason: "closed", EvidenceStrength: "strong"}, false)
			continue
		}
		if pendingMarks[p.SourceJobID] && (ownLinks || ownJSON) {
			// Optional probes can return list-only text on an error. That
			// cannot prove a formerly restricted detail is public again.
			proved := p.ListSignature != "" && !p.NeedsDetail && !(b.Site == "page" && p.SharedApply)
			if ownJSON {
				proved = p.DescriptionPlain != ""
			}
			if !proved && !p.InlineComplete {
				continue
			}
			pendingMarks[p.SourceJobID] = false
		}
		// Optional reads never withdraw an existing listing or overwrite its
		// description or decision. Presence alone confirms the list observation.
		if ownJSON && p.DescriptionPlain == "" {
			if info := history.sources[p.SourceJobID]; info.Stored {
				if res.Truncated && info.DescriptionEmpty && !info.GeoRejected && !history.excluded[p.ListSignature] {
					place := postingPlace(b, p)
					dept := platform.JoinFields(p.Department, p.Team)
					listing := filter.ClassifyListing(p.Title, dept)
					observed := filter.ClassifyWithBoilerplate(p.Title, dept, "", nil)
					if confirmedEmptyJSON(p, listing, observed) && place.Keep && !confirmedWorksite(place, p, "") && filter.GateOverseas(place, "").Keep && !extract.ExplicitInternalOnly(p.Title, "") {
						confirmedPartialIDs = append(confirmedPartialIDs, p.SourceJobID)
					}
				} else {
					confirmStored(p.SourceJobID, info)
				}
				if history.excluded[p.ListSignature] {
					excluded = append(excluded, p.ListSignature)
				}
				continue
			}
		}
		listSignature := p.ListSignature
		locationExclusion := "location:" + listSignature
		revisit := careerList && !efMap && history.recheckPlace(listSignature)
		if old := cardRechecks[p.SourceJobID]; old != "" {
			resolvedPlaces[old] = listSignature != ""
		}
		if ownLinks && listSignature != "" && history.excluded[listSignature] {
			// A cached non-place rejection can have no list location at all.
			excluded = append(excluded, listSignature)
			dropTech++
			continue
		}
		if ownLinks && revisit {
			resolvedPlaces[listSignature] = true
		}
		isSitemapRow := (efMap || sitemapMode) && p.Title == "" && p.NeedsDetail
		var place filter.Place
		var d filter.Decision
		if !isSitemapRow {
			place = postingPlace(b, p)
			if !place.Keep {
				if ownLinks && listSignature != "" {
					markPlace(listSignature)
				}
				remember(p.SourceJobID, filter.Decision{Reason: place.Reason, EvidenceStrength: "strong"}, true)
				dropLoc++
				continue
			}
			dept := platform.JoinFields(p.Department, p.Team)
			d = filter.ClassifyListing(p.Title, dept)
			if !d.Keep && !d.NeedsJD {
				if ownLinks && listSignature != "" {
					excluded = append(excluded, listSignature)
				}
				dropTech++
				remember(p.SourceJobID, d, false)
				noteAttachment(plainOf(p), p.DescriptionHTML)
				writeDecision(p, d, plainOf(p))
				continue
			}
		}
		if careerList && listSignature != "" && !revisit && (efMap || ownLinks || limited || opt.Decisions == "") && history.excluded[locationExclusion] {
			remember(p.SourceJobID, filter.Decision{Reason: "drop_location", EvidenceStrength: "strong"}, true)
			markPlace(listSignature)
			dropLoc++
			continue
		}
		if listSignature != "" && (efMap || ownLinks || limited || opt.Decisions == "") && history.excluded[listSignature] {
			excluded = append(excluded, listSignature)
			dropTech++
			continue
		}
		info, seen := history.sources[p.SourceJobID]
		refresh := (limited || b.Platform == platform.ZohoRecruit || b.Platform == platform.Workday) && p.NeedsDetail && history.refresh(p.SourceJobID, listSignature)
		if refresh {
			pendingMarks[p.SourceJobID] = true
		}
		isRecheck := recheckSet[p.SourceJobID] || revisit || refresh
		// Presence alone preserves detail-only fields on a warm observation.
		if (efMap || limited) && seen && !isRecheck && listSignature != "" && listSignature == baseSig(info.ListSignature) {
			// Revisit a possible subdivision once per rules change, within
			// the same budget as other detail rechecks.
			if b.Platform == platform.SuccessFactors && slices.Contains(info.CountryCodes, "IN") && slices.ContainsFunc(info.CountryCodes, filter.IndiaRegionCode) && !strings.HasSuffix(info.ListSignature, "@regions") {
				isRecheck = opt.recheck.take(b)
			}
			// A plain signature predates office extraction. Revisit a bounded
			// batch once, including when a detail ultimately has no office.
			isRecheck = isRecheck || b.Platform == platform.Oracle && info.Stored && !info.GeoRejected &&
				info.ListSignature == listSignature && len(info.Locations) == 0 &&
				enterprise.OracleListCountry(p.Locations) != "" && opt.recheck.take(b)
			// Breezy gives the full country list on the board. Let a
			// missing code reach body reuse without scheduling a detail.
			missing := b.Platform == platform.Breezy && info.Stored && !info.GeoRejected &&
				slices.Contains(place.CountryCodes, "IN") && slices.ContainsFunc(place.CountryCodes, func(code string) bool { return !slices.Contains(info.CountryCodes, code) })
			if !isRecheck && !missing {
				if info.Stored && !info.GeoRejected && len(info.Locations) == 0 && len(place.Cities) > 0 {
					listCities[p.SourceJobID] = place.Cities
				}
				confirmStored(p.SourceJobID, info)
				continue
			}
		}
		// Descriptions are fetched for new India postings that are kept or still
		// ambiguous (CR-3). A decisions run also refetches stored descriptions so
		// the file has the requirements text.
		wantText := p.NeedsDetail && (opt.Decisions != "" || !seen || info.DescriptionEmpty || isRecheck)
		if listSignature != "" {
			wantText = opt.Decisions != "" || !seen || listSignature != baseSig(info.ListSignature) || isRecheck || b.Platform == platform.ZohoRecruit && info.DescriptionEmpty
		}
		// The list signature cannot attest that an old worksite requirement
		// still applies. Refresh just these conflicting detail-only listings.
		recheckSite := !isSitemapRow && p.NeedsDetail && seen && place.Reason == "india" && filter.ForeignWorksite(p.Title)
		wantText = wantText || recheckSite || wd && seen && info.DescriptionEmpty
		// Date-only detail reads are not part of a normal crawl. A stored null
		// stays null until the explicit recovery pass, including when the detail
		// would succeed. Keka's date is on the list. A 304 returns before this loop.
		recoverDate := !wantText && opt.RecoverPublicationDates && seen && info.PostedMissing &&
			publicationDateNeedsDetail(b.Platform, p)
		if recoverDate {
			wantText = true
		}
		hasPlain := !p.NeedsDetail
		if ownLinks || ownJSON {
			// Fetch already proved new/changed entries. Unchanged entries reuse
			// the stored description even on a decisions export.
			wantText = false
		}
		if wantText {
			if revisit && limited && opt.beforePlaceRechecks != nil {
				opt.beforePlaceRechecks()
			}
			if efMap && !pb.AllowDetail() || wd && !share.take() {
				waiting = append(waiting, p.SourceJobID)
				continue
			}
			if bounded && !opt.budget.takeDetail(b, limited && history.retry(p.SourceJobID)) {
				if b.Platform == platform.ZohoRecruit {
					res.Truncated = true
				} else {
					if revisit {
						// A complete list may still defer details. Leave the mark stale.
						resolvedPlaces[listSignature] = false
					}
					waiting = append(waiting, p.SourceJobID)
					continue
				}
			} else if err := src.Detail(ctx, opt.Client, pb, &p); err != nil {
				if revisit {
					resolvedPlaces[listSignature] = false
				}
				transport := httpclient.JobTransportCategory(err)
				noteDetail(transport)
				if efMap && errors.Is(err, eightfold.ErrExcluded) {
					excluded = append(excluded, listSignature)
					remember(p.SourceJobID, filter.Decision{Reason: "closed", EvidenceStrength: "strong"}, false)
					continue
				}
				if errors.Is(err, enterprise.ErrJobGone) {
					delete(presentSet, p.SourceJobID)
					continue
				}
				if b.Platform == platform.Phenom {
					if ctx.Err() != nil || !errors.Is(err, phenom.ErrDeferred) {
						return failBoard(ctx, opt, boardID, b, err)
					}
					waiting = append(waiting, p.SourceJobID)
					continue
				}
				// A protection/rate response stops the entire board, including
				// detail calls. It must never become a successful missing-job pass.
				if ctx.Err() != nil || blocksBoard(err) {
					return failBoard(ctx, opt, boardID, b, err)
				}
				if b.Platform == platform.SuccessFactors {
					// The list still proves presence. A detail failure cannot
					// erase that evidence or invalidate other jobs' observations.
					issue := enterprise.SFPageIssue(err)
					if issue == "" {
						return failBoard(ctx, opt, boardID, b, err)
					}
					if transport == "" {
						noteDetail(issue)
					}
					waiting = append(waiting, p.SourceJobID)
					continue
				}
				// An optional date read can fail without discarding a complete
				// list. A required description read still leaves the board truncated,
				// so closure does not treat that observation as complete.
				if !recoverDate {
					res.Truncated = true
				}
				if wd {
					workdayFailed = append(workdayFailed, p.SourceJobID)
					continue
				}
				if limited || efMap {
					waiting = append(waiting, p.SourceJobID)
					continue
				}
				if recheckSite {
					// Presence is recorded. Preserve prior scope on a failed refresh.
					continue
				}
				if !seen && !(b.Platform == platform.ZohoRecruit && p.DescriptionPlain != "") {
					if d.NeedsJD {
						d = filter.Decision{Stage: filter.StageJD, DropReason: "no_description"}
						dropTech++
					}
					noteAttachment(plainOf(p), p.DescriptionHTML)
					writeDecision(p, d, plainOf(p))
					continue
				}
			} else {
				if wd && plainOf(p) == "" {
					workdayFailed = append(workdayFailed, p.SourceJobID)
					res.Truncated = true
					continue
				}
				if pendingMarks[p.SourceJobID] {
					pendingMarks[p.SourceJobID] = false
				}
				hasPlain = true
				if revisit {
					resolvedPlaces[listSignature] = true
				}
				if (isSitemapRow || b.Platform == platform.Radancy) && p.SourceJobID != "" {
					var parts []string
					for _, loc := range p.Locations {
						parts = append(parts, platform.JoinFields(loc.Text, loc.City, loc.Region, loc.Country))
					}
					rawLocations[p.SourceJobID] = strings.Join(parts, " | ")
				}
				if careerList {
					place = postingPlace(b, p)
					if !place.Keep {
						remember(p.SourceJobID, filter.Decision{Reason: "drop_location", EvidenceStrength: "strong"}, true)
						markPlace(listSignature)
						dropLoc++
						continue
					}
				}
				if isSitemapRow {
					dept := platform.JoinFields(p.Department, p.Team)
					d = filter.ClassifyListing(p.Title, dept)
					if !d.Keep && !d.NeedsJD {
						excluded = append(excluded, listSignature)
						dropTech++
						remember(p.SourceJobID, d, false)
						noteAttachment(plainOf(p), p.DescriptionHTML)
						writeDecision(p, d, plainOf(p))
						continue
					}
				}
			}
		}
		if b.Platform == platform.ZohoRecruit && !p.NeedsDetail && pendingMarks[p.SourceJobID] {
			pendingMarks[p.SourceJobID] = false
		}
		if b.Platform == platform.ZohoRecruit && p.NeedsDetail && wantText {
			// Never replace an existing body with a teaser or attest its completeness.
			if history.retry(p.SourceJobID) || seen && !info.DescriptionEmpty || p.DescriptionPlain == "" {
				continue
			}
			hasPlain = true
			listSignature = ""
		}
		if parse.JobType(p.Employment, p.Title, "") == "unknown" && seen && info.JobType != "" && info.JobType != "unknown" {
			p.Employment = info.JobType
		}
		plain := ""
		if hasPlain {
			plain = plainOf(p)
		}
		if (limited || b.Platform == platform.ZohoRecruit) && hasPlain && careerpage.ClosedStatus(plain) {
			pendingMarks[p.SourceJobID] = true
			remember(p.SourceJobID, filter.Decision{Reason: "closed", EvidenceStrength: "strong"}, false)
			continue
		}
		if confirmedWorksite(place, p, plain) {
			if ownLinks && listSignature != "" || limited || efMap {
				markPlace(listSignature)
			}
			remember(p.SourceJobID, filter.Decision{Reason: "foreign_worksite", EvidenceStrength: "strong"}, true)
			dropLoc++
			continue
		}
		if gated := filter.GateOverseas(place, plain); !gated.Keep {
			if ownLinks && listSignature != "" || limited || efMap {
				markPlace(listSignature)
			}
			remember(p.SourceJobID, filter.Decision{Reason: gated.Reason, EvidenceStrength: "strong"}, true)
			dropLoc++
			continue
		} else {
			place = gated
		}
		if plain != "" {
			refreshedSourceIDs = append(refreshedSourceIDs, p.SourceJobID)
		}
		pending = append(pending, pendingPosting{p, place, plain, d, hasPlain, wantText, listSignature})
	}
	boilerplate := jd.Boilerplate{}
	if len(refreshedSourceIDs) > 0 && opt.Applier != nil {
		var err error
		boilerplate, err = opt.Applier.LoadEmployerBoilerplate(ctx, companyID, boardID, refreshedSourceIDs)
		if err != nil {
			return failBoard(ctx, opt, boardID, b, fmt.Errorf("employer boilerplate: %w", err))
		}
	}
	for _, item := range pending {
		if item.plain != "" {
			boilerplate.Observe(item.plain)
		}
	}
	stampBase := time.Now().UnixNano()
	for idx, item := range pending {
		p, place, plain, d, hasPlain := item.posting, item.place, item.plain, item.initial, item.hasPlain
		listSignature := item.listSignature
		info, seen := history.sources[p.SourceJobID]
		// Detail can add a department or team the list did not have.
		if hasPlain {
			dept := platform.JoinFields(p.Department, p.Team)
			d = filter.ClassifyWithBoilerplate(p.Title, dept, plain, boilerplate)
		}
		// The list call has no description. A stored job stays as we left it,
		// including one the JD kept and the title alone would drop. Classifying
		// the title again would wipe those labels and rewrite the row.
		if seen && !hasPlain && info.Stored && (d.Keep || d.NeedsJD) {
			if extract.ExplicitInternalOnly(p.Title, "") {
				d.Keep = false
				d.NeedsJD = false
				d.Stage = filter.StageJD
				d.DropReason = "internal_only"
				writeDecision(p, d, "")
				dropTech++
				continue
			}
			row := reuseStoredBody(toStore(p, place, d, false), info)
			if ownLinks && info.ListSignature == listSignature {
				// CR-5 already considered the detail evidence. Reusing the
				// description must not reinstate a stale remote scope.
				row.Locations, row.CountryCodes = place.Cities, place.CountryCodes
				row.RemoteScope, row.LocationUnknown = place.RemoteScope, place.LocationUnknown
			}
			if careerList && info.Title != "" {
				row.Title = normalize.StoredTitle(info.Title, info.ExtractionVersion)
			}
			kept = append(kept, row)
			if !item.wantText {
				confirmStored(p.SourceJobID, info)
			}
			continue
		}
		if d.NeedsJD {
			d = filter.Decision{Stage: filter.StageJD, DropReason: "no_description"}
		}
		noteAttachment(plain, p.DescriptionHTML)
		if extract.ExplicitInternalOnly(p.Title, plain) {
			d = filter.Decision{Reason: "internal_only", EvidenceStrength: "strong", Stage: filter.StageJD, DropReason: "internal_only"}
		}
		writeDecision(p, d, plain)
		if !d.Keep {
			if d.Reason == "internal_only" && listSignature != "" && (ownLinks || ownJSON || limited || b.Platform == platform.ZohoRecruit) && extract.ReservedAssignment(p.Title+"\n"+plain) {
				pendingMarks[p.SourceJobID] = true
			} else if listSignature != "" && (plain != "" || (limited && hasPlain)) {
				excluded = append(excluded, listSignature)
			}
			remember(p.SourceJobID, d, false)
			dropTech++
			continue
		}
		row := toStore(p, place, d, hasPlain)
		if b.Platform == platform.SuccessFactors && slices.Contains(place.CountryCodes, "IN") {
			for _, loc := range p.Locations {
				if filter.IndiaRegionCode(loc.Region) {
					row.IndiaRegions = append(row.IndiaRegions, strings.ToUpper(strings.TrimSpace(loc.Region)))
				}
			}
		}
		if hasPlain {
			if strings.HasPrefix(listSignature, "sf1:") {
				row.ListSignature = fmt.Sprintf("%s@%d", listSignature, stampBase+int64(idx))
			} else if b.Platform == platform.SuccessFactors && listSignature != "" && slices.Contains(place.CountryCodes, "IN") && slices.ContainsFunc(place.CountryCodes, filter.IndiaRegionCode) {
				row.ListSignature = listSignature + "@regions"
			} else if b.Platform == platform.Oracle && listSignature != "" {
				row.ListSignature = listSignature + "@office"
			} else {
				row.ListSignature = listSignature
			}
			// A full list body supersedes a prior teaser/detail pair. The old
			// signature must not validate the next recurrence of that teaser.
			if b.Platform == platform.ZohoRecruit && !p.NeedsDetail && listSignature == "" && strings.HasPrefix(info.ListSignature, "zoho-") {
				row.ListSignature = "zoho-full"
			}
			if listed && !(b.Platform == platform.ZohoRecruit && p.NeedsDetail) && (plain != "" || ownJSON && confirmedEmptyJSON(p, item.initial, d)) {
				confirmedPartialIDs = append(confirmedPartialIDs, p.SourceJobID)
			}
		}
		kept = append(kept, row)
	}
	applied := store.ApplyResult{}
	if opt.Applier != nil {
		if len(res.PresentIDs) > 0 {
			present = make([]string, 0, len(presentSet))
			for id := range presentSet {
				present = append(present, id)
			}
			sort.Strings(present)
		}
		if !res.Truncated {
			confirmedPartialIDs = nil
		}
		if (queueDetails || ownJSON) && res.Truncated && (!wd || listIncomplete) {
			// Missing IDs on a partial list retain their original priority.
			waiting = retainWaiting(history.waiting, waiting, seenSrc)
		}
		// Failed Workday reads spent their turn. Restore unseen waits first
		// so the previous queue cannot move those failures back to the front.
		if wd {
			waiting = append(waiting, workdayFailed...)
		}
		if res.SitemapCount > 0 {
			if res.SFListIssue != "" || pb.PrevSitemapCount > 0 && res.SitemapCount*2 < pb.PrevSitemapCount {
				excluded = append(excluded, fmt.Sprintf("sf-sitemap-count:%d", pb.PrevSitemapCount))
			} else {
				excluded = append(excluded, fmt.Sprintf("sf-sitemap-count:%d", res.SitemapCount))
			}
		}
		if (careerList || ownJSON) && (res.Truncated || len(resolvedPlaces) > 0) {
			for signature := range history.excluded {
				if strings.HasPrefix(signature, retryPrefix) || strings.HasPrefix(signature, checkedPrefix) {
					continue
				}
				// Carry both keys together on failure, including the previous
				// rules version. A complete decision supersedes both keys.
				sig, _ := strings.CutPrefix(signature, "location:")
				if rest, ok := strings.CutPrefix(signature, "location-rules:"); ok {
					_, sig, _ = strings.Cut(rest, ":")
				}
				resolved, tracked := resolvedPlaces[sig]
				if resolved || !res.Truncated && !tracked {
					continue
				}
				if res.SitemapCount > 0 && strings.HasPrefix(signature, "sf-sitemap-count:") {
					continue
				}
				excluded = append(excluded, signature)
			}
		}
		if limited || ownLinks || ownJSON || b.Platform == platform.ZohoRecruit || b.Platform == platform.Workday {
			excluded = history.saveMarks(excluded, pendingMarks, kept, res.Truncated)
			if slices.ContainsFunc(excluded, func(key string) bool { return strings.HasPrefix(key, retryPrefix) }) {
				res.ETag = ""
			}
		}
		if wd && share.unfinished && (res.Truncated || len(waiting) > 0) {
			excluded = append(excluded, unfinishedPrefix+strconv.FormatInt(share.last, 10))
		}
		sort.Strings(excluded)
		if careerList || ownJSON || b.Platform == platform.ZohoRecruit {
			excluded = slices.Compact(excluded)
		}
		var aerr error
		applied, aerr = opt.Applier.ApplyBoard(ctx, store.ApplyInput{
			BoardID: boardID, CompanyID: companyID, Company: b.Company, Platform: b.Platform,
			ETag: res.ETag, Truncated: res.Truncated, Postings: kept,
			DetailWaiting: waiting, Ladder: opt.ladder, ListExcluded: excluded, ConfirmedPartialIDs: confirmedPartialIDs,
			PresentSourceIDs: present, ScopeUpdates: scopeUpdates, RawLocations: rawLocations,
			ListCities: listCities,
		})
		if aerr != nil {
			return failBoard(ctx, opt, boardID, b, fmt.Errorf("apply: %w", aerr))
		}
	}
	trunc := ""
	if res.Truncated {
		trunc = " truncated=1"
	}
	if res.SFListIssue != "" {
		trunc += " list_issue=" + res.SFListIssue
	}
	if limited || wd || efMap {
		trunc += fmt.Sprintf(" waiting=%d", len(waiting))
	}
	detailFailure, note := cardDetailReport(b, res.DetailStop)
	return boardResult{
		detailFailure: detailFailure,
		completeRead:  wd && !res.Truncated && len(waiting) == 0,
		ok:            true, truncated: res.Truncated, name: label,
		listedTotal: res.ListedTotal,
		emptyList:   !res.Truncated && len(res.Postings) == 0 && len(res.PresentIDs) == 0 && (res.ListedTotal == nil || *res.ListedTotal == 0),
		seen:        len(res.Postings), kept: len(kept), dropLoc: dropLoc, dropTech: dropTech,
		new: applied.New, updated: applied.Updated, expired: applied.Expired, merged: applied.Merged,
		line: fmt.Sprintf("%s status=ok seen=%d kept=%d drop_location=%d drop_tech=%d new=%d updated=%d merged=%d expired=%d%s city_conflict=%d city_foreign=%d",
			label, len(res.Postings), len(kept), dropLoc, dropTech, applied.New, applied.Updated, applied.Merged, applied.Expired, trunc+note, applied.CityConflicts, applied.CityForeign),
	}
}

func boardKey(b seed.Board) string {
	return b.ReportBoard().Key
}

func boardLabel(b seed.Board) string {
	return b.Platform + "/" + b.Key()
}

// cardDetailReport never schedules a retry or marks a list as failed.
func cardDetailReport(b seed.Board, err error) (BoardFailure, string) {
	if err == nil {
		return BoardFailure{}, ""
	}
	if errors.Is(err, careerpage.ErrUnreliable) {
		return BoardFailure{}, " detail_issue=server"
	}
	status, _ := classify(err)
	if status == "robots" || status == "timeout" {
		return BoardFailure{}, " detail_issue=" + status
	}
	failure := BoardFailure{
		Company: b.Company, Platform: b.Platform, Board: boardKey(b),
		Reason: failureReason(status), Note: "list read, job pages refused",
	}
	if errors.Is(err, httpclient.ErrRetryAfterTooLong) {
		if strings.HasPrefix(status, "http_") {
			failure.Note += " (" + status + ")"
		}
		failure.Reason = "retry_after_too_long"
	}
	return failure, fmt.Sprintf(" detail_issue=%s note=%q", failure.Reason, failure.Note)
}

func failureReason(status string) string {
	if status == "forbidden" {
		return "http_403"
	}
	return status
}

func failedResult(b seed.Board, status, reason string) boardResult {
	failure := BoardFailure{Company: b.Company, Platform: b.Platform, Board: boardKey(b), Reason: reason}
	return boardResult{
		failure: failure,
		line:    fmt.Sprintf("%s status=%s reason=%s", b.Platform+"/"+LogBoardKey(failure.Board), status, reason),
	}
}

func failBoard(ctx context.Context, opt Options, boardID int64, b seed.Board, err error) boardResult {
	return failAttempt(ctx, opt, boardID, b, err, false)
}

// Only list/feed reads opt into transport retries. Robots and rate limits
// keep their existing policy regardless of which request encountered them.
func failAttempt(ctx context.Context, opt Options, boardID int64, b seed.Board, err error, listRead bool) boardResult {
	status, msg := classify(err)
	if b.Platform == platform.SuccessFactors && status == "error" {
		if issue := enterprise.SFPageIssue(err); issue != "" {
			status, msg = issue, issue
		}
	}
	result := failedResult(b, status, failureReason(status))
	var challenge *httpclient.ChallengeError
	if b.Platform == platform.Workday && errors.As(err, &challenge) {
		switch {
		case challenge.Status == 429:
			result.refusal = "http_429"
		case challenge.Status == 403 && !challenge.BotPage:
			result.refusal = "http_403"
		default:
			result.refusal = "bot_page"
		}
	}
	var robots *httpclient.RobotsFailure
	if errors.As(err, &robots) {
		result.line += " robots_failure=" + robots.Category()
	}
	until, limited := httpclient.RateLimitUntil(err)
	result.failureStatus, result.failureMessage = status, msg
	result.listTransport = listRead && !limited && robots == nil && status == httpclient.JobTransportCategory(err)
	if opt.latePass {
		// The late pass records the final failure using the run context.
		return result
	}
	retry := limited
	if !limited && ctx.Err() == nil {
		if robots != nil && robots.Transient() {
			result.retryRobots = robots.Category()
			retry = true
		} else if result.listTransport {
			// Keep overflow on the ordinary worker path, including failure writes.
			retry = opt.transportRetries == nil || opt.transportRetries.Add(1) <= maxTransportRetries
		}
	}
	if retry && b.Platform != platform.Eightfold {
		result.retryAt, result.failedBoardID = until, boardID
		result.retryErr = err
	} else {
		recordFailure(ctx, opt, boardID, status, msg)
	}
	return result
}

func recordFailure(ctx context.Context, opt Options, boardID int64, status, msg string) {
	if opt.Applier != nil && boardID != 0 && ctx.Err() == nil {
		_ = opt.Applier.MarkBoardFailure(ctx, boardID, status, msg)
	}
}

func classify(err error) (string, string) {
	var challenge *httpclient.ChallengeError
	var status *httpclient.StatusError
	var cooldown *httpclient.FamilyCooldownError
	var timeout net.Error
	transport := httpclient.JobTransportCategory(err)
	switch {
	case errors.As(err, &challenge):
		return "challenged", challenge.Error()
	case errors.Is(err, httpclient.ErrWorkdayChallengeStop):
		return "workday_challenge_stop", httpclient.ErrWorkdayChallengeStop.Error()
	case errors.Is(err, httpclient.ErrCurlUnavailable):
		return "curl_unavailable", httpclient.ErrCurlUnavailable.Error()
	case errors.Is(err, httpclient.ErrForbidden):
		return "forbidden", err.Error()
	case errors.Is(err, httpclient.ErrRobotsDisallowed):
		return "robots", err.Error()
	case errors.As(err, &cooldown):
		return cooldown.Family + "_cooldown", cooldown.Error()
	case errors.Is(err, errEmptyPortal):
		return "empty_portal", err.Error()
	case errors.Is(err, platform.ErrInvalidPortal):
		return "invalid_portal", err.Error()
	case errors.Is(err, httpclient.ErrRobotsUnavailable):
		// Connector wrappers can include request URLs. Only the robots
		// diagnostic belongs in the board message and verifier detail.
		msg := httpclient.ErrRobotsUnavailable.Error()
		var robots *httpclient.RobotsFailure
		if errors.As(err, &robots) {
			msg = robots.Error()
		}
		if errors.As(err, &status) {
			return fmt.Sprintf("robots_%d", status.Status), msg
		}
		if errors.As(err, &timeout) && timeout.Timeout() {
			return "robots_timeout", msg
		}
		return "robots_unavailable", msg
	case errors.As(err, &status):
		if status.Status == 403 {
			return "forbidden", err.Error()
		}
		return fmt.Sprintf("http_%d", status.Status), err.Error()
	case transport != "":
		return transport, "job request: " + transport
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()):
		return "timeout", err.Error()
	case errors.Is(err, context.Canceled):
		return "cancelled", err.Error()
	default:
		msg := err.Error()
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "error", msg
	}
}

func blocksBoard(err error) bool {
	var challenge *httpclient.ChallengeError
	var cooldown *httpclient.FamilyCooldownError
	var status *httpclient.StatusError
	return errors.As(err, &challenge) || errors.Is(err, httpclient.ErrWorkdayChallengeStop) ||
		errors.Is(err, httpclient.ErrForbidden) || errors.Is(err, httpclient.ErrRobotsDisallowed) ||
		errors.Is(err, httpclient.ErrRobotsUnavailable) || errors.Is(err, httpclient.ErrRetryAfterTooLong) ||
		errors.Is(err, httpclient.ErrRetriesExhausted) || errors.As(err, &cooldown) ||
		errors.Is(err, httpclient.ErrCareerRequest) || errors.Is(err, httpclient.ErrCurlUnavailable) ||
		(errors.As(err, &status) && (status.Status == 403 || status.Status == 429))
}

// VerifyLine is one seed row checked for an India (or India-remote) job.
type VerifyLine struct {
	Sample         *AdmissionSample `json:",omitempty"`
	Board          seed.Board
	Status         string
	India          int
	Total          int
	Detail         string
	Tech           int            // at most one witness unless CountTech is enabled
	JobTypes       map[string]int `json:",omitempty"`
	Requests       int            `json:",omitempty"`
	DurationMillis int64          `json:",omitempty"`
	RetryAtUnix    int64          `json:",omitempty"`
	Truncated      bool
	DiscoveryLinks []string
	BoardName      string // the board's own public title, for seed curation
}

// Verify requires an India tech witness using the crawl's unchanged filters.
// It never writes the database. Counts cover the fetched list, which may be capped.
func Verify(ctx context.Context, opt Options) ([]VerifyLine, error) {
	opt.careerDetails = new(sync.Map)
	if opt.BaseURL != "" {
		ctx = platform.WithBaseURL(ctx, opt.BaseURL)
	}
	opt.budget = &detailBudget{}
	boards := selectBoards(opt.Seeds, opt.Platform, opt.Board, opt.Limit)
	out := make([]VerifyLine, len(boards))
	workers := 8
	if opt.VerifyWorkers > 0 {
		workers = min(opt.VerifyWorkers, 32)
	}
	if len(boards) < workers {
		workers = len(boards)
	}
	if workers < 1 {
		return nil, nil
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = verifyOne(ctx, opt, boards[i])
				if opt.OnVerify != nil {
					opt.OnVerify(out[i])
				}
			}
		}()
	}
send:
	for i := range boards {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	return out, ctx.Err()
}

func verifyOne(ctx context.Context, opt Options, b seed.Board) (line VerifyLine) {
	line.Board = b
	if opt.CountTech {
		start := time.Now()
		line.Sample = &AdmissionSample{Version: AdmissionVersion, RulesVersion: filter.RulesVersion, StartedUnix: start.Unix()}
		var requests atomic.Int64
		ctx = httpclient.WithRequestCount(ctx, &requests)
		defer func() {
			line.Requests = int(requests.Load())
			line.DurationMillis = time.Since(start).Milliseconds()
		}()
	}
	src, ok := connector(b.Platform)
	if !ok {
		line.Status = "dead"
		line.Detail = "unknown platform"
		return line
	}
	pb := boardOf(b, opt)
	if b.Platform == platform.CareerPage {
		src = opt.ownPage(b, sourceHistory{})
	}
	if enterpriseBoard(b) || b.Platform == platform.ZohoRecruit {
		if opt.budget == nil {
			opt.budget = &detailBudget{}
		}
		pb.AllowDetail = func() bool { return opt.budget.take(b) }
	}
	if eightfoldMap(b) {
		pb.AllowDetail = opt.pageBudget(b).Take
	}
	// Stop pagination only after a confirmed tech witness, including its JD.
	checked := map[string]bool{}
	var witnessErr error
	stopAtWitness := func(posts []platform.Posting) bool {
		for _, p := range posts {
			if checked[p.SourceJobID] {
				continue
			}
			checked[p.SourceJobID] = true
			jobType, err := verifyPosting(ctx, opt.Client, src, pb, b, p)
			if err != nil {
				if b.Platform == platform.SuccessFactors && ctx.Err() == nil && enterprise.SFPageIssue(err) != "" {
					line.Truncated = true
					continue
				}
				if errors.Is(err, phenom.ErrDeferred) {
					continue
				}
				witnessErr = err
				return true
			}
			if jobType != "" {
				line.Tech = 1
				return true
			}
		}
		return false
	}
	if opt.CountTech {
		pb.AdmissionIssue = line.Sample.flag
	} else {
		pb.ShouldStop = stopAtWitness
	}
	res, err := src.Fetch(ctx, opt.Client, pb)
	if err == nil {
		err = witnessErr
	}
	if err != nil {
		if until, limited := httpclient.RateLimitUntil(err); opt.CountTech && limited {
			line.RetryAtUnix = until.Unix() + 1
		}
		status, msg := classify(err)
		line.Status = status
		if !strings.HasPrefix(status, "robots") && status != "forbidden" && status != "challenged" && status != "workday_challenge_stop" && status != "curl_unavailable" && !strings.HasSuffix(status, "_cooldown") {
			line.Status = "dead"
		}
		line.Detail = status + ": " + msg
		return line
	}
	if res.SitemapCount > 0 && !eightfoldMap(b) {
		waitingFirst(res.Postings, nil)
	}
	line.Total = len(res.Postings)
	line.DiscoveryLinks = res.DiscoveryLinks
	line.BoardName = res.BoardName
	line.Truncated = res.Truncated
	if opt.CountTech {
		if detailErr := line.countSample(ctx, opt.Client, src, pb, res); detailErr != nil {
			if until, limited := httpclient.RateLimitUntil(detailErr); limited {
				line.RetryAtUnix = until.Unix() + 1
			}
			line.Status, line.Detail = classify(detailErr)
			return line
		}
	} else {
		for _, p := range res.Postings {
			if filter.DecidePosting(p.Title, toLocs(p.Locations), b.IndiaBased).Keep {
				line.India++
			}
		}
		if line.Tech == 0 {
			stopAtWitness(res.Postings)
			if witnessErr != nil {
				line.Status, line.Detail = classify(witnessErr)
				return line
			}
		}
	}
	switch {
	case line.Tech > 0:
		line.Status = "ok"
	default:
		line.Status = "empty"
		line.Detail = "no_india_tech_witness"
		if line.Truncated {
			line.Detail = "capped_without_india_tech_witness"
		}
	}
	return line
}

// The Radancy country list qualifies a title for triage only. Never use
// company or remote defaults in place of an explicit Indian job address.
func postingPlace(b seed.Board, p platform.Posting) filter.Place {
	if b.Platform == platform.Radancy {
		if p.NeedsDetail {
			return filter.Place{Keep: true}
		}
		if !hasIndianAddress(p) {
			return filter.Place{Reason: "drop_location", WorkMode: "unknown"}
		}
	}
	return filter.DecidePosting(p.Title, toLocs(p.Locations), b.IndiaBased)
}

func hasIndianAddress(p platform.Posting) bool {
	for _, loc := range p.Locations {
		if strings.EqualFold(loc.Country, "India") || strings.EqualFold(loc.Country, "IN") {
			return true
		}
	}
	return false
}

func verifyPosting(ctx context.Context, c *httpclient.Client, src platform.Source, pb platform.Board, b seed.Board, p platform.Posting) (string, error) {
	if p.Closed {
		return "", nil
	}
	sitemapRow := p.Title == "" && p.NeedsDetail
	if !sitemapRow {
		if !postingPlace(b, p).Keep {
			return "", nil
		}
		d := filter.ClassifyListing(p.Title, platform.JoinFields(p.Department, p.Team))
		if !d.Keep && !d.NeedsJD {
			return "", nil
		}
	}
	if p.NeedsDetail {
		if pb.AllowDetail != nil && !pb.AllowDetail() {
			return "", errDetailLimit
		}
		if err := src.Detail(ctx, c, pb, &p); err != nil {
			if sitemapRow && errors.Is(err, enterprise.ErrJobGone) {
				return "", nil
			}
			return "", err
		}
	}
	plain := plainOf(p)
	d := filter.ClassifyWithBoilerplate(p.Title, platform.JoinFields(p.Department, p.Team), plain, nil)
	place := postingPlace(b, p)
	if place.Keep && !confirmedWorksite(place, p, plain) && d.Keep && !d.Unsure && !extract.ExplicitInternalOnly(p.Title, plain) {
		return parse.JobType(p.Employment, p.Title, plain), nil
	}
	return "", nil
}

// Check only the current posting body. A detail response can add a remote
// option even if the list contained only the Indian sourcing city.
func confirmedWorksite(place filter.Place, p platform.Posting, plain string) bool {
	if place.Reason != "india" || !filter.ConfirmedWorksite(place, p.Title, plain) {
		return false
	}
	detail := filter.Decide(toLocs(p.Locations), false)
	workplace := strings.ToLower(p.Workplace)
	return detail.RemoteScope == "" && detail.WorkMode != "remote" && detail.WorkMode != "hybrid" &&
		!strings.Contains(workplace, "remote") && !strings.Contains(workplace, "hybrid")
}
