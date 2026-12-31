package lever

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestFetchIncludesDescription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		if r.URL.Query().Get("mode") != "json" {
			t.Errorf("mode %s", r.URL.RawQuery)
		}
		w.Header().Set("ETag", `"L"`)
		_, _ = w.Write([]byte(`[{"id":"abc","text":"Backend Engineer","categories":{"commitment":"Full-time","department":"Engineering","team":"Platform","location":"Bangalore","allLocations":["Bangalore","Hyderabad"]},"description":"<p>Build</p>","descriptionPlain":"Build services","lists":[{"text":"Requirements","content":"<li>Go</li>"}],"applyUrl":"https://jobs.lever.co/acme/abc/apply","createdAt":1700000000000,"country":"IN","workplaceType":"hybrid"}]`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 1 || res.Postings[0].NeedsDetail || res.Postings[0].DescriptionPlain == "" {
		t.Fatalf("%+v", res.Postings)
	}
	if res.Postings[0].DescriptionPlain == "" || len(res.Postings[0].Locations) != 2 {
		t.Fatalf("%+v", res.Postings[0])
	}
	if p := res.Postings[0]; p.PostedAt == nil || p.PostedAt.UnixMilli() != 1700000000000 || p.DateEvidence != "lever.createdAt" {
		t.Fatal(p)
	}
	if res.Postings[0].Employment != "Full-time" || res.Postings[0].Department != "Engineering" || res.Postings[0].Team != "Platform" {
		t.Fatalf("employment %q department %q team %q", res.Postings[0].Employment, res.Postings[0].Department, res.Postings[0].Team)
	}
}

func TestPreferPublished(t *testing.T) {
	p := lvJob{PublishedAt: "2024-01-02", CreatedAt: "1700000000000"}.posting()
	if p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2024-01-02" || p.DateEvidence != "lever.publishedAt" {
		t.Fatal(p)
	}
}

func TestListCellDisplay(t *testing.T) {
	j := lvJob{Plain: "Opening", Additional: "Pune"}
	j.Lists = append(j.Lists, struct {
		Text    string `json:"text"`
		Content string `json:"content"`
	}{"Qualifications", "<td>Education</td><td>Diploma</td>"})
	p := j.posting()
	if p.DescriptionPlain != "Opening\nQualifications\nEducationDiploma\nPune" || p.DescriptionDisplay != "Opening\nQualifications\nEducation Diploma\nPune" {
		t.Fatalf("%q / %q", p.DescriptionPlain, p.DescriptionDisplay)
	}
}
