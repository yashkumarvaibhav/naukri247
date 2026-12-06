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
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

const (
	teamtailorKept = "11111111-1111-4111-8111-111111111111"
	teamtailorGone = "22222222-2222-4222-8222-222222222222"
)

// A complete RSS channel can close a job that leaves it, including a channel
// that names itself and lists nothing. Trailing markup, a second root, a
// second channel, and an empty channel with no title leave stored rows and
// absence counts in place.
func TestTeamtailorCrawlClosesOnlyACompleteFeed(t *testing.T) {
	kept := teamtailorItem(teamtailorKept, "1001", "Backend Engineer")
	gone := teamtailorItem(teamtailorGone, "1002", "Software Engineer")
	full := teamtailorChannel("Northwind", kept, gone)
	one := teamtailorChannel("Northwind", kept)
	feeds := map[string]string{
		"full":         full,
		"one":          one,
		"titled-empty": teamtailorChannel("Northwind"),
		"trailing":     full + " trailing",
		"second-root":  full + `<rss version="2.0"><channel><title>Other</title></channel></rss>`,
		"two-channels": strings.Replace(one, "</channel></rss>", `</channel><channel><title>Other</title></channel></rss>`, 1),
		"untitled":     `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel></channel></rss>`,
	}
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	mode := atomic.Value{}
	mode.Store("full")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
			return
		}
		if r.URL.Path != "/jobs.rss" || r.URL.RawQuery != "offset=0&per_page=100" {
			t.Errorf("request %s", r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, ok := feeds[mode.Load().(string)]
		if !ok {
			t.Errorf("mode %v", mode.Load())
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	opt := crawl.Options{
		Applier: st, Out: io.Discard, BaseURL: srv.URL,
		Seeds: []seed.Board{{
			Company: "Northwind", Domain: "northwind.example", Platform: platform.Teamtailor,
			Token: "https://careers.northwind.example/jobs.rss",
		}},
	}
	run := func() crawl.Summary {
		t.Helper()
		opt.Client = httpclient.New(httpclient.Options{
			UserAgent: version.UserAgent, HostRPS: 1000, MaxRetries: 0,
			Sleep: func(context.Context, time.Duration) error { return nil },
		})
		summary, err := crawl.Run(ctx, opt)
		if err != nil {
			t.Fatal(err)
		}
		return summary
	}
	ids := func() []string {
		t.Helper()
		rows, err := db.Query(ctx, `SELECT source_job_id FROM jobs.job_sources ORDER BY source_job_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	missed := func(id string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	confirmedAt := func() time.Time {
		t.Helper()
		var at time.Time
		if err := db.QueryRow(ctx, `SELECT last_ok_at FROM jobs.boards`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	first := run()
	if first.BoardsOK != 1 || first.Kept != 2 || first.New != 2 || first.Expired != 0 || first.DropLocation != 0 || first.DropTech != 0 {
		t.Fatalf("first %+v", first)
	}
	if got := ids(); len(got) != 2 || got[0] != teamtailorKept || got[1] != teamtailorGone {
		t.Fatalf("stored %v", got)
	}
	mode.Store("one")
	absent := run()
	if absent.BoardsOK != 1 || absent.Expired != 0 || absent.New != 0 || missed(teamtailorGone) != 1 || missed(teamtailorKept) != 0 {
		t.Fatalf("first absence %+v gone=%d kept=%d", absent, missed(teamtailorGone), missed(teamtailorKept))
	}
	confirmed := confirmedAt()
	for _, bad := range []string{"trailing", "second-root", "two-channels", "untitled"} {
		mode.Store(bad)
		sum := run()
		reason := ""
		if len(sum.Failures) > 0 {
			reason = sum.Failures[0].Reason
		}
		if sum.BoardsFailed != 1 || sum.BoardsOK != 0 || sum.Expired != 0 || sum.New != 0 || reason != "invalid_portal" {
			t.Fatalf("%s reason=%s %+v", bad, reason, sum)
		}
		if got := ids(); len(got) != 2 || missed(teamtailorGone) != 1 || missed(teamtailorKept) != 0 || !confirmedAt().Equal(confirmed) {
			t.Fatalf("%s stored %v confirmed %s", bad, got, confirmedAt())
		}
	}
	mode.Store("one")
	second := run()
	if second.BoardsOK != 1 || second.Expired != 1 || second.New != 0 {
		t.Fatalf("second absence %+v", second)
	}
	if got := ids(); len(got) != 1 || got[0] != teamtailorKept || missed(teamtailorKept) != 0 {
		t.Fatalf("after two absences %v miss=%d", got, missed(teamtailorKept))
	}
	mode.Store("titled-empty")
	empty := run()
	if empty.BoardsOK != 1 || empty.Expired != 0 || empty.New != 0 || missed(teamtailorKept) != 1 {
		t.Fatalf("titled empty %+v miss=%d", empty, missed(teamtailorKept))
	}
	confirmed = confirmedAt()
	for _, bad := range []string{"untitled", "trailing", "two-channels"} {
		mode.Store(bad)
		sum := run()
		if sum.BoardsFailed != 1 || sum.Expired != 0 || missed(teamtailorKept) != 1 || !confirmedAt().Equal(confirmed) {
			t.Fatalf("%s after empty %+v miss=%d", bad, sum, missed(teamtailorKept))
		}
	}
	mode.Store("titled-empty")
	closed := run()
	if closed.BoardsOK != 1 || closed.Expired != 1 || len(ids()) != 0 {
		t.Fatalf("empty channel closure %+v stored %v", closed, ids())
	}
}

func teamtailorChannel(title string, items ...string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel>`)
	if title != "" {
		b.WriteString("<title>")
		b.WriteString(title)
		b.WriteString("</title>")
	}
	for _, item := range items {
		b.WriteString(item)
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func teamtailorItem(id, requisition, title string) string {
	slug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	return fmt.Sprintf(`<item><title>%s</title><description><![CDATA[<p>Build Go services.</p>]]></description><pubDate>Mon, 02 Jan 2006 15:04:05 +0000</pubDate><link>https://careers.northwind.example/jobs/%s-%s</link><guid>%s</guid><remoteStatus>none</remoteStatus><department>Engineering</department><locations><location><city>Bengaluru</city><country>India</country></location></locations></item>`,
		title, requisition, slug, id)
}
