package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestCatalogRefreshRules(t *testing.T) {
	tests := []struct {
		name      string
		scheduled int
		sum       Summary
		want      bool
	}{
		{"truncation puts the pass below half", 100, Summary{BoardsOK: 50, BoardsTruncated: 1}, false},
		{"304 brings the pass to half", 100, Summary{BoardsOK: 50, BoardsTruncated: 1, BoardsNotModified: 1}, true},
		{"304 alone qualifies", 3, Summary{BoardsNotModified: 3}, true},
		{"odd total rounds the minimum up", 3, Summary{BoardsOK: 1}, false},
		{"odd total reaches the minimum", 3, Summary{BoardsOK: 2}, true},
		{"truncated only", 4, Summary{BoardsOK: 4, BoardsTruncated: 4}, false},
		{"empty selection", 0, Summary{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := catalogRefresh(Options{}, tt.scheduled, tt.sum); got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestWriterUsesAllScheduledBoardsForCatalogRefresh(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/boards/failed-") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[]}`))
	}))
	defer srv.Close()
	for _, tt := range []struct {
		name      string
		completed int
		want      bool
	}{
		{"49 percent", 49, false},
		{"50 percent", 50, true},
		{"100 percent", 100, true},
		{"all failed", 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const scheduled = 100
			boards := make([]seed.Board, 0, scheduled)
			for i := range scheduled {
				prefix := "complete"
				if i >= tt.completed {
					prefix = "failed"
				}
				token := fmt.Sprintf("%s-%d", prefix, i)
				boards = append(boards, seed.Board{Company: token, Domain: token + ".test", Platform: "greenhouse", Token: token})
			}
			fake := &fakeApply{}
			sum, err := Run(context.Background(), Options{
				Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: boards,
			})
			if err != nil || fake.runs != 1 || sum.BoardsOK != tt.completed ||
				sum.BoardsFailed != scheduled-tt.completed || sum.New != 0 || fake.run.CatalogRefresh != tt.want {
				t.Fatalf("refresh=%v runs=%d sum=%s err=%v", fake.run.CatalogRefresh, fake.runs, sum, err)
			}
		})
	}
}

func TestWriterSkipsScopedCatalogRefresh(t *testing.T) {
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
	scoped := &fakeApply{known: known}
	sum, err := Run(context.Background(), Options{Client: testClient(), Applier: scoped, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Platform: "greenhouse"})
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
	empty := &fakeApply{}
	sum, err = Run(context.Background(), Options{Client: testClient(), Applier: empty, BaseURL: srv.URL, Out: io.Discard, Seeds: seedBoard, Platform: "lever"})
	if err != nil || empty.runs != 0 || sum.BoardsOK != 0 || sum.BoardsFailed != 0 {
		t.Fatalf("empty sum=%s runs=%d err=%v", sum, empty.runs, err)
	}
}
