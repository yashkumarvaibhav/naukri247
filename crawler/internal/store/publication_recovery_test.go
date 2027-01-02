package store_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestStoredCareerCardAndRecovery(t *testing.T) {
	defer func() {
		if t.Failed() {
			fmt.Printf("::error title=%s::Synthetic publication fixture failed\n", t.Name())
		}
	}()
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	var mode, calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/work":
			action := "<button>Apply now</button>"
			if mode.Load() > 0 {
				action = `<a href="/job?id=8">View More</a>`
			}
			switch mode.Load() {
			case 4:
				action = `<a href="/work/8">Apply now</a>`
			case 5:
				action = `<a href="/work/8">View &amp; Apply</a>`
			case 6:
				action = `<a href="/work/8">Apply →</a>`
			}
			_, _ = io.WriteString(w, `<div><div>Backend Engineer</div><p>Location: Pune</p>`+action+`</div>`)
		case "/job?id=8", "/work/8":
			calls.Add(1)
			if mode.Load() == 4 {
				_, _ = io.WriteString(w, "<h1>Backend Engineer</h1><form>Submit application</form>")
				return
			}
			if mode.Load() == 6 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			date := ""
			switch mode.Load() {
			case 2:
				date = "<p>Posted on 2020-03-04</p>"
			case 3:
				date = "<p>Posted on 2026-11-21</p>"
			}
			_, _ = io.WriteString(w, "<h1>Backend Engineer</h1>"+date+"<p>Location: Pune</p><p>Experience: 3-5 years</p><p>Requirements: Build Go APIs with PostgreSQL and AWS. Maintain database migrations, monitor service performance and investigate errors.</p><button>Apply now</button>")
		default:
			t.Errorf("unexpected route %s", r.URL.RequestURI())
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Token: "https://careers.lilac.example/work", Site: "page"}
	options := func() crawl.Options { return dateCrawlOptions(st, server.URL, b.Platform, b) }
	run := func() {
		got, err := crawl.Run(ctx, options())
		if err != nil || got.BoardsOK != 1 || got.BoardsTruncated != 0 {
			t.Fatalf("%+v %v", got, err)
		}
	}
	run()
	var job, source, board int64
	var key string
	if err := db.QueryRow(ctx, "SELECT job_id,id,board_id,source_job_id FROM jobs.job_sources").Scan(&job, &source, &board, &key); err != nil {
		t.Fatal(err)
	}
	pinPublication(t, db, ctx, job)
	if _, err := db.Exec(ctx, "INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES ($1,'review','fixture')", job); err != nil {
		t.Fatal(err)
	}
	mode.Store(1)
	run()
	run()
	if calls.Load() != 1 {
		t.Fatal("cache", calls.Load())
	}
	var checked, okAt, first time.Time
	var body []byte
	var address string
	if err := db.QueryRow(ctx, `SELECT s.last_seen_at,b.last_ok_at,j.first_seen_at,j.description,j.apply_url
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.boards b ON b.id=s.board_id JOIN jobs.publication_holds h ON h.job_id=j.id AND h.active AND h.batch_id='fixture'
 WHERE s.id=$1 AND j.id=$2 AND s.source_job_id=$3 AND (SELECT count(*) FROM jobs.jobs)=1 AND j.experience_min=3`, source, job, key).Scan(&checked, &okAt, &first, &body, &address); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(address, "?id=8") || !strings.Contains(gunzipDescription(t, body), "PostgreSQL") {
		t.Fatal(address)
	}
	if _, err := db.Exec(ctx, "UPDATE jobs.job_sources SET missed_runs=1"); err != nil {
		t.Fatal(err)
	}
	audit := func(apply bool, want string) {
		rows, err := crawl.PublicationBatch(ctx, st, options(), b, board, 0, 1, apply)
		if err != nil || len(rows) != 1 || rows[0].Status != want || rows[0].JobID != job || rows[0].SourceID != source || rows[0].Evidence == "" {
			t.Fatalf("%+v %v", rows, err)
		}
	}
	mode.Store(3)
	audit(false, "after_first_seen")
	mode.Store(2)
	audit(false, "fill")
	var unknown bool
	if err := db.QueryRow(ctx, "SELECT posted_at IS NULL FROM jobs.jobs WHERE id=$1", job).Scan(&unknown); err != nil || !unknown {
		t.Fatal("preview wrote", err)
	}
	audit(true, "fill")
	audit(true, "unchanged")
	var consistent bool
	if err := db.QueryRow(ctx, `SELECT j.posted_at=s.source_posted_at AND q.posted_on=DATE '2020-03-04' AND s.missed_runs=1 AND s.last_seen_at=$1 AND b.last_ok_at=$2 AND j.first_seen_at=$3
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.boards b ON b.id=s.board_id WHERE s.id=$4`, checked, okAt, first, source).Scan(&consistent); err != nil || !consistent {
		t.Fatal("date or observation drift", err)
	}

	var batch int64
	if err := db.QueryRow(ctx, "SELECT batch_id FROM jobs.publication_undo WHERE source_id=$1", source).Scan(&batch); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		var n int
		if err := db.QueryRow(ctx, "SELECT jobs.undo_publication($1,$2)", board, batch).Scan(&n); err != nil || n != want {
			t.Fatal(n, err)
		}
	}
	if err := db.QueryRow(ctx, `SELECT j.posted_at IS NULL AND s.source_posted_at IS NULL AND q.posted_on IS NULL AND j.date_fact IS NULL AND s.date_fact IS NULL AND j.first_seen_at=$1 AND s.last_seen_at=$2 AND s.missed_runs=1
 FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.job_search q ON q.job_id=j.id WHERE s.id=$3`, first, checked, source).Scan(&consistent); err != nil || !consistent {
		t.Fatal("undo", err)
	}
	audit(true, "fill")

	// A changed card can move between inline and proved details without
	// changing the hold or recreating the source. Read each warm state twice.
	for _, step := range []struct {
		mode      int32
		wantCalls int32
		wantURL   string
		wantText  string
	}{
		{4, 1, b.Token, "Apply now"},
		{5, 1, "https://careers.lilac.example/work/8", "PostgreSQL"},
		{6, 2, "https://careers.lilac.example/work/8", "PostgreSQL"},
	} {
		mode.Store(step.mode)
		calls.Store(0)
		run()
		run()
		if calls.Load() != step.wantCalls {
			t.Fatalf("mode %d requests %d", step.mode, calls.Load())
		}
		if err := db.QueryRow(ctx, `SELECT j.apply_url,j.description
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.publication_holds h ON h.job_id=j.id AND h.active AND h.batch_id='fixture'
 WHERE s.id=$1 AND j.id=$2 AND s.source_job_id=$3 AND j.first_seen_at=$4 AND j.posted_at='2020-03-04T00:00:00Z'::timestamptz
 AND (SELECT count(*) FROM jobs.job_sources)=1`, source, job, key, first).Scan(&address, &body); err != nil {
			t.Fatalf("mode %d: %v", step.mode, err)
		}
		if address != step.wantURL || !strings.Contains(gunzipDescription(t, body), step.wantText) {
			t.Fatalf("mode %d: %s %s", step.mode, address, gunzipDescription(t, body))
		}
	}
}
