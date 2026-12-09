package filter

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
)

type incidentFixture struct {
	IncidentID             string   `json:"incident_id"`
	Employer               string   `json:"employer"`
	DedupGroup             string   `json:"dedup_group"`
	Evidence               string   `json:"evidence"`
	Title                  string   `json:"title"`
	Department             string   `json:"department"`
	Text                   string   `json:"text"`
	Keep                   bool     `json:"keep"`
	Domains                []string `json:"domains"`
	Subdomains             []string `json:"subdomains"`
	Strength               string   `json:"strength"`
	Primary                string   `json:"primary"`
	Reasons                []string `json:"reasons"`
	Employment             string   `json:"employment"`
	Location               string   `json:"location"`
	LocationCities         int      `json:"location_cities"`
	IndiaCompany           bool     `json:"india_company"`
	MetadataKeep           bool     `json:"metadata_keep"`
	PlaceKeep              bool     `json:"place_keep"`
	PlaceReason            string   `json:"place_reason"`
	JobType                string   `json:"job_type"`
	Boundary               string   `json:"boundary"`
	BaselinePublished      bool     `json:"baseline_published"`
	BaselineDomain         string   `json:"baseline_domain"`
	BaselineDepartmentKeep bool     `json:"baseline_department_keep"`
}

type neighborFixture struct {
	ID         string   `json:"id"`
	Employer   string   `json:"employer"`
	DedupGroup string   `json:"dedup_group"`
	Evidence   string   `json:"evidence"`
	Title      string   `json:"title"`
	Department string   `json:"department"`
	Text       string   `json:"text"`
	Keep       bool     `json:"keep"`
	Domains    []string `json:"domains"`
	Subdomains []string `json:"subdomains"`
	Reasons    []string `json:"reasons"`
}

type holdoutFixture struct {
	ID         string   `json:"id"`
	Employer   string   `json:"employer"`
	DedupGroup string   `json:"dedup_group"`
	Evidence   string   `json:"evidence"`
	Title      string   `json:"title"`
	Department string   `json:"department"`
	Text       string   `json:"text"`
	Keep       bool     `json:"keep"`
	Domains    []string `json:"domains"`
	Subdomains []string `json:"subdomains"`
}

func TestCatalogIncidentFixtures(t *testing.T) {
	rows := readJSONL[incidentFixture](t, "testdata/catalog_relevance/incidents.jsonl")
	if len(rows) != 13 {
		t.Fatalf("incidents=%d", len(rows))
	}
	seen := map[string]struct{}{}
	for _, row := range rows {
		if row.IncidentID == "" || row.Employer == "" || row.DedupGroup == "" || row.Evidence == "" || row.Title == "" {
			t.Fatalf("incomplete incident %+v", row)
		}
		if _, ok := seen[row.IncidentID]; ok {
			t.Fatalf("duplicate %s", row.IncidentID)
		}
		seen[row.IncidentID] = struct{}{}
		got := Classify(row.Title, row.Department, row.Text)
		if !row.BaselinePublished || row.BaselineDomain != "software_it" {
			t.Fatalf("%s baseline publication fact missing", row.IncidentID)
		}
		if legacyDepartmentKeeps(row.Department) != row.BaselineDepartmentKeep {
			t.Fatalf("%s baseline department keep=%v dept %q", row.IncidentID, legacyDepartmentKeeps(row.Department), row.Department)
		}
		if row.IncidentID == "11650" {
			place := Decide([]Loc{{Text: row.Location}}, row.IndiaCompany)
			if place.Keep != row.MetadataKeep || len(place.Cities) != row.LocationCities {
				t.Fatalf("asml metadata %+v", place)
			}
			gated := GateOverseas(place, row.Text)
			if gated.Keep != row.PlaceKeep || gated.Reason != row.PlaceReason {
				t.Fatalf("asml description %+v", gated)
			}
			if parse.JobType(row.Employment, row.Title, row.Text) != row.JobType {
				t.Fatalf("asml job type %s", parse.JobType(row.Employment, row.Title, row.Text))
			}
			continue
		}
		if got.Keep != row.Keep {
			t.Fatalf("%s keep=%v reason=%s %+v", row.IncidentID, got.Keep, got.Reason, got)
		}
		if !row.Keep {
			if !contains(row.Reasons, got.Reason) && !contains(row.Reasons, got.DropReason) {
				t.Fatalf("%s reason %s/%s not in %v", row.IncidentID, got.Reason, got.DropReason, row.Reasons)
			}
			continue
		}
		if !sameSet(got.Domains, row.Domains) || !sameSet(got.Subdomains, row.Subdomains) || got.EvidenceStrength != row.Strength {
			t.Fatalf("%s %+v", row.IncidentID, got)
		}
		if len(got.Primary) == 0 || got.Primary[0].ID != row.Primary {
			t.Fatalf("%s primary %+v", row.IncidentID, got.Primary)
		}
		ev := got.Evidence()
		if ev.Version != 1 || ev.Decision != "keep" || ev.LegacyFlat {
			t.Fatalf("%s evidence %+v", row.IncidentID, ev)
		}
	}
	var boundary string
	for _, row := range rows {
		if row.IncidentID == "20024" {
			boundary = row.Boundary
		}
	}
	if boundary == "" {
		t.Fatal("risk analyst boundary note missing")
	}
}

func TestCatalogNeighbors(t *testing.T) {
	rows := readJSONL[neighborFixture](t, "testdata/catalog_relevance/neighbors.jsonl")
	if len(rows) < 4 {
		t.Fatalf("neighbors=%d", len(rows))
	}
	for _, row := range rows {
		if row.Evidence != "synthetic-contrast" || row.DedupGroup == "" {
			t.Fatalf("neighbor provenance %+v", row)
		}
		got := Classify(row.Title, row.Department, row.Text)
		if got.Keep != row.Keep {
			t.Fatalf("%s keep=%v reason=%s %+v", row.ID, got.Keep, got.Reason, got)
		}
		if row.Keep {
			if !sameSet(got.Domains, row.Domains) || !sameSet(got.Subdomains, row.Subdomains) {
				t.Fatalf("%s %+v", row.ID, got)
			}
			continue
		}
		if !contains(row.Reasons, got.Reason) && !contains(row.Reasons, got.DropReason) {
			t.Fatalf("%s reason %s/%s", row.ID, got.Reason, got.DropReason)
		}
	}
}

// legacyDepartmentKeeps is the e646dd8 department early return: the first
// positive department rule kept the posting, including a weak placeholder.
func legacyDepartmentKeeps(department string) bool {
	if department == "" || hardDept.MatchString(department) {
		return false
	}
	for _, r := range deptRules {
		if r.re.MatchString(department) {
			return true
		}
	}
	return false
}

func TestCatalogHoldout(t *testing.T) {
	incidents := readJSONL[incidentFixture](t, "testdata/catalog_relevance/incidents.jsonl")
	rows := readJSONL[holdoutFixture](t, "testdata/catalog_relevance/holdout.jsonl")
	blockedID := map[string]struct{}{}
	blockedTitle := map[string]struct{}{}
	for _, row := range incidents {
		blockedID[row.IncidentID] = struct{}{}
		blockedTitle[strings.ToLower(row.Title)] = struct{}{}
	}
	var tp, fp, fn, domainHit, domainN, subTP, subFP, subFN int
	for _, row := range rows {
		if row.ID == "" || row.Employer == "" || row.DedupGroup == "" || row.Evidence == "" {
			t.Fatalf("incomplete holdout %+v", row)
		}
		if _, ok := blockedID[row.ID]; ok {
			t.Fatalf("holdout reuses incident id %s", row.ID)
		}
		if _, ok := blockedTitle[strings.ToLower(row.Title)]; ok {
			t.Fatalf("holdout reuses incident title %s", row.Title)
		}
		got := Classify(row.Title, row.Department, row.Text)
		switch {
		case row.Keep && got.Keep:
			tp++
		case !row.Keep && got.Keep:
			fp++
		case row.Keep && !got.Keep:
			fn++
		}
		if row.Keep {
			domainN++
			if sameSet(got.Domains, row.Domains) {
				domainHit++
			}
			a, b, c := micro(got.Subdomains, row.Subdomains)
			subTP += a
			subFP += b
			subFN += c
		}
	}
	prec, rec, dom, f1 := ratio(tp, tp+fp), ratio(tp, tp+fn), ratio(domainHit, domainN), microF1(subTP, subFP, subFN)
	fmt.Printf("holdout provenance=synthetic-author-split precision=%.3f recall=%.3f domain=%.3f subdomain_f1=%.3f keep_tp=%d keep_fp=%d keep_fn=%d\n", prec, rec, dom, f1, tp, fp, fn)
	fmt.Printf("incidents provenance=production-shaped-synthetic rows=%d baseline_published=13\n", len(incidents))
	if prec < 0.95 || rec < 0.95 || dom < 0.95 || f1 < 0.90 {
		t.Fatalf("below CR-6 bar: precision=%.3f recall=%.3f domain=%.3f subdomain_f1=%.3f", prec, rec, dom, f1)
	}
}

func readJSONL[T any](t *testing.T, path string) []T {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var row T
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
