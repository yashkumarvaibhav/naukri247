package httpclient

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// politeTransport gates every hop. Workday hops (robots, list, detail and the
// redirects of a Workday robots fetch) go to the curl wire; every other hop goes
// to the Go wire in next (D-099, D-100).
type politeTransport struct {
	client  *Client
	next    http.RoundTripper
	workday http.RoundTripper
}

type wireReady interface{ ready() error }

// wire picks the sender for one hop before any request is counted. A Workday
// hop never falls back to the Go client.
func (t politeTransport) wire(workday bool) (http.RoundTripper, string, error) {
	if !workday {
		if _, curl := t.next.(*curlTransport); curl {
			return t.next, "curl", nil
		}
		return t.next, "", nil
	}
	if t.workday == nil {
		return nil, "", ErrCurlUnavailable
	}
	if r, ok := t.workday.(wireReady); ok {
		if err := r.ready(); err != nil {
			return nil, "", err
		}
	}
	return t.workday, "curl", nil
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
	family := c.requestFamily(ctx, req.URL.Hostname())
	robotsHost, _ := ctx.Value(robotsRequestKey{}).(string)
	workday := c.isWorkdayHost(host) || (robotsHost != "" && c.isWorkdayHost(robotsHost))
	// A robots redirect can leave the tenant domain. Keep its original
	// gate and recheck the origin after waiting behind another tenant.
	if workday {
		family = &c.workday
	}
	wire, via, err := t.wire(workday)
	if publicPeersOnly(ctx) || (robotsHost != "" && robotsHost != host && ctx.Value(careerNoRedirectsKey{}) == true) {
		wire = c.public
	}
	if err != nil {
		return nil, err
	}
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
	if workday && robotsHost != "" {
		if err := c.challengeBlock(robotsHost); err != nil {
			done()
			return nil, err
		}
	}
	if err := c.careerStop(ctx, host); err != nil {
		done()
		return nil, err
	}
	req = req.Clone(wireCtx)
	if err := c.webBotAuth.sign(req); err != nil {
		closeRequestBody(req)
		done()
		return nil, err
	}
	if family != nil {
		now := time.Now()
		family.lastStart = now
		c.mu.Lock()
		h.lastStart = now
		c.mu.Unlock()
		// Fresh HTTP/1.1 connections keep transport-level automatic retries
		// on stale idle connections from bypassing the family scheduler.
		req.Close = true
	}
	noteRequest(ctx)
	res, err := wire.RoundTrip(req)
	if err != nil {
		c.noteResponse(host, 0, nil, via)
		if robotsHost == "" && ctx.Err() == nil {
			err = jobTransportFailure(host, err)
		}
		done()
		return nil, err
	}
	refused := res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests
	var refusal *HTTPRefusal
	eightfoldRefusal := family == &c.eightfold && refused
	if eightfoldRefusal {
		refusal = eightfoldRefusalReceipt(req, res)
	}
	c.noteResponse(host, res.StatusCode, refusal, via)
	evidence := hasChallengeEvidence(req, res, workday)
	challenged := evidence || workday && refused
	var rateLimitedUntil time.Time
	serverError := res.StatusCode >= 500 && res.StatusCode < 600
	limited := res.StatusCode == http.StatusTooManyRequests
	after := res.Header.Get("Retry-After") != ""
	if family != nil && (limited || serverError || refused && after) {
		attempt, _ := ctx.Value(attemptKey{}).(int)
		wait := retryWait(res.Header, attempt)
		if limited {
			wait = max(wait, family429Cooldown)
		}
		until := time.Now().Add(wait)
		if serverError && !after && !workday && family != &c.eightfold {
			c.mu.Lock()
			h.retryAt, h.retryStatus = until, res.StatusCode
			c.mu.Unlock()
		} else {
			family.retryAt, family.retryStatus = until, res.StatusCode
			if limited {
				rateLimitedUntil = until
			}
		}
	}
	if family == &c.eightfold && (refused || challenged) {
		// Set before releasing the family slot. Even already queued robots and
		// redirect hops must observe the first refusal.
		c.mu.Lock()
		c.eightfoldReason = "bot_page"
		if refused {
			c.eightfoldReason = fmt.Sprintf("http_%d", res.StatusCode)
		}
		c.eightfoldUntil = family.retryAt
		c.mu.Unlock()
		family.stopped = true
		family.retryStatus = res.StatusCode
	}
	if challenged {
		challenge := c.markChallenge(host, res.StatusCode, evidence)
		if robotsHost != "" && robotsHost != host {
			c.markChallenge(robotsHost, res.StatusCode, evidence)
		}
		_ = res.Body.Close()
		done()
		return nil, challenge
	}
	if careerRequests(ctx) && refused {
		c.stopCareer(ctx, host, &StatusError{Status: res.StatusCode, Path: req.URL.Path})
	}
	res.Body = &limitedBody{ReadCloser: res.Body, release: done, rateLimitedUntil: rateLimitedUntil}
	return res, nil
}

func eightfoldRefusalReceipt(req *http.Request, res *http.Response) *HTTPRefusal {
	headers := make(http.Header)
	for key, values := range res.Header {
		if strings.EqualFold(key, "Retry-After") || strings.HasPrefix(strings.ToLower(key), "x-ratelimit-") {
			headers[http.CanonicalHeaderKey(key)] = slices.Clone(values)
		}
	}
	return &HTTPRefusal{Path: req.URL.EscapedPath(), StatusLine: res.Proto + " " + res.Status, Headers: headers}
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
	stopped     bool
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

func (c *Client) requestFamily(ctx context.Context, hostname string) *familyGate {
	if ctx.Value(enterpriseKey{}) == true {
		hostname = strings.ToLower(hostname)
		if inHostFamily(hostname, "ripplehire.com") {
			return &c.ripple
		}
		if inHostFamily(hostname, "oraclecloud.com") {
			return &c.oracle
		}
		return &c.host(hostname).enterprise
	}
	if ctx.Value(eightfoldRequestsKey{}) == true {
		return &c.eightfold
	}
	return c.familyFor(hostname)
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
	// Recheck after queuing behind another request for this tenant.
	// Never hold the family slot during a tenant's private backoff.
	for {
		select {
		case g.slot <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
		c.mu.Lock()
		until, status := h.retryAt, h.retryStatus
		c.mu.Unlock()
		wait := time.Until(until)
		if wait <= 0 {
			break
		}
		<-g.slot
		if wait > c.retryAfterMax {
			return &FamilyCooldownError{Family: g.name, Status: status, until: until, host: host}
		}
		if err := waitContext(ctx, wait); err != nil {
			return err
		}
	}
	if err := c.challengeBlock(host); err != nil {
		<-g.slot
		return err
	}
	if err := c.careerStop(ctx, host); err != nil {
		<-g.slot
		return err
	}
	if g.stopped || time.Until(g.retryAt) > c.retryAfterMax {
		<-g.slot
		return &FamilyCooldownError{Family: g.name, Status: g.retryStatus, until: g.retryAt, host: host}
	}
	c.mu.Lock()
	delay, lastHostStart := h.delay, h.lastStart
	c.mu.Unlock()
	next := g.lastStart.Add(g.gap)
	for _, at := range []time.Time{lastHostStart.Add(delay), g.retryAt} {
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
		enterprise: newFamilyGate("successfactors", c.enterpriseGap),
		lim:        rate.NewLimiter(rate.Limit(c.hostRPS), 1),
		sem:        make(chan struct{}, c.hostN),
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
