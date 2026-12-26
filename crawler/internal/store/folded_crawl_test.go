package store_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestQuillRefreshBefore304(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	board := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: "greenhouse", Token: "quill"}
	_, id, err := st.EnsureBoard(ctx, board.Company, board.Domain, board.Platform, board.Token, "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, `UPDATE jobs.boards SET rules_version='4',etag='"same"' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		if r.Header.Get("If-None-Match") != "" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"same"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[]}`))
	}))
	defer srv.Close()
	for i := 0; i < 2; i++ {
		sum, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, board.Platform, board))
		if err != nil || sum.BoardsFailed != 0 || sum.BoardsNotModified != i {
			t.Fatalf("pass %d %s %v", i, sum.String(), err)
		}
	}
}
