// Package crawl runs one polite pass over the seed list and stores what it keeps.
package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/ashby"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/greenhouse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/jsonld"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/keka"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/lever"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/smartrecruiters"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/workable"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/workday"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/zohorecruit"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Applier is the jobs schema. A nil applier means JSONL-only, with no database writes.
type Applier interface {
	EnsureBoard(ctx context.Context, company, domain, platform, token, tenant, site, wd string, india bool) (int64, int64, error)
	BoardETag(ctx context.Context, boardID int64) (string, error)
	KnownSources(ctx context.Context, boardID int64) (map[string]store.SourceInfo, error)
	ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error)
	MarkBoardFailure(ctx context.Context, boardID int64, status, msg string) error
	NoteBoardEffort(ctx context.Context, boardID int64, duration time.Duration, requests int) error
	SaveRun(ctx context.Context, r store.RunRecord) error
}

// Options is one crawl or verify invocation.
type Options struct {
	Client       *httpclient.Client
	Applier      Applier
	Seeds        []seed.Board
	Platform     string
	Board        string
	Limit        int
	JSONL        string
	Decisions    string
	BaseURL      string
	WorkdayPages int
	SRPages      int
	CareerPages  int
	Out          io.Writer
	// OnVerify, when set, is called as each seed board finishes.
	OnVerify func(VerifyLine)
	decLog   *decisionLog
	attach   *atomic.Int64
}

// Summary is the line printed at the end of a crawl.
type Summary struct {
	BoardsOK          int
	BoardsNotModified int
	BoardsFailed      int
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
}

func (s Summary) String() string {
	return fmt.Sprintf("boards_ok=%d boards_304=%d boards_failed=%d boards_truncated=%d seen=%d kept=%d new=%d updated=%d merged=%d expired=%d bytes=%d duration=%s empty_jd_attachment=%d decisions=%d",
		s.BoardsOK, s.BoardsNotModified, s.BoardsFailed, s.BoardsTruncated, s.Seen, s.Kept, s.New, s.Updated, s.Merged, s.Expired, s.Bytes, s.Duration.Round(time.Second), s.EmptyJDAttachment, s.DecisionRows)
}

type boardResult struct {
	ok, notModified, failed       bool
	truncated                     bool
	name                          string
	seen, kept, dropLoc, dropTech int
	new, updated, expired, merged int
	line                          string
}

// Run fetches every selected board, keeps India tech jobs, and stores them.
func Run(ctx context.Context, opt Options) (Summary, error) {
	if opt.Out == nil {
		opt.Out = os.Stdout
	}
	boards := selectBoards(opt.Seeds, opt.Platform, opt.Board, opt.Limit)
	started := time.Now()
	opt.attach = &atomic.Int64{}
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
	workers := 4
	if opt.Client != nil {
		// The HTTP client already limits global and per-host concurrency.
		workers = n
		if workers > 32 {
			workers = 32
		}
	}
	jobs := make(chan seed.Board)
	results := make(chan boardResult, n)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				results <- crawlOne(ctx, opt, b, enc)
			}
		}()
	}
	go func() {
		for _, b := range boards {
			jobs <- b
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	var sum Summary
	for r := range results {
		fmt.Fprintln(opt.Out, r.line)
		if r.ok {
			sum.BoardsOK++
		}
		if r.notModified {
			sum.BoardsNotModified++
		}
		if r.failed {
			sum.BoardsFailed++
		}
		sum.Seen += r.seen
		sum.Kept += r.kept
		sum.New += r.new
		sum.Updated += r.updated
		sum.Merged += r.merged
		sum.Expired += r.expired
		sum.DropLocation += r.dropLoc
		sum.DropTech += r.dropTech
		if r.truncated {
			sum.BoardsTruncated++
			sum.Truncated = append(sum.Truncated, r.name)
		}
	}
	sort.Strings(sum.Truncated)
	sum.Duration = time.Since(started)
	if opt.attach != nil {
		sum.EmptyJDAttachment = int(opt.attach.Load())
	}
	if opt.decLog != nil {
		sum.DecisionRows = opt.decLog.N()
	}
	if opt.Client != nil {
		sum.Bytes = opt.Client.BytesDownloaded()
		sum.Robots = opt.Client.Findings()
		sum.HTTP = opt.Client.Metrics()
		sort.Slice(sum.Robots, func(i, j int) bool { return sum.Robots[i].Host < sum.Robots[j].Host })
	}
	if opt.Applier != nil {
		_ = opt.Applier.SaveRun(ctx, store.RunRecord{
			Started: started, Seen: sum.Seen, Kept: sum.Kept,
			BoardsOK: sum.BoardsOK, BoardsNotModified: sum.BoardsNotModified, BoardsFailed: sum.BoardsFailed,
			New: sum.New, Updated: sum.Updated, Expired: sum.Expired, Bytes: sum.Bytes,
			DropLocation: sum.DropLocation, DropTech: sum.DropTech, Duration: sum.Duration,
			Notes: fmt.Sprintf("empty_jd_attachment=%d decisions=%d", sum.EmptyJDAttachment, sum.DecisionRows),
		})
	}
	return sum, nil
}

func selectBoards(all []seed.Board, platformName, board string, limit int) []seed.Board {
	var out []seed.Board
	for _, b := range all {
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
	case platform.JSONLD:
		return jsonld.Source{}, true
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

func crawlOne(ctx context.Context, opt Options, b seed.Board, enc *lockedJSON) boardResult {
	started := time.Now()
	var reqs atomic.Int64
	ctx = httpclient.WithRequestCount(ctx, &reqs)
	var boardID int64
	defer func() {
		if opt.Applier != nil && boardID != 0 {
			_ = opt.Applier.NoteBoardEffort(context.WithoutCancel(ctx), boardID, time.Since(started), int(reqs.Load()))
		}
	}()
	src, ok := connector(b.Platform)
	label := b.Platform + "/" + b.Key()
	if !ok {
		return boardResult{failed: true, line: label + " status=error invalid platform"}
	}
	var companyID int64
	var known map[string]store.SourceInfo
	if opt.Applier != nil {
		var err error
		companyID, boardID, err = opt.Applier.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, b.Tenant, b.Site, b.WD, b.IndiaBased)
		if err != nil {
			return boardResult{failed: true, line: label + " status=error ensure board"}
		}
		etag, err := opt.Applier.BoardETag(ctx, boardID)
		if err != nil {
			return failBoard(ctx, opt, boardID, label, fmt.Errorf("read etag: %w", err))
		}
		known, err = opt.Applier.KnownSources(ctx, boardID)
		if err != nil {
			return failBoard(ctx, opt, boardID, label, fmt.Errorf("known sources: %w", err))
		}
		pb := boardOf(b, opt)
		// A decisions file has to see every current posting, so this run does not
		// send If-None-Match. A 304 board would contribute no rows.
		if opt.Decisions == "" {
			pb.ETag = etag
		}
		return finish(ctx, opt, b, src, pb, companyID, boardID, known, enc)
	}
	return finish(ctx, opt, b, src, boardOf(b, opt), 0, 0, nil, enc)
}

func boardOf(b seed.Board, opt Options) platform.Board {
	pb := platform.Board{Token: b.Token, Tenant: b.Tenant, Site: b.Site, WD: b.WD}
	switch b.Platform {
	case platform.Workday:
		pb.PageCap = opt.WorkdayPages
	case platform.SmartRecruiters:
		pb.PageCap = opt.SRPages
	case platform.JSONLD:
		pb.PageCap = opt.CareerPages
	}
	return pb
}

func finish(ctx context.Context, opt Options, b seed.Board, src platform.Source, pb platform.Board, companyID, boardID int64, known map[string]store.SourceInfo, enc *lockedJSON) boardResult {
	label := b.Platform + "/" + b.Key()
	res, err := src.Fetch(ctx, opt.Client, pb)
	if err != nil {
		return failBoard(ctx, opt, boardID, label, err)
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
				return failBoard(ctx, opt, boardID, label, fmt.Errorf("apply: %w", aerr))
			}
		}
		return boardResult{notModified: true, expired: applied.Expired, line: fmt.Sprintf("%s status=304 expired=%d", label, applied.Expired)}
	}
	var kept []store.Posting
	var dropLoc, dropTech int
	seenSrc := map[string]struct{}{}
	for i := range res.Postings {
		p := res.Postings[i]
		if p.SourceJobID != "" {
			if _, dup := seenSrc[p.SourceJobID]; dup {
				continue
			}
			seenSrc[p.SourceJobID] = struct{}{}
		}
		place := filter.Decide(toLocs(p.Locations), b.IndiaBased)
		if !place.Keep {
			dropLoc++
			continue
		}
		dept := platform.JoinFields(p.Department, p.Team)
		d := filter.Classify(p.Title, dept, "")
		if !d.Keep && !d.NeedsJD {
			dropTech++
			noteAttachment(opt, plainOf(p), p.DescriptionHTML)
			opt.decLog.Write(b.Company, b.Platform, p, d, plainOf(p))
			continue
		}
		info, seen := known[p.SourceJobID]
		listType := parse.JobType(p.Employment, p.Title, "")
		// Descriptions are fetched for new India postings that are kept or still
		// ambiguous (CR-3). A decisions run also refetches stored descriptions so
		// the file has the requirements text.
		wantText := p.NeedsDetail && (opt.Decisions != "" || !seen || info.DescriptionEmpty)
		// Workday's list puts the time type on the detail call. Requisition ids
		// in bulletFields are not a job type. Fetch the detail once when the
		// stored type is still unknown; later crawls reuse the stored type.
		needType := b.Platform == platform.Workday && seen && !info.DescriptionEmpty && listType == "unknown" && (info.JobType == "" || info.JobType == "unknown")
		hasPlain := !p.NeedsDetail
		if wantText || needType {
			if err := src.Detail(ctx, opt.Client, pb, &p); err != nil {
				// A protection/rate response stops the entire board, including
				// detail calls. It must never become a successful missing-job pass.
				if errors.Is(err, httpclient.ErrForbidden) || errors.Is(err, httpclient.ErrRobotsDisallowed) || errors.Is(err, httpclient.ErrRobotsUnavailable) || errors.Is(err, httpclient.ErrRetryAfterTooLong) || errors.Is(err, httpclient.ErrRetriesExhausted) {
					return failBoard(ctx, opt, boardID, label, err)
				}
				res.Truncated = true
				if !seen {
					if d.NeedsJD {
						d = filter.Decision{Stage: filter.StageJD, DropReason: "no_description"}
						dropTech++
					}
					noteAttachment(opt, plainOf(p), p.DescriptionHTML)
					opt.decLog.Write(b.Company, b.Platform, p, d, plainOf(p))
					continue
				}
			} else if wantText || needType {
				hasPlain = true
			}
		}
		if parse.JobType(p.Employment, p.Title, "") == "unknown" && seen && info.JobType != "" && info.JobType != "unknown" {
			p.Employment = info.JobType
		}
		plain := ""
		if hasPlain {
			plain = plainOf(p)
		}
		// Detail can add a department or team the list did not have.
		dept = platform.JoinFields(p.Department, p.Team)
		if plain != "" || d.NeedsJD {
			d = filter.Classify(p.Title, dept, plain)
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
				opt.decLog.Write(b.Company, b.Platform, p, d, "")
				dropTech++
				continue
			}
			row := reuseStoredBody(toStore(p, place, d, false), info)
			kept = append(kept, row)
			if enc != nil {
				enc.write(row)
			}
			continue
		}
		if d.NeedsJD {
			d = filter.Decision{Stage: filter.StageJD, DropReason: "no_description"}
		}
		noteAttachment(opt, plain, p.DescriptionHTML)
		if extract.ExplicitInternalOnly(p.Title, plain) {
			d.Keep = false
			d.NeedsJD = false
			d.Stage = filter.StageJD
			d.DropReason = "internal_only"
		}
		opt.decLog.Write(b.Company, b.Platform, p, d, plain)
		if !d.Keep {
			dropTech++
			continue
		}
		row := toStore(p, place, d, hasPlain)
		kept = append(kept, row)
		if enc != nil {
			enc.write(row)
		}
	}
	applied := store.ApplyResult{}
	if opt.Applier != nil {
		var aerr error
		applied, aerr = opt.Applier.ApplyBoard(ctx, store.ApplyInput{
			BoardID: boardID, CompanyID: companyID, Company: b.Company, Platform: b.Platform,
			ETag: res.ETag, Truncated: res.Truncated, Postings: kept,
		})
		if aerr != nil {
			return failBoard(ctx, opt, boardID, label, fmt.Errorf("apply: %w", aerr))
		}
	}
	trunc := ""
	if res.Truncated {
		trunc = " truncated=1"
	}
	return boardResult{
		ok: true, truncated: res.Truncated, name: label,
		seen: len(res.Postings), kept: len(kept), dropLoc: dropLoc, dropTech: dropTech,
		new: applied.New, updated: applied.Updated, expired: applied.Expired, merged: applied.Merged,
		line: fmt.Sprintf("%s status=ok seen=%d kept=%d drop_location=%d drop_tech=%d new=%d updated=%d merged=%d expired=%d%s",
			label, len(res.Postings), len(kept), dropLoc, dropTech, applied.New, applied.Updated, applied.Merged, applied.Expired, trunc),
	}
}

func noteAttachment(opt Options, plain, html string) {
	if opt.attach == nil {
		return
	}
	if ok, _ := jd.EmptyWithAttachment(plain, html); ok {
		opt.attach.Add(1)
	}
}

func failBoard(ctx context.Context, opt Options, boardID int64, label string, err error) boardResult {
	status, msg := classify(err)
	if opt.Applier != nil && boardID != 0 {
		_ = opt.Applier.MarkBoardFailure(ctx, boardID, status, msg)
	}
	return boardResult{failed: true, line: fmt.Sprintf("%s status=%s", label, status)}
}

func classify(err error) (string, string) {
	switch {
	case errors.Is(err, httpclient.ErrForbidden):
		return "forbidden", err.Error()
	case errors.Is(err, httpclient.ErrRobotsDisallowed):
		return "robots", err.Error()
	case errors.Is(err, httpclient.ErrRobotsUnavailable):
		return "robots_unavailable", err.Error()
	case errors.Is(err, httpclient.ErrRetryAfterTooLong):
		return "retry_after", err.Error()
	case errors.Is(err, httpclient.ErrRetriesExhausted):
		return "retry_exhausted", err.Error()
	default:
		var se *httpclient.StatusError
		if errors.As(err, &se) {
			if se.Status == 403 {
				return "forbidden", se.Error()
			}
			return fmt.Sprintf("http_%d", se.Status), se.Error()
		}
		msg := err.Error()
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "error", msg
	}
}

// VerifyLine is one seed row checked for an India (or India-remote) job.
type VerifyLine struct {
	Board          seed.Board
	Status         string
	India          int
	Total          int
	Detail         string
	Tech           int // confirmed witness count (at most one), not the board's tech-job total
	Truncated      bool
	DiscoveryLinks []string
	BoardName      string // the board's own public title, for seed curation
}

// Verify requires an India tech witness using the crawl's unchanged filters.
// It never writes the database. Counts cover the fetched list, which may be capped.
func Verify(ctx context.Context, opt Options) ([]VerifyLine, error) {
	if opt.BaseURL != "" {
		ctx = platform.WithBaseURL(ctx, opt.BaseURL)
	}
	boards := selectBoards(opt.Seeds, opt.Platform, opt.Board, opt.Limit)
	out := make([]VerifyLine, len(boards))
	workers := 8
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
	for i := range boards {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out, nil
}

func verifyOne(ctx context.Context, opt Options, b seed.Board) VerifyLine {
	line := VerifyLine{Board: b}
	src, ok := connector(b.Platform)
	if !ok {
		line.Status = "dead"
		line.Detail = "unknown platform"
		return line
	}
	pb := boardOf(b, opt)
	// Stop pagination only after a confirmed tech witness, including its JD.
	checked := map[string]bool{}
	var witnessErr error
	pb.ShouldStop = func(posts []platform.Posting) bool {
		for _, p := range posts {
			if checked[p.SourceJobID] {
				continue
			}
			checked[p.SourceJobID] = true
			keep, err := verifyPosting(ctx, opt.Client, src, pb, b, p)
			if err != nil {
				witnessErr = err
				return true
			}
			if keep {
				line.Tech = 1
				return true
			}
		}
		return false
	}
	res, err := src.Fetch(ctx, opt.Client, pb)
	if err == nil {
		err = witnessErr
	}
	if err != nil {
		status, msg := classify(err)
		line.Status = status
		if status != "robots" && status != "robots_unavailable" && status != "forbidden" {
			line.Status = "dead"
		}
		line.Detail = status + ": " + msg
		return line
	}
	line.Total = len(res.Postings)
	line.DiscoveryLinks = res.DiscoveryLinks
	line.BoardName = res.BoardName
	line.Truncated = res.Truncated
	for _, p := range res.Postings {
		if filter.Decide(toLocs(p.Locations), b.IndiaBased).Keep {
			line.India++
		}
		if line.Tech == 0 && !checked[p.SourceJobID] {
			keep, detailErr := verifyPosting(ctx, opt.Client, src, pb, b, p)
			if detailErr != nil {
				line.Status, line.Detail = classify(detailErr)
				return line
			}
			if keep {
				line.Tech = 1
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

func verifyPosting(ctx context.Context, c *httpclient.Client, src platform.Source, pb platform.Board, b seed.Board, p platform.Posting) (bool, error) {
	if !filter.Decide(toLocs(p.Locations), b.IndiaBased).Keep {
		return false, nil
	}
	d := filter.Classify(p.Title, platform.JoinFields(p.Department, p.Team), "")
	if !d.Keep && !d.NeedsJD {
		return false, nil
	}
	if p.NeedsDetail {
		if err := src.Detail(ctx, c, pb, &p); err != nil {
			return false, err
		}
	}
	plain := plainOf(p)
	d = filter.Classify(p.Title, platform.JoinFields(p.Department, p.Team), plain)
	return filter.Decide(toLocs(p.Locations), b.IndiaBased).Keep && d.Keep && !d.NeedsJD && !extract.ExplicitInternalOnly(p.Title, plain), nil
}
