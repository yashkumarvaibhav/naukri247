package greenhouse

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func client() *httpclient.Client {
	return httpclient.New(httpclient.Options{
		UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2,
		GlobalConcurrency: 4, MaxRetries: 3, RetryAfterMax: 30 * time.Second, Timeout: 5 * time.Second,
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
}

func TestFetchAndDetail(t *testing.T) {
	const etag = `"v1"`
	var detailHits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("ua %s", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		if strings.Contains(r.URL.RawQuery, "content=true") {
			t.Error("list must not request content=true")
		}
		if strings.HasSuffix(r.URL.Path, "/jobs/42") {
			detailHits++
			_, _ = w.Write([]byte(`{"id":42,"title":"Backend Engineer","absolute_url":"https://jobs.example.test/different","content":"<p>Build <b>APIs</b></p><ul><li>Go</li></ul>","requisition_id":"REQ-1"}`))
			return
		}
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte(`{"jobs":[{"id":42,"title":"Backend Engineer","absolute_url":"https://boards.greenhouse.io/acme/jobs/42?utm_source=x","updated_at":"2026-01-02T00:00:00Z","requisition_id":"REQ-1","location":{"name":"Bengaluru, India"},"departments":[{"name":"Engineering"}]}]}`))
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, client(), platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Postings) != 1 || !res.Postings[0].NeedsDetail || res.Postings[0].DescriptionHTML != "" {
		t.Fatalf("list %+v", res.Postings)
	}
	if res.ETag != etag {
		t.Fatalf("etag %s", res.ETag)
	}
	p := res.Postings[0]
	listedURL := p.ApplyURL
	if err := (Source{}).Detail(ctx, client(), platform.Board{Token: "acme"}, &p); err != nil {
		t.Fatal(err)
	}
	if p.ApplyURL != listedURL {
		t.Errorf("ordinary detail changed the list application URL: %q", p.ApplyURL)
	}
	if !strings.Contains(p.DescriptionHTML, "Go") || detailHits != 1 {
		t.Fatalf("detail %q hits %d", p.DescriptionHTML, detailHits)
	}
	again, err := Source{}.Fetch(ctx, client(), platform.Board{Token: "acme", ETag: etag})
	if err != nil {
		t.Fatal(err)
	}
	if !again.NotModified {
		t.Fatal("expected 304")
	}
}

func TestMetadataEmploymentAndDepartment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/jobs/7") {
			_, _ = w.Write([]byte(`{"id":7,"title":"Analyst","content":"<p>Systems</p>","departments":[{"name":"Engineering"}],"metadata":[{"name":"Time Type","value":"Full-time","value_type":"single_select"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"id":7,"title":"Analyst","absolute_url":"https://example.com/7","location":{"name":"Bengaluru"},"metadata":[
			{"name":"Time Type","value":"Full-time","value_type":"single_select"},
			{"name":"Worker Sub-Type","value":"Regular","value_type":"single_select"},
			{"name":"Department","value":"Engineering","value_type":"single_select"},
			{"name":"Job Family","value":"Software","value_type":"single_select"}
		]}]}`))
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	res, err := Source{}.Fetch(ctx, client(), platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	p := res.Postings[0]
	if p.Employment != "Full-time" || p.Department != "Engineering" || p.Team != "Software" {
		t.Fatalf("%+v", p)
	}
	if err := (Source{}).Detail(ctx, client(), platform.Board{Token: "acme"}, &p); err != nil {
		t.Fatal(err)
	}
	if p.Department != "Engineering" || p.Employment != "Full-time" {
		t.Fatalf("detail %+v", p)
	}
}

func TestWorkerSubtypeInternWins(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"id":8,"title":"Engineer","absolute_url":"https://example.com/8","metadata":[
			{"name":"Time Type","value":"Full-time"},
			{"name":"Worker Sub-Type","value":"Intern (Fixed Term)"}
		]}]}`))
	}))
	defer srv.Close()
	res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Postings[0].Employment != "Intern (Fixed Term)" {
		t.Fatalf("%q", res.Postings[0].Employment)
	}
}

func TestNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "missing"})
	var se *httpclient.StatusError
	if !errors.As(err, &se) || se.Status != 404 {
		t.Fatalf("err %v", err)
	}
}

func TestFirstPublicationOnly(t *testing.T) {
	for _, original := range []string{"", "2020-02-03"} {
		var j ghJob
		if err := json.Unmarshal([]byte(`{"updated_at":"2025-01-01","first_published":"`+original+`"}`), &j); err != nil {
			t.Fatal(err)
		}
		got := j.posting().PostedAt
		if original == "" && got != nil || original != "" && (got == nil || got.Year() != 2020) {
			t.Errorf("%q got %v", original, got)
		}
	}
}

func TestCloudflareLocations(t *testing.T) {
	data, err := os.ReadFile("testdata/cloudflare.json")
	if err != nil {
		t.Fatal(err)
	}
	var jobs []ghJob
	if err := json.Unmarshal(data, &jobs); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		mode   string
		places []string
	}{
		{"hybrid", []string{"Bengaluru, India", "India"}},
		{"onsite", []string{"Bengaluru, India"}},
		{"remote", []string{"India"}},
		{"remote", []string{"US"}},
		{"hybrid", []string{"Austin, US", "New York, NY", "San Francisco, CA"}},
		{"remote", []string{"Austin, US", "Denver, CO", "New York, NY", "San Francisco, CA"}},
	}
	if len(jobs) != len(want) {
		t.Fatal(len(jobs))
	}
	for i, j := range jobs {
		p := j.posting()
		remote := want[i].mode == "remote"
		var locations []platform.Location
		for _, place := range want[i].places {
			locations = append(locations, platform.Location{Text: place, Remote: &remote})
		}
		if p.Workplace != want[i].mode || !reflect.DeepEqual(p.Locations, locations) {
			t.Errorf("%s got %q %+v, want %s %v", j.Location.Name, p.Workplace, p.Locations, want[i].mode, want[i].places)
		}
	}
}

func TestUnchangedGreenhouseLocations(t *testing.T) {
	check := func(name, value string) {
		t.Helper()
		var j ghJob
		j.Location.Name = name
		if value != "" {
			j.Metadata = []ghMeta{{Name: "Job Posting Location", Value: json.RawMessage(value)}}
		}
		var want []platform.Location
		if name != "" {
			want = []platform.Location{{Text: name}}
		}
		if p := j.posting(); !reflect.DeepEqual(p.Locations, want) || p.Workplace != "" {
			t.Errorf("%q %s got %+v %s", name, value, p.Locations, p.Workplace)
		}
	}
	// Existing reader and admission boards, plus mixed and named locations.
	for _, name := range []string{"Bengaluru, India", "Bengaluru", "India", "TBD", "Remote", "London, United Kingdom", "Remote - Worldwide", "Remote Mexico", "Singapore", "Hybrid; London", ""} {
		check(name, "")
		if name != "Remote" {
			check(name, `["Paris, France"]`)
		}
	}
	for _, value := range []string{"", "null", "[]", `"India"`, `{"name":"India"}`, `[" "]`, `["India",42]`, `["India",null]`} {
		check("Hybrid", value)
	}
}
