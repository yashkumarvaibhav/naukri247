package ashby

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		if r.URL.Query().Get("includeCompensation") != "true" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"jobs":[{"id":"u1","title":"ML Engineer","department":"Research","employmentType":"FullTime","location":"Bengaluru, India","isRemote":false,"address":{"postalAddress":{"addressCountry":"India","addressLocality":"Bengaluru"}},"jobUrl":"https://jobs.ashbyhq.com/acme/u1","descriptionPlain":"Train models","publishedDate":"2026-02-01","compensation":{"compensationTierSummary":"20-40 LPA"}}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 1 || res.Postings[0].Compensation != "20-40 LPA" || res.Postings[0].NeedsDetail || res.Postings[0].Employment != "FullTime" {
		t.Fatalf("%+v", res.Postings[0])
	}
}
