package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

func TestWorkdayCheckStartup(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "report")
	files := []string{"--seed", filepath.Join(dir, "missing"), "--jsonl", filepath.Join(dir, "jobs"), "--report", report}
	for _, bad := range []string{"", "0", "-1", "abc", "1.5", "0x10", "99999999999999999999999"} {
		if got := runCrawl(append(files, "--workday-check-limit="+bad)); got != 2 {
			t.Fatalf("invalid %q: %d", bad, got)
		}
	}
	for _, args := range [][]string{files[:4:4], {"--report", report}, append(files, "--platform", "lever"), append(files, "--workday-check-limit=0")} {
		if got := runCrawl(append(args, "--workday-check-limit=2")); got != 2 {
			t.Fatalf("unsafe %v: %d", args, got)
		}
	}
	if got := runCrawl(append(files, "--workday-check-limit=2")); got != 1 {
		t.Fatalf("missing seed: want startup error with report, got exit %d", got)
	}
	data, err := os.ReadFile(report) // #nosec G304 -- test output
	var sum struct {
		Partial      bool
		WorkdayCheck struct {
			Attempts, Limit int
			StopReason      string
		}
	}
	if err != nil || json.Unmarshal(data, &sum) != nil || !sum.Partial || sum.WorkdayCheck.Attempts != 0 || sum.WorkdayCheck.Limit != 2 || sum.WorkdayCheck.StopReason != "error" {
		t.Fatalf("report %s: %v", data, err)
	}
}

func TestWorkdayCheckReportExit(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "summary")
	for _, reason := range []string{"complete", "budget", "bot", "http_403", "http_429", "error", "cancelled"} {
		ctx, cancel := context.WithCancel(context.Background())
		sum := crawl.Summary{Partial: true, WorkdayCheck: &httpclient.WorkdayCheck{Limit: 2, Attempts: 2, StopReason: reason}, WorkdayCurl: "curl fixture"}
		if reason == "cancelled" {
			sum.WorkdayCheck.StopReason = "complete"
			cancel()
		}
		status := writeCrawlResult(ctx, sum, nil, report, io.Discard)
		cancel()
		data, err := os.ReadFile(report) // #nosec G304 -- test output
		var got crawl.Summary
		if (status == 0) != (reason == "complete") || err != nil || json.Unmarshal(data, &got) != nil || got.WorkdayCheck == nil || got.WorkdayCheck.StopReason != reason || got.WorkdayCheck.Attempts != 2 || got.WorkdayCurl != sum.WorkdayCurl {
			t.Fatalf("%s exit=%d report=%s err=%v", reason, status, data, err)
		}
	}
	if writeCrawlResult(context.Background(), crawl.Summary{WorkdayCheck: &httpclient.WorkdayCheck{StopReason: "complete"}}, nil, dir, io.Discard) != 1 {
		t.Fatal("ignored unwritable report")
	}
}

func TestCheckCLIRefusalOnLastAttempt(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("ROBOTS_CACHE_DIR", dir)
	t.Setenv("NAUKRI247_ENV_FILE", "")
	t.Setenv("NAUKRI247_WBA_KEY_FILE", "")
	const script = `#!/bin/sh
if [ "$2" = "--version" ]; then echo 'curl 8.fixture'; exit 0; fi
for arg do
 case "$arg" in
 --retry*|--location*|-L) exit 99 ;;
 esac
done
printf '%s\n' "$arg" >> "$0.hops"
printf 'HTTP/1.1 429 Slow\r\nRetry-After: 30\r\n\r\nslow'
`
	if err := os.WriteFile(dir+"/curl", []byte(script), 0700); err != nil { // #nosec G306 -- executable fixture
		t.Fatal(err)
	}
	const seedCSV = "company,domain,platform,tenant,site,wd,how_found\nAlpha,alpha.test,workday,alpha,Careers,wd1,fixture\nBeta,beta.test,workday,beta,Careers,wd1,fixture\n"
	if err := os.WriteFile(dir+"/boards", []byte(seedCSV), 0600); err != nil {
		t.Fatal(err)
	}
	status := runCrawl([]string{"--seed", dir + "/boards", "--jsonl", dir + "/jobs", "--report", dir + "/report", "--workday-check-limit", "1"})
	data, err := os.ReadFile(dir + "/report")       // #nosec G304 -- fixture
	hops, hopErr := os.ReadFile(dir + "/curl.hops") // #nosec G304 -- fixture
	var sum crawl.Summary
	if status != 1 || err != nil || hopErr != nil || string(hops) != "https://alpha.wd1.myworkdayjobs.com/robots.txt\n" || json.Unmarshal(data, &sum) != nil || !sum.Partial || sum.WorkdayCheck == nil || sum.WorkdayCheck.Attempts != 1 || sum.WorkdayCheck.StopReason != "http_429" || len(sum.Robots) != 1 || sum.Robots[0].Status != 429 || sum.HTTP["alpha.wd1.myworkdayjobs.com"].Requests != 1 {
		t.Fatalf("exit=%d hops=%s report=%s errors=%v %v", status, hops, data, err, hopErr)
	}
}
