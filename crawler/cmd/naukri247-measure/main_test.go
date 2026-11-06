package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestMeasurementRefusesUnapprovedDatabaseAndInsecureTLS(t *testing.T) {
	t.Setenv("NAUKRI247_ENV_FILE", "")
	for _, tc := range []struct{ dsn, want string }{
		{"postgres://test@localhost/test?sslmode=disable", "expected approved"},
		{"postgres://test@naukri247-db2.attacker.test/test?sslmode=require", "expected approved"},
		{"postgres://test@naukri247-db2.postgres.database.azure.com/test?sslmode=disable", "sslmode=require"},
	} {
		t.Setenv("DATABASE_URL", tc.dsn)
		if err := run("", "missing-seed.csv"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected early refusal %s; got %v", tc.want, err)
		}
	}
}
func TestMeasurementRejectsMissingBaselineIDsBeforeConnecting(t *testing.T) {
	t.Setenv("NAUKRI247_ENV_FILE", "")
	t.Setenv("DATABASE_URL", "postgres://test@naukri247-db2.postgres.database.azure.com/test?sslmode=require")
	dir := t.TempDir()
	seedPath := filepath.Join(dir, "new.csv")
	if err := seed.Write(seedPath, []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workable", Token: "acme", HowFound: "fixture"}}); err != nil {
		t.Fatal(err)
	}
	baseline := filepath.Join(dir, "baseline.json")
	if err := os.WriteFile(baseline, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(baseline, seedPath); err == nil || !strings.Contains(err.Error(), "missing job_ids") {
		t.Fatalf("invalid baseline accepted: %v", err)
	}
}
