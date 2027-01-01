package crawl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestRobotsBoardDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		exit             int
		category, status string
	}{
		{6, "dns", "robots_unavailable"},
		{7, "connection", "robots_unavailable"},
		{35, "tls", "robots_unavailable"},
		{28, "timeout", "robots_timeout"},
		{99, "unknown", "robots_unavailable"},
	} {
		t.Run(tc.category, func(t *testing.T) {
			// Exercise curl's actual command/exit handling without a network.
			path := filepath.Join(t.TempDir(), "fake-curl")
			script := fmt.Sprintf(`#!/bin/sh
if [ "$2" = "--version" ]; then echo 'curl 8.test'; exit 0; fi
echo 'https://user:private@fake.invalid/?token=private body-private' >&2
case "$*" in
  *"/robots.txt") exit %d ;;
  *) exit 1 ;;
esac
`, tc.exit)
			if err := os.WriteFile(path, []byte(script), 0700); err != nil { // #nosec G306 -- executable test double.
				t.Fatal(err)
			}
			client := httpclient.New(httpclient.Options{CurlPath: path, MaxRetries: 3})
			fake := &fakeApply{}
			var out bytes.Buffer
			sum, err := Run(context.Background(), Options{Client: client, Applier: fake, Out: &out,
				Seeds: []seed.Board{{Platform: "workday", Company: "Fake", Tenant: "fake", WD: "wd1", Site: "Careers"}}})
			if tc.category != "unknown" {
				if err != nil || len(sum.Robots) != 1 || sum.Robots[0].DisallowAll ||
					sum.Robots[0].Error != tc.category+"; proceeding without rules" ||
					!strings.Contains(out.String(), "status=deferred_robots reason="+tc.status+" robots_failure="+tc.category) {
					t.Fatal("wrong late robots diagnostics")
				}
			} else {
				if err != nil || len(sum.Failures) != 1 || sum.Failures[0].Reason != tc.status ||
					len(sum.Robots) != 1 || sum.Robots[0].Error != tc.category || sum.Robots[0].Status != 0 ||
					!sum.Robots[0].DisallowAll || fake.effortN != 1 || fake.applied != 0 || sum.Expired != 0 ||
					len(fake.run.Boards) != 1 || fake.run.Boards[0].Reason != tc.status || fake.run.Boards[0].Closed != 0 {
					t.Fatal("wrong board outcome, effort or robots finding")
				}
				if len(fake.failed) != 1 || fake.failed[0] != tc.status || len(fake.failMsg) != 1 ||
					fake.failMsg[0] != "robots.txt unavailable: "+tc.category ||
					!strings.Contains(out.String(), "status="+tc.status+" reason="+tc.status+" robots_failure="+tc.category+"\n") {
					t.Fatal("wrong board diagnostic")
				}
			}
			report, err := json.Marshal(sum)
			if err != nil || strings.Contains(string(report)+out.String(), "private") {
				t.Fatal("unsafe board diagnostics")
			}
		})
	}
}

func TestRobotsHTTPDiagnosticAndWrapperRedaction(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/robots.txt" {
			t.Error("job requested")
		}
		w.Header().Set("Retry-After", "9999")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "private-body")
	}))
	defer srv.Close()
	c := testClient()
	_, err := c.Get(context.Background(), srv.URL+"/jobs?token=private", nil)
	if err == nil {
		t.Fatal("unavailable policy allowed")
	}
	wrapped := fmt.Errorf("https://user:private@fake.invalid/?token=private: %w", err)
	status, msg := classify(wrapped)
	const key = "https://user:private@fake.invalid/careers?token=private"
	result := failBoard(context.Background(), Options{}, 0, seed.Board{Platform: "jsonld", Token: key}, wrapped)
	if result.failure.Board != key || LogBoardKey(result.failure.Board) != "https://fake.invalid/careers" || strings.Contains(result.line, "private") {
		t.Fatal("URL leaked in log or receipt identity changed")
	}
	if status != "robots_503" || !blocksBoard(wrapped) || result.failure.Reason != status ||
		!strings.HasSuffix(result.line, " robots_failure=http") || requests.Load() != 1 ||
		msg != "robots.txt unavailable: status 503; retry-after exceeds cap" ||
		c.Findings()[0].Error != "status 503; retry-after exceeds cap" {
		t.Fatal("wrong status, retry cap or redaction")
	}
}
