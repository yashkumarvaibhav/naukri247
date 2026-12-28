package store_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

const quillFour = `{"id":"4","title":"Engineer 4","url":"/jobs/4","location":"Pune","datePosted":"2024-02-01T18:30:00Z"}`
const quillFive = `{"id":"5","title":"Engineer 5","url":"/jobs/5","location":"Pune","postingDate":"2024-05-02","updatedAt":"2024-02-01T18:30:00Z"}`

func quillList(rows string) string {
	return `{"total":99,"jobs":[` + rows + `]}`
}

func quillReader(t *testing.T, st *store.Store) (seed.Board, func() crawl.Options, *atomic.Value, *atomic.Int32) {
	t.Helper()
	var body atomic.Value
	body.Store(quillList(quillFour + "," + quillFive))
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/careers":
			calls.Add(1)
			_, _ = io.WriteString(w, body.Load().(string))
		default:
			t.Errorf("unexpected route %s", r.URL.RequestURI())
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: platform.CareerPage, Token: "https://quill.test/careers", Site: "json", Tenant: "https://quill.test/jobs"}
	return b, func() crawl.Options { return dateCrawlOptions(st, server.URL, b.Platform, b) }, &body, &calls
}

func TestPartialJSONDefaultRefusesAndReportsDuplicate(t *testing.T) {
	st, db := store.LegacyCrawlTestStore(t)
	b, options, body, calls := quillReader(t, st)
	for _, duplicate := range []bool{false, true} {
		want := "partial_list"
		if duplicate {
			body.Store(quillList(quillFour + "," + quillFive + "," + quillFour))
			want = "duplicate"
		}
		rows, err := crawl.PublicationBatch(t.Context(), st, options(), b, 3, 0, 2, true)
		if err != nil || len(rows) != 2 || rows[0].Status != want || rows[1].Status != "partial_list" || rows[0].Eligible() || rows[1].Eligible() {
			fmt.Printf("::error title=%s::Expected %s and partial_list on incomplete JSON\n", t.Name(), want)
			t.Fatal(rows, err)
		}
	}
	var untouched bool
	if err := db.QueryRow(t.Context(), `SELECT NOT EXISTS(SELECT FROM jobs.publication_undo)
 AND (SELECT count(*) FROM jobs.published_job_dates WHERE id IN (4,5) AND effective_posted_at IS NULL)=2`).Scan(&untouched); err != nil || !untouched || calls.Load() != 2 {
		t.Fatal(untouched, err, calls.Load())
	}
}
