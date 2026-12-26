package enterprise

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var radBoard = platform.Board{Token: "jobs.petal.test", Site: "en/77"}

const radBase = "https://jobs.petal.test/en/location/india-jobs/77/1269750/2"
const radCard = `<a href="/en/job/pune/developer/77/91" data-job-id="42"><h2>Software Engineer</h2><span>Multiple locations</span></a>`

func radPage(total, pages int, body string) []byte {
	return []byte(fmt.Sprintf(`<section id="search-results" data-total-job-results="%d" data-total-pages="%d">%s</section>`, total, pages, body) + radCard)
}

func TestRadancyPages(t *testing.T) {
	for _, mode := range []string{"complete", "missing", "changed", "short"} {
		t.Run(mode, func(t *testing.T) {
			r, err := list("radancy", radBoard, func(u string, body []byte) ([]byte, error) {
				n := map[string]int{radBase: 1, radBase + "/2": 2, radBase + "/3": 3}[u]
				if n == 0 || body != nil {
					t.Fatal(u)
				}
				if mode == "missing" && n == 2 {
					return nil, errMissingPage
				}
				total := 3
				if mode == "changed" && n == 2 {
					total = 4
				}
				if mode == "short" {
					n = 1
				}
				card := strings.ReplaceAll(radCard, "91", fmt.Sprint(90+n))
				return radPage(total, 3, card+card), nil
			})
			if mode == "missing" {
				if err == nil && !r.Truncated {
					t.Fatal("complete with missing page")
				}
				return
			}
			if err != nil || r.Truncated != (mode != "complete") || len(r.Postings) == 0 {
				t.Fatal(mode, err, r.Truncated)
			}
			p := r.Postings[0]
			if p.Title != "Software Engineer" || p.SourceJobID != "91" || p.ListSignature == "" || !p.NeedsDetail || (mode == "complete" && len(r.Postings) != 3) {
				t.Fatal(p)
			}
		})
	}
}
func TestRadancyLayout(t *testing.T) {
	for _, body := range [][]byte{radPage(0, 1, ""), []byte("<html>unknown</html>"), radPage(1, 1, strings.Replace(radCard, "/en/", "https://other.test/en/", 1))} {
		r, err := list("radancy", radBoard, func(string, []byte) ([]byte, error) { return body, nil })
		if strings.Contains(string(body), `results="0"`) {
			if err != nil || r.Truncated || len(r.Postings) != 0 || r.ListedTotal == nil || *r.ListedTotal != 0 {
				t.Fatal(r, err)
			}
		} else if err == nil {
			t.Fatal("accepted invalid page")
		}
	}
	for _, b := range []platform.Board{{Token: "127.0.0.1", Site: "77"}, {Token: radBoard.Token, Site: "en/../77"}, {Token: radBoard.Token, Site: "en/xx"}, {Token: radBoard.Token, Site: "77", Tenant: "unused"}} {
		if b.Valid("radancy") {
			t.Fatal(b)
		}
	}
}
func TestRadancyDetail(t *testing.T) {
	for _, country := range []string{"India", "IN", "US"} {
		p := platform.Posting{SourceJobID: "91", ApplyURL: "https://jobs.petal.test/en/job/pune/developer/77/91", NeedsDetail: true, Locations: []platform.Location{{Country: "IN"}}}
		loc := fmt.Sprintf(`{"address":{"addressCountry":"%s"}}`, country)
		if country == "India" {
			loc = `[{"address":{"addressCountry":"US"}},` + loc + "]"
		}
		err := detail("radancy", radBoard, &p, func(u string, _ []byte) ([]byte, error) {
			if u != p.ApplyURL {
				t.Fatal(u)
			}
			return []byte(`<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","identifier":{"value":"P-7"},"workHours":"private-field","employmentType":"Regular","description":"Build apps","datePosted":"2026-12-22","jobLocation":` + loc + `}</script>`), nil
		})
		data, _ := json.Marshal(p)
		if err != nil || p.NeedsDetail || p.Title != "Developer" || p.Employment != "Regular" || p.PostedAt == nil || p.RequisitionID != "P-7" || p.DescriptionPlain != "Build apps" || strings.Contains(string(data), "private-field") || len(p.Locations) == 0 || p.Locations[len(p.Locations)-1].Country != country || country == "India" && len(p.Locations) != 2 {
			t.Fatal(country, err, p)
		}
	}
}
func TestRadancyRobots(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" {
			t.Errorf("unexpected %s", r.URL.Path)
		}
		_, _ = w.Write([]byte("User-agent: *\nDisallow: /location/\n"))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: "naukri247-bot/test", HostRPS: 100})
	b := platform.Board{Token: radBoard.Token, Site: "77"}
	if _, err := Source("radancy").Fetch(platform.WithBaseURL(t.Context(), srv.URL), c, b); !errors.Is(err, httpclient.ErrRobotsDisallowed) {
		t.Fatal(err)
	}
}

func TestRadancyInspect(t *testing.T) {
	// The list site and job organization are independent. A plain list can
	// contain language-prefixed job links.
	base := "https://jobs.petal.test/location/india-jobs/88/1269750/2"
	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.json": `{"host":"jobs.petal.test","answers":[{"url":"` + base + `","file":"first"},{"url":"` + base + `/3","file":"last"},{"url":"https://jobs.petal.test/en/job/pune/developer/77/91","file":"job"}]}`,
		"first":      string(radPage(3, 3, radCard)),
		"last":       string(radPage(3, 3, strings.ReplaceAll(radCard, "91", "93"))),
		"job":        `<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","description":"Build apps","identifier":{"value":"P7"},"workHours":"canary"}</script>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var rows, summary bytes.Buffer
	if err := Inspect("radancy", dir, &rows, &summary); err != nil {
		t.Fatal(err)
	}
	if strings.Count(rows.String(), "\n") != 2 || !strings.Contains(rows.String(), `"id":"93"`) || !strings.Contains(rows.String(), `"number":"P7"`) || !strings.Contains(rows.String(), `"text_found":true`) || strings.Contains(rows.String(), "canary") || !strings.Contains(summary.String(), `"complete":false`) || !strings.Contains(summary.String(), `"total":3`) {
		t.Fatal(rows.String(), summary.String())
	}
}

func TestJobPostingStringControls(t *testing.T) {
	const prefix = `{"@type":"JobPosting","title":"Software Engineer",`
	const desc = `"description":"Requirements: Go`
	const end = `SQL. Apply now"}`
	for _, tc := range []struct{ name, script, want string }{
		{"tab", prefix + desc + "\t" + end, "\t"},
		{"line feed", prefix + desc + "\n" + end, "\n"},
		{"carriage return", prefix + desc + "\r" + end, "\n"}, // HTML normalizes CR to LF.
		{"escaped newline", prefix + desc + `\n` + end, "\n"},
		{"escaped quote", prefix + desc + `\"` + "\t" + end, "\"\t"},
		{"between fields", prefix + "\x01" + desc + " " + end, ""},
		{"cut off", prefix + desc + "\t" + `SQL. Apply now"`, ""},
		{"invalid escape", prefix + desc + `\q` + end, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`<script type="application/ld+json">` + tc.script + `</script>`)
			p := platform.Posting{Title: "Software Engineer", SourceJobID: "91", ApplyURL: "https://jobs.petal.test/en/job/pune/developer/77/91"}
			ok := detail("radancy", radBoard, &p, func(string, []byte) ([]byte, error) { return body, nil }) == nil
			if ok != (tc.want != "") || ok && p.DescriptionHTML != "Requirements: Go"+tc.want+"SQL. Apply now" {
				t.Fatalf("accepted=%v description=%q", ok, p.DescriptionHTML)
			}
		})
	}
}
