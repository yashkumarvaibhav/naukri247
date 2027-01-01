package eightfold

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/postingtest"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestPublicSearchAndDetail(t *testing.T) {
	search, err := os.ReadFile("testdata/search.json")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("testdata/detail.json")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent || r.Header.Get("Cookie") != "" {
			t.Errorf("unexpected HTTP client headers")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /api/\nAllow: /api/pcsx/\n"))
		case searchPath:
			q := r.URL.Query()
			if q.Get("location") != "India" || q.Get("domain") != "example.test" {
				t.Error("missing search filter")
			}
			switch q.Get("start") {
			case "0":
				_, _ = w.Write(search)
			case "1":
				_, _ = w.Write([]byte(`{"data":{"count":2,"positions":[{"id":"7","name":"Mechanical Engineer","displayJobId":"93","locations":["Pune, India"]}]}}`))
			default:
				t.Error("wrong page offset")
			}
		case detailPath:
			if r.URL.Query().Get("position_id") != "896397676109" {
				t.Error("wrong detail key")
			}
			_, _ = w.Write(detail)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, EightfoldGap: time.Millisecond})
	b := platform.Board{Token: "https://careers.example.test", Site: "example.test"}
	result, err := (Source{}).Fetch(ctx, c, b)
	if err != nil || result.Truncated || len(result.Postings) != 2 {
		t.Fatalf("list: %+v %v", result, err)
	}
	postingtest.Days(t, result.Postings[:1], "eightfold.postedTs", "2026-12-01")
	p := result.Postings[0]
	if p.RequisitionID != "JR1234" || p.SourceJobID != "896397676109" || !p.NeedsDetail || p.ListSignature == "" {
		t.Fatalf("list row %+v", p)
	}
	if err := (Source{}).Detail(ctx, c, b, &p); err != nil {
		t.Fatal(err)
	}
	if p.NeedsDetail || p.DescriptionPlain != "Build our platform with Go and PostgreSQL." || p.Employment != "Full time" {
		t.Fatalf("detail row %+v", p)
	}

	b.PageCap = 1
	result, err = (Source{}).Fetch(ctx, c, b)
	if err != nil || !result.Truncated || len(result.Postings) != 1 {
		t.Fatalf("capped list: %+v %v", result, err)
	}
}

func TestUnreliableSearchDoesNotConfirmExpiry(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		wantErr        bool
	}{
		{"not enabled", `{"message":"PCSX is not enabled for this user."}`, true},
		{"no count", `{"data":{"positions":[]}}`, true},
		{"missing posting", `{"data":{"count":1,"positions":[]}}`, true},
		{"duplicate", `{"data":{"count":2,"positions":[{"id":"17","name":"Developer","atsJobId":"R-8"},{"id":"17","name":"Developer","atsJobId":"R-8"}]}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == searchPath {
					_, _ = w.Write([]byte(tc.response))
				}
			}))
			defer srv.Close()
			ctx := platform.WithBaseURL(context.Background(), srv.URL)
			c := httpclient.New(httpclient.Options{HostRPS: 1000, EightfoldGap: time.Millisecond})
			b := platform.Board{Token: "https://careers.example.test", Site: "example.test"}
			result, err := (Source{}).Fetch(ctx, c, b)
			if (err != nil) != tc.wantErr || (err == nil && !result.Truncated) {
				t.Fatalf("list: %+v %v", result, err)
			}
		})
	}
}
