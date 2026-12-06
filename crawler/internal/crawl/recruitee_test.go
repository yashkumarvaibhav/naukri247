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

func TestRecruiteeXMLPassesThroughTheCrawler(t *testing.T) {
	body, err := os.ReadFile("../platform/recruitee/testdata/offers.xml")
	if err != nil {
		t.Fatal(err)
	}
	var feeds int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Careers-Sites-Token") != "" {
			t.Error("credential header")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /api/offers.xml\nDisallow: /\n")
		case "/api/offers.xml":
			feeds++
			_, _ = w.Write(body)
		default:
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	boards := []seed.Board{{
		Company: "Acme Labs", Domain: "acme.example", Platform: platform.Recruitee,
		Token: "acme.recruitee.com",
	}}
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: boards,
	})
	if err != nil || feeds != 1 || sum.BoardsOK != 1 || sum.BoardsFailed != 0 || sum.Kept != 3 ||
		sum.DropLocation != 2 || sum.DropTech != 1 || len(fake.postings) != 3 {
		t.Fatalf("feeds=%d sum=%+v rows=%d err=%v", feeds, sum, len(fake.postings), err)
	}
	got := map[string]store.Posting{}
	for _, p := range fake.postings {
		got[p.SourceJobID] = p
		if p.ApplyNorm == "" || p.PostedAt == nil {
			t.Fatalf("missing link or date: %+v", p)
		}
	}
	onsite, remote, world := got["5100670"], got["5849789"], got["5000001"]
	if onsite.Title != "Software Engineer" || onsite.WorkMode != "onsite" || len(onsite.Locations) == 0 || onsite.Locations[0] != "Mumbai" {
		t.Fatalf("onsite %+v", onsite)
	}
	if remote.WorkMode != "remote" || remote.Locations[0] != "Bengaluru" {
		t.Fatalf("remote %+v", remote)
	}
	if world.WorkMode != "remote" || world.RemoteScope != "worldwide" {
		t.Fatalf("worldwide %+v", world)
	}
	for _, id := range []string{"5000002", "5000003", "5000004", "5000005", "5000006"} {
		if _, ok := got[id]; ok {
			t.Fatalf("kept %s", id)
		}
	}
	lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Seeds: boards})
	if err != nil || len(lines) != 1 || lines[0].Status != "ok" || lines[0].Tech != 1 || lines[0].Total != 6 {
		t.Fatalf("verify=%+v err=%v", lines, err)
	}
}
