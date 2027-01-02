package store_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestPlaceMarkRecovery(t *testing.T) {
	for _, kind := range []string{platform.SuccessFactors, platform.CareerPage} {
		t.Run(kind, func(t *testing.T) { checkPlaceMarkRecovery(t, kind, "India (Noida)") })
	}
	t.Run("worldwide", func(t *testing.T) { checkPlaceMarkRecovery(t, platform.CareerPage, "Remote (Global)") })
}

// Publish both rows with real reader signatures, then reproduce the v7 board
// transaction which hid them. Neither list contains the job's actual place.
func checkPlaceMarkRecovery(t *testing.T, kind, label string) {
	ctx := t.Context()
	st, db := store.CrawlTestStore(t)
	b := seed.Board{Company: "Fern", Domain: "fern.test", Platform: kind, Token: "jobs.fern.test"}
	links := kind == platform.CareerPage
	if links {
		b.Token = "https://jobs.fern.test/work"
		b.Site = "links"
	}
	company, board, err := st.EnsureBoard(ctx, b.Company, b.Domain, kind, b.Token, "", b.Site, "", false)
	if err != nil {
		t.Fatal(err)
	}
	var marked atomic.Bool
	var localReads, foreignReads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/work":
			fmt.Fprint(w, `<a href="/jobs/101">Software Engineer</a><a href="/jobs/102">Data Engineer</a><a rel="next" href="?page=2">Next</a>`)
		case "/search/":
			fmt.Fprint(w, "<html></html>")
		case "/sitemap.xml":
			fmt.Fprint(w, `<urlset><url><loc>https://jobs.fern.test/job/Software-Engineer/101/</loc></url><url><loc>https://jobs.fern.test/job/Data-Engineer/102/</loc></url></urlset>`)
		case "/jobs/101", "/job/Software-Engineer/101/":
			localReads.Add(1)
			if links {
				fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","description":"Requirements: Build Go APIs and write software. Design data models, maintain integration tests and investigate request failures. Apply now","jobLocation":{"name":%q,"address":{"addressLocality":"Austin","addressCountry":"USA"}}}</script>`, label)
			} else {
				fmt.Fprint(w, `<h1>Software Engineer</h1><span itemprop="jobLocation">France - Puteaux, Germany - Frankfurt, India - Pune, Romania - Bucharest</span><div itemprop="description">Build Go APIs and write software.</div>`)
			}
		case "/jobs/102", "/job/Data-Engineer/102/":
			foreignReads.Add(1)
			place := "Mumbai, India"
			if marked.Load() {
				place = "London, GB"
			}
			if links {
				fmt.Fprintf(w, `<h1>Data Engineer</h1>Location: %s<br>Requirements: Design SQL data pipelines in Python. Maintain reporting tables, monitor ingestion and test data transformations. Apply now`, place)
			} else {
				fmt.Fprintf(w, `<h1>Data Engineer</h1><span itemprop="jobLocation">%s</span><div itemprop="description">Design SQL data pipelines in Python.</div>`, place)
			}
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	run := func() crawl.Summary {
		t.Helper()
		client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, EnterpriseGap: time.Nanosecond, Sleep: func(context.Context, time.Duration) error { return nil }})
		sum, err := crawl.Run(ctx, crawl.Options{Seeds: []seed.Board{b}, Applier: st, Client: client, BaseURL: srv.URL, Out: io.Discard, CareerPages: 1})
		if err != nil || sum.BoardsFailed != 0 {
			t.Fatalf("crawl %s: %v", sum.String(), err)
		}
		return sum
	}
	if first := run(); first.New != 2 {
		t.Fatalf("initial publication: %s", first.String())
	}
	type source struct {
		id             int64
		key, signature string
	}
	lookup := func(suffix string) source {
		t.Helper()
		var s source
		if err := db.QueryRow(ctx, `SELECT p.id,s.source_job_id,split_part(s.list_signature,'@',1)
			FROM jobs.published_jobs p JOIN jobs.job_sources s ON s.job_id=p.id
			WHERE s.board_id=$1 AND s.source_job_id LIKE $2`, board, "%"+suffix).Scan(&s.id, &s.key, &s.signature); err != nil || s.signature == "" {
			t.Fatalf("published %s: %+v %v", suffix, s, err)
		}
		return s
	}
	local, foreign := lookup("101"), lookup("102")
	if local.id == foreign.id {
		t.Fatal("unexpected merge")
	}
	in := store.ApplyInput{CompanyID: company, BoardID: board, Company: b.Company, Platform: kind}
	for _, s := range []source{local, foreign} {
		in.PresentSourceIDs = append(in.PresentSourceIDs, s.key)
		in.ListExcluded = append(in.ListExcluded, "location:"+s.signature)
		in.ScopeUpdates = append(in.ScopeUpdates, store.ScopeUpdate{SourceJobID: s.key, ReplaceGeography: true, WorkMode: "unknown", Domains: []string{"software_it"}, Subdomains: []string{"software_general"}})
	}
	if !links { // Two rows are less than half the prior sitemap count.
		in.ListExcluded = append(in.ListExcluded, "sf-sitemap-count:9")
	}
	if _, err := st.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE jobs.boards SET rules_version='7' WHERE id=$1", board); err != nil {
		t.Fatal(err)
	}
	visible := func(id int64) bool {
		t.Helper()
		var show bool
		if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT FROM jobs.published_jobs WHERE id=$1)", id).Scan(&show); err != nil {
			t.Fatal(err)
		}
		return show
	}
	if visible(local.id) || visible(foreign.id) {
		t.Fatal("v7 marks did not hide both jobs")
	}
	marked.Store(true)
	localReads.Store(0)
	foreignReads.Store(0)
	for pass := 1; pass <= 2; pass++ {
		sum := run()
		_, v, err := st.BoardETag(ctx, board)
		if err != nil || v != "7" || sum.BoardsTruncated != 1 {
			t.Fatalf("pass %d expected partial board v7, got %q %s %v", pass, v, sum.String(), err)
		}
		// Published sitemap jobs remain subject to the normal 40-job live check.
		if foreignReads.Load() != 1 || (pass == 1 || links) && localReads.Load() != 1 || !visible(local.id) || visible(foreign.id) || sum.New != 0 {
			t.Fatalf("pass %d reads=%d/%d published=%v/%v %s", pass, localReads.Load(), foreignReads.Load(), visible(local.id), visible(foreign.id), sum.String())
		}
		if label == "Remote (Global)" {
			var scope string
			if err := db.QueryRow(ctx, "SELECT remote_scope FROM jobs.jobs WHERE id=$1", local.id).Scan(&scope); err != nil || scope != "worldwide" {
				t.Fatalf("pass %d scope %q %v", pass, scope, err)
			}
		}
		if got := lookup("101"); got != local {
			t.Fatalf("identity changed: %+v -> %+v", local, got)
		}
		marks, err := st.ListExclusions(ctx, board)
		prefix := "location-rules:" + filter.RulesVersion + ":"
		if err != nil || slices.Contains(marks, "location:"+local.signature) || slices.Contains(marks, prefix+local.signature) ||
			!slices.Contains(marks, "location:"+foreign.signature) || !slices.Contains(marks, prefix+foreign.signature) {
			t.Fatalf("pass %d rollback marks=%v err=%v", pass, marks, err)
		}
		for _, m := range marks {
			if strings.HasPrefix(m, "location:") && m != "location:"+foreign.signature {
				t.Fatalf("unexpected location mark %q", m)
			}
		}
	}
}
