package httpclient

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type politeTransport struct {
	client *Client
	next   http.RoundTripper
}

const family429Cooldown = 15 * time.Second

// Gate every HTTP hop, including redirects, until its response body is closed.
func (t politeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := t.client
	ctx := req.Context()
	host := req.URL.Host
	if err := checkCareerURL(ctx, req.URL); err != nil {
		return nil, err
	}
	if err := c.challengeBlock(host); err != nil {
		return nil, err
	}
	h := c.host(host)
	family := c.familyFor(req.URL.Hostname())
	if family != nil {
		if err := c.waitFamily(ctx, family, h, host); err != nil {
			return nil, err
		}
	}
	releaseFamily := func() {
		if family != nil {
			<-family.slot
		}
	}
	release, err := c.acquire(ctx, h)
	if err != nil {
		releaseFamily()
		return nil, err
	}
	// Wire time and queue time have separate budgets. Retry-After can exceed
	// the wire timeout while remaining inside the operator's wait cap.
	wireCtx, cancel := context.WithTimeout(ctx, c.timeout)
	done := func() {
		cancel()
		release()
		releaseFamily()
	}
	if err := ctx.Err(); err != nil {
		done()
		return nil, err
	}
	if err := c.challengeBlock(host); err != nil {
		done()
		return nil, err
	}
	if err := c.careerStop(ctx, host); err != nil {
		done()
		return nil, err
	}
	req = req.Clone(wireCtx)
	firstWorkday := family == &c.workday && family.lastStart.IsZero()
	if family != nil {
		now := time.Now()
		family.lastStart = now
		h.lastStart = now
		// Fresh HTTP/1.1 connections keep transport-level automatic retries
		// on stale idle connections from bypassing the family scheduler.
		req.Close = true
	}
	noteRequest(ctx)
	res, err := t.next.RoundTrip(req)
	if err != nil {
		c.noteResponse(host, 0)
		done()
		return nil, err
	}
	c.noteResponse(host, res.StatusCode)
	if isChallenge(req, res) {
		challenge := c.markChallenge(host, res.StatusCode, firstWorkday)
		if robotsHost, _ := ctx.Value(robotsRequestKey{}).(string); robotsHost != "" && robotsHost != host {
			c.markChallenge(robotsHost, res.StatusCode, false)
		}
		_ = res.Body.Close()
		done()
		return nil, challenge
	}
	if careerRequests(ctx) && (res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests) {
		c.stopCareer(ctx, host, &StatusError{Status: res.StatusCode, Path: req.URL.Path})
	}
	var rateLimitedUntil time.Time
	if family != nil && retryable(res.StatusCode) {
		attempt, _ := ctx.Value(attemptKey{}).(int)
		wait := retryWait(res.Header, attempt)
		if res.StatusCode == http.StatusTooManyRequests {
			wait = max(wait, family429Cooldown)
		}
		family.retryAt = time.Now().Add(wait)
		family.retryStatus = res.StatusCode
		if res.StatusCode == http.StatusTooManyRequests {
			rateLimitedUntil = family.retryAt
		}
	}
	res.Body = &limitedBody{ReadCloser: res.Body, release: done, rateLimitedUntil: rateLimitedUntil}
	return res, nil
}

type limitedBody struct {
	io.ReadCloser
	release          func()
	once             sync.Once
	rateLimitedUntil time.Time
}

func (b *limitedBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.release)
	return err
}

type familyGate struct {
	name        string
	gap         time.Duration
	slot        chan struct{}
	lastStart   time.Time
	retryAt     time.Time
	retryStatus int
}

func newFamilyGate(name string, gap time.Duration) familyGate {
	return familyGate{name: name, gap: gap, slot: make(chan struct{}, 1)}
}

func (c *Client) familyFor(hostname string) *familyGate {
	host := strings.TrimSuffix(strings.ToLower(hostname), ".")
	switch {
	case inHostFamily(host, "myworkdayjobs.com"):
		return &c.workday
	case inHostFamily(host, "keka.com"):
		return &c.keka
	case inHostFamily(host, "zohorecruit.com"), inHostFamily(host, "zohorecruit.in"):
		return &c.zoho
	default:
		return nil
	}
}

func inHostFamily(host, base string) bool {
	return host == base || strings.HasSuffix(host, "."+base)
}

// waitFamily holds the family slot as it waits, without taking a global slot.
func (c *Client) waitFamily(ctx context.Context, g *familyGate, h *hostCtl, host string) error {
	select {
	case g.slot <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := c.challengeBlock(host); err != nil {
		<-g.slot
		return err
	}
	if time.Until(g.retryAt) > c.retryAfterMax {
		<-g.slot
		return &FamilyCooldownError{Family: g.name, Status: g.retryStatus, until: g.retryAt, host: host}
	}
	c.mu.Lock()
	delay := h.delay
	c.mu.Unlock()
	next := g.lastStart.Add(g.gap)
	for _, at := range []time.Time{h.lastStart.Add(delay), g.retryAt} {
		if at.After(next) {
			next = at
		}
	}
	if err := waitContext(ctx, time.Until(next)); err != nil {
		<-g.slot
		return err
	}
	return nil
}

func (c *Client) acquire(ctx context.Context, h *hostCtl) (func(), error) {
	select {
	case h.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case c.global <- struct{}{}:
	case <-ctx.Done():
		<-h.sem
		return nil, ctx.Err()
	}
	waitCtx, cancel := context.WithTimeout(ctx, c.retryAfterMax)
	err := h.lim.Wait(waitCtx)
	cancel()
	if err != nil {
		<-c.global
		<-h.sem
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("host pacing wait: %w", context.DeadlineExceeded)
	}
	return func() {
		<-c.global
		<-h.sem
	}, nil
}

func (c *Client) host(host string) *hostCtl {
	c.mu.Lock()
	defer c.mu.Unlock()
	if h, ok := c.hosts[host]; ok {
		return h
	}
	h := &hostCtl{
		lim: rate.NewLimiter(rate.Limit(c.hostRPS), 1),
		sem: make(chan struct{}, c.hostN),
	}
	c.hosts[host] = h
	return h
}

func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable
}

func retryWait(h http.Header, attempt int) time.Duration {
	backoff := time.Second << min(attempt, 10)
	v := strings.TrimSpace(h.Get("Retry-After"))
	if sec, err := strconv.ParseUint(v, 10, 64); err == nil {
		if sec > uint64(math.MaxInt64/int64(time.Second)) {
			return time.Duration(math.MaxInt64)
		}
		return max(backoff, time.Duration(sec)*time.Second) // #nosec G115 -- overflow checked above.
	} else if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
		return time.Duration(math.MaxInt64)
	}
	if when, err := http.ParseTime(v); err == nil {
		return max(backoff, time.Until(when))
	}
	return backoff
}

func waitContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
