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
	"slices"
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
	cold    int
	seconds int
}

func promote(seedFile, candidateFile, receiptDir, outDir, date string, baseline int) error {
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
	var used int
	var rows []decision
	for _, candidate := range candidates {
		key := boardKey(candidate)
		line, checked := receipts[key]
		row := decision{board: candidate, receipt: line}
		switch {
		case !checked:
			row.outcome = "pending"
		case line.Status != "ok":
			row.outcome = line.Status
		case line.Truncated:
			row.outcome = "incomplete"
		case line.Tech < 1 || line.India < line.Tech || line.Requests < 1 || !typeTotalMatches(line):
			return fmt.Errorf("incomplete tech count or request receipt for %s", key)
		case companyKey(candidate.Company) == "":
			row.outcome = "unclear company"
		case known[key]:
			row.outcome = "duplicate board"
		default:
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
			used += row.seconds
			companies.add(b)
			known[key] = true
			existing = append(existing, b)
		}
		rows = append(rows, row)
	}
	if err := seed.Write(filepath.Join(outDir, "seed_boards.csv"), existing); err != nil {
		return err
	}
	fmt.Printf("verification_receipts=%d eligible_budget_seconds=%d estimated_added_seconds=%d\n", len(receipts), budget, used)
	return writeCSV(filepath.Join(outDir, "results.csv"), []string{
		"system", "board", "sources", "status", "outcome", "india", "india_tech", "full_time", "internship",
		"other_stated", "unknown_type", "verify_requests", "verify_ms", "estimated_cold_requests", "budget_seconds",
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
			writeRow(w, []string{row.board.Platform, boardKey(row.board), strings.Join(sources, " "), line.Status, row.outcome,
				intString(line.India), intString(line.Tech), intString(line.JobTypes["full-time"]), intString(line.JobTypes["internship"]),
				intString(other), intString(line.JobTypes["unknown"]), intString(line.Requests), intString(int(line.DurationMillis)),
				intString(row.cold), intString(row.seconds)})
		}
	})
}

func readReceipts(dir string) (map[string]crawl.VerifyLine, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files, err := fs.Glob(root.FS(), "*.json")
	if err != nil {
		return nil, err
	}
	receipts := map[string]crawl.VerifyLine{}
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
			receipts[boardKey(line.Board)] = line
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
		receipts[boardKey(line.Board)] = line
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

func typeTotalMatches(line crawl.VerifyLine) bool {
	total := 0
	for _, n := range line.JobTypes {
		total += n
	}
	return total == line.Tech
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
