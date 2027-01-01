package jsonld

import (
	"context"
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

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("testdata/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func TestJobPostingGraphRemoteAndBroken(t *testing.T) {
	posts, _, broken := parseHTML(fixture(t, "jobs.html"), "https://acme.test/careers", time.Now())
	if broken || len(posts) != 2 {
		t.Fatalf("posts=%+v broken=%v", posts, broken)
	}
	postingtest.Days(t, posts[:1], "jsonld.datePosted", "2026-11-01")
	if posts[0].RequisitionID != "REQ1" || posts[0].Locations[0].Country != "India" || posts[0].DescriptionPlain != "Build APIs with Go and PostgreSQL." || posts[1].Workplace != "remote" || posts[1].Locations[0].Country != "India" {
		t.Fatalf("%+v", posts)
	}
	posts, _, broken = parseHTML(fixture(t, "broken.html"), "https://acme.test/careers", time.Now())
	if !broken || len(posts) != 1 {
		t.Fatalf("posts=%+v broken=%v", posts, broken)
	}
}
func TestDiscoverySitemapRobotsCapAndIsolation(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("UA")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /jobs/private\nSitemap: /career-sitemap.xml\n"))
		case "/careers":
			_, _ = w.Write([]byte(`<a href="https://other.test/jobs/1">external</a><a href="/news">unrelated</a>`))
		case "/sitemap.xml":
			_, _ = w.Write([]byte(`<sitemapindex><sitemap><loc>/career-sitemap.xml</loc></sitemap></sitemapindex>`))
		case "/career-sitemap.xml":
			_, _ = w.Write([]byte(`<urlset><url><loc>/jobs/1</loc></url><url><loc>/news</loc></url></urlset>`))
		case "/jobs/1":
			_, _ = w.Write([]byte(fixture(t, "jobs.html")))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	mk := func() *httpclient.Client {
		return httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000})
	}
	res, err := Source{}.Fetch(ctx, mk(), platform.Board{Token: "https://acme.test/careers", PageCap: 4})
	if err != nil || len(res.Postings) != 2 || res.Truncated {
		t.Fatalf("cap %+v %v", res, err)
	}
	res, err = Source{}.Fetch(ctx, mk(), platform.Board{Token: "https://acme.test/careers", PageCap: 3})
	if err != nil || !res.Truncated || len(res.Postings) != 0 {
		t.Fatalf("cap %+v %v", res, err)
	}
	if strings.Contains(strings.Join(paths, ","), "/news") {
		t.Fatalf("unrelated page fetched: %v", paths)
	}
	_, err = Source{}.Fetch(ctx, mk(), platform.Board{Token: "https://acme.test/jobs/private"})
	if err != httpclient.ErrRobotsDisallowed && (err == nil || !strings.Contains(err.Error(), "disallows")) {
		t.Fatalf("robots %v", err)
	}
}
func TestMalformedObservationNeverAuthorizesExpiry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/sitemap.xml":
			w.WriteHeader(404)
		default:
			_, _ = w.Write([]byte(fixture(t, "broken.html")))
		}
	}))
	defer srv.Close()
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000}), platform.Board{Token: "https://acme.test/careers"})
	if err != nil || !res.Truncated || len(res.Postings) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
}
func TestCareerURLValidation(t *testing.T) {
	for _, raw := range []string{"http://acme.test/careers", "https://127.0.0.1/jobs", "https://localhost/jobs", "https://user:pass@acme.test/jobs", "https://in.linkedin.com/jobs", "https://naukri.com/jobs"} {
		if platform.ValidCareerURL(raw) {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestPublicationMetadataRequiresOwnURL(t *testing.T) {
	defer func() {
		if t.Failed() {
			fmt.Printf("::error title=%s::Synthetic publication fixture failed\n", t.Name())
		}
	}()
	const page = "https://jobs.example/jobs/1"
	const job = `{"@type":"JobPosting","url":"https://jobs.example/jobs/1","title":"Engineer","description":"Build APIs"}`
	for _, tc := range []struct{ data, want string }{
		{job, "2023-03-01"},
		{strings.Replace(job, "jobs/1", "jobs/2", 1), ""},
		{`{"@type":"ItemList","itemListElement":[` + job + `]}`, ""},
		{strings.Replace(job, `"description"`, `"datePosted":"2024-04-02","description"`, 1), "2024-04-02"},
		{strings.Replace(job, `"description"`, `"createdAt":1700000000000,"description"`, 1), "2023-03-01"},
	} {
		body := `<meta property="article:published_time" content="2023-03-01"><h1>Engineer</h1><script type="application/ld+json">` + tc.data + `</script>`
		jobs, broken := ParseJobPostings(body, page, time.Time{})
		if broken || len(jobs) != 1 {
			t.Fatal(jobs, broken)
		}
		got := ""
		if jobs[0].PostedAt != nil {
			got = jobs[0].PostedAt.Format(time.DateOnly)
		}
		if got != tc.want {
			t.Error(tc, got)
		}
	}
}

func TestValidityIncludesIndiaDay(t *testing.T) {
	now := time.Date(2026, 11, 28, 17, 0, 0, 0, time.UTC)
	job := map[string]any{"title": "Developer", "description": "Apply by 2026-11-01", "validThrough": "2026-11-28T01:00:00Z", "url": "https://example.test/jobs/42"}
	p, ok, broken := posting(job, "https://example.test", now)
	if !ok || broken || p.ApplyBy == nil || p.ApplyBy.Format(time.DateOnly) != "2026-11-28" {
		t.Fatalf("validity: %+v", p)
	}
	if _, ok, broken := posting(job, "https://example.test", now.Add(2*time.Hour)); ok || broken {
		t.Fatal("expired after India midnight")
	}
	job["datePosted"] = "2026-11-29"
	if kept, ok, broken := posting(job, "https://example.test", now.Add(2*time.Hour)); !ok || broken || kept.ApplyBy != nil {
		t.Fatal("inconsistent validity must not authorize expiry")
	}
}

func TestUnusableValidityKeepsCompleteJob(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, raw := range []string{"2099-12-31", "2026-11-01"} {
		body := fmt.Sprintf(`<script type="application/ld+json">{"@type":"JobPosting","title":"Developer","datePosted":"2026-11-15","validThrough":"%s","description":"Develop services","url":"https://example.test/jobs/42"}</script>`, raw)
		rows, _, broken := parseHTML(body, "https://example.test/jobs/42", now)
		if broken || len(rows) != 1 || rows[0].ApplyBy != nil || rows[0].DescriptionPlain != "Develop services" {
			t.Fatalf("%s: rows=%+v broken=%v", raw, rows, broken)
		}
	}
}
