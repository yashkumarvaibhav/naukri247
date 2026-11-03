package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmptyResultsDoNotMeetModelBar(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "empty.jsonl")
	if err := os.WriteFile(out, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code := classifyScore([]string{
		"--csv", "../../internal/filter/testdata/labeled_titles.csv",
		"--results", out,
	})
	if code == 0 {
		t.Fatal("empty model answers met the bar")
	}
}
