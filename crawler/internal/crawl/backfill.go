package crawl

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// ReportConfirmations recovers the latest complete pass for each board from
// scheduled run reports. A legacy report needs the seed CSV used for that run.
func ReportConfirmations(dir, legacySeeds, legacyLogs string, zone *time.Location, now time.Time, notes io.Writer) (map[seed.ReportBoard]time.Time, error) {
	files, err := filepath.Glob(filepath.Join(dir, "report-*.json"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no scheduled reports found")
	}
	latest := make(map[seed.ReportBoard]time.Time)
	for _, file := range files {
		stamp := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(file), "report-"), ".json")
		started, err := time.ParseInLocation("20060102-1504", stamp, zone)
		if err != nil || started.Before(time.Unix(0, 0)) || started.After(now) {
			return nil, fmt.Errorf("invalid report timestamp in %s", filepath.Base(file))
		}
		data, err := os.ReadFile(file) // #nosec G304 G703 -- explicit operator report directory.
		if err != nil {
			return nil, fmt.Errorf("cannot read %s", filepath.Base(file))
		}
		var summary Summary
		if err := json.Unmarshal(data, &summary); err != nil {
			return nil, fmt.Errorf("invalid JSON in %s", filepath.Base(file))
		}
		path := ""
		if legacySeeds != "" {
			path = filepath.Join(legacySeeds, "seed-"+stamp+".csv")
		}
		if len(summary.Failures) == 0 && summary.BoardsFailed > 0 && legacyLogs != "" && path != "" {
			logPath := filepath.Join(legacyLogs, "crawl-"+stamp+".log")
			failures, err := legacyReportFailures(summary, path, logPath)
			if err != nil {
				fmt.Fprintf(notes, "%s skipped: %s\n", filepath.Base(file), err)
				continue
			}
			summary.Failures = failures
		}
		active, err := reportBoards(summary, path)
		if err != nil {
			fmt.Fprintf(notes, "%s skipped: %s\n", filepath.Base(file), err)
			continue
		}
		for _, board := range active {
			if started.After(latest[board]) {
				latest[board] = started.UTC()
			}
		}
	}
	return latest, nil
}

func reportBoards(summary Summary, seedPath string) ([]seed.ReportBoard, error) {
	reported := summary.BoardsOK + summary.BoardsNotModified + summary.BoardsFailed
	if reported <= 0 || summary.BoardsOK < summary.BoardsTruncated ||
		summary.BoardsNotModified < 0 || len(summary.Failures) != summary.BoardsFailed ||
		len(summary.Truncated) != summary.BoardsTruncated {
		return nil, fmt.Errorf("incomplete board outcomes")
	}
	var active []seed.ReportBoard
	if len(summary.BoardEffort) > 0 {
		for _, row := range summary.BoardEffort {
			active = append(active, seed.ReportBoard{Platform: row.Platform, Key: row.Board})
		}
	} else {
		if seedPath == "" {
			return nil, fmt.Errorf("historical seed CSV required")
		}
		boards, err := seed.Load(seedPath)
		if err != nil {
			return nil, fmt.Errorf("cannot read historical seed CSV")
		}
		for _, b := range selectBoards(boards, "", "", 0) {
			active = append(active, b.ReportBoard())
		}
	}
	if len(active) != reported {
		return nil, fmt.Errorf("board roster has %d rows; outcomes cover %d", len(active), reported)
	}

	blocked := map[seed.ReportBoard]bool{}
	seen := map[seed.ReportBoard]bool{}
	for _, row := range active {
		if row.Platform == "" || row.Key == "" || seen[row] {
			return nil, fmt.Errorf("missing or duplicate board identity")
		}
		seen[row] = true
	}
	block := func(platform, key string) bool {
		found := false
		for _, row := range active {
			if platform != "" && platform != row.Platform {
				continue
			}
			// Older Workday and Zoho reports can name the tenant/account
			// without its site. Exclude every matching site if ambiguous.
			if row.Key == key || strings.HasPrefix(row.Key, key+"/") {
				blocked[row] = true
				found = true
			}
		}
		return found
	}
	for _, row := range summary.Failures {
		if row.Board == "" || !block(row.Platform, row.Board) {
			return nil, fmt.Errorf("failure has no board in the roster")
		}
	}
	for _, label := range summary.Truncated {
		platform, key, ok := strings.Cut(label, "/")
		if !ok || key == "" || !block(platform, key) {
			return nil, fmt.Errorf("truncation has no board in the roster")
		}
	}

	var complete []seed.ReportBoard
	for _, row := range active {
		if !blocked[row] {
			complete = append(complete, row)
		}
	}
	want := summary.BoardsOK + summary.BoardsNotModified - summary.BoardsTruncated
	if len(complete) > want {
		return nil, fmt.Errorf("board exclusions do not cover all unsuccessful outcomes")
	}
	return complete, nil
}

// Some early reports counted failures without naming the boards. Their matching
// scheduler log records one final status line per selected board. Confirm its
// roster and status tallies before using those lines to fill the missing list.
func legacyReportFailures(summary Summary, seedPath, logPath string) ([]BoardFailure, error) {
	boards, err := seed.Load(seedPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read historical seed CSV")
	}
	roster := make(map[string]int)
	for _, board := range selectBoards(boards, "", "", 0) {
		roster[boardLabel(board)]++
	}
	file, err := os.Open(logPath) // #nosec G304 G703 -- explicit operator legacy logs directory.
	if err != nil {
		return nil, fmt.Errorf("cannot read historical crawl log")
	}
	defer file.Close()
	var ok, notModified, truncated int
	var failures []BoardFailure
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		label, detail, found := strings.Cut(scan.Text(), " status=")
		remaining, known := roster[label]
		if !found || !known {
			continue
		}
		if remaining == 0 {
			return nil, fmt.Errorf("historical crawl log repeats a board outcome")
		}
		roster[label]--
		status, _, _ := strings.Cut(detail, " ")
		switch status {
		case "ok":
			ok++
			if strings.HasSuffix(detail, " truncated=1") {
				truncated++
			}
		case "304":
			notModified++
		default:
			platform, key, _ := strings.Cut(label, "/")
			failures = append(failures, BoardFailure{Platform: platform, Board: key, Reason: status})
		}
	}
	if err := scan.Err(); err != nil {
		return nil, fmt.Errorf("cannot scan historical crawl log")
	}
	for _, remaining := range roster {
		if remaining != 0 {
			return nil, fmt.Errorf("historical crawl log is missing board outcomes")
		}
	}
	if ok != summary.BoardsOK || notModified != summary.BoardsNotModified ||
		truncated != summary.BoardsTruncated || len(failures) != summary.BoardsFailed {
		return nil, fmt.Errorf("historical crawl log counts disagree with the report")
	}
	return failures, nil
}
