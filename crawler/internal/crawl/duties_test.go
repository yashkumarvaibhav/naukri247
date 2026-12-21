package crawl

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestConflictingDepartmentReachesDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			return
		case strings.HasSuffix(r.URL.Path, "/jobs/51"):
			_, _ = io.WriteString(w, `{"id":51,"title":"Pega Business Analyst","departments":[{"name":"Finance Operations"}],
				"content":"<h2>Responsibilities</h2><p>Design case life cycles and configure case types and data objects in App Studio.</p>"}`)
		default:
			_, _ = io.WriteString(w, `{"jobs":[{"id":51,"title":"Pega Business Analyst","absolute_url":"https://example.test/51",
				"location":{"name":"Pune, India"},"departments":[{"name":"Operations"}]}]}`)
		}
	}))
	defer srv.Close()
	fake := &fakeApply{}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Example", Domain: "example.test", Platform: "greenhouse", Token: "example"}},
	})
	if err != nil || sum.DropTech != 0 || len(fake.postings) != 1 {
		t.Fatalf("summary=%+v postings=%+v err=%v", sum, fake.postings, err)
	}
	p := fake.postings[0]
	if p.Department != "Finance Operations" || !p.HasPlain || p.TechUnsure || !hasSub(p.Subdomains, "it_systems") {
		t.Fatalf("missing confident detail decision: %+v", p)
	}
}
