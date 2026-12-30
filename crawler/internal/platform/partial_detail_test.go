package platform_test

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/zohorecruit"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

// Exercise the actual queue, confirmations and expiry in the disposable
// PostgreSQL service of the remaining-packages Actions job.
type detailBoard struct {
	board seed.Board
	st    *store.Store
	db    *pgx.Conn
	id    int64
}

func newDetailBoard(t *testing.T, board seed.Board) detailBoard {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("requires the Actions PostgreSQL service")
	}
	ctx := t.Context()
	dsn := os.Getenv("DATABASE_URL")
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Host != "localhost" || cfg.Database != "naukri247" {
		t.Fatal("expected the disposable crawler test database")
	}
	st, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	_, id, err := st.EnsureBoard(ctx, board.Company, board.Domain, board.Platform, board.Token, "", board.Site, "", false)
	if err != nil {
		t.Fatal(err)
	}
	return detailBoard{board, st, db, id}
}

func (b detailBoard) run(t *testing.T, handler http.HandlerFunc, truncated, expired int) crawl.Summary {
	t.Helper()
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			fmt.Fprintln(w, "User-agent: *\nDisallow: /services/\nDisallow: /recruit/")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		handler(w, r)
	}))
	defer srv.Close()
	var log strings.Builder
	sum, err := crawl.Run(t.Context(), crawl.Options{
		Client: httpclient.New(httpclient.Options{
			UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 1, EnterpriseGap: time.Nanosecond,
			Sleep: func(context.Context, time.Duration) error { return nil },
		}),
		Applier: b.st, Seeds: []seed.Board{b.board}, BaseURL: srv.URL, Out: &log,
	})
	if err != nil || sum.BoardsOK != 1 || sum.BoardsTruncated != truncated || sum.Expired != expired {
		t.Fatalf("crawl err=%v %s\n%s", err, sum.String(), log.String())
	}
	return sum
}

type observation struct {
	jobID  int64
	seen   time.Time
	misses int
	date   string
}

func (b detailBoard) source(t *testing.T, id string) observation {
	t.Helper()
	var o observation
	err := b.db.QueryRow(t.Context(), `
		SELECT job_id, last_seen_at, missed_runs, coalesce(to_char(source_posted_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'), '')
		FROM jobs.job_sources WHERE board_id=$1 AND source_job_id=$2`, b.id, id).
		Scan(&o.jobID, &o.seen, &o.misses, &o.date)
	if err != nil {
		t.Fatalf("source %s: %v", id, err)
	}
	return o
}

func (b detailBoard) closed(t *testing.T, jobID int64) {
	t.Helper()
	var exists bool
	if err := b.db.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM jobs.jobs WHERE id=$1)", jobID).Scan(&exists); err != nil || exists {
		t.Fatalf("job %d remains=%t err=%v", jobID, exists, err)
	}
}

func (b detailBoard) partial(t *testing.T, lastGood, confirmed time.Time) {
	t.Helper()
	var valid bool
	err := b.db.QueryRow(t.Context(), `
		SELECT last_status='truncated' AND etag='' AND last_ok_at=$2 AND last_run_at=$3
		FROM jobs.boards WHERE id=$1`, b.id, lastGood, confirmed).Scan(&valid)
	if err != nil || !valid {
		t.Fatalf("partial confirmation or board checkpoint changed: %v", err)
	}
}

func (b detailBoard) waiting(t *testing.T, want []string) {
	t.Helper()
	got, err := b.st.DetailWaiting(t.Context(), b.id)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("queue err=%v got %d %v want %d %v", err, len(got), got[:min(4, len(got))], len(want), want[:min(4, len(want))])
	}
}

func sfIDs(first, last int) []string {
	var ids []string
	for i := first; i <= last; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	return ids
}

func sfFile(host string, ids []string) string {
	var xml strings.Builder
	xml.WriteString("<urlset>")
	for _, id := range ids {
		fmt.Fprintf(&xml, "<url><loc>https://%s/job/Pune-Software-Engineer/%s/</loc></url>", host, id)
	}
	xml.WriteString("</urlset>")
	return xml.String()
}

func sfPage(w http.ResponseWriter, id, place string) {
	fmt.Fprintf(w, `<h1>Software Engineer %s</h1><span itemprop="location">%s</span>
		<span data-careersite-propertyid="postingStartDate">2025-10-28</span>
		<div itemprop="description">Build Go APIs for project %s.</div>`, id, place, id)
}

func TestHCLTechDetailQueue(t *testing.T) {
	// Match the historical queue size once. Drain a smaller stable inventory
	// through the same two full budgets and a final under-budget pass.
	for _, size := range []int{13003, 565} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			domain := fmt.Sprintf("hcl%d.test", size)
			b := newDetailBoard(t, seed.Board{Company: "Synthetic " + domain, Domain: domain, Platform: platform.SuccessFactors, Token: "jobs." + domain})
			xml := sfFile(b.board.Token, sfIDs(1, size))
			pass := func(fail string, wantCalls, pending []string, added int) {
				t.Helper()
				var calls []string
				sum := b.run(t, func(w http.ResponseWriter, r *http.Request) {
					switch r.URL.Path {
					case "/search/":
						fmt.Fprint(w, "<html></html>")
					case "/sitemap.xml":
						fmt.Fprint(w, xml)
					default:
						if !strings.HasPrefix(r.URL.Path, "/job/") {
							t.Errorf("unexpected path %s", r.URL.Path)
							http.NotFound(w, r)
							return
						}
						id := path.Base(r.URL.Path)
						calls = append(calls, id)
						if id == fail {
							fmt.Fprint(w, "<html></html>")
							return
						}
						place := "Pune, IN"
						if n, _ := strconv.Atoi(id); n <= 60 {
							place = "London, GB"
						}
						sfPage(w, id, place)
					}
				}, 0, 0)
				if sum.New != added || !slices.Equal(calls, wantCalls) {
					t.Fatalf("new=%d want=%d detail calls=%d want=%d first=%v", sum.New, added, len(calls), len(wantCalls), calls[:min(5, len(calls))])
				}
				b.waiting(t, pending)
			}
			pass("", sfIDs(1, 300), sfIDs(301, size), 240)
			if size == 13003 {
				return
			}
			// A repeated list must not spend the budget on the same prefix.
			pass("301", slices.Concat(sfIDs(61, 100), sfIDs(301, 560)), append([]string{"301"}, sfIDs(561, 565)...), 259)
			pass("", slices.Concat(sfIDs(101, 140), []string{"301"}, sfIDs(561, 565)), nil, 6)
			pass("", sfIDs(141, 180), nil, 0)
		})
	}
}

func TestHCLTechRepeatedFilesAndClosure(t *testing.T) {
	const host = "jobs.fable.test"
	b := newDetailBoard(t, seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.SuccessFactors, Token: host})
	pass := func(second []string, fail bool, partial, expired int) {
		t.Helper()
		b.run(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/search/":
				fmt.Fprint(w, "<html></html>")
			case "/sitemap.xml":
				fmt.Fprint(w, "<sitemapindex><sitemap><loc>https://"+host+"/a.xml</loc></sitemap><sitemap><loc>https://"+host+"/b.xml</loc></sitemap></sitemapindex>")
			case "/a.xml":
				fmt.Fprint(w, sfFile(host, []string{"1", "2"}))
			case "/b.xml":
				fmt.Fprint(w, sfFile(host, second))
			default:
				id := path.Base(r.URL.Path)
				if fail && id == "1" {
					fmt.Fprint(w, "<html></html>")
					return
				}
				sfPage(w, id, "Pune, IN")
			}
		}, partial, expired)
	}
	pass([]string{"3", "4"}, false, 0, 0)
	pass([]string{"3"}, false, 0, 0)
	failed, peer, hidden, gone := b.source(t, "1"), b.source(t, "2"), b.source(t, "3"), b.source(t, "4")
	if gone.misses != 1 || failed.date != "2025-10-28" {
		t.Fatalf("first miss=%+v target=%+v", gone, failed)
	}
	for range 2 {
		pass([]string{"2", "1"}, true, 1, 0)
		b.waiting(t, []string{"1"})
		if b.source(t, "1") != failed || b.source(t, "3") != hidden || b.source(t, "4") != gone {
			t.Fatal("partial list changed a failed or unseen source")
		}
		updated := b.source(t, "2")
		b.partial(t, failed.seen, updated.seen)
		if !updated.seen.After(peer.seen) || updated.jobID != peer.jobID || updated.date != peer.date {
			t.Fatalf("partial peer before=%+v after=%+v", peer, updated)
		}
		peer = updated
	}
	pass([]string{"3"}, false, 0, 1)
	b.waiting(t, nil)
	if got := b.source(t, "1"); got.jobID != failed.jobID || got.date != failed.date || !got.seen.After(failed.seen) {
		t.Fatalf("recovered source %+v", got)
	}
	b.closed(t, gone.jobID)
}

func TestYubiPartialDetail(t *testing.T) {
	b := newDetailBoard(t, seed.Board{Company: "Synthetic Yubi", Domain: "yubi.test", Platform: platform.ZohoRecruit, Token: "synthetic-yubi.zohorecruit.in", Site: "Careers"})
	const (
		peer   = `{"id":"101","Posting_Title":"Backend Developer","Country":"India","Date_Opened":"2025-08-01","Job_Description":"Build Go services."}`
		gone   = `{"id":"102","Posting_Title":"Data Engineer","Country":"India","Job_Description":"Build SQL pipelines."}`
		target = `{"id":"103","Posting_Title":"Software Engineer","Country":"India"}`
	)
	pass := func(rows, detailID string, partial, expired int) {
		t.Helper()
		var details int
		b.run(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/jobs/Careers":
				w.Header().Set("ETag", `"fixture"`)
				fmt.Fprintf(w, `<input type="hidden" id="pageJson" value='{"detail":{"section":{"data":[{"blocktype":"jobs"}]}}}'><input type="hidden" id="jobs" value="[%s]">`, html.EscapeString(rows))
			case "/jobs/Careers/103/Software-Engineer":
				details++
				fmt.Fprintf(w, `<script>var jobs = JSON.parse('[{"id":"%s","Date_Opened":"2025-08-09","Job_Description":"Build Go and PostgreSQL services."}]');</script>`, detailID)
			default:
				t.Errorf("unexpected request %s", r.URL.Path)
				http.NotFound(w, r)
			}
		}, partial, expired)
		if details > 1 || (details == 1) != (detailID != "") {
			t.Fatalf("detail requests=%d response id=%q", details, detailID)
		}
	}
	pass(peer+","+gone, "", 0, 0)
	pass(peer, "", 0, 0)
	missing, warm := b.source(t, "102"), b.source(t, "101")
	lastGood := warm.seen
	if missing.misses != 1 || warm.date != "2025-08-01" {
		t.Fatalf("missing=%+v warm=%+v", missing, warm)
	}
	// Zoho has a single embedded list. Put the missed job just beyond the
	// cap and repeat the candidate to check deduplication before detail reads.
	rows := peer + "," + target + "," + target
	var capped strings.Builder
	capped.WriteString(rows)
	for i := 0; i < zohorecruit.MaxJobs-2; i++ {
		fmt.Fprintf(&capped, `,{"id":"%d","Posting_Title":"Software Engineer","Country":"Germany"}`, 1000+i)
	}
	capped.WriteString("," + gone)
	for _, list := range []string{rows, capped.String(), capped.String()} {
		pass(list, "101", 1, 0)
		known, err := b.st.KnownSources(t.Context(), b.id)
		if err != nil || len(known) != 2 || known["103"].Stored || b.source(t, "102") != missing {
			t.Fatalf("mismatched detail or unseen source changed, stored=%d err=%v", len(known), err)
		}
		updated := b.source(t, "101")
		b.partial(t, lastGood, updated.seen)
		if updated.jobID != warm.jobID || !updated.seen.After(warm.seen) || updated.date != warm.date {
			t.Fatalf("peer before=%+v after=%+v", warm, updated)
		}
		warm = updated
	}
	pass(capped.String(), "103", 1, 0)
	repaired := b.source(t, "103")
	b.partial(t, lastGood, repaired.seen)
	if repaired.date != "2025-08-09" || repaired.misses != 0 || b.source(t, "102") != missing {
		t.Fatalf("recovered detail %+v", repaired)
	}
	pass(rows, "", 0, 1)
	b.closed(t, missing.jobID)
	if got := b.source(t, "103"); got.jobID != repaired.jobID || got.date != repaired.date || !got.seen.After(repaired.seen) {
		t.Fatalf("warm detail before=%+v after=%+v", repaired, got)
	}
}
