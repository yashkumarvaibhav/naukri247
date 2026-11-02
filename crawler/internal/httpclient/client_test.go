package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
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
	if err != ErrRetriesExhausted {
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
	if err != ErrRetryAfterTooLong {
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
