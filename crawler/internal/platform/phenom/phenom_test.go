package phenom

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/postingtest"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

const listPath = "/us/en/search-results"
const indiaURL = "https://careers.acme.test" + listPath + "?qcountry=India"

func TestPublicEmbeddedListAndJobPosting(t *testing.T) {
	for _, prefix := range []string{"", "/careers", "/careers/job-search"} {
		t.Run("list"+prefix, func(t *testing.T) { checkPublicList(t, prefix) })
	}
}

func TestPhenomInvalidPrefix(t *testing.T) {
	for _, prefix := range []string{"/a/b/c", "/..", "/a/..", "/a%2Fb", "/a//b", "/a/%2e%2e"} {
		b := platform.Board{Token: "https://careers.acme.test" + prefix + "/global/en/search-results?qcountry=India"}
		if b.Valid(platform.Phenom) {
			t.Errorf("accepted %s", prefix)
		}
	}
}

func checkPublicList(t *testing.T, prefix string) {
	globalListPath := prefix + "/global/en/search-results"
	globalJobPath := prefix + "/global/en/job/R-288001"
	list, err := os.ReadFile("testdata/list.html")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("testdata/detail.html")
	if err != nil {
		t.Fatal(err)
	}
	var pages atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != version.UserAgent ||
			r.Header.Get("Cookie") != "" || r.Header.Get("Referer") != "" {
			t.Error("expected signed-out GET with the honest user agent")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: */apply\n")
		case globalListPath:
			pages.Add(1)
			q := r.URL.Query()
			if q.Get("qcountry") != "India" || q.Has("s") {
				t.Errorf("filter lost: %s", r.URL.RawQuery)
			}
			switch q.Get("from") {
			case "":
				_, _ = w.Write(list)
			case "2":
				_, _ = io.WriteString(w, `<script>phApp.ddo={"eagerLoadRefineSearch":{"status":200,"totalHits":3,"hits":1,"data":{"ui_selections":{"country":["India"]},"jobs":[{"jobId":"R-288003","reqId":"R-288003","title":"IT Engineer","country":"India","city":"Mumbai"}]}}};</script>`)
			default:
				t.Errorf("unexpected offset %s", q.Get("from"))
			}
		case globalJobPath:
			w.Header().Set("Set-Cookie", "fixture_session=ignore")
			http.Redirect(w, r, globalJobPath+"/Platform-Engineer", http.StatusFound)
		case globalJobPath + "/Platform-Engineer":
			_, _ = w.Write(detail)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000})
	b := platform.Board{Token: "https://careers.acme.test" + globalListPath + "?qcountry=India"}
	got, err := (Source{}).Fetch(ctx, client, b)
	if err != nil || got.Truncated || got.ListedTotal == nil || *got.ListedTotal != 3 || len(got.Postings) != 3 || pages.Load() != 2 {
		t.Fatalf("result=%+v pages=%d err=%v", got, pages.Load(), err)
	}
	postingtest.Days(t, got.Postings[:1], "phenom.postedDate", "2026-12-01")
	p := got.Postings[0]
	if p.SourceJobID != "R-288001" || p.RequisitionID != p.SourceJobID || p.PostedAt == nil ||
		p.ApplyURL != "https://careers.acme.test"+globalJobPath || len(p.Locations) != 2 ||
		p.Locations[0].Country != "Singapore" || p.Locations[1].Text != "Pune, India" || p.ListSignature == "" {
		t.Fatalf("unexpected posting %+v", p)
	}
	if remote := got.Postings[1]; remote.Workplace != "remote" || remote.Locations[0].Remote == nil || !*remote.Locations[0].Remote {
		t.Fatalf("expected India remote posting: %+v", remote)
	}
	if err := (Source{}).Detail(ctx, client, b, &p); err != nil || p.NeedsDetail ||
		p.DescriptionPlain != "Build Go APIs and operate PostgreSQL." || p.RequisitionID != "R-288001" {
		t.Fatalf("detail=%+v err=%v", p, err)
	}
}

func TestUnreliablePhenomPagesCannotConfirmBoard(t *testing.T) {
	const row = `{"jobId":"R-1","reqId":"R-1","title":"Software Engineer","country":"India"}`
	const prefix = `<script>phApp.ddo={"eagerLoadRefineSearch":{"status":200,"totalHits":2,"hits":1,"data":{`
	const suffix = `"jobs":[` + row + `]}}};</script>`
	const selected = prefix + `"ui_selections":{"country":["India"]},` + suffix
	for _, tc := range []struct {
		name, later string
		cap         int
		wantError   bool
	}{
		{"filter disappeared", prefix + suffix, 0, true},
		{"session-dependent list", `<html><script>phApp.ddo={};</script></html>`, 0, true},
		{"repeated page", selected, 0, false},
		{"page cap", "", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				body := selected
				if r.URL.Query().Get("from") != "" {
					body = tc.later
				}
				_, _ = io.WriteString(w, body)
			}))
			defer srv.Close()
			ctx := platform.WithBaseURL(context.Background(), srv.URL)
			c := httpclient.New(httpclient.Options{HostRPS: 1000})
			result, err := (Source{}).Fetch(ctx, c, platform.Board{Token: indiaURL, PageCap: tc.cap})
			if tc.wantError && !errors.Is(err, platform.ErrInvalidPortal) || !tc.wantError && (err != nil || !result.Truncated) {
				t.Fatalf("list=%+v err=%v", result, err)
			}
		})
	}
}

func TestPhenomStopsOnChallenge(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/robots.txt" {
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<html><title>Just a moment...</title></html>")
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	client := httpclient.New(httpclient.Options{HostRPS: 1000, MaxRetries: 3})
	source, board := Source{}, platform.Board{Token: indiaURL}
	_, err := source.Fetch(ctx, client, board)
	var challenged *httpclient.ChallengeError
	if !errors.As(err, &challenged) {
		t.Fatalf("list challenge: %v", err)
	}
	p := platform.Posting{SourceJobID: "R-1", RequisitionID: "R-1"}
	if err := source.Detail(ctx, client, board, &p); !errors.As(err, &challenged) || requests.Load() != 2 {
		t.Fatalf("request after challenge: err=%v requests=%d", err, requests.Load())
	}
}

func TestDetailRejectsDifferentRequisition(t *testing.T) {
	html, err := os.ReadFile("testdata/detail.html")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/job/") {
			_, _ = w.Write(html)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	client := httpclient.New(httpclient.Options{HostRPS: 1000})
	p := platform.Posting{SourceJobID: "R-288004", RequisitionID: "R-288004"}
	if err := (Source{}).Detail(ctx, client, platform.Board{Token: indiaURL}, &p); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("mismatched requisition accepted: %v", err)
	}
}

func TestPublicEmbeddedDetailRequiresMatchingOpenExternalJob(t *testing.T) {
	const job = `{"jobId":"R-288004","reqId":"R-288004","postingStatus":"OPEN","visibilityType":"External",
		"type":"Full time","description":"<p>Build Go APIs.</p>","multi_location":[{"city":"Pune","country":"India"}]}`
	for _, tc := range []struct {
		name, old, new string
		wantError      bool
	}{
		{"open", "", "", false},
		{"different requisition", `"reqId":"R-288004"`, `"reqId":"R-288005"`, true},
		{"different posting", `"jobId":"R-288004"`, `"jobId":"R-288005"`, true},
		{"closed", `"OPEN"`, `"CLOSED"`, true},
		{"internal", `"External"`, `"Internal"`, true},
		{"past end date", `"type":"Full time"`, `"jobPostingEndDate":"2000-01-01"`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
				case "/us/en/job/R-288004":
					row := strings.Replace(job, tc.old, tc.new, 1)
					_, _ = fmt.Fprintf(w, `<script type="application/ld+json"></script>
						<script>phApp.ddo={"jobDetail":{"status":200,"data":{"job":%s}}};</script>`, row)
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
				}
			}))
			defer server.Close()
			ctx := platform.WithBaseURL(context.Background(), server.URL)
			client := httpclient.New(httpclient.Options{HostRPS: 1000})
			p := platform.Posting{SourceJobID: "R-288004", RequisitionID: "R-288004", NeedsDetail: true}
			err := (Source{}).Detail(ctx, client, platform.Board{Token: indiaURL}, &p)
			if tc.wantError {
				if !errors.Is(err, platform.ErrInvalidPortal) || !p.NeedsDetail {
					t.Fatalf("invalid posting accepted: %+v %v", p, err)
				}
			} else if err != nil || p.NeedsDetail || p.DescriptionPlain != "Build Go APIs." || p.Employment != "Full time" {
				t.Fatalf("valid posting rejected: %+v %v", p, err)
			}
		})
	}
}

func TestOverlappingPagesRecoverUnstableBoundaries(t *testing.T) {
	var mu sync.Mutex
	var offsets []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		offset := r.URL.Query().Get("from")
		mu.Lock()
		offsets = append(offsets, offset)
		mu.Unlock()
		var a, b string
		switch offset {
		case "":
			a, b = "R-1", "R-2"
		case "2":
			a, b = "R-2", "R-4"
		case "1":
			a, b = "R-2", "R-3"
		default:
			t.Errorf("unexpected offset %q", offset)
		}
		_, _ = fmt.Fprintf(w, `<script>phApp.ddo={"eagerLoadRefineSearch":{"status":200,"totalHits":4,"hits":2,
		  "data":{"ui_selections":{"country":["India"]},"jobs":[
		    {"jobId":%q,"reqId":%q,"title":"Software Engineer","country":"India"},
		    {"jobId":%q,"reqId":%q,"title":"Software Engineer","country":"India"}
		  ]}}};</script>`, a, a, b, b)
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	client := httpclient.New(httpclient.Options{HostRPS: 1000, HostConcurrency: 1})
	result, err := (Source{}).Fetch(ctx, client, platform.Board{Token: indiaURL})
	mu.Lock()
	defer mu.Unlock()
	if err != nil || result.Truncated || len(result.Postings) != 4 || !slices.Equal(offsets, []string{"", "2", "1"}) {
		t.Fatalf("result=%+v offsets=%v err=%v", result, offsets, err)
	}
}

func TestPhenomJobPrefixCanonical(t *testing.T) {
	const origin = "https://careers.acme.test"
	list, err := url.Parse(origin + "/job/global/en/search-results/")
	if err != nil {
		t.Fatal(err)
	}
	page := detailBase(list) + "J7"
	link := []byte(`<link rel="canonical" href="/job/global/en/job/J7/Engineer">`)
	if page != origin+"/job/global/en/job/J7" || !canonicalMatches(link, page, "J7", "SEQ7") || canonicalMatches(link, origin+"/global/en/job/J7", "J7", "SEQ7") {
		t.Fatal(page)
	}
}

func TestRepostedPhenom(t *testing.T) {
	p, ok := (job{ID: "R-700", Requisition: "R-700", Title: "Data Engineer", PostedDate: "2026-09-29"}).posting("https://larkpond.example/job/")
	if !ok {
		t.Fatal("list row")
	}
	err := applyDetail([]byte(`<script type="application/ld+json">{"@type":"JobPosting","identifier":"R-700","title":"Data Engineer","description":"Build cloud tooling","datePosted":"2026-11-25"}</script>`), p.ApplyURL, &p)
	if err != nil || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-09-29" || !strings.Contains(p.DateEvidence, "reposted") {
		t.Fatal(err, p)
	}
}

func TestEmbeddedAndMarkupRepost(t *testing.T) {
	const markup = `<script type="application/ld+json">{"@type":"JobPosting","identifier":"Q-990","title":"QA Engineer","description":"Design test plans","datePosted":"2026-11-25"}</script>`
	for _, tc := range []struct{ id, want string }{{"Q-990", "2026-09-29"}, {"Q-991", "2026-11-25"}} {
		p := platform.Posting{Title: "QA Engineer", SourceJobID: "Q-990", RequisitionID: "Q-990"}
		body := markup + `<script>phApp.ddo={"jobDetail":{"status":200,"data":{"job":{"jobId":"` + tc.id + `","reqId":"Q-990","postedDate":"2026-09-29","postingStatus":"OPEN","visibilityType":"External"}}}};</script>`
		if err := applyDetail([]byte(body), "https://birchpond.example/job/Q-990", &p); err != nil || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != tc.want {
			t.Fatal(err, p)
		}
	}
}
