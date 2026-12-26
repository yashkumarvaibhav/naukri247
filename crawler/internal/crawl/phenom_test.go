package crawl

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

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestPhenomWaitsForOneDetail(t *testing.T) {
	var failHTTP atomic.Bool
	var rows []string
	for i := range 10 {
		rows = append(rows, fmt.Sprintf(`{"jobId":"J%d","reqId":"J%d","title":"Software Engineer","country":"India","location":"Pune, India","visibilityType":"Internal/External"}`, i, i))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/us/en/search-results":
			_, _ = fmt.Fprintf(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":10,"totalHits":10,"data":{"ui_selections":{"country":["India"]},"jobs":[%s]}}}</script>`, strings.Join(rows, ","))
		case "/us/en/job/J0":
			if failHTTP.Load() {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = io.WriteString(w, "<html>unavailable</html>")
		default:
			_, _ = fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","description":"Build Go and PostgreSQL services.","identifier":{"value":%q}}</script>`, strings.TrimPrefix(r.URL.Path, "/us/en/job/"))
		}
	}))
	defer srv.Close()
	fake := &fakeApply{}
	opt := Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: []seed.Board{{Company: "Fable", Domain: "fable.test", Platform: "phenom", Token: "https://careers.fable.test/us/en/search-results?qcountry=India"}}}
	_, err := Run(context.Background(), opt)
	if err != nil || fake.last.Truncated || len(fake.postings) != 9 || !slices.Equal(fake.last.DetailWaiting, []string{"J0"}) {
		t.Fatalf("jobs=%d waiting=%v truncated=%v err=%v", len(fake.postings), fake.last.DetailWaiting, fake.last.Truncated, err)
	}
	lines, err := Verify(context.Background(), opt)
	if err != nil || len(lines) != 1 || lines[0].Tech != 1 {
		t.Fatalf("verify=%+v err=%v", lines, err)
	}

	opt.CountTech = true
	lines, err = Verify(context.Background(), opt)
	if err != nil || len(lines) != 1 || lines[0].Sample == nil || lines[0].Sample.Complete || lines[0].Sample.Distinct != 10 || lines[0].India != 9 {
		t.Fatalf("sample=%+v err=%v", lines, err)
	}
	failHTTP.Store(true)
	fake = &fakeApply{}
	opt.Applier = fake
	opt.CountTech = false
	_, err = Run(context.Background(), opt)
	if err != nil || fake.applied != 0 || len(fake.failed) != 1 {
		t.Fatalf("HTTP error should stop board: applied=%d failed=%v err=%v", fake.applied, fake.failed, err)
	}
}
