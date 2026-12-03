package seed

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "boards.csv")
	in := []Board{{
		Company: "Razorpay", Domain: "razorpay.com", Platform: "greenhouse",
		Token: "razorpaysoftwareprivatelimited", IndiaBased: true, HowFound: "verified", InactiveReason: "http_404",
	}}
	if err := Write(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Token != in[0].Token || !out[0].IndiaBased || out[0].InactiveReason != in[0].InactiveReason {
		t.Fatalf("%+v", out)
	}
	bad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(bad, []byte("company,domain,platform,token,tenant,site,wd,india_based,how_found\nX,x.test,greenhouse,../evil,,,,false,x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil {
		t.Fatal("expected invalid token")
	}
}

func TestRepositoryCoverageSeeds(t *testing.T) {
	for _, name := range []string{"seed_boards.csv", "seed_candidates.csv", "seed_discovered_02a.csv"} {
		rows, err := Load(filepath.Join("..", "..", "..", "data", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(rows) == 0 {
			t.Fatalf("%s empty", name)
		}
		seen := map[string]bool{}
		for _, b := range rows {
			key := b.Platform + "|" + b.Token + "|" + b.Tenant + "|" + b.Site
			if seen[key] {
				t.Errorf("%s duplicate board %s", name, key)
			}
			seen[key] = true
			if b.HowFound == "" {
				t.Errorf("%s missing provenance for %s", name, key)
			}
		}
	}
}
