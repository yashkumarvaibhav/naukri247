package crawl

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// The Keka and Zoho Recruit fixtures pass through the unchanged India and
// tech filters, keep structured job type and experience, and a closed page
// fails the board instead of looking like an empty one.
func TestIndiaHRConnectorsPipeline(t *testing.T) {
	for _, tc := range []struct {
		platform, token, fixture, path string
		kept                           int
		types                          map[string]int
	}{
		// Keka: Pune SE, Bengaluru intern, remote-India part-time backend, data engineer (IN);
		// the US job is a location drop and Account Executive a tech drop.
		{"keka", "acme", "../platform/keka/testdata/active.json", "/careers/api/jobs/default/active", 4, map[string]int{"full-time": 2, "internship": 1, "part-time": 1}},
		// Zoho: Bengaluru SE, Pune intern, remote-India contract data engineer; US = location
		// drop, HR Executive = tech drop, unpublished QA row never listed.
		{"zohorecruit", "acme.zohorecruit.in", "../platform/zohorecruit/testdata/careers.html", "/jobs/Careers", 3, map[string]int{"full-time": 1, "internship": 1, "contract": 1}},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Clean(tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			var closed atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/robots.txt":
					return
				case r.URL.Path != tc.path:
					t.Errorf("path %s", r.URL.Path)
				case closed.Load():
					_, _ = w.Write([]byte(`<html><head><title>Page does not exist</title></head><body>Invalid Tenant</body></html>`))
				default:
					_, _ = w.Write(body)
				}
			}))
			defer srv.Close()
			boards := []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: tc.platform, Token: tc.token}}
			fake := &fakeApply{known: map[string]store.SourceInfo{}}
			sum, err := Run(context.Background(), Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: boards})
			if err != nil || sum.BoardsOK != 1 || sum.Kept != tc.kept || sum.DropLocation != 1 || sum.DropTech != 1 || len(fake.postings) != tc.kept {
				t.Fatalf("sum=%+v rows=%d err=%v", sum, len(fake.postings), err)
			}
			types := map[string]int{}
			for _, p := range fake.postings {
				types[p.JobType]++
				if p.ApplyNorm == "" || p.ExpMin == nil {
					t.Errorf("apply/experience missing: %+v", p)
				}
			}
			for k, v := range tc.types {
				if types[k] != v {
					t.Fatalf("job types %v want %v", types, tc.types)
				}
			}
			first := fake.postings[0]
			if *first.ExpMin < 4 || first.ExpMax == nil {
				t.Fatalf("structured experience not used: %+v", first)
			}
			lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Seeds: boards})
			if err != nil || len(lines) != 1 || lines[0].Status != "ok" || lines[0].Tech != 1 || lines[0].India < tc.kept {
				t.Fatalf("verify=%+v err=%v", lines, err)
			}
			if tc.platform == "zohorecruit" && lines[0].BoardName != "Jobs at Acme Labs" {
				t.Fatalf("board name %q", lines[0].BoardName)
			}
			// A 200 error page is a failed board: nothing is applied, so no job can expire.
			closed.Store(true)
			applied := fake.applied
			sum, err = Run(context.Background(), Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: boards})
			if err != nil || sum.BoardsFailed != 1 || fake.applied != applied || len(fake.failed) != 1 {
				t.Fatalf("closed sum=%+v applied=%d failed=%v err=%v", sum, fake.applied, fake.failed, err)
			}
			lines, err = Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Seeds: boards})
			if err != nil || lines[0].Status != "dead" {
				t.Fatalf("closed verify=%+v err=%v", lines, err)
			}
		})
	}
}
