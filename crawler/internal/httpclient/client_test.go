package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func newClient(sleep func(context.Context, time.Duration) error) *Client {
	return New(Options{
		UserAgent:         version.UserAgent,
		GlobalConcurrency: 4,
		HostConcurrency:   2,
		HostRPS:           1000,
		Timeout:           5 * time.Second,
		MaxRetries:        3,
		RetryAfterMax:     30 * time.Second,
		Sleep:             sleep,
	})
}

func TestUserAgentAndRobotsDisallow(t *testing.T) {
	var api atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /v1/\n"))
			return
		}
		api.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := newClient(func(context.Context, time.Duration) error { return nil })
	_, err := c.Get(context.Background(), srv.URL+"/v1/boards/acme/jobs", nil)
	if err == nil {
		t.Fatal("expected robots disallow")
	}
	if api.Load() != 0 {
		t.Fatalf("api was called %d times", api.Load())
	}
}

func TestForbiddenStops(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow:\n"))
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	c := newClient(func(context.Context, time.Duration) error { return nil })
	_, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if err != ErrForbidden {
		t.Fatalf("err %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestRetryAfter(t *testing.T) {
	var hits atomic.Int32
	var waits []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	c := newClient(func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		return nil
	})
	res, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != 200 {
		t.Fatalf("status %d", res.Status)
	}
	if len(waits) != 1 || waits[0] != 7*time.Second {
		t.Fatalf("waits %v", waits)
	}
}

func TestBackoffWithoutRetryAfter(t *testing.T) {
	var waits []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := newClient(func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		return nil
	})
	_, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if !errors.Is(err, ErrRetriesExhausted) {
		t.Fatalf("err %v", err)
	}
	if len(waits) != 3 || waits[0] != time.Second || waits[1] != 2*time.Second || waits[2] != 4*time.Second {
		t.Fatalf("waits %v", waits)
	}
}

func TestRetryAfterTooLong(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		hits.Add(1)
		w.Header().Set("Retry-After", "9999")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := newClient(func(context.Context, time.Duration) error {
		t.Error("slept despite a long Retry-After")
		return nil
	})
	_, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if !errors.Is(err, ErrRetryAfterTooLong) {
		t.Fatalf("err %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits %d", hits.Load())
	}
}

func TestUserAgentConstant(t *testing.T) {
	if version.UserAgent != "naukri247-bot/0.1 (+https://naukri247.tech/bot)" {
		t.Fatal(version.UserAgent)
	}
}

func TestRobots4xxMeansNoRules(t *testing.T) {
	for _, code := range []int{http.StatusUnauthorized, http.StatusNotFound} {
		var api atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				w.WriteHeader(code)
				return
			}
			api.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		c := newClient(func(context.Context, time.Duration) error { return nil })
		res, err := c.Get(context.Background(), srv.URL+"/v1/postings/acme", nil)
		srv.Close()
		if err != nil || res.Status != http.StatusOK || api.Load() != 1 {
			t.Fatalf("status %d: err=%v api=%d http=%d", code, err, api.Load(), res.Status)
		}
	}
}

func TestRobotsChallengeSkipsHost(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(status)
		}))
		c := newClient(func(context.Context, time.Duration) error {
			t.Error("retried a challenged host")
			return nil
		})
		for _, path := range []string{"/jobs", "/other-jobs"} {
			_, err := c.Get(context.Background(), srv.URL+path, nil)
			var challenge *ChallengeError
			if !errors.As(err, &challenge) || challenge.Status != status {
				t.Errorf("challenge: %v", err)
			}
			c.RecheckLateRobots()
		}
		srv.Close()
		found := c.Findings()
		if hits.Load() != 1 || len(found) != 1 || !found[0].DisallowAll || found[0].Status != status {
			t.Fatalf("hits=%d findings=%+v", hits.Load(), found)
		}
	}
}

func TestChallengeHeaderStopsBeforeFollowingRedirect(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/jobs" {
			w.Header().Set("cf-mitigated", "challenge")
			http.Redirect(w, r, "/follow", http.StatusFound)
		}
	}))
	defer srv.Close()
	c := newClient(nil)
	_, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	var challenge *ChallengeError
	if !errors.As(err, &challenge) || challenge.Status != http.StatusFound || hits.Load() != 2 {
		t.Fatalf("challenge=%+v err=%v hits=%d", challenge, err, hits.Load())
	}
}

func TestRobots5xxAndTimeoutSkipHost(t *testing.T) {
	var api atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		api.Add(1)
	}))
	defer srv.Close()
	c := newClient(func(context.Context, time.Duration) error {
		t.Error("slept on a 5xx robots.txt")
		return nil
	})
	_, err := c.Get(context.Background(), srv.URL+"/jobs", nil)
	if !errors.Is(err, ErrRobotsUnavailable) || api.Load() != 0 {
		t.Fatalf("err %v api %d", err, api.Load())
	}

	var api2 atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" {
			api2.Add(1)
		}
		time.Sleep(time.Second)
	}))
	defer slow.Close()
	c2 := New(Options{
		UserAgent: version.UserAgent, GlobalConcurrency: 2, HostConcurrency: 2,
		HostRPS: 1000, Timeout: 150 * time.Millisecond, MaxRetries: 3, RetryAfterMax: 30 * time.Second,
	})
	_, err = c2.Get(context.Background(), slow.URL+"/jobs", nil)
	if !errors.Is(err, ErrRobotsUnavailable) || api2.Load() != 0 {
		t.Fatalf("timeout err %v api %d", err, api2.Load())
	}
}

func TestCrawlDelayIsHonoured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\nCrawl-delay: 0.3\n"))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := newClient(nil)
	start := time.Now()
	if _, err := c.Get(context.Background(), srv.URL+"/a", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(context.Background(), srv.URL+"/b", nil); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 250*time.Millisecond {
		t.Fatalf("second request was not delayed: %s", time.Since(start))
	}
	var delay time.Duration
	for _, f := range c.Findings() {
		delay = f.CrawlDelay
	}
	if delay != 300*time.Millisecond {
		t.Fatalf("crawl delay %s", delay)
	}
}

func TestRobotsFollowsFiveRedirects(t *testing.T) {
	var hops, api atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			if hops.Add(1) <= 5 {
				http.Redirect(w, r, "/robots.txt", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		api.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := newClient(nil)
	if _, err := c.Get(context.Background(), srv.URL+"/jobs", nil); err != nil {
		t.Fatal(err)
	}
	if api.Load() != 1 || hops.Load() != 6 {
		t.Fatalf("api=%d hops=%d", api.Load(), hops.Load())
	}

	var hops2, api2 atomic.Int32
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			hops2.Add(1)
			http.Redirect(w, r, "/robots.txt", http.StatusFound)
			return
		}
		api2.Add(1)
	}))
	defer srv2.Close()
	c2 := newClient(nil)
	if _, err := c2.Get(context.Background(), srv2.URL+"/jobs", nil); !errors.Is(err, ErrRobotsUnavailable) || api2.Load() != 0 {
		t.Fatalf("err %v api %d hops %d", err, api2.Load(), hops2.Load())
	}
}

func TestRobotsRedirectMayChangeHost(t *testing.T) {
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private\nAllow: /\n"))
			return
		}
		t.Errorf("api host was %s", r.Host)
	}))
	defer dest.Close()
	var api atomic.Int32
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.Redirect(w, r, dest.URL+"/robots.txt", http.StatusFound)
			return
		}
		api.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer src.Close()
	c := newClient(nil)
	if _, err := c.Get(context.Background(), src.URL+"/jobs", nil); err != nil || api.Load() != 1 {
		t.Fatalf("err %v api %d", err, api.Load())
	}
	if _, err := c.Get(context.Background(), src.URL+"/private", nil); !errors.Is(err, ErrRobotsDisallowed) || api.Load() != 1 {
		t.Fatalf("redirected rules lost: %v jobs=%d", err, api.Load())
	}
}

func TestJobRedirectStaysOnHost(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("followed redirect to %s", r.Host)
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		http.Redirect(w, r, other.URL+"/jobs", http.StatusFound)
	}))
	defer srv.Close()
	c := newClient(nil)
	if _, err := c.Get(context.Background(), srv.URL+"/jobs", nil); err == nil {
		t.Fatal("expected the cross-host job redirect to be refused")
	}
}

func TestHostMetricsAndDiscoveryBudget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		w.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()
	c := New(Options{UserAgent: "naukri247-bot/test", HostRPS: 10000})
	if _, err := c.Get(context.Background(), srv.URL+"/jobs", nil); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(srv.URL)
	metrics := c.Metrics()
	m := metrics[u.Host]
	if m.Requests != 2 || m.NotModified != 1 || m.Statuses[200] != 1 || m.Statuses[304] != 1 {
		t.Fatalf("%+v", m)
	}
	m.Statuses[200] = 999
	if c.Metrics()[u.Host].Statuses[200] != 1 {
		t.Fatal("metrics snapshot aliases live map")
	}
	if !c.ReserveDiscoveryPage(srv.URL+"/careers", 1) || c.ReserveDiscoveryPage(srv.URL+"/jobs", 1) {
		t.Fatal("host budget was not shared")
	}
}

func TestMinimumDelayNeverRelaxesRobots(t *testing.T) {
	c := New(Options{HostRPS: 2})
	c.MinimumHostDelay("https://acme.test/jobs", 2*time.Second)
	c.MinimumHostDelay("https://acme.test/jobs", time.Second)
	if got := c.host("acme.test").lim.Limit(); got != 0.5 {
		t.Fatalf("relaxed stricter delay: %v", got)
	}
}
