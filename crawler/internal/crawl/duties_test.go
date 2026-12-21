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
			_, _ = io.WriteString(w, `{"id":51,"title":"Pega Business Analyst","departments":[{"name":"Core Operations Technology"}],
				"content":"<h2>Responsibilities</h2><p>Translate business processes into case lifecycle designs with stages and steps.</p><p>Use App Studio to capture and configure application requirements, including case types, data objects, specifications and low-code application setup.</p>"}`)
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
	if p.Department != "Core Operations Technology" || !p.HasPlain || p.TechUnsure || !hasSub(p.Subdomains, "it_systems") {
		t.Fatalf("missing confident detail decision: %+v", p)
	}
}
