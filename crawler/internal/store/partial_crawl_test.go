package store_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestPartialPhenomPublication(t *testing.T) {
	ctx := context.Background()
	st, db := store.CrawlTestStore(t)
	if _, err := st.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	var phase, details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/us/en/search-results":
			var rows []string
			for i := 1; i <= 9; i++ {
				if i == 3 && phase.Load() > 0 || r.URL.Query().Get("from") != "" {
					continue
				}
				rows = append(rows, fmt.Sprintf(`{"jobId":"J%d","reqId":"J%d","title":"Software Engineer %d","country":"India","location":"Pune, India"}`, i, i, i))
			}
			total := 10
			if phase.Load() >= 2 {
				total = len(rows)
			}
			_, _ = fmt.Fprintf(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":%d,"totalHits":%d,"data":{"ui_selections":{"country":["India"]},"jobs":[%s]}}}</script>`, len(rows), total, strings.Join(rows, ","))
		default:
			details.Add(1)
			id := strings.TrimPrefix(r.URL.Path, "/us/en/job/")
			_, _ = fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer %s","description":"Build Go and PostgreSQL services.","identifier":{"value":%q}}</script>`, strings.TrimPrefix(id, "J"), id)
		}
	}))
	defer srv.Close()
	opt := dateCrawlOptions(st, srv.URL, platform.Phenom, seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.Phenom, Token: "https://careers.fable.test/us/en/search-results?qcountry=India"})
	for day, want := range []int{9, 8, 8, 8} {
		phase.Store(int32(day)) // #nosec G115 -- four fixture reads.
		if day == 1 {
			if _, err := db.Exec(ctx, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '10 days'"); err != nil {
				t.Fatal(err)
			}
		}
		sum, err := crawl.Run(ctx, opt)
		var published, stored, misses int
		if err != nil || sum.BoardsFailed != 0 || (sum.BoardsTruncated == 1) != (day < 2) {
			t.Fatalf("day %d: %s %v", day, sum.String(), err)
		}
		err = db.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.published_jobs),count(*),coalesce(sum(missed_runs),0) FROM jobs.job_sources`).Scan(&published, &stored, &misses)
		if err != nil || published != want || stored != []int{9, 9, 9, 8}[day] || misses != []int{0, 0, 1, 0}[day] || details.Load() != 9 {
			t.Fatalf("day %d published=%d stored=%d misses=%d details=%d err=%v", day, published, stored, misses, details.Load(), err)
		}
	}
}
