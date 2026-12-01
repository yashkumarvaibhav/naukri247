package platform

import (
	"encoding/csv"
	"os"
	"strconv"
	"testing"
)

// The saved Common Crawl rows were normalized offline into this file.
// A later verification pass reads it one board at a time and can resume
// from a checkpoint. This test does not fetch anything.
func TestPreparedCandidateInventory(t *testing.T) {
	f, err := os.Open("../../data/02c-1-lite/candidates.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("empty inventory")
	}
	wantHeader := []string{"platform", "token", "site", "url_rows", "portal_observed"}
	for i, h := range wantHeader {
		if rows[0][i] != h {
			t.Fatalf("header %v", rows[0])
		}
	}
	seen := map[string]bool{}
	keka, zoho := 0, 0
	for _, rec := range rows[1:] {
		if len(rec) != 5 {
			t.Fatalf("row %v", rec)
		}
		platform, token, site, rowsN, observed := rec[0], rec[1], rec[2], rec[3], rec[4]
		if platform != Keka && platform != ZohoRecruit {
			t.Fatalf("platform %q", platform)
		}
		n, err := strconv.Atoi(rowsN)
		if err != nil || n < 1 {
			t.Fatalf("url_rows %q", rowsN)
		}
		b := Board{Token: token, Site: site}
		if !b.Valid(platform) {
			t.Fatalf("invalid candidate %+v", b)
		}
		key := platform + "\x00" + token + "\x00" + site
		if seen[key] {
			t.Fatalf("duplicate %s %s %s", platform, token, site)
		}
		seen[key] = true
		if site == "Carri" {
			t.Fatalf("invented portal %v", rec)
		}
		switch platform {
		case Keka:
			keka++
			if site != "" || observed != "false" {
				t.Fatalf("keka row %v", rec)
			}
		case ZohoRecruit:
			zoho++
			want := "false"
			if site != "" {
				want = "true"
			}
			if observed != want {
				t.Fatalf("portal flag %v", rec)
			}
			if token == "alsorecrutement.zohorecruit.com" && (site != "" || observed != "false" || rowsN != "3") {
				t.Fatalf("alsorecrutement %v", rec)
			}
		}
	}
	if keka != 299 || zoho != 410 {
		t.Fatalf("keka=%d zoho=%d", keka, zoho)
	}
}
