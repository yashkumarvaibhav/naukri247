// Package enterprise reads boards with a shared scheduled detail queue.
package enterprise

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type Source string
type request func(string, []byte) ([]byte, error)
type page struct {
	sfIssue   string // unavailable SF page after any transport retry
	width     int    // measured HTML page size
	total     int
	rows      []platform.Posting
	pagesOnly bool
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`)
var errInvalid = platform.ErrInvalidPortal
var errMissingPage = errors.New("page absent from capture")

// ErrJobGone reports a job detail page that returned 404/410, redirected away
// from the job, or explicitly stated the job is no longer available.
var ErrJobGone = fmt.Errorf("job no longer available: %w", errInvalid)

func (s Source) live(ctx context.Context, c *httpclient.Client, b platform.Board, final *string) request {
	origin := "https://" + b.Token
	base := platform.BaseURL(ctx, origin)
	override, err := url.Parse(platform.BaseURL(ctx, ""))
	if err == nil && override.Scheme == "http" && override.Hostname() == "127.0.0.1" && override.User == nil && override.Port() != "" {
		ctx = httpclient.WithEnterpriseLoopback(ctx)
	} else {
		ctx = httpclient.WithEnterpriseRequests(ctx)
	}
	if s == platform.Kula || s == platform.Radancy {
		ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	}
	return func(u string, body []byte) ([]byte, error) {
		if s == platform.SuccessFactors && ctx.Err() != nil {
			return nil, errors.Join(ctx.Err(), context.Canceled)
		}
		if !strings.HasPrefix(u, origin+"/") {
			return nil, errInvalid
		}
		origURL := u
		u = base + strings.TrimPrefix(u, origin)
		var res httpclient.Response
		var err error
		if s == platform.RippleHire {
			headers := map[string]string{"Accept": "application/json"}
			if body == nil {
				res, err = c.Get(ctx, u, headers)
			} else {
				headers["Content-Type"] = "application/x-www-form-urlencoded"
				res, err = c.Do(ctx, "POST", u, body, headers)
			}
		} else if body == nil {
			res, err = c.Get(ctx, u, nil)
		} else {
			res, err = c.PostJSON(ctx, u, body, nil)
		}
		if err != nil {
			return nil, err
		}
		if (res.Status == http.StatusNotFound || res.Status == http.StatusGone) && s == platform.SuccessFactors && isSFJobURL(origURL, origin) {
			return nil, fmt.Errorf("%w: %w", ErrJobGone, &httpclient.StatusError{Status: res.Status})
		}
		if res.Status != 200 {
			return nil, &httpclient.StatusError{Status: res.Status}
		}
		if final != nil && res.FinalURL != "" {
			*final = res.FinalURL
			if base != origin && strings.HasPrefix(*final, base+"/") {
				*final = origin + strings.TrimPrefix(*final, base)
			}
		}
		return res.Body, nil
	}
}

func isSFJobURL(raw, origin string) bool {
	if !strings.HasPrefix(raw, origin+"/") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	_, _, ok := sfJobPathParts(u.Path)
	return ok
}

func (s Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	read := s.live(ctx, c, b, nil)
	if s == platform.SuccessFactors && b.Valid(platform.SuccessFactors) {
		return sfSearch(b, read, func(raw string, consume func(io.Reader) error) error {
			stream := s.live(httpclient.WithResponseStream(ctx, consume), c, b, nil)
			_, err := sfListReader(stream)(raw, nil)
			return err
		})
	}
	return list(string(s), b, read)
}
func list(kind string, b platform.Board, read request) (platform.Result, error) {
	if !b.Valid(kind) {
		return platform.Result{}, errInvalid
	}
	switch kind {
	case platform.Radancy:
		return radancyList(b, read)
	case platform.BambooHR:
		return bamboo(b, read)
	case platform.Breezy:
		return breezy(b, read)
	case platform.Kula:
		return kula(b, read)
	case platform.RippleHire:
		return rippleList(b, read, 10)
	case platform.Oracle:
		return oracle(b, read)
	case platform.SuccessFactors:
		return successFactors(b, read)
	}
	return platform.Result{}, errInvalid
}
func (s Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if s != platform.SuccessFactors {
		return detail(string(s), b, p, s.live(ctx, c, b, nil))
	}
	final := p.ApplyURL
	return sfDetail(b, p, s.live(ctx, c, b, &final), &final)
}
func detail(kind string, b platform.Board, p *platform.Posting, read request) error {
	if !b.Valid(kind) || !validID.MatchString(p.SourceJobID) {
		return errInvalid
	}
	switch kind {
	case platform.Radancy:
		return radancyDetail(b, p, read)
	case platform.BambooHR:
		return bambooDetail(b, p, read)
	case platform.Breezy, platform.Kula:
		return structuredDetail(kind, b, p, read)
	}
	if kind == platform.RippleHire {
		return rippleDetail(b, p, read)
	}
	if kind == platform.Oracle {
		return oracleDetail(b, p, read)
	}
	final := p.ApplyURL
	return sfDetail(b, p, read, &final)
}
func sign(p *platform.Posting, extra string) {
	p.NeedsDetail = true
	raw, _ := json.Marshal(p)
	p.ListSignature = fmt.Sprintf("%x", sha256.Sum256(append(raw, extra...)))
}

// Count distinct source IDs before local location or title filtering. With
// shifting offsets the missing row can be on either side of a page boundary.
func pages(width, limit int, fetch func(int) (page, error)) (platform.Result, error) {
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	var out platform.Result
	seen := map[string]int{}
	fetched := map[int]bool{}
	total, n := -1, 1
	only := false
	declared := -1
	lastConfirmed := false
	var suspect, other []int
	repairing := false
	read := func(i int) error {
		p, err := fetch(i * width)
		if err != nil {
			return err
		}
		if p.sfIssue != "" {
			fetched[i] = true // exhausted this offset, including during a repair pass
			out.SFListIssue = p.sfIssue
			out.Truncated = true
			return nil
		}
		if p.total < 0 || p.total > 10000000 {
			return errInvalid
		}
		fetched[i] = true
		if total < 0 {
			declared = p.total
			total, only = p.total, p.pagesOnly
			n = max(1, (total+width-1)/width)
			if !only {
				t := total
				out.ListedTotal = &t
			}
		} else {
			if only != p.pagesOnly {
				return errInvalid
			}
			if p.total != declared {
				declared = p.total
				n = max(1, (p.total+width-1)/width)
				total = p.total
				if !only {
					t := total
					out.ListedTotal = &t
				} else {
					out.ListedTotal = nil
					lastConfirmed = false
				}
			}
		}
		if only && i == n-1 {
			if len(p.rows) == 0 || len(p.rows) > width {
				return errInvalid
			}
			total = i*width + len(p.rows)
			t := total
			out.ListedTotal = &t
			lastConfirmed = true
		}
		gap := len(p.rows) != min(width, max(0, total-i*width))
		for _, row := range p.rows {
			if !validID.MatchString(row.SourceJobID) || strings.TrimSpace(row.Title) == "" {
				return errInvalid
			}
			if idx, ok := seen[row.SourceJobID]; ok {
				out.Postings[idx] = row
				gap = true
				continue
			}
			seen[row.SourceJobID] = len(out.Postings)
			out.Postings = append(out.Postings, row)
		}
		if repairing {
			return nil
		}
		if gap {
			suspect = append(suspect, i)
		} else {
			other = append(other, i)
		}
		return nil
	}
	for i := 0; i < min(n, limit); i++ {
		if err := read(i); err != nil {
			return out, err
		}
	}
	missingPage := func() bool {
		for i := 0; i < min(n, limit); i++ {
			if !fetched[i] {
				return true
			}
		}
		return false
	}
	// A known hole cannot be repaired by rereading unrelated pages.
	if out.SFListIssue != "" {
		return out, nil
	}
	if n <= limit && (len(seen) < total || missingPage()) {
		repairing = true
		for i := 0; i < min(n, limit); i++ {
			if !fetched[i] {
				if err := read(i); err != nil {
					return out, err
				}
			}
		}
		if len(seen) < total {
			for _, i := range append(suspect, other...) {
				if err := read(i); err != nil {
					return out, err
				}
				for j := 0; j < min(n, limit); j++ {
					if !fetched[j] {
						if err := read(j); err != nil {
							return out, err
						}
					}
				}
				if n > limit || (len(seen) >= total && !missingPage()) {
					break
				}
			}
		}
	}
	out.Truncated = out.Truncated || n > limit || missingPage() || len(seen) != total || (only && !lastConfirmed)
	return out, nil
}

// Supports identifies boards sharing the scheduled cohort and detail queue.
func Supports(kind string) bool {
	switch kind {
	case platform.Oracle, platform.SuccessFactors, platform.RippleHire, platform.BambooHR, platform.Breezy, platform.Kula, platform.Radancy:
		return true
	}
	return false
}
