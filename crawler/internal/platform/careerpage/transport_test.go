package careerpage

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestSignedAndPaced(t *testing.T) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "signer.pem")
	if err = os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	signer, err := httpclient.LoadWebBotAuth(file)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var times []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		times = append(times, time.Now())
		if r.Header.Get("Signature") == "" || r.Header.Get("User-Agent") != version.UserAgent || r.Method != http.MethodGet {
			t.Error("unsigned or unexpected request")
		}
		switch r.URL.RequestURI() {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /\n")
		case "/work?lang=en":
			_, _ = io.WriteString(w, `<a href="/jobs/1">Software Engineer</a>`)
		case "/jobs/1":
			_, _ = io.WriteString(w, proof)
		case "/partial":
			_, _ = io.WriteString(w, `{"hasMore":true,"jobs":[{"id":"1","title":"Software Engineer","location":"Pune","url":"/jobs/1","datePosted":"2024-03-01"}]}`)
		default:
			t.Error(r.URL)
		}
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, WebBotAuth: signer, HostRPS: 1000})
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	if _, err = (Source{}).Fetch(ctx, c, board("links")); err != nil {
		t.Fatal(err)
	}
	// The ordinary JSON list request supplies the entire review. Even a
	// partial response with a detail URL adds no follow-up or page fetch.
	b := board("json")
	b.Token = "https://jobs.lilac.example/partial"
	review := JSONReview{Selected: map[string]bool{"1": true}}
	result, err := (Source{JSONReview: &review}).Fetch(ctx, c, b)
	if err != nil || !result.Truncated || !review.Direct("1") || len(result.Postings) != 1 {
		t.Fatal(result, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(times) != 4 || times[2].Sub(times[0]) < 1800*time.Millisecond {
		t.Fatal(times)
	}
}

func TestDisallowedCardPaths(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /jobs/\n")
		case "/work":
			_, _ = io.WriteString(w, `<a href="/jobs/a"><h3>Map Developer</h3><p>Full-time</p></a><a href="/jobs/b"><h3>Map Analyst</h3><p>Full-time</p></a>`)
		default:
			t.Errorf("forbidden request %s", r.URL)
		}
	}))
	defer server.Close()
	client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000})
	r, err := (Source{}).Fetch(platform.WithBaseURL(context.Background(), server.URL), client, board("page"))
	if err != nil || r.Truncated || len(r.Postings) != 2 || r.Postings[0].ApplyURL != cardHost+"/jobs/a" || r.Postings[1].ApplyURL != cardHost+"/jobs/b" {
		t.Fatal(err, r)
	}
}

func TestExpiredCardBoard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("expired board requested %s", r.URL.Path)
	}))
	defer srv.Close()
	ctx, cancel := context.WithDeadline(platform.WithBaseURL(context.Background(), srv.URL), time.Now().Add(-time.Second))
	defer cancel()
	c := httpclient.New(httpclient.Options{Timeout: 100 * time.Millisecond})
	r, err := (Source{}).Fetch(ctx, c, board("page"))
	if !errors.Is(err, context.DeadlineExceeded) || len(r.Postings) != 0 {
		t.Fatalf("expired board: %v jobs=%d", err, len(r.Postings))
	}
}
