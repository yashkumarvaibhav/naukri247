package careerpage

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestRecheckSiemens(t *testing.T) {
	const title = "Automation Test engineer(Playwright) (5-7 Years)"
	for _, slug := range []string{"", "Automation-Test-engineer-Playwright-5-7-Years/"} {
		p := platform.Posting{ApplyURL: "https://jobs.siemens.com/en_US/externaljobs/JobDetail/" + slug + "533186", SourceJobID: "533186", Title: title}
		if !avDetail(&p, avFile(t, "siemens-533186")) || !strings.Contains(fmt.Sprint(p.Locations), "Pune") || !strings.Contains(strings.ToLower(p.DescriptionPlain), "playwright") {
			t.Errorf("failed detail %s: %v", p.ApplyURL, p.Locations)
		}
	}
}

const widgetSearch = "https://avature.sandisk.com/Careers/SearchJobs"
const widgetJob = "https://avature.sandisk.com/Careers/JobDetail/Software-Engineer/3134"

// The saved shell advertises RSS but does not contain the response. Use the
// Avature RSS item structure with the saved canonical detail and title.
const widgetFeed = `<rss version="2.0"><channel><item><title>Software Engineer</title><link>` + widgetJob + `</link><pubDate>Tue, 15 Feb 2022 00:00:00 +0000</pubDate></item></channel></rss>`

func TestRecheckSandisk(t *testing.T) {
	r, err := Read(platform.Board{Site: platform.Avature, Token: widgetSearch}, func(u string) ([]byte, error) {
		switch u {
		case widgetSearch:
			return avFile(t, "sandisk-list"), nil
		case widgetSearch + "/feed/":
			return []byte(widgetFeed), nil
		case widgetJob:
			return avFile(t, "sandisk"), nil
		}
		return nil, fmt.Errorf("unexpected request %s", u)
	})
	if err != nil || !r.Truncated || len(r.Postings) != 1 || r.Postings[0].SourceJobID != "3134" || !strings.Contains(r.Postings[0].DescriptionPlain, "DevOps-focused") || r.Postings[0].PostedAt != nil {
		t.Fatalf("widget err=%v partial=%t jobs=%d", err, r.Truncated, len(r.Postings))
	}
}

func TestRecheckSummaries(t *testing.T) {
	for _, tc := range []struct {
		id     string
		titles []string
		city   string
	}{
		{"V01", []string{"Electronics Engineer", "Mechanical Engineer", "Product Manager", "Product Quality Engineer", "Program Manager"}, "Bangalore"},
		{"V02", []string{"Hardware Security Engineer", "Physical Design Engineer"}, "Bengaluru"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			b, err := os.ReadFile("testdata/" + tc.id + ".html")
			if err != nil {
				t.Fatal(err)
			}
			r := parse(t, "page", string(b), nil)
			if len(r.Postings) != len(tc.titles) {
				t.Errorf("got %d jobs", len(r.Postings))
			}
			for i, p := range r.Postings {
				if i >= len(tc.titles) || p.Title != tc.titles[i] || !strings.Contains(fmt.Sprint(p.Locations), tc.city) {
					t.Errorf("got %q %v", p.Title, p.Locations)
				}
			}
		})
	}
}
