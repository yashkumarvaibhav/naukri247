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

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

var qualBoard = seed.Board{Company: "Qualcomm", Domain: "qualcomm.com", Platform: "eightfold", Token: "https://careers.qualcomm.com", Site: "qualcomm.com"}

type efFixture struct {
	fakeApply
	state string
}

func (f *efFixture) LoadEightfoldIntake(context.Context) (string, error) { return f.state, nil }
func (f *efFixture) SaveEightfoldIntake(_ context.Context, old, next string) error {
	if old != f.state {
		return fmt.Errorf("stale write")
	}
	f.state = next
	return nil
}
func (f *efFixture) DetailWaiting(context.Context, int64) ([]string, error) {
	return f.last.DetailWaiting, nil
}

func TestEightfoldPauseAndReview(t *testing.T) {
	for _, status := range []int{429, 403, 200} {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				return
			}
			calls.Add(1)
			if status == 200 {
				w.Header().Set("Cf-Mitigated", "challenge")
			}
			w.WriteHeader(status)
		}))
		f := new(efFixture)
		start := time.Now()
		other := seed.Board{Company: "Fortive", Domain: "fortive.com", Platform: "eightfold", Token: "https://fortive.eightfold.ai", Site: "fortive.com"}
		for _, step := range []struct {
			hours  int
			boards []seed.Board
			want   int32
		}{
			{0, []seed.Board{qualBoard, other}, 1}, {23, []seed.Board{other}, 1}, {25, []seed.Board{qualBoard}, 2}, {50, []seed.Board{qualBoard}, 2}, {51, []seed.Board{other}, 3},
		} {
			s, e := Run(context.Background(), Options{Seeds: step.boards, Client: testClient(), BaseURL: srv.URL, Applier: f, Out: io.Discard, workdayNow: func() time.Time { return start.Add(time.Duration(step.hours) * time.Hour) }})
			if e != nil || len(s.Failures) == 0 || calls.Load() != step.want || f.applied != 0 {
				t.Fatalf("status %d hour %d calls %d failures %+v err %v", status, step.hours, calls.Load(), s.Failures, e)
			}
		}
		srv.Close()
	}
}
func TestEightfoldMapBudget(t *testing.T) {
	var lists, details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			return
		case r.URL.RequestURI() == "/careers/sitemap.xml?domain=qualcomm.com":
			lists.Add(1)
			fmt.Fprint(w, "<urlset>")
			for i := 1; i <= 42; i++ {
				fmt.Fprintf(w, "<url><loc>%s/careers/job/%d-software-engineer-india</loc><lastmod>2026-12-01</lastmod></url>", qualBoard.Token, i)
			}
			fmt.Fprint(w, "</urlset>")
		case strings.HasPrefix(r.URL.Path, "/careers/job/"):
			details.Add(1)
			fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","url":"%s%s","title":"Software Engineer","datePosted":"2026-10-10","description":"Build Go APIs and distributed software systems.","jobLocation":{"address":{"addressCountry":"IN","addressLocality":"Pune"}}}</script>`, qualBoard.Token, r.URL.Path)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer srv.Close()
	f := new(efFixture)
	f.known = map[string]store.SourceInfo{}
	for i, want := range []int32{40, 42, 42, 43} {
		if i == 3 {
			f.known["1"] = store.SourceInfo{Stored: true, ListSignature: "old"}
		}
		s, e := Run(context.Background(), Options{Seeds: []seed.Board{qualBoard}, Client: testClient(), BaseURL: srv.URL, Applier: f, Out: io.Discard})
		if e != nil || len(s.Failures) > 0 || details.Load() != want || int(lists.Load()) != i+1 || i == 0 && len(f.last.DetailWaiting) != 2 {
			t.Fatalf("pass %d: lists %d details %d waiting %v failures %+v err %v", i, lists.Load(), details.Load(), f.last.DetailWaiting, s.Failures, e)
		}
		for _, p := range f.last.Postings {
			f.known[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature}
		}
	}
}

func (*fakeApply) LoadEightfoldIntake(context.Context) (string, error)       { return "", nil }
func (*fakeApply) SaveEightfoldIntake(context.Context, string, string) error { return nil }

func TestEightfoldDetailStop(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/careers/sitemap.xml":
			fmt.Fprint(w, "<urlset>")
			for i := 1; i <= 3; i++ {
				fmt.Fprintf(w, "<url><loc>%s/careers/job/%d-software-engineer-india</loc><lastmod>2026-12-01</lastmod></url>", qualBoard.Token, i)
			}
			fmt.Fprint(w, "</urlset>")
		case "/careers/job/1-software-engineer-india":
			hits.Add(1)
			w.WriteHeader(429)
		default:
			t.Errorf("unexpected follow-up %s", r.URL)
		}
	}))
	defer srv.Close()
	f := new(efFixture)
	other := seed.Board{Company: "Fortive", Domain: "fortive.com", Platform: "eightfold", Token: "https://fortive.eightfold.ai", Site: "fortive.com"}
	s, e := Run(context.Background(), Options{Seeds: []seed.Board{qualBoard, other}, Client: testClient(), BaseURL: srv.URL, Applier: f, Out: io.Discard})
	if e != nil || hits.Load() != 1 || f.applied != 0 || len(s.Failures) != 2 || !strings.Contains(f.state, `"qualcomm.com":1`) {
		t.Fatalf("hits %d applied %d state %s failures %+v err %v", hits.Load(), f.applied, f.state, s.Failures, e)
	}
}

func TestEightfoldNewestAcrossWaiting(t *testing.T) {
	f := new(efFixture)
	for i := 42; i >= 1; i-- {
		f.last.DetailWaiting = append(f.last.DetailWaiting, fmt.Sprint(i))
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/careers/sitemap.xml":
			fmt.Fprint(w, "<urlset>")
			for i := 1; i <= 43; i++ {
				stamp := "2026-12-01"
				switch i {
				case 1:
					stamp = "invalid"
				case 2:
					stamp = ""
				case 42:
					stamp = "2026-12-01T23:00:00-02:00"
				case 43:
					stamp = "2026-12-02T02:00:00Z"
				}
				fmt.Fprintf(w, "<url><loc>%s/careers/job/%d-software-engineer-india</loc><lastmod>%s</lastmod></url>", qualBoard.Token, i, stamp)
			}
			fmt.Fprint(w, "</urlset>")
		default:
			n := hits.Add(1)
			want := n
			if n == 1 {
				want = 43
			} else if n == 2 {
				want = 42
			}
			if r.URL.Path != fmt.Sprintf("/careers/job/%d-software-engineer-india", want) {
				t.Errorf("request %d got %s want ID %d", n, r.URL.Path, want)
			}
			fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","url":"%s%s","title":"Software Engineer","description":"Build Go APIs and distributed software systems.","jobLocation":{"address":{"addressCountry":"IN","addressLocality":"Pune"}}}</script>`, qualBoard.Token, r.URL.Path)
		}
	}))
	defer srv.Close()
	s, err := Run(context.Background(), Options{Seeds: []seed.Board{qualBoard}, Client: testClient(), BaseURL: srv.URL, Applier: f, Out: io.Discard})
	if err != nil || len(s.Failures) != 0 || hits.Load() != 40 || strings.Join(f.last.DetailWaiting, ",") != "41,1,2" {
		t.Fatalf("requests %d waiting %v failures %+v err %v", hits.Load(), f.last.DetailWaiting, s.Failures, err)
	}
}
