package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestDetailTransportKeepsPartialBoard(t *testing.T) {
	for _, tc := range []struct {
		name, platform string
		count          int
		allFail        bool
	}{
		{"middle detail", platform.Greenhouse, 21, false},
		{"all requested details", platform.Greenhouse, 6, true},
		{"company budget", platform.BambooHR, 301, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := seed.Board{Company: "Fable", Domain: "fable.test", Platform: tc.platform, Token: "fable"}
			var rows, want, waiting []string
			var wantDetails int32
			for i := 1; i <= tc.count; i++ {
				id := fmt.Sprint(i)
				if tc.platform == platform.BambooHR {
					b.Token = "fable.bamboohr.com"
					rows = append(rows, fmt.Sprintf(`{"id":%d,"jobOpeningName":"Software Engineer","location":{"city":"Pune","country":"India"}}`, i))
					if i == 11 || i > 300 {
						waiting = append(waiting, id)
					}
					if i > 300 {
						continue
					}
				} else {
					// Even if all detail requests fail, a job with inline text is confirmed.
					inline := ""
					if i == 1 {
						inline = `,"content":"Develop Go services."`
					}
					rows = append(rows, fmt.Sprintf(`{"id":%d,"title":"Software Engineer","absolute_url":"https://fable.test/jobs/%d","location":{"name":"Pune, India"}%s}`, i, i, inline))
					if i == 1 {
						want = append(want, id)
						continue
					}
				}
				wantDetails++
				if i != 11 && !tc.allFail {
					want = append(want, id)
				}
			}
			var lists, details atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
				case "/v1/boards/fable/jobs":
					lists.Add(1)
					_, _ = fmt.Fprintf(w, `{"jobs":[%s]}`, strings.Join(rows, ","))
				case "/careers/list":
					lists.Add(1)
					_, _ = fmt.Fprintf(w, `{"result":[%s]}`, strings.Join(rows, ","))
				default:
					details.Add(1)
					if tc.allFail || strings.HasSuffix(r.URL.Path, "/11") || r.URL.Path == "/careers/11/detail" {
						resetJobBody(t, w)
					} else if tc.platform == platform.BambooHR {
						_, _ = io.WriteString(w, `{"result":{"jobOpening":{"description":"Build Go APIs."}}}`)
					} else {
						_, _ = io.WriteString(w, `{"content":"Build Go APIs."}`)
					}
				}
			}))
			defer srv.Close()
			f := &fakeApply{known: map[string]store.SourceInfo{}}
			var out strings.Builder
			client := httpclient.New(httpclient.Options{HostRPS: 1000, EnterpriseGap: time.Nanosecond})
			sum, err := Run(context.Background(), Options{Client: client, BaseURL: srv.URL, Applier: f, Seeds: []seed.Board{b}, Out: &out})
			if err != nil || lists.Load() != 1 || details.Load() != wantDetails || f.applied != 1 || len(f.failed) != 0 ||
				len(sum.DeferredTransport) != 0 || sum.BoardsFailed != 0 || sum.BoardsOK != 1 || sum.BoardsTruncated != 1 {
				t.Fatalf("lists=%d details=%d applied=%d failed=%v err=%v output=%s", lists.Load(), details.Load(), f.applied, f.failed, err, out.String())
			}
			var saved []string
			for _, p := range f.last.Postings {
				saved = append(saved, p.SourceJobID)
			}
			if !f.last.Truncated || !slices.Equal(saved, want) || !slices.Equal(f.last.ConfirmedPartialIDs, want) ||
				!slices.Equal(f.last.DetailWaiting, waiting) || sum.Expired != 0 || len(f.run.Boards) != 1 || f.run.Boards[0].Closed != 0 ||
				f.run.Boards[0].Outcome != "ok" || f.run.Boards[0].Reason != "truncated" {
				t.Fatalf("saved=%d confirmed=%d want=%d waiting=%v output=%s", len(saved), len(f.last.ConfirmedPartialIDs), len(want), f.last.DetailWaiting, out.String())
			}
			data, err := json.Marshal(sum.BoardEffort)
			if err != nil || !strings.Contains(string(data), `"DetailIssues":["connection"]`) || !strings.Contains(out.String(), "detail_issue=connection") {
				t.Fatalf("missing detail diagnostic: %s %s", data, out.String())
			}
		})
	}
}

func TestLateTransportOnLaterListPage(t *testing.T) {
	page := func(start, count int) string {
		var rows []string
		for i := range count {
			rows = append(rows, fmt.Sprintf(`{"title":"Engineer","externalPath":"/job/Paris/%d","locationsText":"Paris, France"}`, start+i))
		}
		return "HTTP/1.1 200 OK\r\n\r\n" + `{"total":21,"jobPostings":[` + strings.Join(rows, ",") + `]}`
	}
	var lists atomic.Int32
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/robots.txt") {
			_, _ = io.WriteString(w, lateAllow)
			return
		}
		switch lists.Add(1) {
		case 1, 3:
			_, _ = io.WriteString(w, page(0, 20))
		case 2:
			_, _ = io.WriteString(w, "exit28")
		default:
			_, _ = io.WriteString(w, page(20, 1))
		}
	})
	f := opt.Applier.(*fakeApply)
	sum, err := Run(context.Background(), opt)
	if err != nil || lists.Load() != 4 || f.applied != 1 || len(f.failed) != 0 || sum.BoardsOK != 1 ||
		len(sum.DeferredTransport) != 1 || sum.DeferredTransport[0].Reason != "timeout" || sum.Platforms["workday"].TransportRecovered != 1 {
		t.Fatalf("lists=%d applied=%d err=%v output=%s", lists.Load(), f.applied, err, opt.Out)
	}
}

// These readers stop on a failed detail request on b040d921. They must
// preserve that outcome without replaying the entire list.
func TestDetailTransportDoesNotRestartReader(t *testing.T) {
	for _, b := range []seed.Board{
		{Platform: platform.Phenom, Token: "https://careers.fable.test/us/en/search-results?qcountry=India"},
		{Platform: platform.CareerPage, Site: "links", Token: "https://fable.test/work"},
		{Platform: platform.JSONLD, Token: "https://fable.test/work"},
	} {
		t.Run(b.Platform, func(t *testing.T) {
			var lists, details atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
				case "/sitemap.xml":
					http.NotFound(w, r)
				case "/us/en/search-results":
					lists.Add(1)
					_, _ = io.WriteString(w, `<script>{"eagerLoadRefineSearch":{"status":200,"hits":1,"totalHits":1,"data":{"ui_selections":{"country":["India"]},"jobs":[{"jobId":"J1","reqId":"J1","title":"Software Engineer","country":"India","location":"Pune, India","visibilityType":"Internal/External"}]}}}</script>`)
				case "/work":
					lists.Add(1)
					_, _ = io.WriteString(w, `<a href="/jobs/1">Backend Engineer <span>Apply 1</span></a>`)
				case "/jobs/1", "/us/en/job/J1":
					details.Add(1)
					resetJobBody(t, w)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			f := &fakeApply{}
			sum, err := Run(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Applier: f, Seeds: []seed.Board{b}, Out: io.Discard})
			if err != nil || lists.Load() != 1 || details.Load() != 1 || f.applied != 0 || len(f.failed) != 1 ||
				sum.BoardsFailed != 1 || sum.Expired != 0 || len(sum.DeferredTransport) != 0 {
				t.Fatalf("lists=%d details=%d applied=%d failed=%v deferred=%d err=%v", lists.Load(), details.Load(), f.applied, f.failed, len(sum.DeferredTransport), err)
			}
		})
	}
}
