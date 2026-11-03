package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func TestEmptyResultsDoNotMeetModelBar(t *testing.T) {
	csvPath := "../../internal/filter/testdata/labeled_titles.csv"
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.jsonl")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if classifyScore([]string{"--csv", csvPath, "--results", empty}) == 0 {
		t.Fatal("a score without the prompt manifest met the bar")
	}
	prompts := filepath.Join(dir, "prompts.jsonl")
	if classifyPrompts([]string{"--csv", csvPath, "--out", prompts, "--run-id", "run-1"}) != 0 {
		t.Fatal("prompts")
	}
	if classifyScore([]string{"--csv", csvPath, "--prompts", prompts, "--results", empty}) == 0 {
		t.Fatal("empty model answers met the bar")
	}
}

func TestScoreBindsToTheCurrentCSV(t *testing.T) {
	dir := t.TempDir()
	runID := "custom-run-7"
	base := buildScore(t, dir, "current", runID, benchRows(), benchAnswers())
	body, err := os.ReadFile(base.csv)
	if err != nil {
		t.Fatal(err)
	}
	promptText, err := os.ReadFile(base.prompts)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(promptText), runID) || !strings.Contains(string(promptText), filter.DatasetSHA(body)) {
		t.Fatal("prompts dropped the custom run id or the dataset hash")
	}
	code, out := captureStdout(t, func() int {
		return classifyScore([]string{"--csv", base.csv, "--prompts", base.prompts, "--results", base.results})
	})
	if code != 0 || !strings.Contains(out, "meets bar") || strings.Contains(out, "below bar") || !strings.Contains(out, "coverage=2/2") {
		t.Fatalf("valid current input code=%d out=%s", code, out)
	}

	partial := filepath.Join(dir, "partial.jsonl")
	writeResults(t, base.prompts, partial, map[int]string{1: benchAnswers()[1]}, "")
	code, out = captureStdout(t, func() int {
		return classifyScore([]string{"--csv", base.csv, "--prompts", base.prompts, "--results", partial})
	})
	if code == 0 || !strings.Contains(out, "below bar") || !strings.Contains(out, "coverage=1/2") || !strings.Contains(out, "fallback ") {
		t.Fatalf("partial answers code=%d out=%s", code, out)
	}
	wrong := filepath.Join(dir, "wrong-run.jsonl")
	writeResults(t, base.prompts, wrong, benchAnswers(), "other-run")
	code, out = captureStdout(t, func() int {
		return classifyScore([]string{"--csv", base.csv, "--prompts", base.prompts, "--results", wrong})
	})
	if code == 0 || !strings.Contains(out, "below bar") || !strings.Contains(out, "coverage=0/2") {
		t.Fatalf("wrong run code=%d out=%s", code, out)
	}

	edited := append([][]string{}, benchRows()...)
	edited[1] = append([]string{}, edited[1]...)
	edited[1][4] = "Build Kotlin services and own the API."
	rejectRebound(t, dir, "edited", base, edited, true)
	swapped := [][]string{benchPair()[1], benchPair()[0]}
	pair := buildScore(t, dir, "pair", runID, benchPair(), map[int]string{
		0: benchAnswers()[1],
		1: `{"keep":true,"domains":["software_it"],"subdomains":["qa_test"],"confidence":0.9,"reason":"Tests."}`,
	})
	rejectRebound(t, dir, "reordered", pair, swapped, true)
	substituted := [][]string{
		{"Acme", "greenhouse", "Treasury Analyst", "", "Reconcile the daily cash position.", "false", "", ""},
		{"Acme", "greenhouse", "Data Analyst", "Finance", "Prepare monthly reports.", "true", "software_it", "data_analytics"},
		{"Acme", "greenhouse", "Recruiter", "People", "Hire engineers.", "false", "", ""},
	}
	rejectRebound(t, dir, "substituted", base, substituted, false)

	dup := filepath.Join(dir, "dup.jsonl")
	copyFirstTwice(t, base.prompts, dup)
	rejectScore(t, base.csv, dup, base.results)
	missing := filepath.Join(dir, "missing.jsonl")
	dropLast(t, base.prompts, missing)
	rejectScore(t, base.csv, missing, base.results)
	extra := filepath.Join(dir, "extra.jsonl")
	appendExtra(t, base.prompts, extra)
	rejectScore(t, base.csv, extra, base.results)
}

func benchRows() [][]string {
	return [][]string{
		{"Acme", "greenhouse", "Pharmacy Intern", "Pharmacy", "Dispense medication.", "false", "", ""},
		{"Acme", "greenhouse", "Software Engineer", "Engineering", "Build services.", "true", "software_it", "backend"},
		{"Acme", "greenhouse", "Associate", "", "Map the procurement process.", "true", "software_it", "it_systems"},
	}
}

func benchPair() [][]string {
	return [][]string{
		{"Acme", "greenhouse", "Software Engineer", "Engineering", "Build services.", "true", "software_it", "backend"},
		{"Acme", "greenhouse", "QA Engineer", "Engineering", "Write automated tests for the billing service.", "true", "software_it", "qa_test"},
	}
}

func benchAnswers() map[int]string {
	return map[int]string{
		1: `{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.9,"reason":"Services."}`,
		2: `{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.9,"reason":"ERP."}`,
	}
}

type scorePaths struct {
	csv, prompts, results string
}

func buildScore(t *testing.T, dir, name, runID string, rows [][]string, answers map[int]string) scorePaths {
	t.Helper()
	csvPath := filepath.Join(dir, name+".csv")
	writeBench(t, csvPath, rows)
	prompts := filepath.Join(dir, name+".prompts.jsonl")
	if classifyPrompts([]string{"--csv", csvPath, "--out", prompts, "--run-id", runID}) != 0 {
		t.Fatal("prompts")
	}
	results := filepath.Join(dir, name+".results.jsonl")
	writeResults(t, prompts, results, answers, "")
	return scorePaths{csvPath, prompts, results}
}

func rejectRebound(t *testing.T, dir, name string, old scorePaths, rows [][]string, spoof bool) {
	t.Helper()
	csvPath := filepath.Join(dir, name+".csv")
	writeBench(t, csvPath, rows)
	prompts := filepath.Join(dir, name+".prompts.jsonl")
	body, err := os.ReadFile(old.prompts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(prompts, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if spoof {
		csvBody, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatal(err)
		}
		rewriteDataset(t, prompts, filter.DatasetSHA(csvBody))
	}
	rejectScore(t, csvPath, prompts, old.results)
}

func rejectScore(t *testing.T, csvPath, prompts, results string) {
	t.Helper()
	code, out := captureStdout(t, func() int {
		return classifyScore([]string{"--csv", csvPath, "--prompts", prompts, "--results", results})
	})
	if code == 0 || strings.Contains(out, "meets bar") {
		t.Fatalf("accepted %s code=%d out=%s", csvPath, code, out)
	}
}

func writeBench(t *testing.T, path string, rows [][]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"company", "platform", "title", "department", "requirements", "keep", "domains", "subdomains"}); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			t.Fatal(err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
}

func writeResults(t *testing.T, prompts, results string, answers map[int]string, runID string) {
	t.Helper()
	lines := readLines(t, prompts)
	var out []byte
	for _, line := range lines {
		var row struct {
			ID    int    `json:"id"`
			Key   string `json:"inference_key"`
			Model string `json:"model_version"`
			Run   string `json:"run_id"`
		}
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		text, ok := answers[row.ID]
		if !ok {
			continue
		}
		if runID != "" {
			row.Run = runID
		}
		rec, err := json.Marshal(map[string]any{
			"id": row.ID, "inference_key": row.Key, "model_version": row.Model, "run_id": row.Run, "text": text,
		})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, rec...)
		out = append(out, '\n')
	}
	if err := os.WriteFile(results, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func rewriteDataset(t *testing.T, path, dataset string) {
	t.Helper()
	lines := readLines(t, path)
	var out []byte
	for _, line := range lines {
		var row map[string]any
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		row["dataset_sha256"] = dataset
		rec, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, rec...)
		out = append(out, '\n')
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func copyFirstTwice(t *testing.T, src, dst string) {
	t.Helper()
	lines := readLines(t, src)
	body := bytes.Join(append(lines, lines[0]), []byte("\n"))
	body = append(body, '\n')
	if err := os.WriteFile(dst, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

func dropLast(t *testing.T, src, dst string) {
	t.Helper()
	lines := readLines(t, src)
	if len(lines) < 2 {
		t.Fatal("need two prompt rows")
	}
	body := append(bytes.Join(lines[:len(lines)-1], []byte("\n")), '\n')
	if err := os.WriteFile(dst, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendExtra(t *testing.T, src, dst string) {
	t.Helper()
	lines := readLines(t, src)
	var row map[string]any
	if err := json.Unmarshal(lines[0], &row); err != nil {
		t.Fatal(err)
	}
	row["id"] = 99
	row["inference_key"] = strings.Repeat("ab", 32)
	extra, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	body := append(bytes.Join(lines, []byte("\n")), '\n')
	body = append(body, extra...)
	body = append(body, '\n')
	if err := os.WriteFile(dst, body, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readLines(t *testing.T, path string) [][]byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines [][]byte
	for _, line := range bytes.Split(body, []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		t.Fatal("empty prompt file")
	}
	return lines
}

func captureStdout(t *testing.T, fn func() int) (int, string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	code := fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	return code, buf.String()
}
