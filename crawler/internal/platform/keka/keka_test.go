package keka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/postingtest"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

// Keka tenants publish this robots.txt (checked 2026-11-06).
const tenantRobots = "User-agent: *\nDisallow: /\nAllow: /careers\nAllow: /careers/\n"

func fixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/active.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func client() *httpclient.Client {
	return httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000})
}

func serve(t *testing.T, status int, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("missing honest UA")
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(tenantRobots))
			return
		}
		if r.URL.Path != listPath {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestParseFixtureMapsFields(t *testing.T) {
	res, err := Parse(fixture(t), "https://acme.keka.com")
	if err != nil || res.Truncated || len(res.Postings) != 6 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	postingtest.Days(t, res.Postings, "publishedOn", "2026-11-04", "2026-11-03", "2026-11-02", "2026-11-01", "2026-11-01", "2026-10-30")
	p := res.Postings[0]
	if p.SourceJobID != "101" || p.RequisitionID != "ACME-12" || p.Title != "Senior Software Engineer" || p.Department != "Engineering" {
		t.Fatalf("identity %+v", p)
	}
	if p.ApplyURL != "https://acme.keka.com/careers/jobdetails/101" || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-11-04" {
		t.Fatalf("apply/posted %q %v", p.ApplyURL, p.PostedAt)
	}
	if p.Employment != "Full Time" || p.Experience != "5 - 7 Years" || p.NeedsDetail || !strings.Contains(p.DescriptionPlain, "Build Go services") {
		t.Fatalf("fields %+v", p)
	}
	if len(p.Locations) != 1 || p.Locations[0].City != "Pune" || p.Locations[0].Country != "IN" || p.Locations[0].Remote != nil || p.Workplace != "" {
		t.Fatalf("location %+v", p.Locations)
	}
	// Keka has no internship value: the title decides, "Full Time" never overrides it.
	if res.Postings[1].Employment != "" {
		t.Fatalf("intern employment %q", res.Postings[1].Employment)
	}
	remote := res.Postings[2]
	if remote.Employment != "Part Time" || remote.Workplace != "remote" || remote.Locations[0].Remote == nil || !*remote.Locations[0].Remote || remote.Locations[0].Country != "IN" {
		t.Fatalf("remote %+v", remote)
	}
	// Placeholder "." names and cities are dropped; the country stays.
	if l := res.Postings[5].Locations[0]; l.City != "" || l.Text != "" || l.Country != "IN" {
		t.Fatalf("placeholder %+v", l)
	}
}

func TestFetchUsesPublicListAnd304(t *testing.T) {
	body := fixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("missing honest UA")
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(tenantRobots))
			return
		}
		if r.Header.Get("If-None-Match") == `W/"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `W/"v1"`)
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	c := client()
	res, err := Source{}.Fetch(ctx, c, platform.Board{Token: "acme"})
	if err != nil || len(res.Postings) != 6 || res.ETag != `W/"v1"` {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if res.Postings[0].ApplyURL != "https://acme.keka.com/careers/jobdetails/101" {
		t.Fatalf("apply %s", res.Postings[0].ApplyURL)
	}
	res, err = Source{}.Fetch(ctx, c, platform.Board{Token: "acme", ETag: `W/"v1"`})
	if err != nil || !res.NotModified || res.ETag != `W/"v1"` {
		t.Fatalf("304 %+v %v", res, err)
	}
	if got := c.Metrics(); len(got) == 0 {
		t.Fatal("no metrics")
	}
}

func TestErrorPagesAndBadResponsesNeverLookEmpty(t *testing.T) {
	invalid := []byte("\xef\xbb\xbf<!DOCTYPE html><html><head><title>Invalid Tenant</title></head><body>Invalid Tenant</body></html>")
	for name, tc := range map[string]struct {
		status int
		body   []byte
	}{
		"invalid tenant 200": {200, invalid},
		"object":             {200, []byte(`{"jobs":[]}`)},
		"broken json":        {200, []byte(`[{"id":1,`)},
		"missing id":         {200, []byte(`[{"title":"Software Engineer"}]`)},
		"missing title":      {200, []byte(`[{"id":7}]`)},
		"not found":          {404, []byte(`not found`)},
		"server error":       {500, []byte(`oops`)},
	} {
		t.Run(name, func(t *testing.T) {
			srv := serve(t, tc.status, tc.body)
			_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme"})
			if err == nil {
				t.Fatal("accepted a bad response as a board")
			}
		})
	}
	t.Run("forbidden stops the board", func(t *testing.T) {
		srv := serve(t, 403, []byte(`<html>blocked</html>`))
		_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme"})
		if !errors.Is(err, httpclient.ErrForbidden) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("an empty list is a real empty board", func(t *testing.T) {
		srv := serve(t, 200, []byte(` [] `))
		res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme"})
		if err != nil || len(res.Postings) != 0 || res.Truncated {
			t.Fatalf("res=%+v err=%v", res, err)
		}
	})
}

func TestTooManyRequestsDoesNotBecomeAnEmptyBoard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(tenantRobots))
			return
		}
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000, MaxRetries: 0})
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "acme"})
	if !errors.Is(err, httpclient.ErrRetriesExhausted) {
		t.Fatalf("err=%v", err)
	}
}

func TestRobotsDisallowIsRespected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /careers/api/\n"))
			return
		}
		t.Errorf("fetched disallowed %s", r.URL.Path)
	}))
	defer srv.Close()
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme"})
	if !errors.Is(err, httpclient.ErrRobotsDisallowed) {
		t.Fatalf("err=%v", err)
	}
}

func TestCapMarksTruncated(t *testing.T) {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i <= MaxJobs; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"title":"Software Engineer","jobType":2,"jobLocations":[{"city":"Pune","countryCode":"IN"}]}`, i+1)
	}
	b.WriteByte(']')
	res, err := Parse([]byte(b.String()), "https://acme.keka.com")
	if err != nil || !res.Truncated || len(res.Postings) != MaxJobs {
		t.Fatalf("n=%d truncated=%v err=%v", len(res.Postings), res.Truncated, err)
	}
}

func TestRepeatedIDKeepsAllLocations(t *testing.T) {
	res, err := Parse([]byte(`[{"id":1,"title":"Software Engineer","jobLocations":[{"city":"Austin","countryCode":"US"}]},{"id":1,"title":"Software Engineer","jobLocations":[{"city":"Pune","countryCode":"IN"}]}]`), "https://acme.keka.com")
	if err != nil || len(res.Postings) != 1 || len(res.Postings[0].Locations) != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestEmployment(t *testing.T) {
	for _, tc := range []struct{ jobType, title, text, want string }{
		{"2", "Senior Software Engineer", "", "Full Time"},
		{"1", "Software Engineer", "", "Part Time"},
		{"2", "Software Engineering Intern", "", ""},
		{"2", "Contract Java Developer", "", ""},
		{"2", "Software Engineer", "This is an internship for students.", ""},
		{"", "Software Engineer", "", ""},
		{"9", "Software Engineer", "", ""},
	} {
		if got := Employment(tc.jobType, tc.title, tc.text); got != tc.want {
			t.Errorf("Employment(%q,%q)=%q want %q", tc.jobType, tc.title, got, tc.want)
		}
	}
}

func TestPublishedOnSentinelStaysUnknown(t *testing.T) {
	res, err := Parse([]byte(`[
		{"id":1,"title":"Software Engineer","description":"<p>Build Go APIs.</p>","jobLocations":[{"city":"Pune","countryCode":"IN"}],"publishedOn":"0001-01-01T00:00:00","publishedSinceDays":739955},
		{"id":2,"title":"Backend Engineer","description":"<p>Build Go APIs.</p>","jobLocations":[{"city":"Pune","countryCode":"IN"}],"publishedOn":"0001-01-01T00:00:00Z"},
		{"id":3,"title":"Platform Engineer","description":"<p>Build Go APIs.</p>","jobLocations":[{"city":"Pune","countryCode":"IN"}],"publishedOn":"2026-08-27T04:53:28.6Z","publishedSinceDays":101}
	]`), "https://acme.keka.com")
	if err != nil || len(res.Postings) != 3 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if res.Postings[0].PostedAt != nil || res.Postings[1].PostedAt != nil {
		t.Fatalf("sentinel dates %+v %+v", res.Postings[0].PostedAt, res.Postings[1].PostedAt)
	}
	if res.Postings[2].PostedAt == nil || res.Postings[2].PostedAt.UTC().Format(time.RFC3339Nano) != "2026-08-27T04:53:28.6Z" {
		t.Fatalf("real date %v", res.Postings[2].PostedAt)
	}
}

func TestFixtureIsSanitised(t *testing.T) {
	var jobs []map[string]any
	if err := json.Unmarshal(fixture(t), &jobs); err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		blob, _ := json.Marshal(j)
		if strings.Contains(string(blob), "@") {
			t.Fatalf("fixture carries an address: %s", blob)
		}
	}
}

func TestRepeatedOpeningPublication(t *testing.T) {
	r, err := Parse([]byte(`[{"id":913,"title":"Data Engineer","publishedOn":"2025-10-01"},{"id":913,"title":"Data Engineer","publishedOn":"2025-04-01"},{"id":914,"title":"QA Engineer","publishedOn":"2020-04-01"}]`), "https://mosspond.example")
	if err != nil || len(r.Postings) != 2 {
		t.Fatal(err, r)
	}
	p := r.Postings[0]
	if p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2025-04-01" || !strings.Contains(p.DateEvidence, "reposted") {
		t.Fatal(p)
	}
}

func TestDescriptionDayBeforePublishedAge(t *testing.T) {
	p := job{Title: "Data Engineer", JobNumber: "A-41", PublishedSinceDays: json.RawMessage("30"),
		Description: "<p>Published on:</p><p>21st July, 2024.</p><p>Joining date: 2024-10-01</p>"}.posting("41", "https://acme.keka.com")
	f := p.ResolveDate(time.Date(2024, 9, 1, 0, 0, 0, 0, time.UTC))
	if f == nil || f.Approximate || f.Date != "2024-07-21" || f.Source != "label" || p.PostedAt == nil || p.SourceJobID != "41" || p.RequisitionID != "A-41" {
		fmt.Printf("::error title=%s::Expected the job description day before the rounded age\n", t.Name())
		t.Fatalf("%+v, %+v", p, f)
	}
}
