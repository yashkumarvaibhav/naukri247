package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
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
	for _, args := range [][]string{files[:4], {"--report", report}, append(files, "--platform", "lever"), append(files, "--workday-check-limit=0")} {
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
