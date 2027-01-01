package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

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
