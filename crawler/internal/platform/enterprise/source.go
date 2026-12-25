// Package enterprise reads boards with a shared scheduled detail queue.
package enterprise

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type Source string
type request func(string, []byte) ([]byte, error)
type page struct {
	width     int // measured HTML page size
	total     int
	rows      []platform.Posting
	pagesOnly bool
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`)
var errInvalid = platform.ErrInvalidPortal
var errMissingPage = errors.New("page absent from capture")

func (s Source) live(ctx context.Context, c *httpclient.Client, b platform.Board) request {
	origin := "https://" + b.Token
	base := platform.BaseURL(ctx, origin)
	ctx = httpclient.WithEnterpriseRequests(ctx)
	if s == platform.Kula {
		ctx = httpclient.WithCareerRequestsNoRedirects(ctx)
	}
	return func(u string, body []byte) ([]byte, error) {
		if !strings.HasPrefix(u, origin+"/") {
			return nil, errInvalid
		}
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
		if res.Status != 200 {
			return nil, &httpclient.StatusError{Status: res.Status}
		}
		return res.Body, nil
	}
}
func (s Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	return list(string(s), b, s.live(ctx, c, b))
}
func list(kind string, b platform.Board, read request) (platform.Result, error) {
	if !b.Valid(kind) {
		return platform.Result{}, errInvalid
	}
	switch kind {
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
	return detail(string(s), b, p, s.live(ctx, c, b))
}
func detail(kind string, b platform.Board, p *platform.Posting, read request) error {
	if !b.Valid(kind) || !validID.MatchString(p.SourceJobID) {
		return errInvalid
	}
	switch kind {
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
	if !strings.HasPrefix(p.ApplyURL, "https://"+b.Token+"/job/") {
		return errInvalid
	}
	data, err := read(p.ApplyURL, nil)
	if err != nil {
		return err
	}
	return htmlDetail(data, p)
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
	seen := map[string]string{}
	total, n := -1, 1
	only := false
	declared := -1
	var suspect, other []int
	repairing := false
	read := func(i int) error {
		p, err := fetch(i * width)
		if err != nil {
			return err
		}
		if p.total < 0 || p.total > 10000000 {
			return errInvalid
		}
		if total < 0 {
			declared = p.total
			total, only = p.total, p.pagesOnly
			n = max(1, (total+width-1)/width)
			if !only {
				out.ListedTotal = &total
			}
		} else if only != p.pagesOnly || declared != p.total {
			return errInvalid
		}
		if only && i == n-1 {
			if len(p.rows) == 0 || len(p.rows) > width {
				return errInvalid
			}
			if out.ListedTotal != nil && total != i*width+len(p.rows) {
				return errInvalid
			}
			total = i*width + len(p.rows)
			out.ListedTotal = &total
		}
		gap := len(p.rows) != min(width, total-i*width)
		for _, row := range p.rows {
			if !validID.MatchString(row.SourceJobID) || strings.TrimSpace(row.Title) == "" {
				return errInvalid
			}
			if sig, ok := seen[row.SourceJobID]; ok {
				if sig != row.ListSignature {
					return errInvalid
				}
				gap = true
				continue
			}
			seen[row.SourceJobID] = row.ListSignature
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
	if n <= limit && len(seen) < total {
		repairing = true
		for _, i := range append(suspect, other...) {
			if err := read(i); err != nil {
				return out, err
			}
			if len(seen) >= total {
				break
			}
		}
	}
	out.Truncated = n > limit || len(seen) != total
	return out, nil
}

// Supports identifies boards sharing the scheduled cohort and detail queue.
func Supports(kind string) bool {
	switch kind {
	case platform.Oracle, platform.SuccessFactors, platform.RippleHire, platform.BambooHR, platform.Breezy, platform.Kula:
		return true
	}
	return false
}
