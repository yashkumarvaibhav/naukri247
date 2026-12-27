package ashby

import (
	"context"
	"encoding/json"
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
		_, _ = w.Write([]byte(`{"jobs":[{"id":"u1","title":"ML Engineer","department":"Research","employmentType":"FullTime","location":"Bengaluru, India","isRemote":false,"address":{"postalAddress":{"addressCountry":"India","addressLocality":"Bengaluru"}},"jobUrl":"https://jobs.ashbyhq.com/acme/u1","descriptionPlain":"Train models","publishedAt":"2026-02-01T00:15:22.393+05:30","compensation":{"compensationTierSummary":"20-40 LPA"}}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 1 || res.Postings[0].Compensation != "20-40 LPA" || res.Postings[0].NeedsDetail || res.Postings[0].Employment != "FullTime" {
		t.Fatalf("postings: %+v", res.Postings)
	}
	if got := res.Postings[0].PostedAt; got == nil || got.UTC().Format(time.RFC3339Nano) != "2026-01-31T18:45:22.393Z" {
		t.Fatalf("posted date = %v", got)
	}
}

func TestPostedAt(t *testing.T) {
	tests := []struct{ name, fields, want string }{
		{"documented takes precedence", `"publishedAt":"2026-02-01T03:00:00Z","publishedDate":"2026-01-30"`, "2026-02-01T03:00:00Z"},
		{"legacy date only", `"publishedDate":"2026-02-01"`, "2026-02-01T00:00:00Z"},
		{"legacy timestamp", `"publishedDate":"2026-02-01T03:00:00Z"`, "2026-02-01T03:00:00Z"},
		{"legacy when current is invalid", `"publishedAt":123,"publishedDate":"2026-02-01"`, "2026-02-01T00:00:00Z"},
		{"absent", "", ""},
		{"null", `"publishedAt":null,"publishedDate":null`, ""},
		{"empty", `"publishedAt":"","publishedDate":""`, ""},
		{"invalid timestamp", `"publishedAt":"2026-02-30T03:00:00Z","publishedDate":"yesterday"`, ""},
		{"date only in current field", `"publishedAt":"2026-02-01"`, ""},
		{"wrong types", `"publishedAt":{},"publishedDate":false`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var j ashJob
			if err := json.Unmarshal([]byte("{"+tt.fields+"}"), &j); err != nil {
				t.Fatal(err)
			}
			got := j.posting().PostedAt
			if tt.want == "" {
				if got != nil {
					t.Fatalf("posted date = %v, want nil", got)
				}
			} else if got == nil || got.UTC().Format(time.RFC3339Nano) != tt.want {
				t.Fatalf("posted date = %v, want %s", got, tt.want)
			}
		})
	}
}
