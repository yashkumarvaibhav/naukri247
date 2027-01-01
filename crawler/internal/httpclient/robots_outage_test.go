package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRobotsOutageRestart(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		const target = "https://board.invalid/jobs"
		check := func(status int, want error) {
			t.Helper()
			c := New(Options{RobotsCacheDir: dir, HostRPS: 1000})
			calls := 0
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == "/jobs" {
					return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
				}
				calls++
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("User-agent: *\nDisallow: /jobs\nCrawl-delay: 3\n"))}, nil
			})
			_, err := c.Get(context.Background(), target, nil)
			if status >= 500 {
				if !errors.Is(err, ErrRobotsUnavailable) {
					t.Fatalf("first: %v", err)
				}
				c.RecheckLateRobots()
				_, err = c.Get(context.Background(), target, nil)
				if calls != 2 {
					t.Fatalf("calls=%d", calls)
				}
			}
			if !errors.Is(err, want) {
				t.Fatalf("status %d: %v want %v", status, err, want)
			}
			if want != nil && c.Findings()[0].CrawlDelay != 3*time.Second {
				t.Fatal("lost delay")
			}
		}
		check(200, ErrRobotsDisallowed)
		time.Sleep(7 * 24 * time.Hour)
		check(502, ErrRobotsDisallowed)
		time.Sleep(71 * time.Hour)
		check(500, ErrRobotsDisallowed)
		time.Sleep(2 * time.Hour)
		check(504, nil)
		check(200, ErrRobotsDisallowed)
		time.Sleep(25 * time.Hour)
		check(502, ErrRobotsDisallowed)
	})
}

func TestRobotsPageEvidence(t *testing.T) {
	for _, tc := range []struct {
		body string
		stop bool
	}{
		{"<html><title>Home</title></html>", false},
		{"not a rule", false},
		{`<TITLE data-rh="true"> Home </TITLE><script src="/app.js"></script>`, false},
		{`<h1>Careers</h1><a href="/login">Sign in</a><div class="cf-turnstile"></div><script src="/captcha.js"></script>`, false},
		{`<p>Contact our team</p><script src="https://js.hcaptcha.com/1/api.js"></script>`, false},
		{`<title>Home</title><H1 class="gate"> Sign <span>in</span> </H1>`, true},
		{`<TITLE data-rh="true"> Access   denied </TITLE><main>Details</main>`, true},
		{`<title>Home</title><script src="/cdn-cgi/challenge-platform/x"></script>`, true},
		{`<main><div class="g-recaptcha"></div></main>`, true},
		{`<main><script>location.reload()</script></main>`, true},
		{"<html><pre>\nDisallow: /\n</pre></html>", false},
		{"<html><script>location.reload()</script></html>", true},
		{"<html>Verify you are human</html>", true},
		{"<html><script src='/captcha.js'></script></html>", true},
		{"<html><title>Security check</title></html>", true},
	} {
		c := New(Options{HostRPS: 1000})
		jobs := 0
		c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/jobs" {
				jobs++
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		_, err := c.Get(WithCareerRequestsNoRedirects(context.Background()), "https://board.invalid/jobs", nil)
		var challenge *ChallengeError
		if errors.As(err, &challenge) != tc.stop || (jobs == 0) != tc.stop {
			t.Errorf("%s jobs=%d err=%v", tc.body, jobs, err)
		}
	}
}

func TestTenantCooldown(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		ctx    context.Context
		domain string
		code   int
		after  string
		shared bool
	}{
		{WithEnterpriseLoopback(ctx), "ripplehire.com", 503, "", false},
		{WithEnterpriseLoopback(ctx), "oraclecloud.com", 502, "", false},
		{ctx, "keka.com", 503, "60", true},
		{ctx, "zohorecruit.in", 502, "60", true},
		{WithEnterpriseLoopback(ctx), "ripplehire.com", 429, "", true},
		{ctx, "wd1.myworkdayjobs.com", 503, "", true},
		{WithEightfoldRequests(ctx), "example.org", 503, "", true},
	} {
		synctest.Test(t, func(t *testing.T) {
			c := New(Options{RetryAfterMax: 500 * time.Millisecond, HostRPS: 1000})
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				r := &http.Response{StatusCode: 200, Header: http.Header{}, Body: http.NoBody}
				if req.URL.Path == "/jobs" && req.URL.Host == "a."+tc.domain {
					r.StatusCode = tc.code
					if tc.after != "" {
						r.Header.Set("Retry-After", tc.after)
					}
				}
				return r, nil
			})
			get := func(prefix string) error {
				_, err := c.Get(tc.ctx, "https://"+prefix+"."+tc.domain+"/jobs", nil)
				return err
			}
			_ = get("a")
			var cooldown *FamilyCooldownError
			err := get("a")
			if tc.code == 429 {
				var status *StatusError
				if !errors.As(err, &status) || status.Status != 429 {
					t.Errorf("career host did not stay closed: %v", err)
				}
			} else if !errors.As(err, &cooldown) {
				t.Errorf("%s missing host pause: %v", tc.domain, err)
			}
			if err := get("b"); errors.As(err, &cooldown) != tc.shared || !tc.shared && err != nil {
				t.Errorf("%s sibling: %v", tc.domain, err)
			}
		})
	}
}

func TestRobotsLate503SingleAttempt(t *testing.T) {
	c := New(Options{HostRPS: 1000, MaxRetries: 3, Sleep: func(context.Context, time.Duration) error { return nil }})
	calls := 0
	c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/jobs" {
			return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
		}
		calls++
		code := 503
		if calls == 1 {
			code = 502
		}
		return &http.Response{StatusCode: code, Body: http.NoBody}, nil
	})
	const target = "https://board.invalid/jobs"
	if _, err := c.Get(context.Background(), target, nil); !errors.Is(err, ErrRobotsUnavailable) {
		t.Fatal(err)
	}
	c.RecheckLateRobots()
	if _, err := c.Get(context.Background(), target, nil); err != nil || calls != 2 {
		t.Fatalf("robots=%d err=%v", calls, err)
	}
}

func TestRobotsRulesBeforeHTML(t *testing.T) {
	for _, page := range []string{
		`<html><script src="https://js.hcaptcha.com/1/api.js"></script>`,
		`<html><title data-rh="true">Home</title><script src="/app.js"></script>`,
		`<!doctype html><title>Home</title>`,
	} {
		c := New(Options{HostRPS: 1000})
		body := "\ufeff# Managed rules\nUser-agent: *\nDisallow: /private\n" + page + "\nAllow: /private\nDisallow: /jobs\n</html>"
		c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/robots.txt" {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			}
			return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
		})
		for path, want := range map[string]error{"/jobs": nil, "/private": ErrRobotsDisallowed} {
			if _, err := c.Get(context.Background(), "https://board.invalid"+path, nil); !errors.Is(err, want) {
				t.Errorf("%s %s: got %v want %v", page, path, err, want)
			}
		}
	}
}
