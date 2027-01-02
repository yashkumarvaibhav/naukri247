package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeWires sends both the Go wire and the Workday curl wire to one fake.
func fakeWires(c *Client, f roundTripFunc) politeTransport {
	return politeTransport{client: c, next: f, workday: f}
}

type heldBody struct {
	io.Reader
	release func()
}

func (b *heldBody) Close() error { b.release(); return nil }

func TestWorkdayFamilyPacesEveryHopThroughBodyClose(t *testing.T) {
	checkFamilyPacing(t, "workday", "https://alpha.wd1.myworkdayjobs.com", "https://beta.wd5.myworkdayjobs.com", 25*time.Millisecond)
}

func TestIndiaHRFamiliesPaceEveryHopThroughBodyClose(t *testing.T) {
	t.Run("keka", func(t *testing.T) {
		t.Parallel()
		checkFamilyPacing(t, "keka", "https://alpha.keka.com", "https://beta.keka.com", FamilyMinGap)
	})
	t.Run("zoho", func(t *testing.T) {
		t.Parallel()
		checkFamilyPacing(t, "zohorecruit", "https://alpha.zohorecruit.com", "https://beta.zohorecruit.in", FamilyMinGap)
	})
}

func TestWorkdayFamilyCompletesRequestsBelowFakeEdgeRate(t *testing.T) {
	c := New(Options{UserAgent: version.UserAgent})
	// A shared edge requires >1.5 s between starts across both clusters. This
	// accepts the production 2 s gate and rejects the previous 1 s gate.
	const edgeGap = 1500 * time.Millisecond
	var mu sync.Mutex
	var last time.Time
	var robotsHits, listHits, detailHits, limited int
	c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		status := http.StatusOK
		if now.Sub(last) < edgeGap {
			status = http.StatusTooManyRequests
			limited++
		}
		last = now
		if req.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("unexpected user agent %q", req.Header.Get("User-Agent"))
		}
		switch {
		case req.URL.Path == "/robots.txt":
			robotsHits++
		case req.Method == http.MethodPost:
			listHits++
		default:
			detailHits++
		}
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: http.NoBody}, nil
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for _, origin := range []string{"https://alpha.wd1.myworkdayjobs.com", "https://beta.wd5.myworkdayjobs.com"} {
		wg.Go(func() {
			if _, err := c.PostJSON(ctx, origin+"/jobs", []byte(`{}`), nil); err != nil {
				t.Errorf("list %s: %v", origin, err)
				return
			}
			if _, err := c.Get(ctx, origin+"/job/engineer", nil); err != nil {
				t.Errorf("detail %s: %v", origin, err)
			}
		})
	}
	wg.Wait()
	if limited != 0 || robotsHits != 2 || listHits != 2 || detailHits != 2 {
		t.Fatalf("429=%d robots=%d list=%d details=%d", limited, robotsHits, listHits, detailHits)
	}
}

func TestFamily429WithoutRetryAfterDefersInsteadOfRetryingInline(t *testing.T) {
	c := New(Options{MaxRetries: 3, UserAgent: version.UserAgent, HostRPS: 1000})
	c.keka.gap = time.Millisecond
	var jobsHits int
	c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/robots.txt" {
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}
		jobsHits++
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: make(http.Header), Body: http.NoBody}, nil
	}))
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := c.Get(ctx, "https://alpha.keka.com/jobs", nil)
	until, limited := RateLimitUntil(err)
	if !limited || until.Sub(start) < 15*time.Second || jobsHits != 1 {
		t.Fatalf("requests=%d rateLimited=%v delay=%s err=%v", jobsHits, limited, until.Sub(start), err)
	}
}

func TestWorkdayChallengeStopsFamilyOnly(t *testing.T) {
	const first = "https://alpha.wd1.myworkdayjobs.com"
	const second = "https://beta.wd5.myworkdayjobs.com"
	const detail = "/job/engineer"
	const redirect = "https://policy.example/workday-robots.txt"
	for _, tc := range []struct {
		name       string
		url        string
		status     int
		header     http.Header
		body       string
		wireStarts int
	}{
		{"plain refusal", first + "/jobs", 403, nil, "", 2},
		{"plain rate limit", first + detail, 429, http.Header{"Retry-After": {"120"}}, "", 3},
		{"mislabelled robots", first + "/robots.txt", 200, nil, "Verify you are human", 1},
		{"mislabelled list", first + "/jobs", 200, http.Header{"Content-Type": {"application/json"}}, "<title>Just a moment...</title>", 2},
		{"first robots request", first + "/robots.txt", http.StatusTooManyRequests,
			http.Header{"Cf-Mitigated": {"challenge"}}, "", 1},
		{"list after robots", first + "/jobs", http.StatusTooManyRequests,
			http.Header{"Cf-Mitigated": {"challenge"}, "Retry-After": {"60"}}, "", 2},
		{"detail after list", first + detail, http.StatusOK,
			http.Header{"Content-Type": {"text/html; charset=utf-8"}}, "<title>Just a moment...</title>", 3},
		{"robots redirect", redirect, http.StatusOK,
			http.Header{"Content-Type": {"text/html"}}, "<p>Verify you are human</p>", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := New(Options{WorkdayGap: time.Millisecond, HostRPS: 1000, MaxRetries: 3})
			ctx := context.Background()
			var starts atomic.Int64
			ctx = WithRequestCount(ctx, &starts)
			c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch req.URL.String() {
				case tc.url:
					return &http.Response{StatusCode: tc.status, Header: tc.header, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
				case first + "/robots.txt":
					if tc.url == redirect {
						return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {redirect}}, Body: http.NoBody}, nil
					}
				}
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
			}))
			_, err := c.PostJSON(ctx, first+"/jobs", []byte(`{}`), nil)
			if tc.url == first+detail {
				if err != nil {
					t.Fatalf("list before detail: %v", err)
				}
				_, err = c.Get(ctx, first+detail, nil)
			}
			var challenge *ChallengeError
			if !errors.As(err, &challenge) || challenge.Status != tc.status {
				t.Fatalf("first tenant: %v", err)
			}
			_, err = c.Get(ctx, second+"/jobs", nil)
			if !errors.Is(err, ErrWorkdayChallengeStop) || starts.Load() != int64(tc.wireStarts) {
				t.Fatalf("second tenant: %v, %d requests, want %d", err, starts.Load(), tc.wireStarts)
			}
			if _, err := c.Get(ctx, "https://other.example/jobs", nil); err != nil {
				t.Fatalf("other platform: %v", err)
			}
		})
	}
}

func checkFamilyPacing(t *testing.T, name, originA, originB string, gap time.Duration) {
	t.Helper()
	c := New(Options{UserAgent: version.UserAgent, WorkdayGap: 25 * time.Millisecond,
		EightfoldGap: gap, GlobalConcurrency: 2, HostRPS: 1000})
	var starts []time.Time
	var active atomic.Int32
	var mu sync.Mutex
	opened, unblock := make(chan struct{}), make(chan struct{})
	c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gate := c.requestFamily(req.Context(), req.URL.Hostname())
		family := gate != nil && gate.name == name
		res := &http.Response{StatusCode: 200, Header: make(http.Header)}
		if family {
			if active.Add(1) != 1 {
				t.Errorf("overlapping %s requests", name)
			}
			mu.Lock()
			starts = append(starts, time.Now())
			mu.Unlock()
		}
		res.Body = &heldBody{Reader: strings.NewReader(""), release: func() {
			if family {
				active.Add(-1)
			}
		}}
		switch req.URL.String() {
		case originA + "/robots.txt":
			res.StatusCode = http.StatusFound
			res.Header.Set("Location", originB+"/rules.txt")
		case originA + "/jobs":
			close(opened)
			res.Body = &heldBody{Reader: strings.NewReader(""), release: func() {
				<-unblock
				active.Add(-1)
			}}
		}
		return res, nil
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	familyCtx := ctx
	if name == "eightfold" {
		familyCtx = WithEightfoldRequests(ctx)
	}
	first := make(chan error, 1)
	go func() { _, err := c.Get(familyCtx, originA+"/jobs", nil); first <- err }()
	select {
	case <-opened:
	case <-ctx.Done():
		close(unblock)
		t.Fatalf("never reached %s job request: %v", name, <-first)
	}
	second := make(chan error, 1)
	go func() { _, err := c.Get(familyCtx, originB+"/jobs", nil); second <- err }()
	// An unrelated host can use the spare global slot while the body is open.
	if _, err := c.Get(ctx, "https://other.example/jobs", nil); err != nil {
		close(unblock)
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "https://other.example/jobs", nil); err != nil {
		close(unblock)
		t.Fatalf("unrelated host stalled: %v", err)
	}
	select {
	case err := <-second:
		close(unblock)
		t.Fatalf("second %s request completed with a response in flight: %v", name, err)
	case <-time.After(gap + 20*time.Millisecond):
	}
	close(unblock)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if err := <-second; err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(starts) != 5 {
		t.Fatalf("starts=%d, want 5 (including redirected robots)", len(starts))
	}
	for i := 1; i < len(starts); i++ {
		if delta := starts[i].Sub(starts[i-1]); delta < gap-time.Millisecond {
			t.Fatalf("%s requests %d and %d were %s apart", name, i-1, i, delta)
		}
	}
	for _, host := range []string{"myworkdayjobs.com.example.org", "notmyworkdayjobs.com", "fakekeka.com", "keka.com.example.org", "zohorecruit.in.example.org", "fakezohorecruit.com"} {
		if c.familyFor(host) != nil {
			t.Fatalf("suffix lookalike %s matched a family", host)
		}
	}
}

func TestWorkdayRetryAfterBlocksOtherTenantAndLeavesOtherHostsRunning(t *testing.T) {
	c := New(Options{WorkdayGap: time.Millisecond, HostRPS: 1000})
	var sends int
	c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		sends++
		if req.URL.Path == "/robots.txt" || req.URL.Host == "other.example" {
			return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"7200"}}, Body: http.NoBody}, nil
	}))
	ctx := context.Background()
	_, err := c.Get(ctx, "https://a.wd1.myworkdayjobs.com/jobs", nil)
	var challenge *ChallengeError
	if !errors.As(err, &challenge) {
		t.Fatal(err)
	}
	if _, err = c.Get(ctx, "https://b.wd1.myworkdayjobs.com/jobs", nil); !errors.Is(err, ErrWorkdayChallengeStop) || sends != 2 {
		t.Fatalf("sends=%d err=%v", sends, err)
	}
	if _, err = c.Get(ctx, "https://other.example/jobs", nil); err != nil {
		t.Fatal(err)
	}
}

func TestIndiaHRRetryAfterIsSharedOnlyWithinFamily(t *testing.T) {
	checkFamilyCooldown(t, "keka", "a.keka.com", "b.keka.com", "other.zohorecruit.in")
	checkFamilyCooldown(t, "zohorecruit", "a.zohorecruit.com", "b.zohorecruit.in", "other.keka.com")
}

func checkFamilyCooldown(t *testing.T, name, first, second, other string) {
	t.Helper()
	c := New(Options{WorkdayGap: time.Millisecond, RetryAfterMax: time.Second, GlobalConcurrency: 1})
	var calls atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		res := &http.Response{StatusCode: 200, Header: make(http.Header), Body: http.NoBody}
		if req.URL.Path != "/robots.txt" && (req.URL.Hostname() == first || req.URL.Hostname() == second) {
			calls.Add(1)
			res.StatusCode = http.StatusTooManyRequests
			res.Header.Set("Retry-After", "7200")
		}
		return res, nil
	}))
	if _, err := c.Get(ctx, "https://"+first+"/jobs", nil); !errors.Is(err, ErrRetryAfterTooLong) {
		t.Fatalf("first tenant: %v", err)
	}
	var cooldown *FamilyCooldownError
	if _, err := c.Get(ctx, "https://"+second+"/jobs", nil); !errors.As(err, &cooldown) ||
		cooldown.Family != name || cooldown.Status != http.StatusTooManyRequests {
		t.Fatalf("second tenant: %v", err)
	}
	if _, err := c.Get(ctx, "https://"+other+"/jobs", nil); err != nil || calls.Load() != 1 {
		t.Fatalf("other host error=%v %s calls=%d", err, name, calls.Load())
	}
}

func TestEightfoldPacesCustomDomainsAndRobotsRedirectsTogether(t *testing.T) {
	checkFamilyPacing(t, "eightfold", "https://jobs.chip.example", "https://careers.acme.example", 25*time.Millisecond)
}

func TestEightfoldRefusalStopsHostAndHonorsFamilyRetryAfter(t *testing.T) {
	for _, tc := range []struct {
		name, path, status string
		code               int
		challenge          bool
	}{
		{"rate_limit", "/api/pcsx/search", "429 Too Many Requests", http.StatusTooManyRequests, false},
		{"refusal", "/api/pcsx/search", "403 Forbidden", http.StatusForbidden, false},
		{"robots_challenge", "/robots.txt", "403 Forbidden", http.StatusForbidden, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const host = "jobs.chip.example"
			const other = "careers.acme.example"
			const path = "/api/pcsx/search"
			c := New(Options{EightfoldGap: time.Millisecond, HostRPS: 1000, MaxRetries: 3, RetryAfterMax: time.Second})
			c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				res := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}
				if req.URL.Hostname() == host && req.URL.Path == tc.path {
					res.StatusCode, res.Status, res.Proto = tc.code, tc.status, "HTTP/1.1"
					res.Header.Set("Retry-After", "7200")
					res.Header.Set("X-RateLimit-Remaining", "0")
					res.Header.Set("Set-Cookie", "fixture=ignore")
					if tc.challenge {
						res.Header.Set("Cf-Mitigated", "challenge")
					}
				}
				return res, nil
			}))
			ctx := WithEightfoldRequests(context.Background())
			for i := 0; i < 2; i++ {
				if _, err := c.Get(ctx, "https://"+host+path, nil); err == nil {
					t.Fatalf("attempt %d accepted the stopped host", i)
				} else if _, late := RateLimitUntil(err); late {
					t.Fatalf("stopped host could be retried: %v", err)
				}
			}
			var cooldown *FamilyCooldownError
			if _, err := c.Get(ctx, "https://"+other+path, nil); !errors.As(err, &cooldown) ||
				cooldown.Family != "eightfold" || cooldown.Status != tc.code {
				t.Fatalf("other Eightfold domain ignored cooldown: %v", err)
			}
			if _, err := c.Get(context.Background(), "https://unrelated.example/jobs", nil); err != nil {
				t.Fatalf("unrelated site inherited cooldown: %v", err)
			}
			metrics := c.Metrics()
			first := metrics[host]
			wantAttempts := 2
			if tc.challenge {
				wantAttempts = 1
			}
			if first.Requests != wantAttempts || first.Statuses[tc.code] != 1 || metrics[other].Requests != 0 || len(first.Refusals) != 1 {
				t.Fatalf("wrong wire attempts: %+v", metrics)
			}
			refusal := first.Refusals[0]
			if refusal.Path != tc.path || refusal.StatusLine != "HTTP/1.1 "+tc.status ||
				refusal.Headers.Get("Retry-After") != "7200" || refusal.Headers.Get("X-RateLimit-Remaining") != "0" ||
				len(refusal.Headers) != 2 {
				t.Fatalf("wrong refusal receipt: %+v", refusal)
			}
		})
	}
}

func TestRobotsCacheReuseAndExpiry(t *testing.T) {
	dir := t.TempDir()
	var robotHits, jobHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			if robotHits.Add(1) == 1 {
				_, _ = io.WriteString(w, "User-agent: *\nDisallow: /jobs\nSitemap: https://example.org/sitemap.xml\n")
			}
			return
		}
		jobHits.Add(1)
	}))
	defer srv.Close()
	options := Options{UserAgent: version.UserAgent, HostRPS: 1000, RobotsCacheDir: dir}
	cached := New(options)
	for _, c := range []*Client{New(options), cached} {
		if _, err := c.Get(context.Background(), srv.URL+"/jobs", nil); !errors.Is(err, ErrRobotsDisallowed) {
			t.Fatalf("disallow: %v", err)
		}
	}
	if !cached.Findings()[0].CacheHit || len(cached.Sitemaps(srv.URL)) != 1 || robotHits.Load() != 1 || jobHits.Load() != 0 {
		t.Fatalf("robots=%d jobs=%d findings=%+v", robotHits.Load(), jobHits.Load(), cached.Findings())
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("cache files=%v err=%v", files, err)
	}
	expired := robotsRecord{Fetched: time.Now().Add(-25 * time.Hour), Expires: time.Now().Add(-time.Hour), Status: 200, Body: "User-agent: *\nDisallow: /"}
	if err := saveRobotsRecord(filepath.Join(dir, files[0].Name()), expired); err != nil {
		t.Fatal(err)
	}
	if _, err := New(options).Get(context.Background(), srv.URL+"/jobs", nil); err != nil || robotHits.Load() != 2 || jobHits.Load() != 1 {
		t.Fatalf("expired cache: robots=%d jobs=%d err=%v", robotHits.Load(), jobHits.Load(), err)
	}
}

func TestRobots503RetryCoalescesConcurrentChecks(t *testing.T) {
	var robotsHits, jobs atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			if robotsHits.Add(1) == 1 {
				w.WriteHeader(503)
				return
			}
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /private\n")
			return
		}
		jobs.Add(1)
	}))
	defer srv.Close()
	retrying, resume := make(chan struct{}), make(chan struct{})
	c := newClient(func(_ context.Context, delay time.Duration) error {
		if delay != time.Second {
			t.Errorf("robots retry wait %s", delay)
		}
		close(retrying)
		<-resume
		return nil
	})
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Get(context.Background(), srv.URL+"/private", nil); !errors.Is(err, ErrRobotsDisallowed) {
				t.Errorf("err=%v", err)
			}
		}()
	}
	<-retrying
	close(resume)
	wg.Wait()
	if robotsHits.Load() != 2 || jobs.Load() != 0 {
		t.Fatalf("robots=%d jobs=%d", robotsHits.Load(), jobs.Load())
	}
}

func TestRetryAfterDateAndOverflow(t *testing.T) {
	h := make(http.Header)
	h.Set("Retry-After", time.Now().Add(15*time.Second).UTC().Format(http.TimeFormat))
	if wait := retryWait(h, 1); wait < 13*time.Second || wait > 15*time.Second {
		t.Fatalf("date wait %v", wait)
	}
	h.Set("Retry-After", "99999999999999999999999999999")
	if wait := retryWait(h, 0); wait < 120*time.Second {
		t.Fatalf("overflowing wait %v", wait)
	}
}

func TestJobRedirectChecksRobotsPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /private\n")
		case "/jobs":
			http.Redirect(w, r, "/private", http.StatusFound)
		default:
			t.Error("followed a disallowed job redirect")
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	c := newClient(nil)
	if _, err := c.Get(context.Background(), u.String()+"/jobs", nil); !errors.Is(err, ErrRobotsDisallowed) {
		t.Fatalf("redirect err=%v", err)
	}
}

func TestQualcommNeverRequestsAPI(t *testing.T) {
	for _, ctx := range []context.Context{context.Background(), WithEightfoldRequests(context.Background())} {
		c := New(Options{HostRPS: 1000, EightfoldGap: time.Millisecond})
		c.http.Transport = fakeWires(c, roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/robots.txt" {
				t.Errorf("reached wire %s", req.URL)
			}
			h := make(http.Header)
			h.Set("Location", "https://careers.qualcomm.com/api/pcsx/search")
			return &http.Response{StatusCode: 302, Header: h, Body: http.NoBody}, nil
		}))
		for _, path := range []string{"/api/pcsx/search", "/api/pcsx/position_details", "/careers/../%61pi/other"} {
			if _, err := c.Get(ctx, "https://careers.qualcomm.com"+path, nil); !errors.Is(err, ErrCareerRequest) {
				t.Errorf("path %s was not rejected before robots: %v", path, err)
			}
		}
		if _, e := c.Get(ctx, "https://careers.qualcomm.com/careers/job/1-example", nil); e == nil {
			t.Error("accepted robots redirect to API")
		}
	}
}
