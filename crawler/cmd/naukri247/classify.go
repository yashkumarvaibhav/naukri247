package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func runClassify(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "version":
		model, err := selectedModel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
			return 1
		}
		fmt.Println(model)
		return 0
	case "prompts":
		return classifyPrompts(args[1:])
	case "score":
		return classifyScore(args[1:])
	case "export":
		return classifyExport(args[1:])
	case "apply":
		return classifyApply(args[1:])
	case "backfill":
		return classifyBackfill()
	case "status":
		return classifyStatus()
	case "record":
		return classifyRecord(args[1:])
	case "prune":
		return classifyPrune()
	default:
		usage()
		return 2
	}
}

func selectedModel() (string, error) {
	return filter.ApprovedModelVersion(os.Getenv("CLASSIFY_MODEL"))
}

func classifyPrompts(args []string) int {
	fs := flag.NewFlagSet("classify prompts", flag.ContinueOnError)
	csvPath := fs.String("csv", "", "labelled benchmark csv")
	outPath := fs.String("out", "", "jsonl of prompts")
	runFlag := fs.String("run-id", "", "run identity stored on every prompt")
	if err := fs.Parse(args); err != nil || *csvPath == "" || *outPath == "" {
		return 2
	}
	model, err := selectedModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
		return 1
	}
	body, err := os.ReadFile(*csvPath) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read benchmark")
		return 1
	}
	rows, err := loadBench(*csvPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read benchmark")
		return 1
	}
	runID := strings.TrimSpace(*runFlag)
	if runID == "" {
		runID = filter.RunID(model, body)
	}
	dataset := filter.DatasetSHA(body)
	f, err := os.Create(*outPath) // #nosec G304 -- path is the command's output flag.
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot write prompts")
		return 1
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	n := 0
	for _, row := range rows {
		rules := filter.Classify(row.Title, row.Department, row.Requirements)
		if filter.Route(rules) == filter.RouteClearDrop {
			continue
		}
		req, resp := filter.SectionText(row.Requirements)
		system, user := filter.BuildPrompt(row.Title, row.Department, req, resp)
		key := fmt.Sprintf("%x", filter.InferenceKey(row.Title, row.Department, row.Requirements, model))
		line := map[string]any{
			"id":               row.Index,
			"inference_key":    key,
			"description_hash": key,
			"model_version":    model,
			"run_id":           runID,
			"dataset_sha256":   dataset,
			"purpose":          filter.Route(rules),
			"system":           system,
			"user":             user,
		}
		b, err := json.Marshal(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot write prompts")
			return 1
		}
		if _, err := w.Write(append(b, '\n')); err != nil {
			fmt.Fprintln(os.Stderr, "cannot write prompts")
			return 1
		}
		n++
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot write prompts")
		return 1
	}
	fmt.Printf("prompts=%d model=%s run_id=%s\n", n, model, runID)
	return 0
}

func classifyScore(args []string) int {
	fs := flag.NewFlagSet("classify score", flag.ContinueOnError)
	csvPath := fs.String("csv", "", "labelled benchmark csv")
	promptsPath := fs.String("prompts", "", "jsonl of prompts for this run")
	results := fs.String("results", "", "jsonl of model answers")
	if err := fs.Parse(args); err != nil || *csvPath == "" || *results == "" || *promptsPath == "" {
		fmt.Fprintln(os.Stderr, "classify score needs --csv, --prompts and --results")
		return 2
	}
	model, err := selectedModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
		return 1
	}
	body, err := os.ReadFile(*csvPath) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read benchmark")
		return 1
	}
	rows, err := loadBench(*csvPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read benchmark")
		return 1
	}
	prompts, err := loadPromptRefs(*promptsPath)
	if err != nil || filter.ValidatePromptSet(rows, model, filter.DatasetSHA(body), prompts) != nil {
		fmt.Fprintln(os.Stderr, "prompt file does not match this csv")
		return 1
	}
	lines, err := loadCompletions(*results)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read model answers")
		return 1
	}
	got := filter.ScoreCandidate(rows, prompts, lines)
	var clear int
	for _, row := range rows {
		if filter.Route(filter.Classify(row.Title, row.Department, row.Requirements)) == filter.RouteClearDrop {
			clear++
		}
	}
	fmt.Println(got.Model.String())
	fmt.Printf("model_rows=%d fallback_rows=%d clear_drops=%d coverage=%d/%d rejected=%d\n",
		got.Covered, got.Needed-got.Covered, clear, got.Covered, got.Needed, got.Rejected)
	fmt.Println("fallback " + got.Fallback.String())
	if !got.ModelPass() {
		fmt.Println("below bar")
		return 1
	}
	fmt.Println("meets bar")
	return 0
}

func classifyExport(args []string) int {
	fs := flag.NewFlagSet("classify export", flag.ContinueOnError)
	outPath := fs.String("out", "", "jsonl of pending prompts")
	limit := fs.Int("limit", 5000, "max distinct descriptions")
	if err := fs.Parse(args); err != nil || *outPath == "" {
		return 2
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	model, err := selectedModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
		return 1
	}
	rows, err := st.ExportClassify(context.Background(), model, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify export failed")
		return 1
	}
	f, err := os.Create(*outPath) // #nosec G304 -- path is the command's output flag.
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot write prompts")
		return 1
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, row := range rows {
		b, err := json.Marshal(map[string]string{
			"inference_key":    row.DescriptionHash,
			"description_hash": row.DescriptionHash,
			"model_version":    model,
			"purpose":          row.Purpose,
			"system":           row.System,
			"user":             row.User,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot write prompts")
			return 1
		}
		if _, err := w.Write(append(b, '\n')); err != nil {
			fmt.Fprintln(os.Stderr, "cannot write prompts")
			return 1
		}
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot write prompts")
		return 1
	}
	fmt.Printf("export=%d model=%s\n", len(rows), model)
	return 0
}

func classifyApply(args []string) int {
	fs := flag.NewFlagSet("classify apply", flag.ContinueOnError)
	inPath := fs.String("in", "", "jsonl of model answers")
	if err := fs.Parse(args); err != nil || *inPath == "" {
		return 2
	}
	answers, err := loadRawAnswers(*inPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read model answers")
		return 1
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	model, err := selectedModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
		return 1
	}
	stats, err := st.ApplyClassify(context.Background(), model, answers)
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify apply failed")
		return 1
	}
	fmt.Printf("cached=%d invalid=%d fallback=%d kept=%d dropped=%d relabeled=%d stale=%d\n",
		stats.Cached, stats.Invalid, stats.Fallback, stats.Kept, stats.Dropped, stats.Relabeled, stats.Stale)
	return 0
}

func classifyBackfill() int {
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "migrate failed")
		return 1
	}
	model, err := selectedModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify model is not an approved snapshot")
		return 1
	}
	stats, err := st.BackfillClassify(ctx, model)
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify backfill failed")
		return 1
	}
	fmt.Printf("jobs=%d queued=%d cached=%d skipped=%d\n", stats.Jobs, stats.Queued, stats.Cached, stats.Skipped)
	return 0
}

func classifyPrune() int {
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	n, err := st.PruneClassifyQueue(context.Background(), store.TerminalQueueRetention)
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify prune failed")
		return 1
	}
	fmt.Printf("pruned=%d retention_hours=%d\n", n, int(store.TerminalQueueRetention.Hours()))
	return 0
}

func classifyStatus() int {
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	counts, err := st.ClassifyStatus(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "classify status failed")
		return 1
	}
	fmt.Print(counts.Format())
	return 0
}

func classifyRecord(args []string) int {
	fs := flag.NewFlagSet("classify record", flag.ContinueOnError)
	path := fs.String("summary", "", "burst summary json")
	if err := fs.Parse(args); err != nil || *path == "" {
		return 2
	}
	b, err := os.ReadFile(*path) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot read summary")
		return 1
	}
	var raw struct {
		StartedAt      string  `json:"started_at"`
		FinishedAt     string  `json:"finished_at"`
		ModelVersion   string  `json:"model_version"`
		Skipped        bool    `json:"skipped"`
		SkipReason     string  `json:"skip_reason"`
		Items          int     `json:"items"`
		GPUSeconds     float64 `json:"gpu_seconds"`
		ItemsPerMinute float64 `json:"items_per_minute"`
		HostCPUPct     float64 `json:"host_cpu_pct"`
		HostRSSKB      int     `json:"host_rss_kb"`
		Notes          string  `json:"notes"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		fmt.Fprintln(os.Stderr, "cannot read summary")
		return 1
	}
	_, st, err := openDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	defer st.Close()
	rec := store.BurstRecord{
		ModelVersion: raw.ModelVersion, Skipped: raw.Skipped, SkipReason: raw.SkipReason,
		Items: raw.Items, GPUSeconds: raw.GPUSeconds, ItemsPerMinute: raw.ItemsPerMinute,
		HostCPUPct: raw.HostCPUPct, HostRSSKB: raw.HostRSSKB, Notes: raw.Notes,
	}
	if t, err := time.Parse(time.RFC3339, raw.StartedAt); err == nil {
		rec.Started = t
	}
	if t, err := time.Parse(time.RFC3339, raw.FinishedAt); err == nil {
		rec.Finished = t
	}
	if err := st.RecordBurst(context.Background(), rec); err != nil {
		fmt.Fprintln(os.Stderr, "classify record failed")
		return 1
	}
	fmt.Printf("recorded items=%d gpu_seconds=%.1f skipped=%v\n", rec.Items, rec.GPUSeconds, rec.Skipped)
	return 0
}

func loadBench(path string) ([]filter.BenchRow, error) {
	f, err := os.Open(path) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("empty")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	var out []filter.BenchRow
	n := 0
	for _, row := range rows[1:] {
		if len(row) == 0 || strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		out = append(out, filter.BenchRow{
			Index:        n,
			Title:        benchField(row, col, "title"),
			Department:   benchField(row, col, "department"),
			Requirements: benchField(row, col, "requirements"),
			WantKeep:     benchTruth(benchField(row, col, "keep")),
			WantDomains:  benchSplit(benchField(row, col, "domains")),
			WantSubs:     benchSplit(benchField(row, col, "subdomains")),
		})
		n++
	}
	return out, nil
}

func benchField(row []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func benchTruth(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes" || s == "keep"
}

func benchSplit(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '|' || r == ';' }) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func loadPromptRefs(path string) (map[int]filter.PromptRef, error) {
	f, err := os.Open(path) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[int]filter.PromptRef{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var row struct {
			ID           int    `json:"id"`
			InferenceKey string `json:"inference_key"`
			ModelVersion string `json:"model_version"`
			RunID        string `json:"run_id"`
			DatasetSHA   string `json:"dataset_sha256"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, err
		}
		if _, dup := out[row.ID]; dup {
			return nil, fmt.Errorf("duplicate prompt row")
		}
		if row.InferenceKey == "" || row.ModelVersion == "" || row.RunID == "" || row.DatasetSHA == "" {
			return nil, fmt.Errorf("prompt identity")
		}
		out[row.ID] = filter.PromptRef{
			Index: row.ID, InferenceKey: row.InferenceKey, ModelVersion: row.ModelVersion,
			RunID: row.RunID, DatasetSHA: row.DatasetSHA,
		}
	}
	return out, sc.Err()
}

func loadCompletions(path string) ([]filter.Completion, error) {
	f, err := os.Open(path) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []filter.Completion
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var row struct {
			ID           int    `json:"id"`
			Text         string `json:"text"`
			InferenceKey string `json:"inference_key"`
			ModelVersion string `json:"model_version"`
			RunID        string `json:"run_id"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, err
		}
		ans, err := filter.ParseAnswer(row.Text)
		out = append(out, filter.Completion{
			Index: row.ID, Answer: ans, Parsed: err == nil,
			InferenceKey: row.InferenceKey, ModelVersion: row.ModelVersion, RunID: row.RunID,
		})
	}
	return out, sc.Err()
}

func loadRawAnswers(path string) ([]store.RawAnswer, error) {
	f, err := os.Open(path) // #nosec G304 -- path is the command's input flag.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []store.RawAnswer
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var row struct {
			Key          string `json:"inference_key"`
			Hash         string `json:"description_hash"`
			Text         string `json:"text"`
			ModelVersion string `json:"model_version"`
			RunID        string `json:"run_id"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, err
		}
		if row.Key == "" {
			row.Key = row.Hash
		}
		if row.Key == "" {
			continue
		}
		out = append(out, store.RawAnswer{
			DescriptionHash: row.Key, Text: row.Text, ModelVersion: row.ModelVersion, RunID: row.RunID,
		})
	}
	return out, sc.Err()
}
