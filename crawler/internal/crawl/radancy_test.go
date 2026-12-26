package crawl

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestRadancyCountTech(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /search-jobs/\n"))
		case "/location/india-jobs/77/1269750/2":
			_, _ = w.Write([]byte(`<section id="search-results" data-total-results="3" data-total-pages="1">
 <a data-job-id="1" href="/job/pune/developer/77/1">Software Engineer</a>
 <a data-job-id="2" href="/job/pune/developer/77/2">Software Engineer</a>
 <a data-job-id="3" href="/job/pune/sales/77/3">Branch Sales Manager</a></section>`))
		case "/job/pune/developer/77/1", "/job/pune/developer/77/2":
			country := "US"
			if r.URL.Path == "/job/pune/developer/77/1" {
				country = "IN"
			}
			_, _ = fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","description":"Build Go APIs and PostgreSQL backends.","jobLocation":{"address":{"addressCountry":"%s"}}}</script>`, country)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	b := seed.Board{Company: "Petal", Domain: "petal.test", Platform: platform.Radancy, Token: "jobs.petal.test", Site: "77", IndiaBased: true}
	lines, err := Verify(t.Context(), Options{Client: sfTestClient(), BaseURL: srv.URL, CountTech: true, Seeds: []seed.Board{b}})
	if err != nil || len(lines) != 1 || lines[0].India != 1 || lines[0].Tech != 1 || lines[0].Total != 3 || lines[0].Truncated {
		t.Fatal(lines, err)
	}
}
