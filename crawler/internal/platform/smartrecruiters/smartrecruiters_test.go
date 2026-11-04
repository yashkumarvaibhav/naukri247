package smartrecruiters

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestPaginationAndDetail(t *testing.T) {
	var pages atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		if r.URL.Path == "/v1/companies/Visa/postings/abc" {
			_, _ = w.Write([]byte(`{"postingUrl":"https://jobs.smartrecruiters.com/Visa/abc","refNumber":"R1","jobAd":{"sections":{"jobDescription":{"text":"<p>Build payments</p>"},"qualifications":{"text":"<ul><li>Go</li></ul>"}}}}`))
			return
		}
		pages.Add(1)
		if r.URL.Query().Get("offset") == "0" {
			_, _ = w.Write([]byte(`{"totalFound":150,"content":[{"id":"abc","name":"Software Engineer","releasedDate":"2026-03-01T00:00:00.000Z","refNumber":"R1","location":{"city":"Bengaluru","region":"Karnataka","country":"in","remote":false,"fullLocation":"Bengaluru, India"},"department":{"label":"Engineering"},"typeOfEmployment":{"label":"Full-time"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"totalFound":150,"content":[{"id":"def","name":"QA Engineer","location":{"city":"Hyderabad","country":"in","fullLocation":"Hyderabad, India"},"department":{"label":"Quality"},"typeOfEmployment":{"label":"Full-time"}}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Token: "Visa", PageCap: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 2 || pages.Load() != 2 || res.Truncated {
		t.Fatalf("n=%d pages=%d trunc=%v", len(res.Postings), pages.Load(), res.Truncated)
	}
	p := res.Postings[0]
	if err := (Source{}).Detail(ctx, c, platform.Board{Token: "Visa"}, &p); err != nil {
		t.Fatal(err)
	}
	if p.DescriptionPlain == "" || p.RequisitionID != "R1" {
		t.Fatalf("%+v", p)
	}
}
