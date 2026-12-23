// Package admissiontest exercises the two CLI consumers with the same fake
// Greenhouse boards and the actual full-count verification path.
package admissiontest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/crawl"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

type fixture struct {
	name, listPlace, detailPlace string
	listURL, detailURL           [2]string
	reason                       string
	india, outside, requests     int
}

// Greenhouse verifies each board and passes the receipt and expected hold
// reason (empty for a pass) through to the consumer even on a count mismatch.
func Greenhouse(t *testing.T, check func(*testing.T, crawl.VerifyLine, string)) {
	t.Helper()
	const (
		one     = "https://jobs.example.test/apply/1"
		tracked = "https://JOBS.example.test/apply/1/?utm_source=job&gh_src=x#form"
		two     = "https://jobs.example.test/apply/2"
	)
	for _, f := range []fixture{
		{name: "detail TBD", listPlace: "India", detailPlace: "TBD", reason: "ambiguous_location", india: 5, requests: 6},
		{name: "detail unspecified remote", listPlace: "India", detailPlace: "Remote", reason: "ambiguous_location", india: 5, requests: 6},
		{name: "initial TBD", listPlace: "TBD", reason: "ambiguous_location", india: 5, requests: 5},
		{name: "initial unspecified remote", listPlace: "Remote", reason: "ambiguous_location", india: 5, requests: 5},
		{name: "foreign detail", listPlace: "India", detailPlace: "London, United Kingdom", india: 5, outside: 1, requests: 6},
		{name: "foreign list", listPlace: "London, United Kingdom", india: 5, outside: 1, requests: 5},
		{name: "Indian city", listPlace: "India", detailPlace: "Bengaluru, India", reason: "tie", india: 6, requests: 6},
		{name: "worldwide remote", listPlace: "India", detailPlace: "Remote - Worldwide", reason: "tie", india: 6, requests: 6},
		{name: "same detail applications", detailURL: [2]string{one, one}, reason: "ambiguous_identity", india: 5, requests: 5},
		{name: "tracked detail applications", detailURL: [2]string{one, tracked}, reason: "ambiguous_identity", india: 5, requests: 5},
		{name: "detail matches another list", listURL: [2]string{"", one}, detailURL: [2]string{tracked, ""}, reason: "ambiguous_identity", india: 5, requests: 5},
		{name: "conflicting destinations", listURL: [2]string{one, ""}, detailURL: [2]string{two, ""}, reason: "conflicting_detail", india: 5, requests: 5},
		{name: "equivalent forms", listURL: [2]string{one, two}, detailURL: [2]string{tracked, two}, india: 5, requests: 5},
		{name: "distinct applications", detailURL: [2]string{one, two}, india: 5, requests: 5},
	} {
		t.Run(f.name, func(t *testing.T) {
			line := f.verify(t)
			s := line.Sample
			if line.Status != "ok" || line.Requests != f.requests || line.Tech != 3 || line.India != f.india ||
				s.OutsideIndia != f.outside || s.Other != 2 || s.Unsure != f.india-5 ||
				s.Complete != (f.reason == "" || f.reason == "tie") || line.AdmissionReason(time.Now()) != f.reason {
				t.Errorf("got %d/%d outside=%d complete=%v reason=%q requests=%d, want %q (sample=%+v)", line.Tech, line.India, s.OutsideIndia, s.Complete, line.AdmissionReason(time.Now()), line.Requests, f.reason, s)
			}
			check(t, line, f.reason)
		})
	}
}

func (f fixture) verify(t *testing.T) crawl.VerifyLine {
	t.Helper()
	const path = "/v1/boards/example/jobs"
	titles := []string{"Software Engineer", "Data Engineer", "Backend Engineer", "Account Executive", "Account Executive"}
	if f.listPlace != "" {
		titles = append(titles, "Coordinator")
	}
	job := func(i int, detail bool) map[string]any {
		place := "India"
		if i == 6 {
			place = f.listPlace
			if detail {
				place = f.detailPlace
			}
		}
		row := map[string]any{"id": i, "title": titles[i-1], "location": map[string]string{"name": place}}
		if detail {
			row["content"] = "Join our team."
		}
		if i <= 2 {
			if detail {
				row["absolute_url"] = f.detailURL[i-1]
			} else {
				row["absolute_url"] = f.listURL[i-1]
			}
		}
		return row
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/robots.txt":
			return
		case path:
			var jobs []map[string]any
			for i := range titles {
				jobs = append(jobs, job(i+1, false))
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"jobs": jobs}); err != nil {
				t.Error(err)
			}
		default:
			i, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, path+"/"))
			if err != nil || i < 1 || i > len(titles) || i == 4 || i == 5 || i == 6 && f.detailPlace == "" {
				t.Errorf("unexpected request %s", r.URL.Path)
				http.NotFound(w, r)
				return
			}
			if err := json.NewEncoder(w).Encode(job(i, true)); err != nil {
				t.Error(err)
			}
		}
	}))
	defer server.Close()
	client := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, HostConcurrency: 2, GlobalConcurrency: 2})
	lines, err := crawl.Verify(context.Background(), crawl.Options{Client: client, BaseURL: server.URL, CountTech: true,
		Seeds: []seed.Board{{Platform: "greenhouse", Token: "example", Company: "Example", Domain: "example.test"}}})
	if err != nil || len(lines) != 1 || lines[0].Sample == nil || int(calls.Load()) != f.requests || lines[0].Total != len(titles) {
		t.Fatalf("verify=%+v err=%v wire=%d want=%d", lines, err, calls.Load(), f.requests)
	}
	return lines[0]
}
