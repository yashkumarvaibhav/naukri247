package crawl

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// The stub only calls the loopback fixture. It can return a curl exit
// instead of a wire response without depending on real DNS or certificates.
func lateFixture(t *testing.T, handler http.HandlerFunc) Options {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "fake-curl")
	script := `#!/bin/sh
if [ "$2" = "--version" ]; then echo 'curl 8.test'; exit 0; fi
for url do :; done
reply=$(curl -q -sS --noproxy '*' '` + srv.URL + `/'"${url#https://}") || exit 99
case "$reply" in
 exit*) exit "${reply#exit}" ;;
 *) printf '%s' "$reply" ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0700); err != nil { // #nosec G306 -- executable test double.
		t.Fatal(err)
	}
	return Options{Client: httpclient.New(httpclient.Options{CurlPath: path, HostRPS: 1000, WorkdayGap: time.Millisecond}), Applier: &fakeApply{}, Out: &bytes.Buffer{}, Seeds: []seed.Board{lateSeed("alpha")}}
}

func lateSeed(tenant string) seed.Board {
	return seed.Board{Platform: "workday", Company: tenant, Tenant: tenant, WD: "wd1", Site: "Careers"}
}

const lateAllow = "HTTP/1.1 200 OK\r\n\r\nUser-agent: *\nAllow: /"
const lateJobs = "HTTP/1.1 200 OK\r\n\r\n" + `{"total":0,"jobPostings":[]}`

func TestLateRobots(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		hits, ok            int32
	}{
		{"tls", "exit35", lateAllow, 2, 1},
		{"dns", "exit6", lateAllow, 2, 1},
		{"connection", "exit7", lateAllow, 2, 1},
		{"timeout", "exit28", lateAllow, 2, 1},
		{"twice", "exit35", "exit35", 2, 0},
		{"disallow", "exit6", "HTTP/1.1 200 OK\r\n\r\nUser-agent: *\nDisallow: /", 2, 0},
		{"403", "HTTP/1.1 403 Forbidden\r\n\r\nblocked", "", 1, 0},
		{"challenge", "HTTP/1.1 200 OK\r\ncf-mitigated: challenge\r\n\r\nblocked", "", 1, 0},
		{"status", "HTTP/1.1 500 Error\r\n\r\nerror", "", 1, 0},
		{"unknown", "exit99", "", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits, jobs atomic.Int32
			opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/robots.txt") {
					jobs.Add(1)
					_, _ = io.WriteString(w, lateJobs)
					return
				}
				if hits.Add(1) == 1 {
					_, _ = io.WriteString(w, tc.first)
					return
				}
				_, _ = io.WriteString(w, tc.second)
			})
			fake := opt.Applier.(*fakeApply)
			sum, err := Run(context.Background(), opt)
			log := opt.Out.(*bytes.Buffer).String()
			if len(sum.BoardEffort) != 1 || sum.BoardEffort[0].Requests != int(tc.hits+tc.ok) {
				t.Fatalf("effort=%+v", sum.BoardEffort)
			}
			if err != nil || hits.Load() != tc.hits || jobs.Load() != tc.ok ||
				sum.BoardsOK != int(tc.ok) || sum.BoardsFailed != 1-int(tc.ok) ||
				len(fake.failed) != sum.BoardsFailed || fake.applied != int(tc.ok) || sum.Expired != 0 || len(sum.Deferred429) != 0 ||
				len(fake.run.Boards) != 1 || fake.run.Boards[0].Closed != 0 {
				t.Fatalf("robots=%d jobs=%d summary=%+v error=%v log=%s", hits.Load(), jobs.Load(), sum, err, log)
			}
			if strings.Contains(log, "status=deferred_robots") != (tc.hits == 2) ||
				strings.Contains(log, "status=retried_robots") != (tc.hits == 2) ||
				strings.Contains(log, "status=recovered_robots") != (tc.ok == 1) {
				t.Fatal(log)
			}
			if tc.name == "twice" && (sum.Failures[0].Reason != "robots_unavailable" || !strings.Contains(log, "reason=robots_unavailable robots_failure=tls")) {
				t.Fatal(log)
			}
			if tc.name == "disallow" && sum.Failures[0].Reason != "robots" {
				t.Fatal(log)
			}
		})
	}
}

func TestLateRobotsSharedAndRateLimited(t *testing.T) {
	t.Parallel()
	var hits, limited, jobs atomic.Int32
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "beta.") {
			if strings.HasSuffix(r.URL.Path, "/robots.txt") {
				_, _ = io.WriteString(w, lateAllow)
				return
			}
			if limited.Add(1) == 1 {
				_, _ = io.WriteString(w, "HTTP/1.1 429 Slow\r\nRetry-After: 1\r\n\r\nslow")
				return
			}
		} else if strings.HasSuffix(r.URL.Path, "/robots.txt") {
			if hits.Add(1) == 1 {
				_, _ = io.WriteString(w, "exit7")
				return
			}
			if limited.Load() == 0 {
				t.Error("retried before first pass finished")
			}
			_, _ = io.WriteString(w, lateAllow)
			return
		} else {
			jobs.Add(1)
		}
		_, _ = io.WriteString(w, lateJobs)
	})
	other := lateSeed("alpha")
	other.Site = "Other"
	opt.Seeds = append(opt.Seeds, other, lateSeed("beta"))
	sum, err := Run(context.Background(), opt)
	p := sum.Platforms["workday"]
	if err != nil || hits.Load() != 2 || jobs.Load() != 2 || limited.Load() != 2 || sum.BoardsOK != 3 || sum.BoardsFailed != 0 ||
		p.DeferredRobots != 2 || p.RobotsRetried != 2 || p.RobotsRecovered != 2 || len(sum.DeferredRobots) != 2 ||
		p.Deferred429 != 1 || p.LateRetried != 1 || p.LateRecovered != 1 || strings.Count(fmt.Sprint(opt.Out), "status=recovered_robots") != 2 {
		t.Fatalf("summary=%+v err=%v log=%s", sum, err, opt.Out)
	}
}

type deadlineApply struct{ fakeApply }

func (*deadlineApply) NoteBoardEffort(ctx context.Context, _ int64, _ time.Duration, _ int) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestLateRobotsStop(t *testing.T) {
	for _, mode := range []string{"deadline", "pause"} {
		t.Run(mode, func(t *testing.T) {
			var hits atomic.Int32
			opt := lateFixture(t, func(w http.ResponseWriter, _ *http.Request) { hits.Add(1); _, _ = io.WriteString(w, "exit6") })
			ctx := context.Background()
			if mode == "pause" {
				opt.Applier = &stopApplier{}
			} else {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
				opt.Applier = &deadlineApply{}
			}
			sum, err := Run(ctx, opt)
			if err != nil || hits.Load() != 1 || sum.Partial != (mode == "pause") || sum.BoardsFailed != 1 || sum.Failures[0].Reason != "robots_unavailable" ||
				!strings.Contains(fmt.Sprint(opt.Out), "status=deferred_robots") ||
				strings.Contains(fmt.Sprint(opt.Out), "status=retried_robots") {
				t.Fatalf("summary=%+v err=%v log=%s", sum, err, opt.Out)
			}
		})
	}
}
