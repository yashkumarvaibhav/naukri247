package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestPhenomReviewOnly(t *testing.T) {
	b := seed.Board{Platform: "phenom", Company: "NTT DATA"}
	for _, tc := range []struct{ seed, name, company, want string }{
		{"NTT DATA", "Niveus", "Niveus", "hold"},
		{"NTT DATA", "NTTD Info Pro Ser Pte Ltd", "", "hold"},
		{"NTT DATA", "NTT DATA", "Other", "hold"},
		{"NTT DATA", "", "NTT DATA", "unresolved"},
		{"United Airlines", "UNITED AIRLINES", "", "match"},
	} {
		b.Company = tc.seed
		p := store.Posting{Evidence: platform.DetailEvidence{HiringOrganization: tc.name, CompanyName: tc.company, Localities: []string{"Bengaluru / Mumbai"}}, Locations: []string{"Bengaluru", "Mumbai"}, HasPlain: true, Plain: "Develop systems."}
		row := fileEvidence(b, p)
		if row.LocationReview || row.EmployerReview != tc.want || row.SeedCompany != tc.seed || !slices.Equal(row.DisplayLocations, p.Locations) || row.DisplayOrigin != "source" {
			t.Fatal(row)
		}
	}
	for _, p := range []store.Posting{
		{Locations: []string{"Mangaluru"}, Evidence: platform.DetailEvidence{Localities: []string{"Udupi / Mangalore"}}, Plain: "Build systems."},
		{Locations: []string{"Mumbai"}, Plain: "Work at the Mangalore office."},
		{Title: "Developer - Chembur", Plain: "Location: Nashik, India"},
	} {
		p.HasPlain = true
		p.CountryCodes = []string{"IN"}
		row := fileEvidence(b, p)
		if !row.LocationReview || len(p.Locations) > 0 && !slices.Equal(row.DisplayLocations, p.Locations) {
			t.Fatal(row)
		}
	}
}
func TestPhenomFileEvidence(t *testing.T) {
	const plain = "We need a developer to join our team in Pune, Maharashtra, India."
	const coded = "We need a developer to join our team in Bengaluru, Karnataka (IN-KA), India (IN)."
	for _, tc := range []struct {
		name, body, city, locality      string
		remote                          bool
		mode, scope, origin             string
		display                         []string
		brand, hiring, embedded, review string
	}{
		{"Niveus", coded, "", "", false, "unknown", "", "text", []string{"Bengaluru"},
			"NTT DATA", "Niveus", "Niveus", "hold"},
		{"Disney legal suffix", plain, "", "", false, "unknown", "", "text", []string{"Pune"},
			"Disney", "Disney India Pvt Ltd", "Disney", "hold"},
		{"conflict", plain + "<br>Location: Mumbai, India", "", "", false, "unknown", "", "conflict", nil,
			"NTT DATA", "NTT DATA", "", "match"},
		{"remote", plain, "", "", true, "remote", "india", "ineligible", nil,
			"NTT DATA", "", "NTT DATA", "unresolved"},
		{"structured", plain, "Mumbai", "Mumbai", false, "unknown", "", "source", []string{"Mumbai"},
			"NTT DATA", "NTT DATA", "NTT DATA", "match"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
				case "/us/en/search-results":
					_, _ = fmt.Fprintf(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":1,"totalHits":1,"data":{"ui_selections":{"country":["India"]},"jobs":[
						{"jobId":"J1","reqId":"R1","title":"Software Engineer","country":"India","location":"India","city":%q,"remote":%t,"postedDate":"2026-09-29T07:00:00Z","visibilityType":"External"}
					]}}}</script>`, tc.city, tc.remote)
				default:
					_, _ = fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","description":%q,"identifier":{"value":"R1"},
						"jobLocation":{"address":{"addressLocality":%q,"addressCountry":"India"}},"hiringOrganization":{"name":%q}}</script>
						<script>phApp.ddo={"jobDetail":{"status":200,"data":{"job":{"jobId":"J1","reqId":"R1","postingStatus":"OPEN","visibilityType":"External","companyName":%q}}}};</script>`,
						tc.body, tc.locality, tc.hiring, tc.embedded)
				}
			}))
			defer srv.Close()
			file := filepath.Join(t.TempDir(), "kept.jsonl")
			board := seed.Board{Company: tc.brand, Domain: "fable.test", Platform: "phenom", Token: "https://careers.fable.test/us/en/search-results?qcountry=India"}
			_, err := Run(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Out: io.Discard, JSONL: file, Seeds: []seed.Board{board}})
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var row struct {
				store.Posting
				SeedCompany, HiringOrganization, CompanyName, EmployerReview string
				DisplayLocations, DetailLocalities                           []string
				DisplayOrigin                                                string
			}
			if err = json.Unmarshal(data, &row); err != nil {
				t.Fatal(err)
			}
			if row.SourceJobID != "J1" || row.RequisitionID != "R1" || row.Title != "Software Engineer" || row.SeedCompany != tc.brand || row.HiringOrganization != tc.hiring || row.CompanyName != tc.embedded || row.EmployerReview != tc.review {
				t.Errorf("identity %s/%s %q seed %q matched %q embedded %q review %s", row.SourceJobID, row.RequisitionID, row.Title, row.SeedCompany, row.HiringOrganization, row.CompanyName, row.EmployerReview)
			}
			if !slices.Equal(row.CountryCodes, []string{"IN"}) || row.LocationUnknown || row.WorkMode != tc.mode || row.RemoteScope != tc.scope {
				t.Errorf("countries %v unknown %t mode %q scope %q", row.CountryCodes, row.LocationUnknown, row.WorkMode, row.RemoteScope)
			}
			wantDate := platform.DateFact{Kind: "posted", Source: "phenom.postedDate", Date: "2026-09-29", Precision: "instant"}
			if row.PostedAt == nil || row.PostedAt.UTC().Format(time.RFC3339) != "2026-09-29T07:00:00Z" || row.DateFact == nil || *row.DateFact != wantDate {
				t.Errorf("posted %v fact %+v", row.PostedAt, row.DateFact)
			}
			var raw, detail []string
			if tc.city != "" {
				raw = []string{tc.city}
			}
			if tc.locality != "" {
				detail = []string{tc.locality}
			}
			if !slices.Equal(row.Locations, raw) || !slices.Equal(row.DetailLocalities, detail) {
				t.Errorf("raw %v detail %v", row.Locations, row.DetailLocalities)
			}
			canonical, origin := store.PreviewLocations(board.Platform, row.Posting)
			if !slices.Equal(row.DisplayLocations, tc.display) || row.DisplayOrigin != tc.origin || !slices.Equal(canonical, tc.display) || origin != tc.origin {
				t.Errorf("JSONL %v/%s canonical %v/%s want %v/%s", row.DisplayLocations, row.DisplayOrigin, canonical, origin, tc.display, tc.origin)
			}
		})
	}
}
