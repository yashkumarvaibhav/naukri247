package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

const checkOK = "HTTP/1.1 200 OK\r\n\r\n"
const checkDetail = checkOK + `{"jobPostingInfo":{"jobDescription":"<p>Build Go APIs.</p>","location":"Bengaluru","timeType":"Full time","country":{"descriptor":"India"}}}`

func checkList(n int) string {
	var jobs []string
	for i := 0; i < n; i++ {
		jobs = append(jobs, fmt.Sprintf(`{"title":"Software Engineer","externalPath":"/job/Bengaluru/Engineer_JR%d","locationsText":"Bengaluru","postedOn":"Posted Today"}`, i))
	}
	return checkOK + fmt.Sprintf(`{"total":%d,"jobPostings":[%s]}`, n, strings.Join(jobs, ","))
}

func TestOrdinaryWorkdayDetailsAndRetry(t *testing.T) {
	for _, scheduled := range []bool{false, true} {
		var lists, details atomic.Int32
		opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
			reply := lateAllow
			switch {
			case strings.HasSuffix(r.URL.Path, "/jobs"):
				reply = checkList(6)
				if lists.Add(1) == 1 {
					reply = "exit7"
				}
			case strings.Contains(r.URL.Path, "/job/"):
				details.Add(1)
				reply = checkDetail
			}
			_, _ = io.WriteString(w, reply)
		})
		opt.ScheduledCohorts = scheduled
		if scheduled {
			opt.Seeds = make([]seed.Board, 3)
			for i := 0; i < 30; i++ {
				b := lateSeed(fmt.Sprintf("board%d", i))
				opt.Seeds[workdayCohort(b)] = b
			}
			for _, b := range opt.Seeds {
				if b.Tenant == "" {
					t.Fatal("missing cohort")
				}
			}
		}
		sum, err := Run(context.Background(), opt)
		data, marshalErr := json.Marshal(sum)
		if err != nil || marshalErr != nil || lists.Load() != 2 || details.Load() != 6 || sum.Partial || sum.BoardsOK != 1 || sum.Platforms["workday"].TransportRecovered != 1 || strings.Contains(string(data), "WorkdayCheck") {
			t.Fatalf("scheduled=%t lists=%d details=%d err=%v report=%s", scheduled, lists.Load(), details.Load(), err, data)
		}
	}
}

func TestWorkdayCheckWire(t *testing.T) {
	const forbidden = "HTTP/1.1 403 Forbidden\r\n\r\nno"
	const slow = "HTTP/1.1 429 Slow\r\n\r\nslow"
	const bot = checkOK + "<html><title>Just a moment...</title></html>"
	const redirect = "HTTP/1.1 302 Found\r\nLocation: https://other.invalid/policy\r\n\r\nredirect"
	for _, tc := range []struct {
		name, stop string
		limit      int
		replies    []string
	}{
		{"robots denied", "http_403", 1, []string{forbidden}},
		{"robots slow", "http_429", 9, []string{slow}},
		{"robots challenge", "bot", 1, []string{bot}},
		{"redirect", "http_429", 2, []string{redirect, slow}},
		{"redirect budget", "budget", 1, []string{redirect}},
		{"list", "http_403", 2, []string{lateAllow, forbidden}},
		{"detail", "bot", 3, []string{lateAllow, checkList(2), bot}},
		{"partial evidence", "bot", 4, []string{lateAllow, checkList(3), checkDetail, bot}},
		{"detail budget", "budget", 3, []string{lateAllow, checkList(3), checkDetail}},
		{"late", "complete", 5, []string{lateAllow, "exit7", lateAllow, lateJobs, lateJobs}},
		{"no late", "http_429", 8, []string{lateAllow, "exit7", lateAllow, slow}},
		{"late budget", "budget", 4, []string{lateAllow, "exit7", lateAllow, lateJobs}},
		{"between hosts", "budget", 2, []string{lateAllow, lateJobs}},
		{"malformed", "error", 7, []string{lateAllow, checkOK + "{", lateAllow, lateJobs}},
		{"sample", "complete", 9, []string{lateAllow, checkList(6), checkDetail, checkDetail, checkDetail, checkDetail, checkDetail, lateAllow, lateJobs}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var sends atomic.Int32
			opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
				i := int(sends.Add(1)) - 1
				if i >= len(tc.replies) {
					t.Errorf("unexpected send %s", r.URL.Path)
					_, _ = io.WriteString(w, forbidden)
					return
				}
				_, _ = io.WriteString(w, tc.replies[i])
			})
			opt.Applier = nil
			opt.Seeds = append(opt.Seeds, lateSeed("beta"))
			opt.JSONL = t.TempDir() + "/jobs"
			opt.WorkdayCheckLimit = tc.limit
			start := time.Now()
			sum, err := Run(context.Background(), opt)
			check := sum.WorkdayCheck
			if check == nil || !sum.Partial || check.StopReason != tc.stop || check.Attempts != int(sends.Load()) || check.Attempts != len(tc.replies) || check.Limit != tc.limit || sum.WorkdayCurl != "curl 8.test" || time.Since(start) < time.Duration(len(tc.replies)-1)*5*time.Second {
				t.Fatalf("sends=%d err=%v check=%+v summary=%+v", sends.Load(), err, check, sum)
			}
			if tc.name == "partial evidence" || tc.name == "detail budget" {
				data, readErr := os.ReadFile(opt.JSONL) // #nosec G304 -- temporary test output
				if readErr != nil || sum.Kept != 1 || strings.Count(string(data), "\n") != 1 || !strings.Contains(string(data), "Engineer_JR0") {
					t.Fatalf("missing completed job: kept=%d err=%v", sum.Kept, readErr)
				}
			}
			if tc.name == "sample" && (sum.BoardsTruncated != 1 || sum.BoardsOK != 2 || sum.Kept != 5) {
				t.Fatalf("sample %+v", sum)
			}
		})
	}
}
