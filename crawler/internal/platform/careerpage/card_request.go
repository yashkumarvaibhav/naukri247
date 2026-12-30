package careerpage

import (
	"context"
	"errors"
	"io"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// ErrUnreliable is a run-local stop, not a refusal.
var ErrUnreliable = errors.New("consecutive job page server or connection errors")

type cardRedirect struct{ location string }

func (*cardRedirect) Error() string { return "job page redirect" }

func canonicalDetail(list, raw, location string) string {
	from, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	to, err := from.Parse(strings.TrimSpace(location))
	if err != nil || !platform.ValidOwnPageURL(to.String()) || to.String() == raw {
		return ""
	}
	site := func(u *url.URL) string { return strings.TrimPrefix(strings.ToLower(u.Host), "www.") }
	samePage := func(a, b *url.URL) bool {
		return site(a) == site(b) && strings.TrimSuffix(a.EscapedPath(), "/") == strings.TrimSuffix(b.EscapedPath(), "/") && a.RawQuery == b.RawQuery
	}
	origin, err := url.Parse(list)
	if err != nil || site(origin) != site(from) || !samePage(from, to) || samePage(to, origin) || strings.Trim(to.Path, "/") == "" && to.RawQuery == "" {
		return ""
	}
	return to.String()
}

func serverError(err error) bool {
	if err == nil || requestTimedOut(err) || errors.Is(err, httpclient.ErrRetryAfterTooLong) || errors.Is(err, httpclient.ErrRobotsUnavailable) {
		return false
	}
	var status *httpclient.StatusError
	if errors.As(err, &status) {
		return status.Status >= 500 && status.Status < 600
	}
	var curl *httpclient.CurlError
	if errors.As(err, &curl) {
		switch curl.Code {
		case 5, 6, 7, 18, 35, 52, 55, 56: // DNS, connect, partial transfer, TLS, empty reply, send, receive
			return true
		}
	}
	var op *net.OpError
	var dns *net.DNSError
	return errors.As(err, &op) || errors.As(err, &dns) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

// Read one optional page, allowing one canonical hop. Both requests use
// the same loader and both spend a slot. No sleep after the final page.
func (s Source) readCard(ctx context.Context, out *platform.Result, p *platform.Posting, list string, get loader, attempts *int) ([]byte, error) {
	b := s.Budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.consecutive >= 3 {
		out.DetailStop = ErrUnreliable
	}
	for hop := 0; ; hop++ {
		if out.DetailStop != nil || !s.reserve(attempts) {
			if s.Defer != nil && (out.DetailStop == nil || errors.Is(out.DetailStop, ErrUnreliable)) {
				s.Defer(p.SourceJobID)
			}
			return nil, errDeferred
		}
		if delay := time.Until(b.resume); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		body, err := get(p.ApplyURL)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var redirect *cardRedirect
		if hop == 0 && errors.As(err, &redirect) {
			if target := canonicalDetail(list, p.ApplyURL, redirect.location); target != "" {
				p.ApplyURL = target
				continue
			}
		}
		if serverError(err) {
			b.consecutive++
			b.resume = time.Now().Add(5 * time.Second)
			if b.consecutive >= 3 {
				out.DetailStop = ErrUnreliable
			}
		} else {
			b.consecutive = 0
			if err != nil && stopOptional(err) {
				out.DetailStop = err
			} else if err != nil && requestTimedOut(err) && b.timeouts.Add(1) >= 2 {
				out.DetailStop = context.DeadlineExceeded
			}
		}
		if out.DetailStop != nil {
			b.used.Store(MaxDetails)
		}
		return body, err
	}
}

var errDeferred = errors.New("job page deferred")

func (s Source) requestOrder(rows []platform.Posting, cards []jobCard) []int {
	indices := make([]int, len(rows))
	for i := range indices {
		indices[i] = i
	}
	if len(s.Waiting) > 0 {
		ranks := make(map[string]int, len(s.Waiting))
		for i, id := range s.Waiting {
			ranks[id] = i - len(s.Waiting)
		}
		slices.SortStableFunc(indices, func(i, j int) int { return ranks[rows[i].SourceJobID] - ranks[rows[j].SourceJobID] })
	}
	// Supplemental actions must not displace a previously eligible
	// detail or use its last redirect slot. Keep waiting order per group.
	if slices.ContainsFunc(cards, func(c jobCard) bool { return c.linkOnly }) {
		slices.SortStableFunc(indices, func(i, j int) int {
			if cards[i].linkOnly == cards[j].linkOnly {
				return 0
			}
			if cards[i].linkOnly {
				return 1
			}
			return -1
		})
	}
	return indices
}
