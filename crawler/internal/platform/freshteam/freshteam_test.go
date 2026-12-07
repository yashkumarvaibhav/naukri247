package freshteam

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const robots = "User-agent: *\nAllow: /jobs\nDisallow: /\n"

var board = platform.Board{Token: "acme.freshteam.com"}

func TestVerificationDistinguishesUnclaimedFreshteamTenant(t *testing.T) {
	body := []byte(`<html><head><title>Freshteam</title></head><body><h1>We couldn't find</h1><p>May be this is still fresh! You can claim it now at http://www.freshteam.com</p></body></html>`)
	if !unclaimedPortal(body) {
		t.Fatal("unclaimed tenant placeholder was not recognized")
	}
	if unclaimedPortal([]byte(`<title>Freshteam</title><p>We couldn't find any open jobs for this filter</p>`)) {
		t.Fatal("an ordinary empty search was classified as an unclaimed tenant")
	}
}

func TestFreshteamDepartmentCanContainSeveralJobs(t *testing.T) {
	page, err := url.Parse("https://acme.freshteam.com/jobs")
	if err != nil {
		t.Fatal(err)
	}
	list := `<div class="job-role-list"><div class="job-list">
		<a href="/jobs/F-S_1/developer" data-portal-title="developer"><div class="job-title">Developer</div></a>
		<a href="/jobs/_FS-2/engineer" data-portal-title="engineer"><div class="job-title">Engineer</div></a>
	</div></div>`
	jobs, next, _, err := parseList([]byte(list), page, 1, false)
	if err != nil || next != nil || len(jobs) != 2 || jobs[0].SourceJobID != "F-S_1" || jobs[1].SourceJobID != "_FS-2" {
		t.Fatalf("jobs=%+v next=%v error=%v", jobs, next, err)
	}
}

func TestVerifyLegacyFreshteamCardsWithSeparateAnchors(t *testing.T) {
	page, err := url.Parse("https://acme.freshteam.com/jobs")
	if err != nil {
		t.Fatal(err)
	}
	list := `<div class="job-role-list"><ul class="job-list"><li class="heading">
		<div class="job-list-info"><a href="/jobs/FS1/devops-engineer" class="job-title">DevOps Engineer</a>
		<a href="/jobs/FS1/devops-engineer" class="job-desc">Maintain AWS services</a></div>
		<div class="job-location"><a href="/jobs/FS1/devops-engineer" class="location-info">Hyderabad, Telangana<br/>Full Time</a></div>
	</li></ul></div>`
	jobs, _, _, err := parseList([]byte(list), page, 1, true)
	if err != nil || len(jobs) != 1 || jobs[0].SourceJobID != "FS1" || len(jobs[0].Locations) != 1 || !strings.Contains(jobs[0].Locations[0].Text, "Hyderabad") {
		t.Fatalf("legacy verification jobs=%+v, err=%v", jobs, err)
	}
	if _, _, _, err := parseList([]byte(list), page, 1, false); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("production unexpectedly switched layouts: %v", err)
	}
	conflict := strings.Replace(list, `/jobs/FS1/devops-engineer" class="location-info"`, `/jobs/FS2/unrelated" class="location-info"`, 1)
	if _, _, _, err := parseList([]byte(conflict), page, 1, true); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("verification accepted mismatched links: %v", err)
	}
}

func TestPublicListDetailAndPagination(t *testing.T) {
	list, err := os.ReadFile("testdata/list.html")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("testdata/detail.html")
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.UserAgent() != "naukri247-bot/test (+https://naukri247.tech/bot)" ||
			r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" {
			t.Error("unexpected request method or headers")
		}
		switch r.URL.RequestURI() {
		case "/robots.txt":
			w.Header().Set("Set-Cookie", "session=ignore")
			_, _ = io.WriteString(w, robots)
		case "/jobs":
			_, _ = w.Write(list)
		case "/jobs?page=2":
			page := strings.NewReplacer("FS123", "FS456", "Bengaluru, India", "London, United Kingdom").
				Replace(strings.SplitN(string(list), "<link", 2)[0])
			_, _ = io.WriteString(w, page)
		case "/jobs/FS123/software-engineer":
			_, _ = w.Write(detail)
		default:
			t.Errorf("unexpected request %s", r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	ctx := platform.WithBaseURL(context.Background(), server.URL)
	client := httpclient.New(httpclient.Options{UserAgent: "naukri247-bot/test (+https://naukri247.tech/bot)"})
	source := Source{}
	out, err := source.Fetch(ctx, client, board)
	if err != nil || out.Truncated || len(out.Postings) != 2 || out.BoardName != "Acme Careers" {
		t.Fatalf("list %+v: %v", out, err)
	}
	p := out.Postings[0]
	if p.SourceJobID != "FS123" || !p.NeedsDetail || p.Locations[0].Text != "Bengaluru, India" || p.ListSignature == "" ||
		out.Postings[1].SourceJobID != "FS456" || calls.Load() != 3 {
		t.Fatalf("list postings %+v, requests %d", out.Postings, calls.Load())
	}
	if err := source.Detail(ctx, client, board, &p); err != nil {
		t.Fatal(err)
	}
	if p.NeedsDetail || p.DescriptionPlain != "Build and operate Go APIs." || p.PostedAt == nil || p.Employment != "FULL-TIME" || calls.Load() != 4 {
		t.Fatalf("detail %+v, requests %d", p, calls.Load())
	}
	capped := board
	capped.PageCap = 1
	out, err = source.Fetch(ctx, client, capped)
	if err != nil || !out.Truncated || len(out.Postings) != 1 || calls.Load() != 5 {
		t.Fatalf("capped result %+v: %v, requests %d", out, err, calls.Load())
	}
}

func TestVerifyReadsLegacyPublicDetailWithoutInventingIdentity(t *testing.T) {
	const detail = `<main class="job-details"><header class="job-details-header">
		<h1>Machine Learning Engineer</h1></header>
		<section class="job-details-content">Train and deploy machine learning models.</section></main>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, robots)
		case "/jobs/FS1/machine-learning-engineer":
			_, _ = io.WriteString(w, detail)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	ctx := platform.WithBaseURL(context.Background(), server.URL)
	client := httpclient.New(httpclient.Options{UserAgent: "naukri247-bot/test (+https://naukri247.tech/bot)"})
	source := Source{}
	posting := platform.Posting{SourceJobID: "FS1", Title: "Machine Learning Engineer",
		ApplyURL: "https://acme.freshteam.com/jobs/FS1/machine-learning-engineer", NeedsDetail: true}
	if err := source.Detail(ctx, client, board, &posting); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("production accepted a detail without identity metadata: %v", err)
	}
	verify := board
	verify.VerifyOnly = true
	if err := source.Detail(ctx, client, verify, &posting); err != nil || posting.NeedsDetail || !strings.Contains(posting.DescriptionPlain, "machine learning models") {
		t.Fatalf("verification could not read the matching public detail: %+v, %v", posting, err)
	}
	if desc := legacyJobDescription([]byte(detail), "Unrelated opening"); desc != "" {
		t.Fatalf("verification accepted a mismatched title: %q", desc)
	}
}

func TestFreshteamStopsAtChallengesAndRefusals(t *testing.T) {
	for _, status := range []int{200, 403, 429} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Path == "/robots.txt" {
					_, _ = io.WriteString(w, robots)
					return
				}
				w.Header().Set("Content-Type", "text/html")
				w.WriteHeader(status)
				if status == 200 {
					_, _ = io.WriteString(w, "<html><title>Just a moment...</title></html>")
				}
			}))
			defer server.Close()
			ctx := platform.WithBaseURL(context.Background(), server.URL)
			client := httpclient.New(httpclient.Options{MaxRetries: 3})
			for range 2 {
				if _, err := (Source{}).Fetch(ctx, client, board); err == nil {
					t.Fatal("ignored protection response")
				}
			}
			if calls.Load() != 2 {
				t.Fatalf("retried or failed to stop the host: %d requests", calls.Load())
			}
		})
	}
}

func TestFreshteamRejectsSignInRobots(t *testing.T) {
	for _, htmlPage := range []bool{false, true} {
		t.Run(fmt.Sprint(htmlPage), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/robots.txt" {
					t.Errorf("unexpected request %s", r.URL.Path)
				}
				if htmlPage {
					_, _ = io.WriteString(w, "<html><title>Sign in</title></html>")
					return
				}
				http.Redirect(w, r, "/user/login", http.StatusFound)
			}))
			defer server.Close()
			ctx := platform.WithBaseURL(context.Background(), server.URL)
			if _, err := (Source{}).Fetch(ctx, httpclient.New(httpclient.Options{}), board); !errors.Is(err, httpclient.ErrRobotsUnavailable) {
				t.Fatalf("robots error %v", err)
			}
		})
	}
}

func TestFreshteamPublicationDate(t *testing.T) {
	for _, tc := range []struct {
		name, date, want string
	}{
		{name: "utc timestamp", date: "2026-03-02 04:52:14 UTC", want: "2026-03-02T04:52:14Z"},
		{name: "calendar day", date: "2026-11-28", want: "2026-11-28T00:00:00Z"},
		{name: "absent"},
		{name: "malformed", date: "yesterday"},
		{name: "sentinel", date: "0001-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dateField := ""
			if tc.date != "" {
				dateField = `,"datePosted":"` + tc.date + `"`
			}
			page := `<!doctype html><script type="application/ld+json">{
				"@context":"https://schema.org","@type":"JobPosting",
				"title":"Software Engineer",
				"url":"https://acme.freshteam.com/jobs/FS123/software-engineer",
				"description":"<p>Build and operate Go APIs.</p>",
				"employmentType":"FULL_TIME"` + dateField + `}</script>`
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					_, _ = io.WriteString(w, robots)
					return
				}
				if r.URL.Path != "/jobs/FS123/software-engineer" {
					t.Errorf("path %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				_, _ = io.WriteString(w, page)
			}))
			defer server.Close()
			p := platform.Posting{SourceJobID: "FS123", Title: "Software Engineer", ApplyURL: "https://acme.freshteam.com/jobs/FS123/software-engineer", NeedsDetail: true}
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), server.URL), httpclient.New(httpclient.Options{}), board, &p)
			if err != nil || p.NeedsDetail || p.DescriptionPlain != "Build and operate Go APIs." {
				t.Fatalf("detail %+v err %v", p, err)
			}
			switch {
			case tc.want == "" && p.PostedAt != nil:
				t.Fatalf("stored %v for %q", p.PostedAt, tc.date)
			case tc.want != "" && (p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != tc.want):
				t.Fatalf("posted %v want %s", p.PostedAt, tc.want)
			}
		})
	}
}
