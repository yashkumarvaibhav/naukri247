package darwinbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

var board = platform.Board{Token: "example.darwinbox.in", Site: "main"}

func TestSignedOutDarwinboxJobs(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("User-Agent") != version.UserAgent || r.Header.Get("Authorization") != "" ||
			r.Header.Get("Cookie") != "" || r.Header.Get("Referer") != "" || r.Header.Get("Sec-Fetch-Site") != "" {
			t.Errorf("unexpected credentials or browser headers on %s", r.URL.Path)
		}
		w.Header().Set("Set-Cookie", "session=fixture; Path=/")
		switch r.URL.Path {
		case "/robots.txt":
			http.Redirect(w, r, "/user/login", http.StatusFound)
		case "/user/login":
			_, _ = io.WriteString(w, "<html><title>Sign in</title></html>")
		case "/ms/candidatev2/main/careers/allJobs":
			_, _ = io.WriteString(w, "<html><title>Example &amp; Company</title></html>")
		case listAPI:
			body, err := io.ReadAll(r.Body)
			if err != nil || r.Method != http.MethodPost || r.URL.RawQuery != "companyId=main" ||
				r.Header.Get("Content-Type") != "application/json" ||
				string(body) != `{"companyId":"main","page":1,"sort_option":"new","limit":50}` {
				t.Errorf("unexpected public list request %s %s", r.Method, r.URL.RequestURI())
			}
			_, _ = io.WriteString(w, `{"status":"success","job_counts":1,"data":[{"id":"a123","title":"Software Engineer",
				"internal_job_code":"ENG-01","locations":"Multiple Locations","tool_tip_locations":["Pune, India","London, United Kingdom"],
				"jd":"<p>Build development tools in Go.</p>","posted_on":1796300000}]}`)
		default:
			t.Errorf("unexpected request to %s", r.URL.Path)
		}
	}))
	defer server.Close()
	ctx := platform.WithBaseURL(context.Background(), server.URL)
	client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent})
	got, err := (Source{}).Fetch(ctx, client, board)
	if err != nil || got.Truncated || got.BoardName != "Example & Company" || len(got.Postings) != 1 || requests.Load() != 4 {
		t.Fatalf("result=%+v requests=%d err=%v", got, requests.Load(), err)
	}
	post := got.Postings[0]
	if post.NeedsDetail || post.SourceJobID != "a123" || post.RequisitionID != "ENG-01" ||
		post.DescriptionPlain != "Build development tools in Go." || len(post.Locations) != 2 ||
		post.Locations[0].Text != "Pune, India" || post.PostedAt == nil || post.ListSignature == "" {
		t.Fatalf("posting=%+v", post)
	}
}

func TestDarwinboxStopsAtJobListHandoffOrRefusal(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusForbidden, http.StatusTooManyRequests, http.StatusOK} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				switch r.URL.Path {
				case "/robots.txt":
					_, _ = io.WriteString(w, "User-agent: *\nAllow: /ms/\n")
				case "/ms/candidatev2/main/careers/allJobs":
					w.Header().Set("Content-Type", "text/html")
					if status == http.StatusFound {
						w.Header().Set("Location", "/user/login")
					}
					if status == http.StatusTooManyRequests {
						w.Header().Set("Retry-After", "1")
					}
					w.WriteHeader(status)
					if status == http.StatusOK {
						_, _ = io.WriteString(w, "<!doctype html><title>Just a moment...</title>")
					}
				default:
					t.Errorf("requested %s after the stop response", r.URL.Path)
				}
			}))
			defer server.Close()
			ctx := platform.WithBaseURL(context.Background(), server.URL)
			client := httpclient.New(httpclient.Options{MaxRetries: 3})
			_, err := (Source{}).Fetch(ctx, client, board)
			if err == nil || requests.Load() != 2 {
				t.Fatalf("requests=%d err=%v", requests.Load(), err)
			}
			if status == http.StatusFound && !errors.Is(err, httpclient.ErrCareerRequest) {
				t.Fatalf("redirect error=%v", err)
			}
			if status == http.StatusOK {
				var challenge *httpclient.ChallengeError
				if !errors.As(err, &challenge) {
					t.Fatalf("challenge error=%v", err)
				}
			}
		})
	}
}
