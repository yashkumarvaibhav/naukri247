package workday

import (
	"context"
	"fmt"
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
			_, _ = w.Write([]byte(`{"jobPostingInfo":{"postedOn":"Posted 5 Days Ago","startDate":"2026-12-21","title":"Software Engineer","jobDescription":"<p>Build GPUs</p><ul><li>CUDA</li></ul>","location":"Bengaluru","country":{"descriptor":"India"},"timeType":"Full time","externalUrl":"https://nvidia.wd5.myworkdayjobs.com/en-US/NVIDIAExternalCareerSite/job/Bengaluru/Software-Engineer_JR1","jobReqId":"JR1"}}`))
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
	// The sparse fixture returns just two of 21 advertised jobs.
	if len(res.Postings) != 2 || !res.Truncated || posts.Load() != 3 {
		t.Fatalf("n=%d trunc=%v posts=%d", len(res.Postings), res.Truncated, posts.Load())
	}
	if res.Postings[0].RequisitionID != "JR1" || !res.Postings[0].NeedsDetail || res.Postings[0].Employment != "Full time" {
		t.Fatalf("%+v", res.Postings[0])
	}
	if res.Postings[1].Employment != "" {
		t.Fatalf("req id is not a time type: %q", res.Postings[1].Employment)
	}
	p := res.Postings[0]
	if err := (Source{}).Detail(ctx, c, platform.Board{Tenant: "nvidia", Site: "NVIDIAExternalCareerSite", WD: "wd5"}, &p); err != nil {
		t.Fatal(err)
	}
	if p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2026-12-21" {
		t.Fatal(p)
	}
	if !strings.Contains(p.DescriptionPlain, "CUDA") || p.RequisitionID != "JR1" || p.Employment != "Full time" {
		t.Fatalf("%+v plain %q", p, p.DescriptionPlain)
	}
}

func TestManyCityFacetsStillFilter(t *testing.T) {
	var values strings.Builder
	values.WriteString(`{"total":400,"jobPostings":[],"facets":[{"facetParameter":"locations","values":[`)
	for i := 0; i < 30; i++ {
		if i > 0 {
			values.WriteString(",")
		}
		fmt.Fprintf(&values, `{"descriptor":"Office %d, India","facetId":"city-%d"}`, i, i)
	}
	values.WriteString(`]}]}`)
	first := values.String()
	var sawFacet atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "city-0") {
			_, _ = w.Write([]byte(first))
			return
		}
		if !strings.Contains(string(body), "city-29") {
			t.Errorf("facet body missing the last city id: %s", body)
		}
		sawFacet.Store(true)
		_, _ = w.Write([]byte(`{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/Software-Engineer_JR1","locationsText":"Bengaluru, India"}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Tenant: "acme", Site: "Careers", WD: "wd5", PageCap: 3})
	if err != nil {
		t.Fatal(err)
	}
	if !sawFacet.Load() || len(res.Postings) != 1 || res.Truncated {
		t.Fatalf("facet=%v n=%d trunc=%v", sawFacet.Load(), len(res.Postings), res.Truncated)
	}
}

func TestPageCapTruncatesWithoutIndiaFacet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		_, _ = w.Write([]byte(`{"total":100,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Austin/Software-Engineer_JR1","locationsText":"Austin","postedOn":"Posted Today"}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Tenant: "acme", Site: "Careers", WD: "wd5", PageCap: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated || len(res.Postings) != 1 {
		t.Fatalf("trunc=%v n=%d", res.Truncated, len(res.Postings))
	}
}

func TestNestedIndiaCityFacet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "blr") {
			_, _ = w.Write([]byte(`{"total":2000,"jobPostings":[],"facets":[{"facetParameter":"locationMainGroup","values":[{"descriptor":"Locations","facetParameter":"locations","values":[
				{"descriptor":"Austin, TX","id":"austin"},
				{"descriptor":"Bangalore, In","id":"blr"},
				{"descriptor":"Indianapolis, IN","id":"indy"}
			]}]}]}`))
			return
		}
		if strings.Contains(string(body), "indy") || strings.Contains(string(body), "austin") {
			t.Errorf("non-India location id in facet: %s", body)
		}
		_, _ = w.Write([]byte(`{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bangalore/Software-Engineer_JR1","locationsText":"Bangalore, In"}]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Tenant: "capitalone", Site: "Capital_One", WD: "wd12", PageCap: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 1 || res.Truncated {
		t.Fatalf("n=%d trunc=%v", len(res.Postings), res.Truncated)
	}
}

func TestDuplicateExternalPathKeptOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		_, _ = w.Write([]byte(`{"total":2,"jobPostings":[
			{"title":"Engineer","externalPath":"/job/Mumbai/Engineer_JR1","locationsText":"Mumbai"},
			{"title":"Engineer","externalPath":"/job/Mumbai/Engineer_JR1","locationsText":"Mumbai","postedOn":"Posted Today"}
		]}`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, c, platform.Board{Tenant: "browserstack", Site: "External", WD: "wd3", PageCap: 5})
	if err != nil {
		t.Fatal(err)
	}
	// Both rows arrived. Only the second supplies a date for the shared ID.
	if len(res.Postings) != 1 || res.Truncated {
		t.Fatalf("n=%d trunc=%v", len(res.Postings), res.Truncated)
	}
	obs := time.Date(2024, 4, 2, 10, 0, 0, 0, time.UTC)
	if f := res.Postings[0].ResolveDate(obs); f == nil || f.Date != "2024-04-02" {
		t.Fatal("lost duplicate date", f)
	}
}

func TestWorkdayListAgePrecision(t *testing.T) {
	// The observation crosses midnight in India. A label is not an instant,
	// and a stored copy without the list clock cannot reconstruct this fact.
	obs := time.Date(2024, 4, 1, 18, 30, 3, 0, time.UTC)
	var sig string
	for _, tc := range []struct{ raw, kind, precision, value string }{
		{"Posted Today", "posted", "day", "2024-04-02"},
		{"Posted Yesterday", "posted", "day", "2024-04-01"},
		{"Posted 3 Days Ago", "posted", "day", "2024-03-30"},
		{"Posted 30+ Days Ago", "online_since", "day", "2024-03-03"},
		{"Posted 2 Weeks Ago", "posted", "week", "2024-03-19"},
		{"Posted 2+ Months Ago", "online_since", "month", "2024-02"},
		{"Posted 1 Year Ago", "posted", "year", "2023"},
	} {
		p := wdJob{Title: "Engineer", ExternalPath: "/job/India/Engineer_JR4", PostedOn: tc.raw}.posting(platform.Board{Tenant: "quill", Site: "Careers", WD: "wd5"})
		if sig != "" && sig != p.ListSignature || p.ResolveDate(time.Time{}) != nil || platform.ParsePostedOn(tc.raw, obs) != nil {
			t.Fatal(tc.raw)
		}
		sig = p.ListSignature
		f := p.ResolveDate(obs)
		if p.PostedAt != nil || f == nil || !f.Approximate || f.Kind != tc.kind || f.Precision != tc.precision || f.Date != tc.value || f.ObservedAt != obs.Format(time.RFC3339Nano) || f.Source != "workday.postedOn" {
			t.Fatal(tc.raw, f)
		}
	}
}

func TestWorkdayRowCoverage(t *testing.T) {
	const row = `{"title":"Engineer","externalPath":"/job/a"}`
	page := func(total, count int) string {
		rows := strings.TrimSuffix(strings.Repeat(row+",", count), ",")
		return fmt.Sprintf(`{"total":%d,"jobPostings":[%s]}`, total, rows)
	}
	for _, tc := range []struct {
		name             string
		pages            []string
		partial, invalid bool
	}{
		{"increase", []string{page(21, 20), page(22, 2)}, false, false},
		{"extra page after increase", []string{page(21, 20), page(41, 20), page(0, 1)}, false, false},
		{"decrease", []string{page(22, 20), page(21, 2)}, false, false},
		{"overdelivery", []string{page(1, 2)}, false, false},
		{"later zero", []string{page(21, 20), page(0, 1)}, false, false},
		{"later omitted", []string{page(21, 20), `{"jobPostings":[` + row + `]}`}, false, false},
		{"short after increase", []string{page(21, 20), page(22, 1)}, true, false},
		{"short after decrease", []string{page(22, 20), page(21, 1)}, true, false},
		{"short first page", []string{page(21, 19), page(0, 1)}, true, false},
		{"empty page", []string{page(21, 20), page(0, 0)}, true, false},
		{"missing rows", []string{page(21, 20), `{}`}, true, false},
		{"bad path", []string{`{"total":2,"jobPostings":[` + row + `,{"title":"Engineer"}]}`}, true, false},
		{"blank title", []string{`{"total":2,"jobPostings":[` + row + `,{"externalPath":"/job/b","title":" "}]}`}, true, false},
		{"early stop", []string{page(2, 2)}, true, false},
		{"missing total", []string{`{"jobPostings":[]}`}, false, true},
		{"negative total", []string{page(-1, 1)}, false, true},
		{"missing initial rows", []string{`{"total":0}`}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
					return
				}
				i := int(calls.Add(1)) - 1
				if i >= len(tc.pages) {
					t.Error("unexpected page", i)
					http.NotFound(w, r)
					return
				}
				_, _ = io.WriteString(w, tc.pages[i])
			}))
			defer srv.Close()
			b := platform.Board{Tenant: "alpha", Site: "Careers", WD: "wd1", PageCap: 5}
			if tc.name == "early stop" {
				b.ShouldStop = func([]platform.Posting) bool { return true }
			}
			c := httpclient.New(httpclient.Options{HostRPS: 1000})
			res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, b)
			if (err != nil) != tc.invalid || int(calls.Load()) != len(tc.pages) || res.Truncated != tc.partial || !tc.invalid && len(res.Postings) != 1 {
				t.Fatalf("pages=%d jobs=%d truncated=%v err=%v", calls.Load(), len(res.Postings), res.Truncated, err)
			}
		})
	}
}
