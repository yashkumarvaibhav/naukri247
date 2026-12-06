package crawl

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestTeamtailorRSSPassesThroughTheCrawler(t *testing.T) {
	body, err := os.ReadFile("../platform/teamtailor/testdata/root-jobs.rss")
	if err != nil {
		t.Fatal(err)
	}
	var feeds int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/jobs.rss":
			if r.URL.RawQuery != "offset=0&per_page=100" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			feeds++
			_, _ = w.Write(body)
		default:
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	boards := []seed.Board{{
		Company: "Northwind", Domain: "northwind.example", Platform: platform.Teamtailor,
		Token: "https://careers.northwind.example/jobs.rss",
	}}
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: boards,
	})
	if err != nil || feeds != 1 || sum.BoardsOK != 1 || sum.BoardsFailed != 0 || sum.Kept != 1 ||
		sum.DropLocation != 1 || sum.DropTech != 0 || len(fake.postings) != 1 {
		t.Fatalf("feeds=%d sum=%+v rows=%d err=%v", feeds, sum, len(fake.postings), err)
	}
	got := fake.postings[0]
	india := false
	for _, city := range got.Locations {
		if city == "Bengaluru" {
			india = true
		}
	}
	if got.SourceJobID != "11111111-1111-4111-8111-111111111111" || got.Title != "Backend Engineer" ||
		got.WorkMode != "hybrid" || !india || got.PostedAt == nil {
		t.Fatalf("%+v", got)
	}
	lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Seeds: boards})
	if err != nil || len(lines) != 1 || lines[0].Status != "ok" || lines[0].Tech != 1 || lines[0].Total != 2 || lines[0].India != 1 || lines[0].BoardName != "Northwind" {
		t.Fatalf("verify=%+v err=%v", lines, err)
	}
}
