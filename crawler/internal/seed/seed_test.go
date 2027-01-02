package seed

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestVerifiedKekaAndZohoSeedsMatchCheckpoint(t *testing.T) {
	checkpoint, err := os.Open("../../data/02c-1-lite/2026-12-02-verified.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer checkpoint.Close()
	type receipt struct {
		Platform, Token, Domain, Site, Status string
		FinishedAt                            string `json:"finished_at"`
		India, Tech                           int
		Truncated                             bool
	}
	scanner := bufio.NewScanner(checkpoint)
	expected := map[string]receipt{}
	count, okRows := 0, 0
	for scanner.Scan() {
		var r receipt
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		count++
		if r.Status != "ok" {
			continue
		}
		okRows++
		if r.India == 0 || r.Tech != 1 || r.Truncated || !strings.HasPrefix(r.FinishedAt, "2026-12-02T") {
			t.Fatalf("invalid verification receipt for %s", r.Domain)
		}
		// Intelehealth was verified at both case spellings on one host.
		if _, found := expected[r.Domain]; !found || r.Site == "Careers" {
			expected[r.Domain] = r
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 709 || okRows != 198 || len(expected) != 197 {
		t.Fatalf("checkpoint rows=%d ok=%d unique=%d", count, okRows, len(expected))
	}
	boards, err := Load("../../../data/seed_boards.csv")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	tokens := map[string]bool{}
	for _, b := range boards {
		if b.Platform != "keka" && b.Platform != "zohorecruit" {
			continue
		}
		r, found := expected[b.Domain]
		// Check the historical promotion cohort against its immutable receipts.
		// Later enrollment waves carry their own verification provenance.
		if !found && b.HowFound != "verified 2026-12-02" {
			continue
		}
		token := b.Platform + "/" + b.Token
		if tokens[token] || !found || b.Platform != r.Platform || b.Token != r.Token || b.Site != r.Site ||
			b.InactiveReason != "" || b.IndiaBased || b.HowFound != "verified 2026-12-02" {
			t.Fatalf("unverified, duplicate or inconsistent seed %+v", b)
		}
		delete(expected, b.Domain)
		tokens[token] = true
		got[b.Platform]++
	}
	if len(expected) != 0 || got["keka"] != 181 || got["zohorecruit"] != 16 {
		t.Fatalf("seed counts=%v missing=%d", got, len(expected))
	}
}

func TestRecruiteeSeedIdentity(t *testing.T) {
	ok := Board{Company: "Acme Labs", Domain: "acme.example", Platform: platform.Recruitee, Token: "acme.recruitee.com", HowFound: "fixture"}
	if err := ok.Valid(); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"acme", "api.recruitee.com", "www.recruitee.com"} {
		bad := ok
		bad.Token = token
		if err := bad.Valid(); err == nil {
			t.Fatalf("accepted %s", token)
		}
	}
}

func TestTeamtailorSeedIdentity(t *testing.T) {
	ok := Board{Company: "Northwind", Domain: "northwind.example", Platform: platform.Teamtailor, Token: "https://careers.northwind.example/jobs.rss", HowFound: "fixture"}
	if err := ok.Valid(); err != nil {
		t.Fatal(err)
	}
	locale := ok
	locale.Token = "https://acme.teamtailor.com/en-gb/jobs.rss"
	if err := locale.Valid(); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"careers.northwind.example", "https://api.teamtailor.com/jobs.rss", "https://careers.northwind.example/jobs", "https://careers.northwind.example/EN/jobs.rss"} {
		bad := ok
		bad.Token = token
		if err := bad.Valid(); err == nil {
			t.Fatalf("accepted %s", token)
		}
	}
	withSite := ok
	withSite.Site = "en"
	if err := withSite.Valid(); err == nil {
		t.Fatal("accepted a site")
	}
}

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

func TestOwnCareerSitesMatchPausedWorkdaySurvey(t *testing.T) {
	const data = "../../../data/"
	boards, err := Load(data + "seed_boards.csv")
	if err != nil {
		t.Fatal(err)
	}
	activeWorkday := make(map[string]string)
	replacements := make(map[string]Board)
	for _, board := range boards {
		switch board.Platform {
		case "workday":
			// Check continued activation of the 52 historical surveyed boards below.
			// Later enrollment can add other Workday boards.
			if board.InactiveReason == "" {
				activeWorkday[board.Domain] = board.Company
			}
		case "eightfold":
			if board.InactiveReason == "" && strings.HasPrefix(board.HowFound, "02f-e ") {
				replacements[board.Domain] = board
			}
		}
	}
	for _, inventory := range []string{"survey.csv", "supplemental.csv"} {
		t.Run(inventory, func(t *testing.T) {
			file, err := os.Open(data + "research/02f-e/" + inventory)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			rows, err := csv.NewReader(file).ReadAll()
			if err != nil || len(rows) < 2 {
				t.Fatalf("inventory rows=%d err=%v", len(rows), err)
			}
			mainSurvey := inventory == "survey.csv"
			if mainSurvey && len(rows)-1 != 52 {
				t.Fatalf("historical Workday survey rows=%d, want 52", len(rows)-1)
			}
			col := map[string]int{}
			for i, name := range rows[0] {
				col[name] = i
			}
			for _, field := range []string{"company", "domain", "assessed_url", "decision"} {
				if _, ok := col[field]; !ok {
					t.Fatalf("inventory missing %s", field)
				}
			}
			for _, row := range rows[1:] {
				company, domain := row[col["company"]], row[col["domain"]]
				if mainSurvey {
					if expected := activeWorkday[domain]; expected == "" || expected != company {
						t.Fatalf("surveyed Workday company is missing, inactive, or renamed: %s (%s)", company, domain)
					}
				}
				if row[col["decision"]] != "promoted" {
					continue
				}
				board, ok := replacements[domain]
				if !ok || board.Company != company || board.Site != domain ||
					!strings.HasPrefix(row[col["assessed_url"]], board.Token+"/api/pcsx/search?") {
					t.Fatalf("promoted source for %s did not preserve company identity or match the assessed URL", domain)
				}
				delete(replacements, domain)
			}
		})
	}
	if len(replacements) != 0 {
		t.Fatalf("active Eightfold boards without survey proof: %v", replacements)
	}
}

func TestAvatureSeed(t *testing.T) {
	const token = "https://usijobs.deloitte.com/en_US/careersUSI/SearchJobs/india/"
	b := Board{Company: "Deloitte US-India", Domain: "deloitte.com", Platform: platform.CareerPage, Token: token, Site: platform.Avature}
	if err := b.Valid(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{token + "?qtvc=1", token + "feed/", strings.Replace(token, "/careersUSI/", "/careers/", 1), strings.Replace(token, "deloitte.com", "deloitte.com.example", 1), "https://new.avature.net/careers/SearchJobs/India"} {
		b.Token = bad
		if b.Valid() == nil {
			t.Fatal(bad)
		}
	}
}
