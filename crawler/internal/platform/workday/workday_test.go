package workday

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestFacetPaginationAndDetail(t *testing.T) {
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		if strings.Contains(r.URL.Path, "/job/") {
			_, _ = w.Write([]byte(`{"jobPostingInfo":{"title":"Software Engineer","jobDescription":"<p>Build GPUs</p><ul><li>CUDA</li></ul>","location":"Bengaluru","country":{"descriptor":"India"},"timeType":"Full time","externalUrl":"https://nvidia.wd5.myworkdayjobs.com/en-US/NVIDIAExternalCareerSite/job/Bengaluru/Software-Engineer_JR1","jobReqId":"JR1"}}`))
			return
		}
		body, _ := io.ReadAll(r.Body)
		posts.Add(1)
		if !strings.Contains(string(body), "INDIA") && posts.Load() == 1 {
			_, _ = w.Write([]byte(`{"total":40,"jobPostings":[],"facets":[{"facetParameter":"locationCountry","values":[{"descriptor":"India","id":"INDIA","count":21},{"descriptor":"United States","id":"US","count":19}]}]}`))
			return
		}
		if strings.Contains(string(body), `"offset":0`) || strings.Contains(string(body), `"offset": 0`) {
			_, _ = w.Write([]byte(`{"total":21,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/Software-Engineer_JR1","locationsText":"Bengaluru","postedOn":"Posted 3 Days Ago","bulletFields":["JR1","Full time"]}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"total":21,"jobPostings":[{"title":"QA Engineer","externalPath":"/job/Hyderabad/QA_JR2","locationsText":"Hyderabad","postedOn":"Posted Today","bulletFields":["JR2"]}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Tenant: "nvidia", Site: "NVIDIAExternalCareerSite", WD: "wd5", PageCap: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 2 || res.Truncated {
		t.Fatalf("n=%d trunc=%v posts=%d", len(res.Postings), res.Truncated, posts.Load())
	}
	if res.Postings[0].RequisitionID != "JR1" || !res.Postings[0].NeedsDetail {
		t.Fatalf("%+v", res.Postings[0])
	}
	p := res.Postings[0]
	if err := (Source{}).Detail(ctx, c, platform.Board{Tenant: "nvidia", Site: "NVIDIAExternalCareerSite", WD: "wd5"}, &p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.DescriptionPlain, "CUDA") || p.RequisitionID != "JR1" {
		t.Fatalf("%+v plain %q", p, p.DescriptionPlain)
	}
}
