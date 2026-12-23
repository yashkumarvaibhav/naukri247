package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/admissiontest"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestPromoteReviewsUnprovenBoards(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	board := func(name string) seed.Board {
		return seed.Board{Company: name, Domain: name + ".example", Platform: "lever", Token: name, HowFound: "catalog lead"}
	}
	paused := board("paused")
	paused.InactiveReason = "opted_out"
	original := []seed.Board{board("known"), paused}
	seedPath := filepath.Join(dir, "original.csv")
	if err := seed.Write(seedPath, original); err != nil {
		t.Fatal(err)
	}
	var candidates []seed.Board
	var report []crawl.VerifyLine
	var want []string
	var progress bytes.Buffer
	checkpoint := func(line crawl.VerifyLine) {
		t.Helper()
		if err := json.NewEncoder(&progress).Encode(line); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name, reason string, edit func(*crawl.VerifyLine)) {
		b := board(name)
		if name == "alias" {
			b.Domain = original[0].Domain
		}
		candidates = append(candidates, b)
		want = append(want, reason)
		line := crawl.VerifyLine{Board: b, Status: "ok", Total: 7, India: 5, Tech: 3, Requests: 2, DurationMillis: 200,
			JobTypes: map[string]int{"unknown": 3},
			Sample: &crawl.AdmissionSample{Version: crawl.AdmissionVersion, RulesVersion: filter.RulesVersion, StartedUnix: now.Add(-time.Hour).Unix(),
				Distinct: 6, Duplicates: 1, OutsideIndia: 1, Unsure: 1, Other: 1, Complete: true}}
		if edit != nil {
			edit(&line)
		}
		if name != "absent" && name != "checkpoint" {
			report = append(report, line)
		}
	}
	add("known", "duplicate board", nil)
	add("paused", "duplicate board", nil)
	add("alias", "duplicate company", nil)
	add("legacy", "missing_full_count", func(l *crawl.VerifyLine) { l.Sample = nil })
	add("absent", "missing_receipt", nil)
	add("stale", "stale", func(l *crawl.VerifyLine) { l.Sample.StartedUnix = now.Add(-24*time.Hour - time.Second).Unix() })
	add("future", "invalid_time", func(l *crawl.VerifyLine) { l.Sample.StartedUnix = now.Unix() + 1 })
	add("priorversion", "obsolete_evidence", func(l *crawl.VerifyLine) { l.Sample.Version = 1 })
	add("unresolved", "ambiguous_location", func(l *crawl.VerifyLine) { l.Sample.UnresolvedLocation = 1 })
	add("obsolete", "obsolete_evidence", func(l *crawl.VerifyLine) { l.Sample.RulesVersion = "old" })
	add("unknown", "obsolete_evidence", func(l *crawl.VerifyLine) { l.Sample.Version++ })
	add("capped", "truncated", func(l *crawl.VerifyLine) { l.Truncated = true })
	add("partial", "incomplete", func(l *crawl.VerifyLine) { l.Sample.Complete = false })
	add("failed", "unsuccessful", func(l *crawl.VerifyLine) { l.Status = "forbidden" })
	// A legal suffix alone fails the employer check before receipt review.
	add("limited", "unclear company", nil)
	add("ratelimit", "unsuccessful", func(l *crawl.VerifyLine) { l.RetryAtUnix = now.Unix() + 100 })
	add("identity", "board_mismatch", func(l *crawl.VerifyLine) { l.Board.IndiaBased = true })
	add("case", "board_mismatch", func(l *crawl.VerifyLine) { l.Board.Token = "Case" })
	add("invalid", "inconsistent_counts", func(l *crawl.VerifyLine) { l.Sample.Unsure++ })
	add("wire", "inconsistent_counts", func(l *crawl.VerifyLine) { l.Requests = 0 })
	add("types", "inconsistent_counts", func(l *crawl.VerifyLine) { l.JobTypes["unknown"] = 4; l.JobTypes["contract"] = -1 })
	add("cost", "inconsistent_counts", func(l *crawl.VerifyLine) { l.DurationMillis = -1 })
	add("repeat", "ambiguous_candidate", nil)
	add("repeat", "ambiguous_candidate", nil)
	add("conflict", "conflicting_receipts", func(l *crawl.VerifyLine) {
		checkpoint(*l)
		l.Status = "dead"
	})
	add("reversed", "conflicting_receipts", func(l *crawl.VerifyLine) {
		other := *l
		other.Sample = nil
		checkpoint(other)
	})
	// Three cold requests cost four seconds. With eight available, the
	// second addition reaches the strict deadline and must be held.
	add("checkpoint", "promoted", func(l *crawl.VerifyLine) {
		l.Sample.StartedUnix = now.Add(-24 * time.Hour).Unix()
		checkpoint(*l)
	})
	add("matched", "budget", func(l *crawl.VerifyLine) { checkpoint(*l) })
	path := filepath.Join(dir, "candidates.csv")
	if err := seed.Write(path, candidates); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "progress.jsonl"), progress.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := promoteAt(seedPath, path, dir, out, "2026-12-23", deadlineSeconds-8, now); err != nil {
		t.Fatal(err)
	}
	boards, err := seed.Load(filepath.Join(out, "seed_boards.csv"))
	if err != nil || len(boards) != 3 || !slices.Equal(boards[:2], original) || boards[2].Token != "checkpoint" {
		t.Fatalf("proposal=%+v err=%v", boards, err)
	}
	data, err = os.ReadFile(filepath.Join(out, "results.csv"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(rows) != len(want)+1 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	for i, reason := range want {
		row := rows[i+1]
		field := func(key string) string { return row[slices.Index(rows[0], key)] }
		if field("reason") != reason {
			t.Errorf("board=%s got=%q want=%q", field("board"), field("reason"), reason)
		}
		switch reason {
		case "promoted", "budget", "duplicate company", "duplicate board", "unclear company":
			if field("outcome") != reason {
				t.Errorf("outcome=%v", row)
			}
		default:
			if field("outcome") != "review" || field("budget_seconds") != "0" {
				t.Errorf("review=%v", row)
			}
		}
		if reason == "promoted" && (field("india") != "5" || field("india_tech") != "3" || field("india_unsure") != "1" || field("india_other") != "1" || field("budget_seconds") != "4") {
			t.Errorf("counts=%v", row)
		}
	}
}

func TestBudgetCostsRetainCadenceAndElapsedFloor(t *testing.T) {
	for _, tc := range []struct {
		platform string
		ms       int64
		want     int
	}{{"lever", 0, 4}, {"keka", 0, 7}, {"zohorecruit", 0, 7}, {"lever", 10000, 13}} {
		cold, seconds := budgetCost(crawl.VerifyLine{Board: seed.Board{Platform: tc.platform}, Requests: 2, DurationMillis: tc.ms})
		if cold != 3 || seconds != tc.want {
			t.Errorf("%+v got %d cold and %d seconds", tc, cold, seconds)
		}
	}
}

func TestGreenhousePromotion(t *testing.T) {
	admissiontest.Greenhouse(t, func(t *testing.T, line crawl.VerifyLine, reason string) {
		dir := t.TempDir()
		original := seed.Board{Company: "Previous", Platform: "greenhouse", Token: "previous", Domain: "previous.test"}
		base, candidates, out := filepath.Join(dir, "existing.csv"), filepath.Join(dir, "candidates.csv"), filepath.Join(dir, "out")
		if err := seed.Write(base, []seed.Board{original}); err != nil {
			t.Fatal(err)
		}
		if err := seed.Write(candidates, []seed.Board{line.Board}); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal([]crawl.VerifyLine{line})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "receipt.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := promoteAt(base, candidates, dir, out, "2026-12-23", workdayPlanningSeconds, time.Now()); err != nil {
			t.Fatal(err)
		}
		boards, err := seed.Load(filepath.Join(out, "seed_boards.csv"))
		if err != nil || len(boards) == 0 || boards[0] != original {
			t.Fatalf("proposal=%v err=%v", boards, err)
		}
		data, err = os.ReadFile(filepath.Join(out, "results.csv"))
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
		if err != nil || len(rows) != 2 {
			t.Fatalf("rows=%v err=%v", rows, err)
		}
		field := func(name string) string { return rows[1][slices.Index(rows[0], name)] }
		if reason == "ambiguous_location" && (field("outside_india") != "0" || field("unresolved_location") != "1") {
			t.Errorf("ambiguous geography reported incorrectly: %v", rows[1])
		}
		if reason != "" {
			if len(boards) != 1 || field("outcome") != "review" || field("reason") != reason ||
				field("estimated_cold_requests") != "0" || field("budget_seconds") != "0" {
				t.Errorf("want review %s with zero cost, proposal=%d result=%v", reason, len(boards), rows[1])
			}
		} else if len(boards) != 2 || boards[1].Token != line.Board.Token || field("outcome") != "promoted" || field("budget_seconds") == "0" {
			t.Errorf("want promoted, proposal=%d result=%v", len(boards), rows[1])
		}
	})
}
