// Package httpclient is the polite HTTP client: honest user agent, robots.txt,
// per-host limits, and back-off. It never ignores a robots.txt rule, and it
// treats robots.txt status codes the way RFC 9309 specifies.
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
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
	"golang.org/x/time/rate"
)

const maxBody = 32 << 20

// FamilyMinGap is the production start-to-start floor for the shared ATS edges.
const FamilyMinGap = 2 * time.Second

// EightfoldMinGap is the default shared gap across Eightfold career sites.
const EightfoldMinGap = 5 * time.Second

// Errors returned to callers. Boards stop on ErrForbidden and ErrRobotsDisallowed.
var (
	ErrResponseTooLarge  = errors.New("response larger than")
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

// FamilyCooldownError reports a hop skipped during another tenant's Retry-After.
type FamilyCooldownError struct {
	Family string
	Status int
	until  time.Time
	host   string
}

type rateLimitError struct {
	status *StatusError
	until  time.Time
	host   string
}

func (e *rateLimitError) Error() string { return e.status.Error() }
func (e *rateLimitError) Unwrap() error { return e.status }

// RateLimitUntil identifies a 429 or a skipped hop during a 429 family
// cooldown, and returns the earliest time a late retry may start.
func RateLimitUntil(err error) (time.Time, bool) {
	var limit *rateLimitError
	var cooldown *FamilyCooldownError
	switch {
	case errors.As(err, &limit):
		return limit.until, true
	case errors.As(err, &cooldown) && cooldown.Status == http.StatusTooManyRequests:
		return cooldown.until, true
	default:
		return time.Time{}, false
	}
}

// WaitForLateRetry keeps the original Retry-After, the configured wait cap,
// and the remaining crawl budget in force for a deferred board.
func (c *Client) WaitForLateRetry(ctx context.Context, until time.Time) bool {
	if time.Until(until) > c.retryAfterMax {
		return false
	}
	if deadline, ok := ctx.Deadline(); ok && !until.Before(deadline) {
		return false
	}
	return waitContext(ctx, time.Until(until)) == nil
}

func (e *FamilyCooldownError) Error() string {
	return fmt.Sprintf("%s family retry-after cooldown (http %d)", e.Family, e.Status)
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
	WorkdayGap        time.Duration
	EightfoldGap      time.Duration
	EnterpriseGap     time.Duration
	RobotsCacheDir    string
	WebBotAuth        *WebBotAuth
	// CurlPath is the curl program for Workday requests. Empty means "curl"
	// on PATH. A missing or unusable curl stops Workday requests (fail closed).
	CurlPath string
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
	CacheHit    bool
	CacheError  bool
}

// Response is a completed HTTP call.
type Response struct {
	Status        int
	Header        http.Header
	Body          []byte
	ETag          string
	FinalURL      string
	familyRetryAt time.Time
}

// Client fetches URLs politely. One client is one crawl run (robots cached).
type Client struct {
	ua            string
	timeout       time.Duration
	http          *http.Client
	global        chan struct{}
	hostN         int
	hostRPS       float64
	maxRetries    int
	retryAfterMax time.Duration
	sleep         func(ctx context.Context, d time.Duration) error
	workday       familyGate
	oracle        familyGate
	ripple        familyGate
	public        *http.Transport
	eightfold     familyGate
	enterpriseGap time.Duration
	keka          familyGate
	zoho          familyGate
	cacheDir      string
	curl          *curlTransport
	webBotAuth    *WebBotAuth

	mu              sync.Mutex
	hosts           map[string]*hostCtl
	robots          map[string]*robotsEntry
	bytes           int64
	finding         map[string]Finding
	metrics         map[string]HostMetrics
	discoveryPages  map[string]int
	challenged      map[string]*ChallengeError
	workdayStopped  bool
	eightfoldReason string
	eightfoldUntil  time.Time
	careerStops     map[string]*StatusError
}

// HostMetrics counts actual HTTP attempts (including robots and retries).
type HostMetrics struct {
	// Via is "curl" when this host's requests went through the curl wire.
	Via             string `json:",omitempty"`
	Requests        int
	NotModified     int
	Statuses        map[int]int
	TransportErrors int
	Refusals        []HTTPRefusal `json:",omitempty"`
}

// HTTPRefusal contains the wire status line and the permitted rate headers of
// an Eightfold 403 or 429, including responses recognized as challenges.
type HTTPRefusal struct {
	Path       string
	StatusLine string
	Headers    http.Header
}

func (c *Client) Metrics() map[string]HostMetrics {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]HostMetrics{}
	for host, m := range c.metrics {
		copyM := m
		copyM.Statuses = map[int]int{}
		for s, n := range m.Statuses {
			copyM.Statuses[s] = n
		}
		copyM.Refusals = slices.Clone(m.Refusals)
		for i := range copyM.Refusals {
			copyM.Refusals[i].Headers = copyM.Refusals[i].Headers.Clone()
		}
		out[host] = copyM
	}
	return out
}

func (c *Client) noteResponse(host string, status int, refusal *HTTPRefusal, via string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.metrics[host]
	if m.Statuses == nil {
		m.Statuses = map[int]int{}
	}
	m.Requests++
	if via != "" {
		m.Via = via
	}
	if status == 0 {
		m.TransportErrors++
	} else {
		m.Statuses[status]++
	}
	if status == http.StatusNotModified {
		m.NotModified++
	}
	if refusal != nil {
		m.Refusals = append(m.Refusals, *refusal)
	}
	c.metrics[host] = m
}

type hostCtl struct {
	enterprise familyGate
	lim        *rate.Limiter
	sem        chan struct{}
	delay      time.Duration
	// Accessed under Client.mu while holding a family slot.
	lastStart   time.Time
	retryAt     time.Time
	retryStatus int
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
	if opt.WorkdayGap <= 0 {
		opt.WorkdayGap = FamilyMinGap
	}
	if opt.EightfoldGap <= 0 {
		opt.EightfoldGap = EightfoldMinGap
	}
	if opt.EnterpriseGap <= 0 {
		opt.EnterpriseGap = time.Second
	}
	tr := &http.Transport{
		MaxIdleConns:        opt.GlobalConcurrency,
		MaxIdleConnsPerHost: opt.HostConcurrency,
		IdleConnTimeout:     30 * time.Second,
		DisableCompression:  true, // we count wire bytes and gunzip ourselves
		// HTTP/1.1 only. HTTP/2 connections from this network sit open until the
		// client timeout, which stalls a whole host behind two dead sockets.
		ForceAttemptHTTP2: false,
		TLSNextProto:      map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	c := &Client{
		ua:             opt.UserAgent,
		timeout:        opt.Timeout,
		global:         make(chan struct{}, opt.GlobalConcurrency),
		hostN:          opt.HostConcurrency,
		hostRPS:        opt.HostRPS,
		maxRetries:     opt.MaxRetries,
		retryAfterMax:  opt.RetryAfterMax,
		sleep:          opt.Sleep,
		hosts:          map[string]*hostCtl{},
		robots:         map[string]*robotsEntry{},
		workday:        newFamilyGate("workday", opt.WorkdayGap),
		oracle:         newFamilyGate("oracle", time.Second),
		ripple:         newFamilyGate("ripplehire", time.Second),
		public:         publicTransport(tr),
		eightfold:      newFamilyGate("eightfold", opt.EightfoldGap),
		enterpriseGap:  opt.EnterpriseGap,
		keka:           newFamilyGate("keka", FamilyMinGap),
		zoho:           newFamilyGate("zohorecruit", FamilyMinGap),
		cacheDir:       opt.RobotsCacheDir,
		webBotAuth:     opt.WebBotAuth,
		finding:        map[string]Finding{},
		metrics:        map[string]HostMetrics{},
		discoveryPages: map[string]int{},
		challenged:     map[string]*ChallengeError{},
		careerStops:    map[string]*StatusError{},
	}
	c.curl = newCurlTransport(opt.CurlPath, opt.Timeout)
	c.http = &http.Client{
		Transport:     politeTransport{client: c, next: tr, workday: c.curl},
		CheckRedirect: c.redirectPolicy,
	}
	return c
}

// ReserveDiscoveryPage enforces a shared host budget even when multiple seeded
// career paths on that host are fetched concurrently in one run.
func (c *Client) ReserveDiscoveryPage(raw string, limit int) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.discoveryPages[u.Host] >= limit {
		return false
	}
	c.discoveryPages[u.Host]++
	return true
}

// redirectPolicy follows at most 5 redirects (RFC 9309). Job API calls stay on
// the original host. A robots.txt fetch may follow a redirect to another host,
// because that file is allowed to live elsewhere.
func (c *Client) redirectPolicy(req *http.Request, via []*http.Request) error {
	if req.Context().Value(avatureKey{}) == true {
		return ErrCareerRequest
	}
	robotsFetch := req.Context().Value(robotsRequestKey{}) != nil
	if !robotsFetch && req.Context().Value(careerNoRedirectsKey{}) == true {
		if req.Context().Value(careerDetailKey{}) == true {
			return http.ErrUseLastResponse
		}
		return ErrCareerRequest
	}
	if err := checkCareerURL(req.Context(), req.URL); err != nil {
		return err
	}
	if careerRequests(req.Context()) {
		req.Header.Del("Referer")
	}
	// len(via) is how many requests have already completed. Rejecting at 6
	// stops the 6th redirect and allows 5.
	if len(via) >= 6 {
		return errors.New("too many redirects")
	}
	if careerRequests(req.Context()) && robotsFetch {
		p := strings.ToLower(req.URL.Path)
		if req.URL.User != nil || strings.Contains(p, "/login") || strings.Contains(p, "/signin") || strings.Contains(p, "/sign-in") {
			return ErrCareerRequest
		}
	}
	if req.Context().Value(enterpriseKey{}) == true && req.URL.User != nil {
		return ErrCareerRequest
	}
	if !robotsFetch && robotsOrigin(req.URL) != robotsOrigin(via[0].URL) {
		return errors.New("refusing redirect to a different host")
	}
	if !robotsFetch {
		// net/http still holds the previous response here. Use the current
		// origin's checked policy without making a nested robots request.
		c.mu.Lock()
		var policy robotsPolicy
		if entry := c.robots[robotsOrigin(req.URL)]; entry != nil {
			policy = entry.policy
		}
		c.mu.Unlock()
		return c.checkPath(req.URL, policy)
	}
	return nil
}

type requestCountKey struct{}

// WithRequestCount counts HTTP attempts made with this context, including
// retries and the robots.txt fetch. Boards running in parallel each pass
// their own counter.
func WithRequestCount(ctx context.Context, n *atomic.Int64) context.Context {
	return context.WithValue(ctx, requestCountKey{}, n)
}

func noteRequest(ctx context.Context) {
	n, _ := ctx.Value(requestCountKey{}).(*atomic.Int64)
	if n != nil {
		n.Add(1)
	}
}

// WebBotAuthEnabled reports whether this run signs its requests.
func (c *Client) WebBotAuthEnabled() bool { return c.webBotAuth != nil }

// CurlVersion names the curl program that sent this run's Workday requests,
// or is empty when none ran.
func (c *Client) CurlVersion() string {
	if c.curl == nil {
		return ""
	}
	return c.curl.Version()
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

// Sitemaps returns the robots-advertised sitemaps after the first polite fetch.
func (c *Client) Sitemaps(rawURL string) []string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.robots[robotsOrigin(u)]
	if entry == nil || entry.policy.set == nil {
		return nil
	}
	return append([]string(nil), entry.policy.set.Sitemaps...)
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
	return c.fetch(ctx, method, u, body, headers, c.maxRetries)
}

type attemptKey struct{}
type robotsRequestKey struct{}

// fetch shares the same retry policy between robots.txt and job requests.
func (c *Client) fetch(ctx context.Context, method string, u *url.URL, body []byte, headers map[string]string, retries int) (Response, error) {
	if err := checkCareerURL(ctx, u); err != nil {
		return Response{}, err
	}
	isRobots := ctx.Value(robotsRequestKey{}) != nil
	if ctx.Value(eightfoldRequestsKey{}) == true && ctx.Value(careerNoRedirectsKey{}) == true {
		retries = 0
	}
	for attempt := 0; ; attempt++ {
		if err := c.challengeBlock(u.Host); err != nil {
			return Response{}, err
		}
		if err := c.careerStop(ctx, u.Host); err != nil {
			return Response{}, err
		}
		if !isRobots {
			if err := c.checkRobots(ctx, u); err != nil {
				return Response{}, err
			}
		}
		res, err := c.once(context.WithValue(ctx, attemptKey{}, attempt), method, u, body, headers)
		if err != nil {
			return res, err
		}
		if err := c.challengeBlock(u.Host); err != nil {
			return res, err
		}
		if careerRequests(ctx) && res.Status == http.StatusTooManyRequests {
			return res, fmt.Errorf("%w: %w", ErrRetriesExhausted, &StatusError{Status: res.Status, Path: u.Path})
		}
		// A failed optional page is paced by the employer's shared detail
		// budget. Keep the normal Retry-After policy on explicit instructions.
		if !isRobots && ctx.Value(careerDetailKey{}) == true && res.Status == http.StatusServiceUnavailable && res.Header.Get("Retry-After") == "" {
			return res, nil
		}
		if !retryable(res.Status) {
			if !isRobots && res.Status == http.StatusForbidden {
				return res, ErrForbidden
			}
			return res, nil
		}
		status := &StatusError{Status: res.Status, Path: u.Path}
		var failure error = status
		wait := retryWait(res.Header, attempt)
		familyLimited := !res.familyRetryAt.IsZero()
		if res.Status == http.StatusTooManyRequests {
			until := time.Now().Add(wait)
			if familyLimited {
				until = res.familyRetryAt
				wait = time.Until(until)
			}
			failure = &rateLimitError{status: status, until: until, host: u.Host}
		}
		if wait > c.retryAfterMax {
			return res, fmt.Errorf("%w: %w", ErrRetryAfterTooLong, failure)
		}
		if familyLimited || attempt == retries {
			return res, fmt.Errorf("%w: %w", ErrRetriesExhausted, failure)
		}
		if err := c.doSleep(ctx, wait); err != nil {
			return res, err
		}
	}
}

func (c *Client) once(ctx context.Context, method string, u *url.URL, body []byte, headers map[string]string) (Response, error) {
	return c.onceWithClient(ctx, c.http, method, u, body, headers)
}

func (c *Client) onceWithClient(ctx context.Context, client *http.Client, method string, u *url.URL, body []byte, headers map[string]string) (Response, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr) // #nosec G107 -- URL is a seeded board API or its robots.txt; redirects stay on the same host.
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Accept", "application/json, text/plain;q=0.9, */*;q=0.1")
	req.Header.Set("Accept-Encoding", "gzip")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("User-Agent", c.ua)
	resp, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	out := Response{Status: resp.StatusCode, Header: resp.Header.Clone(), ETag: resp.Header.Get("ETag")}
	if resp.Request != nil && resp.Request.URL != nil {
		out.FinalURL = resp.Request.URL.String()
	}
	if retryable(out.Status) {
		if body, ok := resp.Body.(*limitedBody); ok {
			out.familyRetryAt = body.rateLimitedUntil
		}
		return out, nil
	}
	limit := maxBody
	if robotsHost, _ := ctx.Value(robotsRequestKey{}).(string); robotsHost != "" {
		limit = maxRobotsBody
	}
	wire, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		// A broken refusal body must not turn a known HTTP answer into
		// permission to retry the job request.
		if ctx.Value(robotsRequestKey{}) == nil && ctx.Err() == nil {
			if out.Status < 200 || out.Status >= 300 {
				return Response{}, &StatusError{Status: out.Status, Path: u.Path}
			}
			err = jobTransportFailure(u.Host, err)
		}
		return Response{}, err
	}
	if len(wire) > limit {
		return Response{}, fmt.Errorf("%w %d bytes from %s", ErrResponseTooLarge, limit, u.Host)
	}
	c.addBytes(int64(len(wire)))
	payload := wire
	if resp.Header.Get("Content-Encoding") == "gzip" && len(wire) > 0 {
		zr, zerr := gzip.NewReader(bytes.NewReader(wire))
		if zerr != nil {
			return Response{}, zerr
		}
		payload, err = io.ReadAll(io.LimitReader(zr, int64(limit)+1))
		_ = zr.Close()
		if err != nil {
			return Response{}, err
		}
	}
	if len(payload) > limit {
		return Response{}, fmt.Errorf("decoded %w %d bytes from %s", ErrResponseTooLarge, limit, u.Host)
	}
	out.Body = payload
	if ctx.Value(robotsRequestKey{}) == nil {
		out.Body = jobtext.Decode(payload, resp.Header.Get("Content-Type"))
	}
	return out, nil
}

func (c *Client) addBytes(n int64) {
	c.mu.Lock()
	c.bytes += n
	c.mu.Unlock()
}

func (c *Client) tuneDelay(host string, d time.Duration) {
	if d <= 0 {
		return
	}
	interval := time.Duration(float64(time.Second) / c.hostRPS)
	if d <= interval {
		return
	}
	h := c.host(host)
	c.mu.Lock()
	defer c.mu.Unlock()
	if d > h.delay {
		h.delay = d
		h.lim.SetLimit(rate.Every(d))
	}
}

// MinimumHostDelay may tighten a vendor's rate below the global host maximum.
// It never relaxes a stricter robots Crawl-delay or an existing vendor limit.
func (c *Client) MinimumHostDelay(raw string, delay time.Duration) {
	u, err := url.Parse(raw)
	if err == nil {
		c.tuneDelay(u.Host, delay)
	}
}

func (c *Client) doSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if c.sleep != nil {
		return c.sleep(ctx, d)
	}
	return waitContext(ctx, d)
}

// EightfoldStop reports the wire refusal even if it happened during robots.
func (c *Client) EightfoldStop() (string, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.eightfoldReason, c.eightfoldUntil
}
