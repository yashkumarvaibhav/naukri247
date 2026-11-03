package main

import (
	"os"
	"path/filepath"
	"testing"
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
