// Package httpclient is the polite HTTP client: honest user agent, robots.txt,
// per-host limits, and back-off. It never retries a 403 and never ignores robots.txt.
package httpclient

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/robots"
	"golang.org/x/time/rate"
)

const maxBody = 32 << 20

// Errors returned to callers. Boards stop on ErrForbidden and ErrRobotsDisallowed.
var (
	ErrRobotsDisallowed  = errors.New("robots.txt disallows this path")
	ErrRobotsUnavailable = errors.New("robots.txt unavailable")
	ErrForbidden         = errors.New("http 403")
	ErrRetriesExhausted  = errors.New("retries exhausted after 429/503")
	ErrRetryAfterTooLong = errors.New("retry-after exceeds the wait cap; board skipped")
)

// StatusError is a non-retryable HTTP status.
type StatusError struct {
	Status int
	Path   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("http %d %s", e.Status, e.Path)
}

// Options configures a client. Zero values are filled by New.
type Options struct {
	UserAgent         string
	GlobalConcurrency int
	HostConcurrency   int
	HostRPS           float64
	Timeout           time.Duration
	MaxRetries        int
	RetryAfterMax     time.Duration
	// Sleep replaces time.Sleep in tests. Production leaves it nil.
	Sleep func(ctx context.Context, d time.Duration) error
}

// Finding is one host's robots.txt result, for the run report.
type Finding struct {
	Host        string
	RobotsURL   string
	Status      int
	Error       string
	CrawlDelay  time.Duration
	DisallowAll bool
}

// Response is a completed HTTP call.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
	ETag   string
}

// Client fetches URLs politely. One client is one crawl run (robots cached).
type Client struct {
	ua            string
	http          *http.Client
	global        chan struct{}
	hostN         int
	hostRPS       float64
	maxRetries    int
	retryAfterMax time.Duration
	sleep         func(ctx context.Context, d time.Duration) error

	mu      sync.Mutex
	hosts   map[string]*hostCtl
	robots  map[string]*robotsCache
	bytes   int64
	finding map[string]Finding
}

type hostCtl struct {
	lim *rate.Limiter
	sem chan struct{}
}

type robotsCache struct {
	set    *robots.Set
	status int
	err    string
}

// New builds a client. It does not cap the rate; the CLI does (CR-2).
func New(opt Options) *Client {
	if opt.GlobalConcurrency < 1 {
		opt.GlobalConcurrency = 16
	}
	if opt.HostConcurrency < 1 {
		opt.HostConcurrency = 2
	}
	if opt.HostRPS <= 0 {
		opt.HostRPS = 2
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 60 * time.Second
	}
	if opt.MaxRetries < 0 {
		opt.MaxRetries = 3
	}
	if opt.RetryAfterMax <= 0 {
		opt.RetryAfterMax = 120 * time.Second
	}
	tr := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        opt.GlobalConcurrency,
		MaxIdleConnsPerHost: opt.HostConcurrency,
		IdleConnTimeout:     30 * time.Second,
		DisableCompression:  true, // we count wire bytes and gunzip ourselves
		// HTTP/1.1 only. HTTP/2 connections from this network sit open until the
		// client timeout, which stalls a whole host behind two dead sockets.
		ForceAttemptHTTP2: false,
		TLSNextProto:      map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	return &Client{
		ua:            opt.UserAgent,
		http:          &http.Client{Timeout: opt.Timeout, Transport: tr, CheckRedirect: sameHostRedirect},
		global:        make(chan struct{}, opt.GlobalConcurrency),
		hostN:         opt.HostConcurrency,
		hostRPS:       opt.HostRPS,
		maxRetries:    opt.MaxRetries,
		retryAfterMax: opt.RetryAfterMax,
		sleep:         opt.Sleep,
		hosts:         map[string]*hostCtl{},
		robots:        map[string]*robotsCache{},
		finding:       map[string]Finding{},
	}
}

func sameHostRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return errors.New("too many redirects")
	}
	if req.URL.Host != via[0].URL.Host {
		return errors.New("refusing redirect to a different host")
	}
	return nil
}

// BytesDownloaded is the sum of response body sizes on the wire (compressed).
func (c *Client) BytesDownloaded() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes
}

// Findings returns robots.txt notes collected this run.
func (c *Client) Findings() []Finding {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Finding, 0, len(c.finding))
	for _, f := range c.finding {
		out = append(out, f)
	}
	return out
}

// Get fetches a URL.
func (c *Client) Get(ctx context.Context, rawURL string, headers map[string]string) (Response, error) {
	return c.Do(ctx, http.MethodGet, rawURL, nil, headers)
}

// PostJSON posts a JSON body.
func (c *Client) PostJSON(ctx context.Context, rawURL string, body []byte, headers map[string]string) (Response, error) {
	if headers == nil {
		headers = map[string]string{}
	}
	headers["Content-Type"] = "application/json"
	return c.Do(ctx, http.MethodPost, rawURL, body, headers)
}

// Do performs one logical request with robots, limits, and retries.
func (c *Client) Do(ctx context.Context, method, rawURL string, body []byte, headers map[string]string) (Response, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return Response{}, err
	}
	if err := c.ensureRobots(ctx, u); err != nil {
		return Response{}, err
	}
	if !c.pathAllowed(u) {
		return Response{}, fmt.Errorf("%w: %s", ErrRobotsDisallowed, u.Host+u.Path)
	}
	var last Response
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		res, retry, err := c.once(ctx, method, u, body, headers)
		if err != nil {
			return res, err
		}
		last = res
		if !retry {
			return res, nil
		}
		wait := retryWait(res.Header, attempt)
		if wait > c.retryAfterMax {
			return res, ErrRetryAfterTooLong
		}
		if attempt == c.maxRetries {
			return res, ErrRetriesExhausted
		}
		if err := c.doSleep(ctx, wait); err != nil {
			return res, err
		}
	}
	return last, ErrRetriesExhausted
}

func (c *Client) once(ctx context.Context, method string, u *url.URL, body []byte, headers map[string]string) (Response, bool, error) {
	release, err := c.acquire(ctx, u.Host)
	if err != nil {
		return Response{}, false, err
	}
	defer release()

	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr) // #nosec G107 -- URL is a seeded board API or its robots.txt; redirects stay on the same host.
	if err != nil {
		return Response{}, false, err
	}
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Accept", "application/json, text/plain;q=0.9, */*;q=0.1")
	req.Header.Set("Accept-Encoding", "gzip")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return Response{}, false, err
	}
	defer resp.Body.Close()
	wire, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return Response{}, false, err
	}
	if len(wire) > maxBody {
		return Response{}, false, fmt.Errorf("response larger than %d bytes from %s", maxBody, u.Host)
	}
	c.addBytes(int64(len(wire)))
	payload := wire
	if resp.Header.Get("Content-Encoding") == "gzip" && len(wire) > 0 {
		zr, zerr := gzip.NewReader(bytes.NewReader(wire))
		if zerr != nil {
			return Response{}, false, zerr
		}
		payload, err = io.ReadAll(io.LimitReader(zr, maxBody+1))
		_ = zr.Close()
		if err != nil {
			return Response{}, false, err
		}
	}
	out := Response{Status: resp.StatusCode, Header: resp.Header.Clone(), Body: payload, ETag: resp.Header.Get("ETag")}
	switch resp.StatusCode {
	case http.StatusForbidden:
		return out, false, ErrForbidden
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return out, true, nil
	default:
		return out, false, nil
	}
}

func retryWait(h http.Header, attempt int) time.Duration {
	if v := h.Get("Retry-After"); v != "" {
		if sec, err := strconv.Atoi(v); err == nil && sec >= 0 {
			return time.Duration(sec) * time.Second
		}
		if when, err := http.ParseTime(v); err == nil {
			d := time.Until(when)
			if d < 0 {
				return 0
			}
			return d
		}
	}
	d := time.Second
	for i := 0; i < attempt; i++ {
		d *= 2
	}
	return d
}

func (c *Client) acquire(ctx context.Context, host string) (func(), error) {
	select {
	case c.global <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	h := c.host(host)
	select {
	case h.sem <- struct{}{}:
	case <-ctx.Done():
		<-c.global
		return nil, ctx.Err()
	}
	// A limiter with a non-positive rate would wait forever. Cap the wait so one
	// host cannot stall the whole crawl. Crawl-delay is already capped in tuneDelay.
	waitCtx, cancel := context.WithTimeout(ctx, c.retryAfterMax)
	err := h.lim.Wait(waitCtx)
	cancel()
	if err != nil {
		<-h.sem
		<-c.global
		return nil, err
	}
	return func() {
		<-h.sem
		<-c.global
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

func (c *Client) addBytes(n int64) {
	c.mu.Lock()
	c.bytes += n
	c.mu.Unlock()
}

func (c *Client) ensureRobots(ctx context.Context, u *url.URL) error {
	c.mu.Lock()
	if _, ok := c.robots[u.Host]; ok {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	robotsURL := u.Scheme + "://" + u.Host + "/robots.txt"
	ru, err := url.Parse(robotsURL)
	if err != nil {
		return err
	}
	res, retry, err := c.once(ctx, http.MethodGet, ru, nil, nil)
	// Robots fetch itself is not subject to the robots file. Retry 429/503.
	attempts := 0
	for retry && err == nil && attempts < c.maxRetries {
		wait := retryWait(res.Header, attempts)
		if wait > c.retryAfterMax {
			err = ErrRetryAfterTooLong
			break
		}
		if serr := c.doSleep(ctx, wait); serr != nil {
			return serr
		}
		res, retry, err = c.once(ctx, http.MethodGet, ru, nil, nil)
		attempts++
	}
	cache := &robotsCache{status: res.Status}
	finding := Finding{Host: u.Host, RobotsURL: robotsURL, Status: res.Status}
	switch {
	case err != nil && !errors.Is(err, ErrForbidden):
		cache.err = err.Error()
		finding.Error = "fetch failed"
		c.storeRobots(u.Host, cache, finding)
		return fmt.Errorf("%w: %s", ErrRobotsUnavailable, u.Host)
	case res.Status == http.StatusForbidden:
		cache.err = "403"
		finding.Error = "403"
		finding.DisallowAll = true
		cache.set = robots.Parse("User-agent: *\nDisallow: /\n")
		c.storeRobots(u.Host, cache, finding)
		return nil
	case res.Status == http.StatusNotFound || res.Status == http.StatusOK || res.Status == http.StatusNoContent:
		body := ""
		if res.Status == http.StatusOK {
			body = string(res.Body)
		}
		cache.set = robots.Parse(body)
		finding.CrawlDelay = cache.set.CrawlDelay(c.ua)
		finding.DisallowAll = !cache.set.Allowed(c.ua, "/")
		c.tuneDelay(u.Host, finding.CrawlDelay)
		c.storeRobots(u.Host, cache, finding)
		return nil
	default:
		cache.err = fmt.Sprintf("status %d", res.Status)
		finding.Error = cache.err
		c.storeRobots(u.Host, cache, finding)
		return fmt.Errorf("%w: %s status %d", ErrRobotsUnavailable, u.Host, res.Status)
	}
}

func (c *Client) storeRobots(host string, cache *robotsCache, f Finding) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.robots[host] = cache
	c.finding[host] = f
}

func (c *Client) tuneDelay(host string, d time.Duration) {
	if d <= 0 {
		return
	}
	interval := time.Duration(float64(time.Second) / c.hostRPS)
	if d <= interval {
		return
	}
	if d > c.retryAfterMax {
		d = c.retryAfterMax
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	h, ok := c.hosts[host]
	if !ok {
		h = &hostCtl{sem: make(chan struct{}, c.hostN)}
		c.hosts[host] = h
	}
	// Crawl-delay is stricter than our default: one request per delay.
	h.lim = rate.NewLimiter(rate.Every(d), 1)
}

func (c *Client) pathAllowed(u *url.URL) bool {
	c.mu.Lock()
	cache := c.robots[u.Host]
	c.mu.Unlock()
	if cache == nil || cache.set == nil {
		return false
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	ok := cache.set.Allowed(c.ua, path)
	if !ok {
		c.mu.Lock()
		f := c.finding[u.Host]
		f.DisallowAll = f.DisallowAll || path == "/"
		if f.Error == "" {
			f.Error = "disallows " + path
		}
		c.finding[u.Host] = f
		c.mu.Unlock()
	}
	return ok
}

func (c *Client) doSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if c.sleep != nil {
		return c.sleep(ctx, d)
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
