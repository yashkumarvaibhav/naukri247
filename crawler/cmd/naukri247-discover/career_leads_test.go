package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestCareerLeadsReusesArchiveAndSeedIdentities(t *testing.T) {
	dir := t.TempDir()
	seedPath := filepath.Join(dir, "seeds.csv")
	if err := seed.Write(seedPath, []seed.Board{
		{Company: "Existing Employer", Domain: "known.example.com", Platform: "jsonld", Token: "https://known.freshteam.com/jobs"},
		{Company: "Acme Technologies", Domain: "acmetech.example.com", Platform: "greenhouse", Token: "acmetech"},
	}); err != nil {
		t.Fatal(err)
	}
	archives := map[string]string{
		"CC-MAIN-2026-43.darwinbox-in.cdx": `{"url":"http://sample.darwinbox.in/ms/candidate/careers?tracking=discard","status":"200"}`,
		"CC-MAIN-2026-47.darwinbox-com.cdx": `{"url":"https://sample.darwinbox.com/ms/candidatev2/main/careers/jobDetails/a123456","status":"200"}
{"url":"https://other.darwinbox.com/user/login","status":"200"}`,
		"CC-MAIN-2026-47.freshteam.cdx": `{"url":"https://known.freshteam.com/jobs"}
{"url":"https://acmetech.freshteam.com/jobs"}
{"url":"https://bad.freshteam.com/jobs","status":"404"}`,
	}
	for name, data := range archives {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	output := filepath.Join(dir, "out.csv")
	if err := careerLeads(seedPath, dir, output); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	wants := [][]string{
		{"darwinbox/other", "https://other.darwinbox.com", "CC-MAIN-2026-47", "", "", "origin_only", ""},
		{"darwinbox/sample", "https://sample.darwinbox.com https://sample.darwinbox.in", "CC-MAIN-2026-43 CC-MAIN-2026-47", "https://sample.darwinbox.in/ms/candidate/careers", "https://sample.darwinbox.com", "career_capture", ""},
		{"freshteam/acmetech", "https://acmetech.freshteam.com", "CC-MAIN-2026-47", "https://acmetech.freshteam.com/jobs", "", "possible_duplicate_company", "Acme Technologies"},
		{"freshteam/known", "https://known.freshteam.com", "CC-MAIN-2026-47", "https://known.freshteam.com/jobs", "", "duplicate_board", "Existing Employer"},
	}
	for i, want := range wants {
		if !slices.Equal(rows[i+1], want) {
			t.Errorf("row %d = %q, want %q", i+1, rows[i+1], want)
		}
	}
}
