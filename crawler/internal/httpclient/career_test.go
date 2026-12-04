package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestCareerRequestsCannotReachWorkdayOrLegacyEightfold(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/robots.txt" {
			w.Header().Set("Location", "https://example.wd5.myworkdayjobs.com/robots.txt")
		} else {
			w.Header().Set("Location", "/wday/cxs/example/site/jobs")
		}
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	c := New(Options{HostRPS: 1000})
	ctx := WithCareerRequests(context.Background())
	for _, location := range []string{
		"https://example.wd5.myworkdayjobs.com/Example",
		srv.URL + "/wday/%63xs/example/site/jobs",
		srv.URL + "/api/apply/v2/jobs?domain=example.com",
	} {
		if _, err := c.Get(ctx, location, nil); !errors.Is(err, ErrCareerRequest) {
			t.Fatalf("%s: %v", location, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("blocked URLs went to the wire")
	}
	if _, err := c.Get(ctx, srv.URL+"/jobs", nil); !errors.Is(err, ErrRobotsUnavailable) {
		t.Fatalf("robots redirect: %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("robots redirect reached target, requests=%d", requests.Load())
	}
	u, _ := url.Parse(srv.URL)
	args := []*http.Request{{URL: u}}
	for _, target := range []string{"/wday/cxs/example/site/jobs", "/api/apply/v2/jobs"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+target, nil)
		if err != nil || !errors.Is(c.redirectPolicy(req, args), ErrCareerRequest) {
			t.Fatalf("job redirect to %s accepted", target)
		}
	}
}

func TestCareerRequestsStopOnRefusalRateLimitOrChallenge(t *testing.T) {
	for _, code := range []int{200, 403, 429} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.URL.Path == "/robots.txt" {
					return
				}
				w.Header().Set("Content-Type", "text/html")
				w.Header().Set("Retry-After", "30")
				w.WriteHeader(code)
				if code == 200 {
					_, _ = fmt.Fprint(w, "<html><title>Just a moment...</title></html>")
				}
			}))
			defer srv.Close()
			ctx := WithCareerRequests(context.Background())
			c := New(Options{HostRPS: 1000, MaxRetries: 3})
			if _, err := c.Get(ctx, srv.URL+"/jobs", nil); err == nil {
				t.Fatal("accepted stop response")
			} else if _, retry := RateLimitUntil(err); retry {
				t.Fatal("career read was deferred for retry")
			}
			if _, err := c.Get(ctx, srv.URL+"/job/1", nil); err == nil {
				t.Fatal("host stayed open after a stop response")
			}
			if requests.Load() != 2 {
				t.Fatalf("requests=%d, want robots and one list call", requests.Load())
			}
		})
	}
}

func TestSharedRobotsHandoffAndExactPaths(t *testing.T) {
	for _, tc := range []struct {
		name, mime, body string
		status           int
		blocked          bool
	}{
		{"login HTML", "text/html", "<html><title>Sign in</title><form></form></html>", 200, false},
		{"no valid rules", "text/plain", "Disallow: /\nUser-agent: *\nDisallow: invalid", 200, false},
		{"real rules", "text/plain", "User-agent: *\nDisallow: /jobs?private=1$\nDisallow: /detail%2Fprivate$\n", 200, true},
		{"unavailable", "text/plain", "User-agent: *\nDisallow: /", 401, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/user/login" ||
					r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
					t.Errorf("unexpected robots redirect request %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", tc.mime)
				w.Header().Set("Set-Cookie", "private=session; Path=/")
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			defer policy.Close()
			board := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
					t.Error("sent credentials")
				}
				if r.URL.Path == "/robots.txt" {
					http.Redirect(w, r, policy.URL+"/user/login", http.StatusFound)
					return
				}
				if tc.blocked && (r.URL.RawQuery == "private=1" || r.URL.EscapedPath() == "/detail%2Fprivate") {
					t.Errorf("sent a disallowed request %s", r.URL.RequestURI())
				}
			}))
			defer board.Close()
			c := New(Options{HostRPS: 1000})
			ctx := WithCareerRequestsNoRedirects(context.Background())
			for _, p := range []string{"/jobs?private=1", "/detail%2Fprivate", "/jobs?private=12", "/detail/private"} {
				_, err := c.Get(ctx, board.URL+p, nil)
				if tc.blocked && (p == "/jobs?private=1" || p == "/detail%2Fprivate") {
					if !errors.Is(err, ErrRobotsDisallowed) {
						t.Errorf("%s: got %v, want robots disallow", p, err)
					}
				} else if err != nil {
					t.Errorf("%s: %v", p, err)
				}
			}
		})
	}
}
