package store_test

import (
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
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestCandidateWarmPlacesAndDates(t *testing.T) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.CareerPage, Site: "links", Token: "https://fable.test/work"}
	company, board, err := st.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, "", b.Site, "", false)
	if err != nil {
		t.Fatal(err)
	}
	const list = `<a href="/jobs/world">Backend Engineer</a><a href="/jobs/uk">Data Engineer</a>`
	var extra atomic.Bool
	var reads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/work":
			_, _ = io.WriteString(w, list)
			if extra.Load() {
				for i := range careerpage.MaxDetails {
					_, _ = fmt.Fprintf(w, `<a href="/jobs/new-%d">Software Engineer</a>`, i)
				}
			}
		default:
			if !strings.HasPrefix(r.URL.Path, "/jobs/new-") {
				t.Errorf("unchanged detail requested: %s", r.URL.Path)
			}
			reads.Add(1)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	opt := dateCrawlOptions(st, srv.URL, b.Platform, b)
	src := careerpage.Source{Known: func(*platform.Posting) bool { return true }}
	res, err := src.Fetch(platform.WithBaseURL(ctx, srv.URL), opt.Client, platform.Board{Token: b.Token, Site: b.Site})
	if err != nil || len(res.Postings) != 2 {
		t.Fatalf("fixture rows=%d err=%v", len(res.Postings), err)
	}
	stamp := time.Date(2024, 7, 21, 0, 0, 0, 0, time.UTC)
	in := store.ApplyInput{CompanyID: company, BoardID: board, Company: b.Company, Platform: b.Platform, RawLocations: map[string]string{}}
	for _, p := range res.Postings {
		raw := "Remote worldwide"
		if strings.HasSuffix(p.ApplyURL, "/uk") {
			raw = "Anywhere in UK"
		}
		in.RawLocations[p.SourceJobID] = raw
		in.Postings = append(in.Postings, store.Posting{
			SourceJobID: p.SourceJobID, Title: p.Title, ListSignature: p.ListSignature,
			ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyURL, WorkMode: "remote", RemoteScope: "worldwide",
			JobType: "full-time", Domains: []string{"software_it"}, Subdomains: []string{"software_general"},
			HasPlain: true, Plain: p.Title + " building services.", PostedAt: &stamp,
			DateFact: &platform.DateFact{Kind: "posted", Source: "jsonld.datePosted", Precision: "day", Date: "2024-07-21"},
		})
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	for pass := range 2 {
		extra.Store(pass == 1)
		sum, err := crawl.Run(ctx, dateCrawlOptions(st, srv.URL, b.Platform, b))
		if err != nil || sum.BoardsOK != 1 || sum.Kept != 1 || sum.DropLocation != 1 || reads.Load() != int32(pass*careerpage.MaxDetails) {
			t.Errorf("pass=%d kept=%d dropped=%d details=%d err=%v", pass, sum.Kept, sum.DropLocation, reads.Load(), err)
		}
		var intact bool
		err = db.QueryRow(ctx, `
			SELECT count(*)=2 AND count(*) FILTER (WHERE s.raw_location='Anywhere in UK')=1
				AND bool_and((s.raw_location=CASE WHEN s.apply_url LIKE '%/uk' THEN 'Anywhere in UK' ELSE 'Remote worldwide' END
				AND j.posted_at=$1 AND s.source_posted_at=$1 AND s.date_fact=j.date_fact
				AND j.date_fact->>'kind'='posted' AND j.date_fact->>'source'='jsonld.datePosted'
				AND j.date_fact->>'precision'='day' AND j.date_fact->>'date'='2024-07-21') IS TRUE)
			FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id WHERE s.board_id=$2`, stamp, board).Scan(&intact)
		if err != nil || !intact {
			t.Errorf("pass=%d original places or publication changed: %v", pass, err)
		}
	}
}
