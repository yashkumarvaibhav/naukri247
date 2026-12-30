package crawl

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
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

const candidateDetail = "<h1>Backend Engineer</h1><p>Location: Pune</p><p>Posted on: 21-07-2024</p>Requirements: Java and SQL. Apply now"

func candidateBoard(t *testing.T, site string, handler http.HandlerFunc) (Summary, *fakeApply, string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: platform.CareerPage, Site: site, Token: "https://fable.test/work"}
	f := &fakeApply{known: map[string]store.SourceInfo{}}
	var out strings.Builder
	client := httpclient.New(httpclient.Options{HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }})
	sum, err := Run(t.Context(), Options{Applier: f, Client: client, BaseURL: srv.URL, Seeds: []seed.Board{b}, Out: &out})
	if err != nil {
		t.Fatal(err)
	}
	return sum, f, out.String()
}

func TestCandidateLaterListRetryBudget(t *testing.T) {
	var first, second atomic.Int32
	var details [careerpage.MaxDetails]atomic.Int32
	sum, f, out := candidateBoard(t, "links", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
		case "/work":
			first.Add(1)
			_, _ = io.WriteString(w, `<a href="/jobs/0">Backend Engineer</a><a rel="next" href="?page=2">Next</a>`)
		case "/work?page=2":
			if second.Add(1) == 1 {
				resetJobBody(t, w)
				return
			}
			for i := 1; i < len(details); i++ {
				_, _ = fmt.Fprintf(w, `<a href="/jobs/%d">Backend Engineer</a>`, i)
			}
		default:
			var id int
			if _, err := fmt.Sscanf(r.URL.Path, "/jobs/%d", &id); err != nil || id < 0 || id >= len(details) {
				t.Errorf("unexpected detail %s", r.URL.Path)
				return
			}
			details[id].Add(1)
			_, _ = io.WriteString(w, candidateDetail)
		}
	})
	counts := sum.Platforms[platform.CareerPage]
	if len(sum.DeferredTransport) != 1 || counts.DeferredTransport != 1 || counts.TransportRetried != 1 || counts.TransportRecovered != 1 {
		t.Fatalf("late retry counts=%+v output=%s", counts, out)
	}
	if first.Load() != 2 || second.Load() != 2 || f.applied != 1 || len(f.failed) != 0 ||
		sum.BoardsOK != 1 || sum.BoardsTruncated != 0 || len(f.last.Postings) != len(details) {
		t.Fatalf("lists=%d/%d applied=%d saved=%d failed=%v output=%s", first.Load(), second.Load(), f.applied, len(f.last.Postings), f.failed, out)
	}
	for i := range details {
		if details[i].Load() != 1 {
			t.Errorf("detail %d read %d times", i, details[i].Load())
		}
	}
	for _, p := range f.last.Postings {
		if p.DateFact == nil || p.DateFact.Date != "2024-07-21" || p.PostedAt == nil {
			t.Errorf("lost publication on %s: %+v", p.SourceJobID, p.DateFact)
		}
	}
}

func TestCandidateDetailTransport(t *testing.T) {
	for _, site := range []string{"links", "page"} {
		t.Run(site, func(t *testing.T) {
			var lists, details atomic.Int32
			sum, f, out := candidateBoard(t, site, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
				case "/work":
					lists.Add(1)
					if site == "links" {
						_, _ = io.WriteString(w, `<a href="/jobs/1">Backend Engineer</a>`)
					} else {
						_, _ = io.WriteString(w, `<article><div><h3>Backend Engineer</h3><p>Location: Pune</p><p>Full time</p><p>Maintain the bronze queue.</p></div><div><a href="/jobs/1">Apply</a></div></article>`)
					}
				case "/jobs/1":
					details.Add(1)
					resetJobBody(t, w)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			})
			if lists.Load() != 1 || details.Load() != 1 || len(sum.DeferredTransport) != 0 ||
				len(sum.BoardEffort) != 1 || strings.Join(sum.BoardEffort[0].DetailIssues, ",") != "connection" ||
				!strings.Contains(out, "detail_issue=connection") ||
				(site == "links" && (f.applied != 0 || sum.BoardsFailed != 1)) ||
				(site == "page" && (f.applied != 1 || sum.BoardsOK != 1)) {
				t.Fatalf("lists=%d details=%d applied=%d output=%s", lists.Load(), details.Load(), f.applied, out)
			}
		})
	}
}

func TestCandidateMissingDetailIsLocal(t *testing.T) {
	const list = `<a href="/jobs/gone">Backend Engineer</a><a href="/jobs/ok">Backend Engineer</a>`
	sum, f, out := candidateBoard(t, "links", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
		case "/work":
			_, _ = io.WriteString(w, list+`<a href="/jobs/absent">Backend Engineer</a>`)
		case "/jobs/gone":
			w.WriteHeader(http.StatusGone)
		case "/jobs/absent":
			http.NotFound(w, r)
		case "/jobs/ok":
			_, _ = io.WriteString(w, candidateDetail)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	if f.applied != 1 || sum.BoardsTruncated != 1 || len(f.last.Postings) != 1 || f.last.Postings[0].DateFact == nil {
		t.Fatal(out)
	}
	b := platform.Board{Token: "https://fable.test/work", Site: "links"}
	res, err := careerpage.Read(b, func(raw string) ([]byte, error) {
		switch raw {
		case b.Token:
			return []byte(list), nil
		case "https://fable.test/jobs/ok":
			return []byte(candidateDetail), nil
		default:
			return nil, careerpage.ErrMissingFile
		}
	})
	if err != nil || !res.Truncated || len(res.Postings) != 1 || res.Postings[0].ResolveDate(time.Now()) == nil {
		t.Fatalf("saved files: rows=%d truncated=%t err=%v", len(res.Postings), res.Truncated, err)
	}
}
