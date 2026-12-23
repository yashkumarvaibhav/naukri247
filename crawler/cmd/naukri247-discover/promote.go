package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

const deadlineSeconds = 4*3600 + 45*60

// The archived healthy-volume Workday planning case in 02f-b uses 6,912 wire
// attempts at two seconds each. The latest receipt may be shorter because of
// capped board attempts. Use the higher baseline for promotion.
const workdayPlanningSeconds = 6912 * 2

type decision struct {
	board   seed.Board
	receipt crawl.VerifyLine
	outcome string
	reason  string
	cold    int
	seconds int
}

func promote(seedFile, candidateFile, receiptDir, outDir, date string, baseline int) error {
	return promoteAt(seedFile, candidateFile, receiptDir, outDir, date, baseline, time.Now())
}

func promoteAt(seedFile, candidateFile, receiptDir, outDir, date string, baseline int, now time.Time) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return err
	}
	existing, err := seed.Load(seedFile)
	if err != nil {
		return err
	}
	candidates, err := seed.Load(candidateFile)
	if err != nil {
		return err
	}
	receipts, err := readReceipts(receiptDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o750); err != nil { // #nosec G703 -- explicit output directory from the CLI operator.
		return err
	}
	known := map[string]bool{}
	companies := companyIndex{}
	for _, b := range existing {
		known[boardKey(b)] = true
		companies.add(b)
	}
	budget := deadlineSeconds - max(baseline, workdayPlanningSeconds)
	candidateCount := map[string]int{}
	for _, candidate := range candidates {
		candidateCount[boardKey(candidate)]++
	}
	var used, reviewed, promoted int
	var rows []decision
	for _, candidate := range candidates {
		key := boardKey(candidate)
		group, checked := receipts[key]
		line := group.first
		row := decision{board: candidate, receipt: line, outcome: "review"}
		switch {
		case known[key]:
			row.outcome = "duplicate board"
		case candidateCount[key] > 1:
			row.reason = "ambiguous_candidate"
		case candidate.InactiveReason != "":
			row.reason = "inactive_board"
		case companyKey(candidate.Company) == "":
			row.outcome = "unclear company"
		case !checked:
			row.reason = "missing_receipt"
		case group.conflict:
			row.reason = "conflicting_receipts"
		case !matchesCandidate(line.Board, candidate):
			row.reason = "board_mismatch"
		default:
			if row.reason = line.AdmissionReason(now); row.reason != "" {
				break
			}
			b := row.board
			if name := strings.TrimSpace(line.BoardName); safeCompanyName(name, b) {
				b.Company = name
			}
			if duplicate := companies.match(b); duplicate != "" {
				row.outcome = "duplicate company"
				break
			}
			row.cold, row.seconds = budgetCost(line)
			if used+row.seconds >= budget {
				row.outcome = "budget"
				break
			}
			b.HowFound = "02b-lite " + b.HowFound + " | seeds verify " + date
			row.outcome, row.board = "promoted", b
			promoted++
			used += row.seconds
			companies.add(b)
			known[key] = true
			existing = append(existing, b)
		}
		if row.outcome == "review" {
			reviewed++
		} else {
			row.reason = row.outcome
		}
		rows = append(rows, row)
	}
	if err := seed.Write(filepath.Join(outDir, "seed_boards.csv"), existing); err != nil {
		return err
	}
	fmt.Printf("verification_receipts=%d eligible_budget_seconds=%d estimated_added_seconds=%d promoted=%d review=%d\n", len(receipts), budget, used, promoted, reviewed)
	return writeCSV(filepath.Join(outDir, "results.csv"), []string{
		"system", "board", "sources", "status", "outcome", "india", "india_tech", "full_time", "internship",
		"other_stated", "unknown_type", "verify_requests", "verify_ms", "estimated_cold_requests", "budget_seconds",
		"reason", "total", "distinct", "duplicates", "outside_india", "india_unsure", "india_other", "complete", "started_unix", "unresolved_location",
	}, func(w *csv.Writer) {
		for _, row := range rows {
			line := row.receipt
			var sources []string
			for _, entry := range strings.Split(row.board.HowFound, " | ") {
				source, _, _ := strings.Cut(strings.TrimPrefix(entry, "02b-lite "), " ")
				if source != "seeds" {
					sources = append(sources, source)
				}
			}
			other := line.Tech - line.JobTypes["full-time"] - line.JobTypes["internship"] - line.JobTypes["unknown"]
			// Leave unavailable evidence blank on historical and witness receipts.
			var sample [8]string
			if s := line.Sample; s != nil {
				sample = [8]string{intString(s.Distinct), intString(s.Duplicates), intString(s.OutsideIndia),
					intString(s.Unsure), intString(s.Other), strconv.FormatBool(s.Complete), strconv.FormatInt(s.StartedUnix, 10)}
				if s.Version == crawl.AdmissionVersion {
					sample[7] = intString(s.UnresolvedLocation)
				}
			}
			fields := []string{row.board.Platform, boardKey(row.board), strings.Join(sources, " "), line.Status, row.outcome,
				intString(line.India), intString(line.Tech), intString(line.JobTypes["full-time"]), intString(line.JobTypes["internship"]),
				intString(other), intString(line.JobTypes["unknown"]), intString(line.Requests), intString(int(line.DurationMillis)),
				intString(row.cold), intString(row.seconds), row.reason, intString(line.Total)}
			writeRow(w, append(fields, sample[:]...))
		}
	})
}

// Discovery provenance can be augmented during review. All fields affecting
// source selection, employer identity, activity or location must still match.
func matchesCandidate(verified, candidate seed.Board) bool {
	verified.HowFound = candidate.HowFound
	return verified == candidate
}

type receiptGroup struct {
	first    crawl.VerifyLine
	conflict bool
}

func readReceipts(dir string) (map[string]receiptGroup, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files, err := fs.Glob(root.FS(), "*.json")
	if err != nil {
		return nil, err
	}
	receipts := map[string]receiptGroup{}
	// A checkpoint and its final report can contain the same observation.
	// Never choose a winner by filename or allow a later success to erase a hold.
	record := func(line crawl.VerifyLine) {
		key := boardKey(line.Board)
		group, found := receipts[key]
		if !found {
			group.first = line
		} else if !reflect.DeepEqual(group.first, line) {
			group.conflict = true
		}
		receipts[key] = group
	}
	for _, path := range files {
		data, err := root.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var lines []crawl.VerifyLine
		if err := json.Unmarshal(data, &lines); err != nil {
			return nil, fmt.Errorf("decode %s: %w", filepath.Base(path), err)
		}
		for _, line := range lines {
			record(line)
		}
	}
	f, err := root.Open("progress.jsonl")
	if errors.Is(err, fs.ErrNotExist) {
		return receipts, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		var line crawl.VerifyLine
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return nil, fmt.Errorf("decode verification checkpoint: %w", err)
		}
		record(line)
	}
	return receipts, scanner.Err()
}

// A job title or boilerplate portal label is insufficient to replace a slug.
// Prefer a board's own name when its letters agree with the discovered identity.
func safeCompanyName(name string, b seed.Board) bool {
	key := companyKey(name)
	return len(name) <= 100 && len(key) >= 3 && !strings.ContainsAny(name, "\r\n<>:;/@") &&
		slices.Contains(companyAliases(b), key)
}

// Model every promoted board serially. Include an extra cold robots request,
// floor each start at the discovery cadence, and reserve 10% for app/DB work.
func budgetCost(line crawl.VerifyLine) (cold int, seconds int) {
	cold = line.Requests + 1
	gap := 1
	if line.Board.Platform == "keka" || line.Board.Platform == "zohorecruit" {
		gap = 2
	}
	wireMillis := int64(cold * gap * 1000)
	ms := max(line.DurationMillis+int64(gap*1000), wireMillis)
	return cold, int((ms*11 + 9999) / 10000)
}
