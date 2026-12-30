package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestLateJobTransport(t *testing.T) {
	for _, tc := range []struct {
		first, kind, second, final string
	}{
		{"exit60", "tls", lateJobs, ""},
		{"exit7", "connection", lateJobs, ""},
		{"exit6", "dns", lateJobs, ""},
		{"exit28", "timeout", lateJobs, ""},
		{"exit60", "tls", "exit60", "tls"},
		{"exit6", "dns", "exit7", "connection"},
		{"exit28", "timeout", "HTTP/1.1 403 Forbidden\r\n\r\nblocked", "http_403"},
		{"exit7", "connection", "HTTP/1.1 429 Slow\r\n\r\nslow", "http_429"},
	} {
		t.Run(tc.kind+"/"+tc.final, func(t *testing.T) {
			var jobs atomic.Int32
			opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/robots.txt"):
					_, _ = io.WriteString(w, lateAllow)
				case jobs.Add(1) == 1:
					_, _ = io.WriteString(w, tc.first)
				default:
					_, _ = io.WriteString(w, tc.second)
				}
			})
			f := opt.Applier.(*fakeApply)
			sum, err := Run(context.Background(), opt)
			log := fmt.Sprint(opt.Out)
			if err != nil || jobs.Load() != 2 || len(sum.BoardEffort) != 1 || sum.BoardEffort[0].Requests != 3 ||
				len(sum.Deferred429)+len(sum.DeferredRobots) != 0 || len(f.run.Boards) != 1 || sum.Platforms["workday"].Scheduled != 1 ||
				!strings.Contains(log, "status=deferred_transport reason="+tc.kind) {
				t.Fatalf("jobs=%d err=%v effort=%+v output=%s", jobs.Load(), err, sum.BoardEffort, log)
			}
			data, err := json.Marshal(sum)
			var report struct{ DeferredTransport []BoardFailure }
			if err != nil || json.Unmarshal(data, &report) != nil || len(report.DeferredTransport) != 1 || report.DeferredTransport[0].Reason != tc.kind {
				t.Fatalf("missing first failure %s in report", tc.kind)
			}
			p := sum.Platforms["workday"]
			if p.DeferredTransport != 1 || p.TransportRetried != 1 || p.TransportRecovered != sum.BoardsOK ||
				sum.BoardEffort[0].EmptyList != (tc.final == "") {
				t.Fatalf("counts=%+v effort=%+v", p, sum.BoardEffort)
			}
			row := f.run.Boards[0]
			if tc.final == "" {
				if sum.BoardsOK != 1 || sum.BoardsFailed != 0 || len(f.failed) != 0 || f.applied != 1 || row.Outcome != "ok" ||
					row.Reason != "" || !strings.Contains(log, "status=ok seen=0") {
					t.Fatalf("valid empty list did not recover: %+v %s", row, log)
				}
				return
			}
			status := tc.final
			if status == "http_403" {
				status = "forbidden"
			}
			if sum.BoardsFailed != 1 || sum.Failures[0].Reason != tc.final || len(f.failed) != 1 || f.failed[0] != status ||
				f.applied != 0 || row.Outcome != "failed" || row.Reason != tc.final || row.New+row.Updated+row.Closed != 0 {
				t.Fatalf("unexpected result: %+v marks=%v applied=%d %s", row, f.failed, f.applied, log)
			}
		})
	}
}

func TestLateJobDetailFailureDoesNotApply(t *testing.T) {
	var lists, details atomic.Int32
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/robots.txt"):
			_, _ = io.WriteString(w, lateAllow)
		case strings.HasSuffix(r.URL.Path, "/jobs"):
			lists.Add(1)
			_, _ = io.WriteString(w, "HTTP/1.1 200 OK\r\n\r\n"+`{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/one","locationsText":"Bengaluru"}]}`)
		default:
			details.Add(1)
			_, _ = io.WriteString(w, "exit28")
		}
	})
	f := opt.Applier.(*fakeApply)
	sum, err := Run(context.Background(), opt)
	if err != nil || lists.Load() != 2 || details.Load() != 2 || f.applied != 0 || len(f.failed) != 1 ||
		f.failed[0] != "timeout" || sum.BoardsFailed != 1 || sum.BoardsTruncated != 0 || sum.Expired != 0 {
		t.Fatalf("lists=%d details=%d applied=%d err=%v output=%s", lists.Load(), details.Load(), f.applied, err, opt.Out)
	}
}

func TestNoJobTransportRetry(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		applyErr       error
	}{
		{"challenge", "HTTP/1.1 200 OK\r\ncf-mitigated: challenge\r\n\r\nblocked", nil},
		{"redirect", "HTTP/1.1 302 Found\r\nLocation: https://other.invalid/jobs\r\n\r\nredirect", nil},
		{"bad JSON", "HTTP/1.1 200 OK\r\n\r\n{", nil},
		{"unknown", "exit99", nil},
		{"store reset", lateJobs, syscall.ECONNRESET},
		{"store timeout", lateJobs, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var jobs atomic.Int32
			opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/robots.txt") {
					_, _ = io.WriteString(w, lateAllow)
					return
				}
				jobs.Add(1)
				_, _ = io.WriteString(w, tc.response)
			})
			f := opt.Applier.(*fakeApply)
			f.applyErr = tc.applyErr
			sum, err := Run(context.Background(), opt)
			if err != nil || jobs.Load() != 1 || sum.BoardsFailed != 1 || len(f.failed) != 1 || f.applied != 0 || strings.Contains(fmt.Sprint(opt.Out), "deferred_") {
				t.Fatalf("jobs=%d err=%v output=%s", jobs.Load(), err, opt.Out)
			}
		})
	}
}

func TestLateJobConnectionReset(t *testing.T) {
	var jobs atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /")
			return
		}
		if jobs.Add(1) == 1 {
			w.Header().Set("Content-Length", "500")
			_, _ = io.WriteString(w, `{"jobs":[`)
			w.(http.Flusher).Flush()
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.(interface{ SetLinger(int) error }).SetLinger(0)
			_ = conn.Close()
			return
		}
		_, _ = io.WriteString(w, `{"jobs":[]}`)
	}))
	defer srv.Close()
	f := &fakeApply{}
	sum, err := Run(context.Background(), Options{Client: testClient(), Applier: f, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Example", Platform: "greenhouse", Token: "example"}}})
	if err != nil || jobs.Load() != 2 || sum.BoardsOK != 1 || f.applied != 1 || len(f.failed) != 0 {
		t.Fatalf("jobs=%d err=%v failures=%v", jobs.Load(), err, sum.Failures)
	}
}

func TestLateJobTransportStop(t *testing.T) {
	var jobs atomic.Int32
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/robots.txt") {
			_, _ = io.WriteString(w, lateAllow)
			return
		}
		jobs.Add(1)
		_, _ = io.WriteString(w, "exit6")
	})
	opt.Applier = &stopApplier{}
	sum, err := Run(context.Background(), opt)
	if err != nil || !sum.Partial || jobs.Load() != 1 || sum.BoardsFailed != 1 || sum.Failures[0].Reason != "dns" ||
		strings.Contains(fmt.Sprint(opt.Out), "status=retried_transport") {
		t.Fatalf("jobs=%d err=%v output=%s", jobs.Load(), err, opt.Out)
	}
}

func TestLateJobTransportBurst(t *testing.T) {
	// A single serialized family makes the pass boundary observable.
	const boards = 67
	var jobs atomic.Int32
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/robots.txt") {
			_, _ = io.WriteString(w, lateAllow)
			return
		}
		if jobs.Add(1) <= boards {
			_, _ = io.WriteString(w, "exit7")
			return
		}
		_, _ = io.WriteString(w, lateJobs)
	})
	opt.Seeds = nil
	for i := range boards {
		b := lateSeed("example")
		b.Site = fmt.Sprintf("Board%d", i)
		opt.Seeds = append(opt.Seeds, b)
	}
	f := opt.Applier.(*fakeApply)
	sum, err := Run(context.Background(), opt)
	if err != nil || jobs.Load() != boards+64 || len(f.run.Boards) != boards || f.applied != 64 ||
		len(f.failed) != boards-64 || sum.BoardsFailed != boards-64 || sum.BoardsOK != 64 {
		t.Fatalf("jobs=%d applied=%d failed=%d err=%v", jobs.Load(), f.applied, len(f.failed), err)
	}
}
