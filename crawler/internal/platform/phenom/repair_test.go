package phenom

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestDetailEvidence(t *testing.T) {
	const anonymous = `<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","description":"Build tools"}</script>`
	const identified = `<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","description":"Build services","identifier":{"value":"J7"}}</script>`
	const canonical = `<link rel="canonical" href="https://careers.acme.test/us/en/job/J7/Engineer">`
	const embedded = `<script>{"jobDetail":"data.job","jobDetail":{"status":200,"data":{"job":{"jobId":"J7","jobSeqNo":"SEQ7","reqId":"J7","visibilityType":"Internal/External"}}}}</script>`
	for _, tc := range []struct{ name, body, want string }{
		{"later match", anonymous + strings.ReplaceAll(identified, "J7", "J8") + identified, "Build services"},
		{"number", canonical + embedded + anonymous, "Build tools"},
		{"sequence", strings.ReplaceAll(canonical, "J7", "SEQ7") + embedded + anonymous, "Build tools"},
		{"wrong canonical", strings.ReplaceAll(canonical, "J7", "J70") + embedded + anonymous, ""},
		{"wrong job", canonical + strings.ReplaceAll(embedded, "J7", "J8") + anonymous, ""},
		{"wrong identifier", canonical + embedded + strings.ReplaceAll(identified, "J7", "J8"), ""},
		{"no canonical", embedded + anonymous, ""},
		{"mapping before object", `<script>{"jobDetail":"data.job"}</script><script>{"jobDetail":{"status":200,"data":{"job":{"jobId":"J7","reqId":"J7","visibilityType":"External","postingStatus":"OPEN","description":"Write tests"}}}}</script>`, "Write tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/robots.txt" {
					_, _ = io.WriteString(w, tc.body)
				}
			}))
			defer srv.Close()
			p := platform.Posting{SourceJobID: "J7", RequisitionID: "J7", NeedsDetail: true}
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{HostRPS: 1000}), platform.Board{Token: indiaURL}, &p)
			if p.DescriptionPlain != tc.want || p.NeedsDetail != (tc.want == "") || (tc.want == "" && !errors.Is(err, platform.ErrInvalidPortal)) || (tc.want != "" && err != nil) {
				t.Fatalf("detail=%+v err=%v", p, err)
			}
		})
	}
}

func TestBoundedPageRepair(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		changeAt, repairAt, requests int
		complete                     bool
	}{
		{"swapped boundary", 0, 9, 9, true},
		{"changing total", 4, 0, 4, false},
		{"changed on retry", 9, 0, 9, false},
		{"quarter budget", 0, 0, 10, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				n := int(calls.Add(1))
				offset, _ := strconv.Atoi(r.URL.Query().Get("from"))
				if n == 9 && offset != 6 {
					t.Errorf("first repair offset=%d", offset)
				}
				total := 16
				if n == tc.changeAt {
					total++
				}
				a := offset
				if offset == 6 && n != tc.repairAt {
					a = 5
				}
				_, _ = fmt.Fprintf(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":2,"totalHits":%d,"data":{"ui_selections":{"country":["India"]},"jobs":[{"jobId":"J%d","reqId":"J%d","title":"Engineer"},{"jobId":"J%d","reqId":"J%d","title":"Engineer"}]}}}</script>`, total, a, a, offset+1, offset+1)
			}))
			defer srv.Close()
			got, err := (Source{}).Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{HostRPS: 1000}), platform.Board{Token: indiaURL})
			if err != nil || got.Truncated == tc.complete || int(calls.Load()) != tc.requests || tc.complete && len(got.Postings) != 16 {
				t.Fatalf("requests=%d truncated=%v jobs=%d err=%v", calls.Load(), got.Truncated, len(got.Postings), err)
			}
		})
	}
}
