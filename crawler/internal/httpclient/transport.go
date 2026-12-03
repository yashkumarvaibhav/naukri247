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

// Gate every HTTP hop, including redirects, until its response body is closed.
func (t politeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := t.client
	ctx := req.Context()
	host := req.URL.Host
	h := c.host(host)
	family := isWorkday(req.URL.Hostname())
	if family {
		if err := c.waitWorkday(ctx, h); err != nil {
			return nil, err
		}
	}
	releaseFamily := func() {
		if family {
			<-c.workday.slot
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
	req = req.Clone(wireCtx)
	if family {
		now := time.Now()
		c.workday.lastStart = now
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
	if family && retryable(res.StatusCode) {
		attempt, _ := ctx.Value(attemptKey{}).(int)
		c.workday.retryAt = time.Now().Add(retryWait(res.Header, attempt))
		c.workday.retryStatus = res.StatusCode
	}
	res.Body = &limitedBody{ReadCloser: res.Body, release: done}
	return res, nil
}

type limitedBody struct {
	io.ReadCloser
	release func()
	once    sync.Once
}

func (b *limitedBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.release)
	return err
}

type workdayGate struct {
	slot        chan struct{}
	lastStart   time.Time
	retryAt     time.Time
	retryStatus int
}

func isWorkday(hostname string) bool {
	host := strings.TrimSuffix(strings.ToLower(hostname), ".")
	return host == "myworkdayjobs.com" || strings.HasSuffix(host, ".myworkdayjobs.com")
}

// waitWorkday holds the family slot as it waits, without taking a global slot.
func (c *Client) waitWorkday(ctx context.Context, h *hostCtl) error {
	g := &c.workday
	select {
	case g.slot <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	if time.Until(g.retryAt) > c.retryAfterMax {
		<-g.slot
		return fmt.Errorf("%w: %w", ErrWorkdayCooldown, &StatusError{Status: g.retryStatus, Path: "Workday family cooldown"})
	}
	c.mu.Lock()
	delay := h.delay
	c.mu.Unlock()
	next := g.lastStart.Add(c.workdayGap)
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
