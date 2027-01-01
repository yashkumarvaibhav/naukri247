package crawl

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestPhenomFileEvidence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/us/en/search-results":
			_, _ = io.WriteString(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":1,"totalHits":1,"data":{"ui_selections":{"country":["India"]},"jobs":[{"jobId":"J1","reqId":"R1","title":"Software Engineer","country":"India","location":"India","visibilityType":"External"}]}}}</script>`)
		default:
			_, _ = io.WriteString(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","description":"We need a developer to join our team in Bengaluru, Karnataka (IN-KA), India (IN).","identifier":{"value":"R1"},"jobLocation":{"address":{"addressLocality":"","addressCountry":"India"}},"hiringOrganization":{"name":"Niveus"}}</script><script>phApp.ddo={"jobDetail":{"status":200,"data":{"job":{"jobId":"J1","reqId":"R1","postingStatus":"OPEN","visibilityType":"External","companyName":"Niveus"}}}};</script>`)
		}
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "kept.jsonl")
	_, err := Run(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Out: io.Discard, JSONL: file, Seeds: []seed.Board{{Company: "NTT DATA", Domain: "fable.test", Platform: "phenom", Token: "https://careers.fable.test/us/en/search-results?qcountry=India"}}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var row struct {
		Locations, DisplayLocations                                                                                    []string
		DisplayOrigin, SeedCompany, HiringOrganization, CompanyName, EmployerReview, SourceJobID, RequisitionID, Title string
	}
	if err = json.Unmarshal(data, &row); err != nil {
		t.Fatal(err)
	}
	if row.SourceJobID != "J1" || row.RequisitionID != "R1" || row.Title != "Software Engineer" || len(row.Locations) != 0 || !slices.Equal(row.DisplayLocations, []string{"Bengaluru"}) || row.DisplayOrigin != "text" || row.SeedCompany != "NTT DATA" || row.HiringOrganization != "Niveus" || row.CompanyName != "Niveus" || row.EmployerReview != "hold" {
		t.Errorf("file evidence %+v", row)
	}
}
