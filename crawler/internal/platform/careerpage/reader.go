// Package careerpage reads employer lists without executing scripts.
package careerpage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const MaxDetails = 40

// DetailBudget is shared by the employer's boards and late passes in one run.
type DetailBudget struct {
	used     atomic.Int64
	retries  atomic.Int64
	timeouts atomic.Int32
	// Serialize optional requests across boards so the next request observes
	// the previous response, including its backoff.
	mu          sync.Mutex
	resume      time.Time
	consecutive int
}

type Source struct {
	// Set on a copy only after the live reader returns no postings.
	expanded bool
	cached   map[string]savedResponse
	// JSON filters are evaluated on list facts before spending a slot.
	Eligible  func(platform.Posting) bool
	EmptyText func(signature string)
	// Optional metadata for publication review only, before list deduplication.
	JSONReview *JSONReview
	// Known matches the last proven list signature, including cached exclusions.
	Known  func(*platform.Posting) bool
	Budget *DetailBudget
	// Give ordinary details on all sibling sites priority over stale marks.
	Recheck        func(id, signature string) bool
	BeforeRechecks func()
	// NoteDetail reports transport errors consumed by optional card fallback.
	NoteDetail func(string)
	// Waiting orders requests only. Defer records unrequested listing IDs.
	Retry   func(string) bool
	Waiting []string
	Defer   func(string)
	// Retain restores a previously proved detail after an inconclusive
	// optional read. Its old signature is left in place for a future retry.
	Retain func(*platform.Posting) bool
	byURL  map[string]string
	byID   map[string]string
}

// Keep a proved www redirect associated with the original list address.
func cardURLKey(raw string) string {
	return strings.Replace(normalize.ApplyURL(raw), "https://www.", "https://", 1)
}

// Remember binds a previously proved direct detail to its listing ID.
// Shared list URLs and form destinations have no identity.
func (s *Source) Remember(id, norm string) {
	if norm == "" {
		return
	}
	norm = cardURLKey(norm)
	if s.byURL == nil {
		s.byURL = map[string]string{}
		s.byID = map[string]string{}
	}
	if old, ok := s.byURL[norm]; ok && old != id {
		s.byURL[norm] = ""
	} else {
		s.byURL[norm] = id
	}
	s.byID[id] = norm
}

func (s Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	if b.Site == platform.Avature {
		ctx = httpclient.WithAvatureRequests(ctx)
	}
	// Only the explicit httptest loopback override uses the test transport.
	override, err := url.Parse(platform.BaseURL(ctx, ""))
	if err != nil || override.Scheme != "http" || override.Hostname() != "127.0.0.1" || override.User != nil || override.Port() == "" {
		ctx = httpclient.WithPublicPeers(ctx)
	}
	result, err := s.readContext(ctx, b, func(raw string) ([]byte, error) {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		base := platform.BaseURL(ctx, "https://"+u.Host)
		c.MinimumHostDelay(base, time.Second)
		requestCtx := ctx
		optional := (b.Site == "page" || b.Site == "json") && raw != b.Token
		if optional {
			requestCtx = httpclient.WithCareerDetail(ctx)
		}
		res, err := c.Get(requestCtx, base+u.RequestURI(), nil)
		if err != nil {
			if optional {
				err = s.detailError(err)
			}
			return nil, err
		}
		if optional {
			switch res.Status {
			case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
				return nil, &cardRedirect{location: res.Header.Get("Location")}
			}
		}
		if res.Status != http.StatusOK {
			return nil, &httpclient.StatusError{Status: res.Status, Path: u.Path}
		}
		return res.Body, nil
	})
	if b.Site == "page" && ctx.Err() != nil {
		return platform.Result{}, ctx.Err()
	}
	return result, err
}

// Details are proved before exposing the result to either admission or expiry.
func (Source) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	return platform.ErrInvalidPortal
}

type loader func(string) ([]byte, error)

type savedResponse struct {
	body []byte
	err  error
}

// Read uses only the supplied offline loader. A missing indexed file is
// incomplete evidence, never an instruction to try the network.
func Read(b platform.Board, get loader) (platform.Result, error) {
	return Source{}.read(b, func(u string) ([]byte, error) {
		data, err := get(u)
		if err != nil && u != b.Token {
			if b.Site == platform.Avature || stopOptional(err) {
				return nil, err
			}
			// Offline reads have no board deadline. Keep individual timeouts
			// visible to the same detail budget as live reads.
			if b.Site == "page" && (requestTimedOut(err) || serverError(err)) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %v", ErrMissingFile, err)
		}
		return jobtext.Decode(data, ""), err
	})
}

func (s Source) read(b platform.Board, get loader) (platform.Result, error) {
	return s.readContext(context.Background(), b, get)
}

func (s Source) readContext(ctx context.Context, b platform.Board, get loader) (platform.Result, error) {
	var out platform.Result
	if !b.Valid(platform.CareerPage) {
		return out, platform.ErrInvalidPortal
	}
	body, err := get(b.Token)
	if err != nil {
		return out, err
	}
	switch b.Site {
	case platform.Avature:
		return s.avature(b, body, get)
	case "links":
		// Links may have loaded pagination and details before finding no
		// proved jobs. Reuse even negative responses and their budget slots.
		if s.Budget == nil {
			s.Budget = new(DetailBudget)
		}
		s.cached = map[string]savedResponse{b.Token: {body: body}}
		load := func(url string) ([]byte, error) {
			if r, ok := s.cached[url]; ok {
				return r.body, r.err
			}
			data, err := get(url)
			s.cached[url] = savedResponse{data, err}
			return data, err
		}
		out, err = s.links(b, body, load)
		if !s.expanded && retryEmpty(ctx, out, err) {
			s.expanded = true
			return s.links(b, body, load)
		}
		return out, err
	case "json":
		// Both rule sets use the same JSON reader. Never repeat enrichment.
		records := make(map[string]fields)
		out, err = rows(body, b.Tenant, b.Token, s.JSONReview, records)
		if err == nil {
			out = distinct(out)
			fillListText(out.Postings, records)
			if s.JSONReview == nil {
				err = s.enrichJSON(ctx, b, &out, records, get)
			}
			for i := range out.Postings {
				p := &out.Postings[i]
				p.ClosingText = p.DescriptionPlain
				p.Closed = p.Closed || ClosedStatus(p.DescriptionPlain)
			}
			return out, err
		}
	case "page":
		out, err = s.inline(ctx, body, b.Token, get)
		// Inline enrichment only loads details for existing postings.
		if !s.expanded && retryEmpty(ctx, out, err) {
			s.expanded = true
			out, err = s.inline(ctx, body, b.Token, get)
		}
	}
	if err != nil {
		return platform.Result{}, err
	}
	return distinct(out), nil
}

func retryEmpty(ctx context.Context, out platform.Result, err error) bool {
	return len(out.Postings) == 0 && out.DetailStop == nil && ctx.Err() == nil &&
		(err == nil || errors.Is(err, platform.ErrInvalidPortal) && !stopOptional(err))
}

func distinct(r platform.Result) platform.Result {
	seen := map[string]bool{}
	urls := map[string]int{}
	result := r.Postings[:0]
	for _, p := range r.Postings {
		if localeCode(p.Title) {
			continue
		}
		if seen[p.SourceJobID] {
			r.Truncated = true
			continue
		}
		seen[p.SourceJobID] = true
		urls[normalize.ApplyURL(p.ApplyURL)]++
		result = append(result, p)
	}
	for i, p := range result {
		if urls[normalize.ApplyURL(p.ApplyURL)] > 1 {
			result[i].SharedApply = true
		}
	}
	r.Postings = result
	return r
}

// Career list signatures cache both successful details and exclusions.
// Revisit decisions made before the current relevance rules without changing
// the listing identity or bypassing the shared detail budget.
func decisionSignature(parts ...string) string {
	return digest(append(parts, filter.RulesVersion)...)
}

func digest(parts ...string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, "\x00"))))
}

func resolve(base, ref string) string {
	if strings.TrimSpace(ref) == "" {
		return ""
	}
	u, err := url.Parse(base)
	if err != nil {
		return ""
	}
	v, err := u.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ""
	}
	v.Fragment = ""
	if u.Scheme == "https" && v.Scheme == "http" && strings.EqualFold(v.Host, u.Host) {
		v.Scheme = "https"
	}
	if !platform.ValidOwnPageURL(v.String()) {
		return ""
	}
	return v.String()
}

func (s Source) links(b platform.Board, body []byte, get loader) (platform.Result, error) {
	var out platform.Result
	limit := 6
	if b.PageCap > 0 {
		limit = min(limit, b.PageCap)
	}
	pages := []string{b.Token}
	queued := map[string]bool{b.Token: true}
	seen := map[string]bool{}
	// A later list page may need a late retry. Finish pagination before
	// spending the employer's shared detail slots on this board.
	var lists []listing
	total, attempts := 0, 0
	var rechecks []platform.Posting
	strict := map[string]bool{}
	readDetail := func(p platform.Posting, fromSlug bool) error {
		ok, err := s.loadDetail(&p, fromSlug, get, &attempts)
		if err != nil {
			return err
		}
		if !ok {
			out.Truncated = true
			return nil
		}
		out.Postings = append(out.Postings, p)
		return nil
	}
	for i := 0; i < len(pages); i++ {
		raw := pages[i]
		if i > 0 {
			var err error
			body, err = get(raw)
			if errors.Is(err, ErrMissingFile) {
				out.Truncated = true
				continue
			}
			if err != nil {
				return platform.Result{}, err
			}
		}
		list := s.jobLinks(body, raw)
		if len(list.jobs) == 0 && (!list.empty || i != 0) {
			return platform.Result{}, platform.ErrInvalidPortal
		}
		total = max(total, list.total)
		out.Truncated = out.Truncated || list.partial
		for _, next := range list.next {
			if queued[next] {
				continue
			}
			if len(pages) >= limit {
				out.Truncated = true
				break
			}
			queued[next] = true
			pages = append(pages, next)
		}
		lists = append(lists, list)
	}
	for _, list := range lists {
		for _, p := range list.jobs {
			if seen[p.SourceJobID] {
				out.Truncated = true
				continue
			}
			seen[p.SourceJobID] = true
			if !p.Closed && (s.Retry != nil && s.Retry(p.SourceJobID) || s.Recheck != nil && s.Recheck(p.SourceJobID, p.ListSignature)) {
				rechecks = append(rechecks, p)
				strict[p.SourceJobID] = list.fromSlug[p.SourceJobID]
			} else if err := readDetail(p, list.fromSlug[p.SourceJobID]); err != nil {
				return platform.Result{}, err
			}
		}
	}
	// A new arrival may be on the last list page. Reuse the same employer
	// counter and proof requirements for any remaining slots.
	if len(rechecks) > 0 && s.BeforeRechecks != nil {
		s.BeforeRechecks()
	}
	for _, i := range s.requestOrder(rechecks) {
		c := rechecks[i]
		if err := readDetail(c, strict[c.SourceJobID]); err != nil {
			return platform.Result{}, err
		}
	}
	if len(out.Postings) == 0 && len(seen) > 0 {
		return platform.Result{}, platform.ErrInvalidPortal
	}
	out.Truncated = out.Truncated || total > len(out.Postings)
	return distinct(out), nil
}

var ErrMissingFile = errors.New("detail absent from saved files")

func (s Source) loadDetail(p *platform.Posting, strict bool, get loader, attempts *int) (bool, error) {
	if p.Closed {
		return true, nil
	}
	if s.Known != nil && s.Known(p) {
		p.NeedsDetail = true
		return true, nil
	}
	if _, cached := s.cached[p.ApplyURL]; !cached && !s.reserve(attempts, p.SourceJobID) {
		if s.Retry != nil && s.Retry(p.SourceJobID) {
			s.Defer(p.SourceJobID)
			p.NeedsDetail = true
			return true, nil
		}
		return false, nil
	}
	body, err := get(p.ApplyURL)
	if err != nil {
		if missingDetail(err) {
			return false, nil
		}
		return false, s.detailError(err)
	}
	return s.proveDetail(p, body, strict), nil
}

func (s Source) detailError(err error) error {
	category := httpclient.JobTransportCategory(err)
	if category == "" {
		return err
	}
	if s.NoteDetail != nil {
		s.NoteDetail(category)
	}
	return fmt.Errorf("%w: %w", platform.ErrDetailRead, err)
}

// Take reserves one request across all boards for this employer.
func (b *DetailBudget) Take() bool { return b.used.Add(1) <= MaxDetails }

func (s Source) reserve(attempts *int, id string) bool {
	// Reopening requests, including redirect hops, share a tenth of the domain cap.
	if s.Retry != nil && s.Retry(id) && s.Budget.retries.Add(1) > MaxDetails/10 {
		return false
	}
	if *attempts >= MaxDetails || s.Budget != nil && !s.Budget.Take() {
		return false
	}
	*attempts++
	return true
}

func missingDetail(err error) bool {
	var status *httpclient.StatusError
	return errors.As(err, &status) && (status.Status == 404 || status.Status == 410) || errors.Is(err, ErrMissingFile)
}
