package eightfold

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const chip = "https://careers.qualcomm.com"

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name) // #nosec G304 -- fixture names from this test
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestReviewedSitemaps(t *testing.T) {
	for _, tc := range []struct{ name, origin, id string }{
		{"qualcomm", chip, "446715641036"}, {"infineon", "https://jobs.infineon.com", "563808971836304"}, {"ericsson", "https://jobs.ericsson.com", "563121777774209"},
	} {
		body := fixture(t, tc.name+".xml")
		r, err := parseMap([]byte(body), tc.origin, 0)
		if err != nil || r.Truncated || r.SitemapCount != 1 || len(r.Postings) != 1 || r.Postings[0].SourceJobID != tc.id || r.Postings[0].ListSignature == "" {
			t.Fatalf("%s: %+v %v", tc.name, r, err)
		}
		for _, bad := range []string{strings.Split(body, "</urlset>")[0], body + "<urlset/>", body + "junk"} {
			if got, e := parseMap([]byte(bad), tc.origin, 0); e == nil && !got.Truncated {
				t.Error("accepted incomplete or trailing XML")
			}
		}
		if got, e := parseMap([]byte(body), tc.origin, 3); e == nil && !got.Truncated {
			t.Error("accepted shrunken sitemap")
		}
	}
}

func TestIndiaSuffix(t *testing.T) {
	for _, slug := range []string{"1-software-engineer-indiana", "1-software-engineer-indianapolis", "1-india-engineer-london", "2-retail-sales-associate-india", "abc-engineer-india", "1-foo/bar-india"} {
		body := "<urlset><url><loc>" + chip + "/careers/job/" + slug + "</loc></url><url><loc>https://else.example/careers/job/9-engineer-india</loc></url></urlset>"
		if r, _ := parseMap([]byte(body), chip, 0); len(r.Postings) != 0 {
			t.Errorf("accepted %s", slug)
		}
	}
}

func TestSingleIndiaPosting(t *testing.T) {
	now := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	body := fixture(t, "india.html")
	id := "446717261607"
	p, err := parseJob(body, chip, id, now)
	if err != nil || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-11-11" || p.ApplyBy == nil || p.DescriptionPlain == "" || p.Locations[0].City != "Bengaluru" || p.SourceJobID != id {
		t.Fatalf("%+v %v", p, err)
	}
	for _, bad := range []string{body + body, strings.ReplaceAll(body, id, "123"), strings.ReplaceAll(body, "2027-05-10", "2026-12-20"), strings.ReplaceAll(body, "url", "other"), strings.ReplaceAll(body, "description", "other"), strings.ReplaceAll(body, `"IN"`, `"US"`), strings.ReplaceAll(fixture(t, "us.html"), "446722007066", id)} {
		if _, e := parseJob(bad, chip, id, now); e == nil {
			t.Error("accepted invalid detail")
		}
	}
}

func TestIndiaTrailingDashes(t *testing.T) {
	for _, slug := range []string{"principal-system-applications-engineer-bangalore-india-", "senior-project-leader-software-bangalore-mg-india-", "software-engineer-bangalore-btp---", "software-engineer-pune-"} {
		if indiaTitle(slug) == "" {
			t.Errorf("missed %s", slug)
		}
	}
	for _, slug := range []string{"developer-indiana-", "developer-indianapolis--"} {
		if indiaTitle(slug) != "" {
			t.Errorf("accepted %s", slug)
		}
	}
}

// Each saved job contributes its last two slug words plus any trailing
// dashes. This covers all current city aliases without retaining job titles.
func TestSavedIndiaCountsBeforeTitleFilter(t *testing.T) {
	var endings map[string]map[string]int
	if err := json.Unmarshal([]byte(fixture(t, "places.json")), &endings); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		total, india int
	}{
		{"qualcomm", 2131, 557}, {"ericsson", 362, 55}, {"infineon", 1281, 148},
	} {
		total, india := 0, 0
		for suffix, n := range endings[tc.name] {
			total += n
			if indiaTitle("role-"+suffix) != "" {
				india += n
			}
		}
		if total != tc.total || india != tc.india {
			t.Errorf("%s got %d/%d India addresses, want %d/%d", tc.name, india, total, tc.india, tc.total)
		}
	}
}

func TestBangaloreSiteTitle(t *testing.T) {
	for _, suffix := range []string{"-bangalore-mg", "--bangalore-mg", "-bangalore-mg-india-", "-bangalore-btp", "-bangalore-btp-india-"} {
		if got := indiaTitle("senior-project-leader-software" + suffix); got != "senior project leader software" {
			t.Errorf("%s got title %q, want only the role", suffix, got)
		}
	}
	for _, slug := range []string{"software-engineer-mg", "software-engineer-london-mg", "software-engineer-bangalore-unknown"} {
		if got := indiaTitle(slug); got != "" {
			t.Errorf("unexpected India match for %s: %q", slug, got)
		}
	}
}

func jobPage(origin, id, posted, valid string) string {
	return `<script type="application/ld+json">{
  "@context": "http://schema.org",
  "@type": "JobPosting",
  "title": "Software Engineer",
  "description": "Build backend services in India.",
  "datePosted": "` + posted + `",
  "validThrough": "` + valid + `",
  "url": "` + origin + `/careers/job/` + id + `-software-engineer-india",
  "jobLocation": {
    "@type": "Place",
    "address": {
      "@type": "PostalAddress",
      "addressCountry": {"@type": "Country", "name": "IN"},
      "addressLocality": "Bengaluru"
    }
  }
}</script>`
}

func TestLocalDateTimes(t *testing.T) {
	for _, tc := range []struct {
		name, origin, id       string
		posted, valid          string
		wantPosted, wantExpiry string
		lastDay, dayAfter      time.Time
	}{
		{
			name:       "ericsson",
			origin:     "https://jobs.ericsson.com",
			id:         "900001",
			posted:     "2026-12-18T07:52:29",
			valid:      "2027-06-16T07:52:29",
			wantPosted: "2026-12-18",
			wantExpiry: "2027-06-16",
			lastDay:    time.Date(2027, 6, 16, 18, 29, 59, 0, time.UTC),
			dayAfter:   time.Date(2027, 6, 16, 18, 30, 0, 0, time.UTC),
		},
		{
			name:       "infineon",
			origin:     "https://jobs.infineon.com",
			id:         "900002",
			posted:     "2026-11-26T09:02:40",
			valid:      "2027-05-25T09:02:40",
			wantPosted: "2026-11-26",
			wantExpiry: "2027-05-25",
			lastDay:    time.Date(2027, 5, 25, 18, 29, 59, 0, time.UTC),
			dayAfter:   time.Date(2027, 5, 25, 18, 30, 0, 0, time.UTC),
		},
		{
			name:       "late-evening-unshifted",
			origin:     "https://jobs.ericsson.com",
			id:         "900003",
			posted:     "2026-12-18T23:59:59",
			valid:      "2027-06-16T23:59:59",
			wantPosted: "2026-12-18",
			wantExpiry: "2027-06-16",
			lastDay:    time.Date(2027, 6, 16, 18, 29, 59, 0, time.UTC),
			dayAfter:   time.Date(2027, 6, 16, 18, 30, 0, 0, time.UTC),
		},
		{
			name:       "midnight",
			origin:     chip,
			id:         "900004",
			posted:     "2026-12-18T00:00:00",
			valid:      "2027-06-16T00:00:00",
			wantPosted: "2026-12-18",
			wantExpiry: "2027-06-16",
			lastDay:    time.Date(2027, 6, 16, 18, 29, 59, 0, time.UTC),
			dayAfter:   time.Date(2027, 6, 16, 18, 30, 0, 0, time.UTC),
		},
		{
			name:       "plain-day",
			origin:     chip,
			id:         "900005",
			posted:     "2026-12-18",
			valid:      "2027-06-16",
			wantPosted: "2026-12-18",
			wantExpiry: "2027-06-16",
			lastDay:    time.Date(2027, 6, 16, 18, 29, 59, 0, time.UTC),
			dayAfter:   time.Date(2027, 6, 16, 18, 30, 0, 0, time.UTC),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := jobPage(tc.origin, tc.id, tc.posted, tc.valid)
			p, err := parseJob(body, tc.origin, tc.id, tc.lastDay)
			if err != nil {
				t.Fatalf("last day rejected: %v", err)
			}
			if p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != tc.wantPosted+"T00:00:00Z" || extract.IndiaDay(*p.PostedAt).Format("2006-01-02") != tc.wantPosted {
				t.Fatalf("postedAt = %v, want %s day", p.PostedAt, tc.wantPosted)
			}
			if p.ApplyBy == nil || p.ApplyBy.Format("2006-01-02") != tc.wantExpiry {
				t.Fatalf("applyBy = %v, want %s", p.ApplyBy, tc.wantExpiry)
			}
			if _, err := parseJob(body, tc.origin, tc.id, tc.dayAfter); !errors.Is(err, ErrExcluded) {
				t.Fatalf("day after err = %v, want ErrExcluded", err)
			}
		})
	}

	t.Run("zoned", func(t *testing.T) {
		origin := "https://jobs.ericsson.com"
		id := "900006"
		posted := "2026-12-18T20:00:00-05:00"
		valid := "2027-06-16T20:30:00Z"
		body := jobPage(origin, id, posted, valid)
		lastDay := time.Date(2027, 6, 17, 18, 29, 59, 0, time.UTC)
		dayAfter := time.Date(2027, 6, 17, 18, 30, 0, 0, time.UTC)
		p, err := parseJob(body, origin, id, lastDay)
		if err != nil {
			t.Fatalf("zoned last day rejected: %v", err)
		}
		wantPosted, _ := time.Parse(time.RFC3339, posted)
		if p.PostedAt == nil || !p.PostedAt.Equal(wantPosted) || extract.IndiaDay(*p.PostedAt).Format("2006-01-02") != "2026-12-19" {
			t.Fatalf("zoned postedAt = %v, want %v", p.PostedAt, wantPosted)
		}
		if p.ApplyBy == nil || p.ApplyBy.Format("2006-01-02") != "2027-06-17" {
			t.Fatalf("zoned applyBy = %v, want 2027-06-17", p.ApplyBy)
		}
		if _, err := parseJob(body, origin, id, dayAfter); !errors.Is(err, ErrExcluded) {
			t.Fatalf("zoned day after err = %v, want ErrExcluded", err)
		}
	})

	t.Run("broken", func(t *testing.T) {
		origin := "https://jobs.ericsson.com"
		id := "900007"
		now := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
		for _, bad := range []string{
			"2026-13-40T07:52:29",
			"2026-12-18T27:99:00",
			"2026-02-29T07:52:29",
			"2026-12-18T24:00:00",
			"2026-12-18T07:60:00",
			"2026-12-18T07:52:60",
			"2026-12-18T07:52:29.000",
		} {
			if _, err := parseJob(jobPage(origin, id, "2026-12-18T07:52:29", bad), origin, id, now); !errors.Is(err, platform.ErrInvalidPortal) {
				t.Errorf("validThrough %q err = %v, want ErrInvalidPortal", bad, err)
			}
			p, err := parseJob(jobPage(origin, id, bad, "2027-06-16"), origin, id, now)
			if err != nil || p.PostedAt != nil {
				t.Errorf("datePosted %q got postedAt=%v err=%v, want nil date and nil err", bad, p.PostedAt, err)
			}
		}
		for _, bad := range []string{" 2026-12-18T07:52:29", "2026-12-18T07:52:29 "} {
			if _, err := parseJob(jobPage(origin, id, "2026-12-18", bad), origin, id, now); !errors.Is(err, platform.ErrInvalidPortal) {
				t.Errorf("validThrough %q err = %v, want ErrInvalidPortal", bad, err)
			}
		}
	})
}
