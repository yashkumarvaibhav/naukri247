package phenom

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Positions and IDs are one-based. Requests use zero-based offsets, with a
// short last page. All cards deliberately have the same title.
func TestPhenomMovingBoundaries(t *testing.T) {
	const total, width, pages = 305, 10, 31
	type cards map[int]int // position -> replacement ID, otherwise identity
	repeat := cards{101: 100}
	swap := cards{101: 111, 111: 101}
	for _, tc := range []struct {
		name          string
		first, repair cards
		changeTotal   int // request number
		conflict      int // request number
		challenge     int // request number
		pageCap       int
		retries       []int
		missing       []int
		truncated     bool
	}{
		{name: "stable"},
		{name: "duplicate page recovers both cards", first: cards{101: 99, 102: 100}, retries: []int{100}},
		{name: "original page recovers", first: cards{100: 101}, retries: []int{100, 90}},
		{name: "second move exposes another original", first: repeat, repair: swap, retries: []int{100, 90, 110}},
		{name: "new original still subject to challenge", first: repeat, repair: swap, challenge: 34, retries: []int{100, 90, 110}},
		{name: "new originals share quarter budget", first: repeat,
			repair:  cards{101: 111, 111: 121, 121: 131, 131: 141, 141: 151, 151: 161, 161: 101},
			retries: []int{100, 90, 110, 120, 130, 140, 150}, missing: []int{101}, truncated: true},
		{name: "persistent repeat", first: repeat, repair: repeat, retries: []int{100, 90}, missing: []int{101}, truncated: true},
		{name: "same page repeat", first: cards{305: 304}, retries: []int{300}},
		{name: "total changes on last page", changeTotal: 31, missing: []int{301, 302, 303, 304, 305}, truncated: true},
		{name: "total changes during repair", first: repeat, changeTotal: 32, retries: []int{100}, missing: []int{101}, truncated: true},
		{name: "conflict on first pass", first: repeat, conflict: 11, missing: []int{101}, truncated: true},
		{name: "full count with conflict", first: repeat, conflict: 32, retries: []int{100}, truncated: true},
		{name: "page cap during repair", first: repeat, repair: swap, pageCap: 33, retries: []int{100, 90}, missing: []int{101}, truncated: true},
		{name: "quarter budget", first: cards{11: 10, 21: 20, 31: 30, 41: 40, 51: 50, 61: 60, 71: 70, 81: 80},
			retries: []int{10, 20, 30, 40, 50, 60, 70}, missing: []int{81}, truncated: true},
		{name: "challenge during repair", first: repeat, challenge: 32, retries: []int{100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls, robots atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					robots.Add(1)
					_, _ = io.WriteString(w, "User-agent: *\nDisallow: /apply\n")
					return
				}
				n := int(calls.Add(1))
				offset, replacements := (n-1)*width, tc.first
				if n > pages {
					if n > pages+len(tc.retries) {
						t.Errorf("unexpected request %d", n)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					offset, replacements = tc.retries[n-pages-1], tc.repair
				}
				from := ""
				if offset > 0 {
					from = strconv.Itoa(offset)
				}
				q := r.URL.Query()
				if robots.Load() != 1 || r.URL.Path != listPath || q.Get("qcountry") != "India" || q.Get("from") != from {
					t.Errorf("request %d: robots=%d url=%s want offset %d", n, robots.Load(), r.URL, offset)
				}
				w.Header().Set("Content-Type", "text/html")
				if n == tc.challenge {
					_, _ = io.WriteString(w, "<html><title>Just a moment...</title></html>")
					return
				}
				declared := total
				if n == tc.changeTotal {
					declared++
				}
				hits := min(width, total-offset)
				_, _ = fmt.Fprintf(w, `<script>{"eagerLoadRefineSearch":{"status":200,"totalHits":%d,"hits":%d,"data":{"ui_selections":{"country":["India"]},"jobs":[`, declared, hits)
				for pos := offset + 1; pos <= offset+hits; pos++ {
					if pos > offset+1 {
						_, _ = io.WriteString(w, ",")
					}
					id := pos
					if replacement, ok := replacements[pos]; ok {
						id = replacement
					}
					city := "Pune"
					if n == tc.conflict && (id == 100 || id == 102) {
						city = "Delhi"
					}
					_, _ = fmt.Fprintf(w, `{"jobId":"J%d","reqId":"R%d","title":"Engineer","city":%q,"country":"India","postedDate":"2026-09-29"}`, id, id, city)
				}
				_, _ = io.WriteString(w, `]}}}</script>`)
			}))
			defer srv.Close()
			client := httpclient.New(httpclient.Options{HostRPS: 1000})
			got, err := (Source{}).Fetch(platform.WithBaseURL(context.Background(), srv.URL), client, platform.Board{Token: indiaURL, PageCap: tc.pageCap})
			if tc.challenge != 0 {
				var challenge *httpclient.ChallengeError
				if !errors.As(err, &challenge) || int(calls.Load()) != tc.challenge || len(got.Postings) != 0 {
					t.Fatalf("calls=%d jobs=%d err=%v", calls.Load(), len(got.Postings), err)
				}
				return
			}
			if err != nil || got.ListedTotal == nil || *got.ListedTotal != total {
				t.Fatalf("listed=%v err=%v", got.ListedTotal, err)
			}
			seen := make(map[string]bool)
			for _, p := range got.Postings {
				id := p.SourceJobID
				if len(id) < 2 || seen[id] || p.Title != "Engineer" || p.RequisitionID != "R"+id[1:] ||
					p.ApplyURL != "https://careers.acme.test/us/en/job/"+id || !p.NeedsDetail ||
					p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-09-29" {
					t.Fatalf("duplicate or altered card %+v", p)
				}
				seen[id] = true
			}
			var missing []int
			for id := 1; id <= total; id++ {
				if !seen["J"+strconv.Itoa(id)] {
					missing = append(missing, id)
				}
			}
			if len(seen) != total-len(tc.missing) || !slices.Equal(missing, tc.missing) ||
				int(calls.Load()) != pages+len(tc.retries) || got.Truncated != tc.truncated {
				t.Fatalf("unique=%d missing=%v requests=%d truncated=%v, want %d %v %d %v",
					len(seen), missing, calls.Load(), got.Truncated, total-len(tc.missing), tc.missing, pages+len(tc.retries), tc.truncated)
			}
		})
	}
}
