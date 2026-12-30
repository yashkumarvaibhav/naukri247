package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSavedInputOnly(t *testing.T) {
	var out bytes.Buffer
	args := []string{"-site", "page", "-token", "https://jobs.example/careers"}
	body := `<article><h3>Map Developer</h3><p>Location: Pune</p><a href="/role">Details</a></article>`
	if err := run(args, strings.NewReader(body), &out); err != nil {
		t.Fatal(err)
	}
	var row struct{ Title, Candidate, Reason string }
	if err := json.Unmarshal(out.Bytes(), &row); err != nil || row.Title != "Map Developer" ||
		row.Candidate != "https://jobs.example/role" || row.Reason != "needs_detail" {
		t.Fatal(out.String(), err)
	}
	out.Reset()
	if err := run(args, strings.NewReader("Loading"), &out); err == nil || out.Len() != 0 {
		t.Fatal(err, out.String())
	}
}
