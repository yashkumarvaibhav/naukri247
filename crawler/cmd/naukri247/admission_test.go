package main

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestKeepRequiresFullEvidence(t *testing.T) {
	if code := runSeeds([]string{"verify", "--keep", "unused.csv"}); code != 2 {
		t.Fatalf("witness export exit=%d", code)
	}
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	line := crawl.VerifyLine{Board: seed.Board{Platform: "lever", Token: "good", Company: "Example", Domain: "example.test"},
		Status: "ok", India: 5, Tech: 3, Total: 5, JobTypes: map[string]int{"unknown": 3}, Requests: 2,
		Sample: &crawl.AdmissionSample{Version: 1, RulesVersion: filter.RulesVersion, StartedUnix: now.Unix(), Complete: true, Distinct: 5, Unsure: 2}}
	old, partial, duplicate := line, line, line
	old.Board.Token, old.Sample = "old", nil
	partial.Board.Token, partial.Truncated = "part", true
	duplicate.Board.Token = "other"
	got := screenedCandidates([]crawl.VerifyLine{old, partial, duplicate, line, duplicate}, now)
	if len(got) != 1 || got[0] != line.Board {
		t.Fatalf("kept=%+v", got)
	}
}
