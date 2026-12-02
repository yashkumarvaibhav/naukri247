package crawl

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestCatalogRefreshRules(t *testing.T) {
	check := func(name, platform, board string, limit, ok, truncated, notModified int, runErr string, want bool) {
		t.Helper()
		if got := CatalogRefresh(platform, board, limit, ok, truncated, notModified, runErr); got != want {
			t.Fatalf("%s: got %v want %v", name, got, want)
		}
	}
	check("full pass, no new listings required", "", "", 0, 3, 0, 0, "", true)
	check("not-modified only", "", "", 0, 0, 0, 138, "", true)
	check("not-modified with complete boards", "", "", 0, 10, 0, 20, "", true)
	check("partial board failures still have a complete observation", "", "", 0, 130, 5, 3, "", true)
	check("one truncated board does not hide another complete board", "", "", 0, 2, 1, 0, "", true)
	check("truncated-only is not a complete observation", "", "", 0, 4, 4, 0, "", false)
	check("no complete observation", "", "", 0, 0, 0, 0, "", false)
	check("run error", "", "", 0, 10, 0, 0, "timeout", false)
	check("platform only", "greenhouse", "", 0, 20, 0, 0, "", false)
	check("one board", "", "acme", 0, 1, 0, 0, "", false)
	check("limit", "", "", 2, 2, 0, 0, "", false)
	check("broken truncated count", "", "", 0, 1, 3, 0, "", false)
}

func TestWriterRecordsCatalogRefresh(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}}]}`))
	}))
	defer srv.Close()
	seedBoard := []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}}
	known := map[string]store.SourceInfo{"1": {Stored: true, JobType: "full-time"}}
	full := &fakeApply{known: known}
	sum, err := Run(context.Background(), Options{Client: testClient(), Applier: full, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard})
	if err != nil || full.runs != 1 || sum.BoardsOK != 1 || sum.BoardsFailed != 0 || sum.BoardsTruncated != 0 {
		t.Fatalf("sum=%s runs=%d err=%v", sum, full.runs, err)
	}
	if !full.run.CatalogRefresh || full.run.CatalogRefresh != CatalogRefresh("", "", 0, sum.BoardsOK, sum.BoardsTruncated, sum.BoardsNotModified, "") {
		t.Fatalf("full catalog refresh=%v summary=%s", full.run.CatalogRefresh, sum)
	}
	scoped := &fakeApply{known: known}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: scoped, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Platform: "greenhouse"})
	if err != nil || scoped.runs != 1 || sum.BoardsOK != 1 || scoped.run.CatalogRefresh {
		t.Fatalf("platform run refresh=%v sum=%s err=%v", scoped.run.CatalogRefresh, sum, err)
	}
	oneBoard := &fakeApply{known: known}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: oneBoard, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Board: "acme"})
	if err != nil || oneBoard.runs != 1 || sum.BoardsOK != 1 || oneBoard.run.CatalogRefresh {
		t.Fatalf("board run refresh=%v sum=%s err=%v", oneBoard.run.CatalogRefresh, sum, err)
	}
	limited := &fakeApply{known: known}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: limited, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Limit: 1})
	if err != nil || limited.runs != 1 || sum.BoardsOK != 1 || limited.run.CatalogRefresh {
		t.Fatalf("limited run refresh=%v sum=%s err=%v", limited.run.CatalogRefresh, sum, err)
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer down.Close()
	failed := &fakeApply{known: known}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: failed, BaseURL: down.URL, Out: io.Discard, Seeds: seedBoard})
	if err != nil || failed.runs != 1 || sum.BoardsFailed != 1 || sum.BoardsOK != 0 || failed.run.CatalogRefresh {
		t.Fatalf("failed run refresh=%v sum=%s err=%v", failed.run.CatalogRefresh, sum, err)
	}
	empty := &fakeApply{}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: empty, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Platform: "lever"})
	if err != nil || empty.runs != 0 || sum.BoardsOK != 0 || sum.BoardsFailed != 0 {
		t.Fatalf("empty sum=%s runs=%d err=%v", sum, empty.runs, err)
	}
}
