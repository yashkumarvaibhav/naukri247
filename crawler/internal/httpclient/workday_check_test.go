package httpclient

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

func TestCheckRetryAndPacing(t *testing.T) {
	for _, limit := range []int{2, 3} {
		synctest.Test(t, func(t *testing.T) {
			c := New(Options{UserAgent: version.UserAgent, WebBotAuth: rfc8037Signer(t), WorkdayGap: 7 * time.Second, MaxRetries: 2})
			check := &WorkdayCheck{Limit: limit}
			var sends int
			var last time.Time
			c.http.Transport = fakeWires(c, func(r *http.Request) (*http.Response, error) {
				sends++
				if check.Attempts != sends || r.UserAgent() != version.UserAgent || r.Header.Get("Signature") == "" {
					t.Fatalf("send %d not counted or signed", sends)
				}
				if !last.IsZero() && time.Since(last) < 9*time.Second {
					t.Fatal("ignored crawl delay")
				}
				last = time.Now()
				res := &http.Response{Header: http.Header{}, StatusCode: 200, Body: http.NoBody}
				switch sends {
				case 1:
					res.Body = io.NopCloser(strings.NewReader("User-agent: *\nCrawl-delay: 9\nAllow: /\n"))
				case 2:
					res.StatusCode = 503
				}
				return res, nil
			})
			_, err := c.Get(WithWorkdayCheck(context.Background(), check), "https://a.wd1.myworkdayjobs.com/jobs", nil)
			if sends != limit || check.Attempts != sends || (limit == 2 && (check.StopReason != "budget" || err == nil)) || (limit == 3 && (check.StopReason != "" || err != nil)) {
				t.Fatalf("sends=%d check=%+v err=%v", sends, check, err)
			}
		})
	}
}

func TestCheckCurlPreparationIsNotASend(t *testing.T) {
	check := &WorkdayCheck{Limit: 2}
	c := New(Options{CurlPath: t.TempDir() + "/absent"})
	_, err := c.Get(WithWorkdayCheck(context.Background(), check), "https://a.wd1.myworkdayjobs.com/jobs", nil)
	if err == nil || check.Attempts != 0 {
		t.Fatalf("check=%+v err=%v", check, err)
	}
}
