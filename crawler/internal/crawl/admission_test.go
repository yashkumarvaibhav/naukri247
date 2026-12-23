package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestAdmissionBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 23, 4, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		india, tech int
		reason      string
	}{
		{4, 4, "too_few_eligible"}, {5, 3, ""}, {5, 2, "minority"}, {6, 3, "tie"}, {6, 4, ""},
	} {
		line := VerifyLine{Status: "ok", Total: tc.india, India: tc.india, Tech: tc.tech, Requests: 1,
			JobTypes: map[string]int{"unknown": tc.tech},
			Sample: &AdmissionSample{Version: admissionVersion, RulesVersion: filter.RulesVersion, StartedUnix: now.Unix(),
				Complete: true, Distinct: tc.india, Unsure: tc.india - tc.tech}}
		if got := line.AdmissionReason(now); got != tc.reason {
			t.Errorf("%d/%d got %q want %q", tc.tech, tc.india, got, tc.reason)
		}
	}
}

func verifyFixture(t *testing.T, system string, count bool, handler http.HandlerFunc) VerifyLine {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/robots.txt" {
			handler(w, r)
		}
	}))
	defer srv.Close()
	var checkpoint VerifyLine
	lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, CountTech: count,
		Seeds:    []seed.Board{{Company: "Example", Domain: "example.test", Platform: system, Token: "example"}},
		OnVerify: func(line VerifyLine) { checkpoint = line },
	})
	if err != nil || len(lines) != 1 || checkpoint.Sample != lines[0].Sample {
		t.Fatalf("lines=%+v err=%v checkpoint=%+v", lines, err, checkpoint)
	}
	if count && (lines[0].Sample == nil || lines[0].Requests != int(requests.Load())) {
		t.Fatalf("line=%+v wire=%d", lines[0], requests.Load())
	}
	return lines[0]
}

func TestAdmissionFullList(t *testing.T) {
	const first = `{"id":"1","text":"Software Engineer","categories":{"location":"India"}}`
	const jobs = first + `,
		{"id":"2","text":"Backend Engineer","categories":{"location":"Bengaluru, India"}},
		{"id":"3","text":"Data Engineer","categories":{"location":"Remote - Worldwide"}},
		{"id":"4","text":"Coordinator","categories":{"location":"India"}},
		{"id":"5","text":"Account Executive","categories":{"location":"India"}},
		{"id":"6","text":"Software Engineer","categories":{"location":"London, UK"}}`
	for _, tc := range []struct {
		name, extra, reason string
	}{
		{"identical duplicate", first, ""},
		{"conflicting duplicate", strings.Replace(first, "Software Engineer", "Account Executive", 1), "conflicting_id"},
		{"missing identity", strings.Replace(first, `"1"`, `" "`, 1), "missing_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			line := verifyFixture(t, "lever", true, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, "["+jobs+","+tc.extra+"]")
			})
			s := line.Sample
			if line.Requests != 2 || line.Total != 7 || line.India != 5 || line.Tech != 3 ||
				s.Distinct != 6 || s.OutsideIndia != 1 || s.Unsure != 1 || s.Other != 1 ||
				line.AdmissionReason(time.Now()) != tc.reason || s.Complete != (tc.reason == "") {
				t.Fatalf("line=%+v sample=%+v", line, s)
			}
		})
	}
	line := verifyFixture(t, "lever", false, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "["+jobs+"]")
	})
	if line.Status != "ok" || line.Tech != 1 || line.Sample != nil || line.AdmissionReason(time.Now()) != "missing_full_count" {
		t.Fatalf("witness=%+v", line)
	}
}

func TestAdmissionUnfinishedDetail(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusOK} {
		line := verifyFixture(t, "greenhouse", true, func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/jobs") {
				var jobs []string
				for i := 1; i <= 6; i++ {
					jobs = append(jobs, fmt.Sprintf(`{"id":%d,"title":"Software Engineer","location":{"name":"India"}}`, i))
				}
				_, _ = fmt.Fprintf(w, `{"jobs":[%s]}`, strings.Join(jobs, ","))
				return
			}
			if strings.HasSuffix(r.URL.Path, "/6") {
				w.WriteHeader(code)
				_, _ = io.WriteString(w, `{}`)
				return
			}
			_, _ = io.WriteString(w, `{"content":"Build software for our team."}`)
		})
		if line.Requests != 8 || line.Sample.Complete || line.AdmissionReason(time.Now()) == "" {
			t.Fatalf("code=%d line=%+v sample=%+v", code, line, line.Sample)
		}
	}
}

func TestLegacyReceiptIsDiagnosticOnly(t *testing.T) {
	var line VerifyLine
	if err := json.Unmarshal([]byte(`{"Status":"ok","India":7,"Tech":6,"Total":7,"JobTypes":{"unknown":6},"Requests":3}`), &line); err != nil {
		t.Fatal(err)
	}
	if line.Tech != 6 || line.AdmissionReason(time.Now()) != "missing_full_count" {
		t.Fatalf("legacy=%+v", line)
	}
}
