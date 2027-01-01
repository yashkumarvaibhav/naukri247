package httpclient

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRobotsNoStoreRedirectFloor(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		c := New(Options{RobotsCacheDir: dir, HostRPS: 1000})
		starts, hops, jobs := 0, 0, 0
		c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
			r := &http.Response{StatusCode: 200, Header: http.Header{}, Body: http.NoBody}
			switch req.URL.Path {
			case "/jobs":
				jobs++
			case "/5":
				r.Header.Set("Cache-Control", "no-cache, no-store")
				r.Body = io.NopCloser(strings.NewReader("User-agent: *\nAllow: /\n"))
			default:
				if req.URL.Path == "/robots.txt" {
					starts++
				}
				hops++
				r.StatusCode = 302
				r.Header.Set("Location", fmt.Sprintf("/%d", (hops-1)%5+1))
			}
			return r, nil
		})
		for range 20 {
			if _, err := c.Get(context.Background(), "https://board.invalid/jobs", nil); err != nil {
				t.Fatal(err)
			}
		}
		if starts != 1 || hops != 5 || jobs != 20 {
			t.Errorf("starts=%d redirects=%d jobs=%d", starts, hops, jobs)
		}
	})
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("files=%v err=%v", files, err)
	}
}

func TestRobotsRefreshFloor(t *testing.T) {
	for _, mode := range []string{"tls", "502", "403", "429", "deny", "challenge"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := New(Options{HostRPS: 1000})
				calls, jobs := 0, 0
				c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
					r := &http.Response{StatusCode: 200, Header: http.Header{}, Body: http.NoBody}
					if req.URL.Path != "/robots.txt" {
						jobs++
						return r, nil
					}
					calls++
					r.Header.Set("Cache-Control", "max-age=120")
					r.Header.Set("Age", "60")
					path := "/private"
					if calls > 1 {
						switch mode {
						case "tls":
							return nil, tls.RecordHeaderError{}
						case "502":
							r.StatusCode = 502
						case "403":
							r.StatusCode = 403
						case "429":
							r.StatusCode = 429
						case "deny":
							path = "/jobs"
						case "challenge":
							r.Header.Set("Cf-Mitigated", "challenge")
						}
					}
					r.Body = io.NopCloser(strings.NewReader("User-agent: *\nDisallow: " + path + "\n"))
					return r, nil
				})
				get := func(path string) error {
					_, err := c.Get(context.Background(), "https://board.invalid"+path, nil)
					return err
				}
				if err := get("/jobs"); err != nil {
					t.Fatal(err)
				}
				time.Sleep(59 * time.Minute)
				if err := get("/jobs"); err != nil || calls != 1 {
					t.Errorf("early refresh calls=%d err=%v", calls, err)
					return
				}
				if mode == "502" {
					c.RecheckLateRobots()
				}
				time.Sleep(time.Minute)
				err := get("/jobs")
				if calls != 2 {
					t.Fatalf("refresh calls=%d", calls)
				}
				var challenge *ChallengeError
				switch mode {
				case "deny":
					if !errors.Is(err, ErrRobotsDisallowed) || jobs != 2 {
						t.Fatalf("jobs=%d err=%v", jobs, err)
					}
				case "challenge", "403", "429":
					if !errors.As(err, &challenge) || jobs != 2 {
						t.Fatalf("jobs=%d err=%v", jobs, err)
					}
				default:
					if err != nil || jobs != 3 {
						t.Fatalf("refresh: %v jobs=%d", err, jobs)
					}
					c.RecheckLateRobots()
					if err := get("/private"); !errors.Is(err, ErrRobotsDisallowed) || calls != 2 || jobs != 3 {
						t.Fatalf("lost in-memory rules calls=%d jobs=%d err=%v", calls, jobs, err)
					}
					time.Sleep(73 * time.Hour)
					if err := get("/private"); err != nil || jobs != 4 || calls != 3 {
						t.Fatalf("past outage window calls=%d jobs=%d err=%v", calls, jobs, err)
					}
				}
			})
		})
	}
}

func TestRobotsShortDiskLifetime(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		client := func() *Client {
			c := New(Options{RobotsCacheDir: dir})
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				if req.URL.Path != "/robots.txt" {
					t.Fatal("blocked path reached")
				}
				calls++
				return &http.Response{StatusCode: 200, Header: http.Header{"Cache-Control": {"max-age=120"}, "Age": {"60"}}, Body: io.NopCloser(strings.NewReader("User-agent: *\nDisallow: /jobs\n"))}, nil
			})
			return c
		}
		check := func(c *Client, want int) {
			t.Helper()
			if _, err := c.Get(context.Background(), "https://board.invalid/jobs", nil); !errors.Is(err, ErrRobotsDisallowed) || calls != want {
				t.Fatalf("calls=%d want=%d err=%v", calls, want, err)
			}
		}
		first := client()
		check(first, 1)
		second := client()
		check(second, 1)
		time.Sleep(time.Minute)
		check(first, 1)
		check(second, 1)
		check(client(), 2)
	})
}
