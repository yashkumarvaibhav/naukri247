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
				_, _ = io.WriteString(w, `{"id":6}`)
				return
			}
			_, _ = fmt.Fprintf(w, `{"id":%s,"content":"Build software for our team."}`, r.URL.Path[len(r.URL.Path)-1:])
		})
		want := "detail_failed"
		if code == http.StatusOK {
			want = "incomplete_detail"
		}
		if line.Requests != 8 || line.Sample.Complete || line.Tech != 5 || line.AdmissionReason(time.Now()) != want {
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

func TestAdmissionReaderEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, system, body, reason string
		india, tech                int
	}{
		{"same job split across locations", "workable", `{"jobs":[
			{"shortcode":"1","title":"Software Engineer","country":"US"},
			{"shortcode":"1","title":"Software Engineer","country":"IN"}]}`, "too_few_eligible", 1, 1},
		{"conflict before location merge", "workable", `{"jobs":[
			{"shortcode":"1","title":"Software Engineer","country":"IN"},
			{"shortcode":"1","title":"Account Executive","country":"IN"}]}`, "conflicting_id", 1, 1},
		{"publisher count mismatch", "greenhouse", `{"meta":{"total":10},"jobs":[
			{"id":1,"title":"Software Engineer","location":{"name":"India"},"content":"Build APIs."}]}`, "incomplete_list", 1, 1},
		{"missing location", "lever", `[{"id":"1","text":"Software Engineer"}]`, "ambiguous_location", 0, 0},
		{"normalized apply collision", "lever", `[
			{"id":"1","text":"Software Engineer","applyUrl":"https://example.test/role","categories":{"location":"India"}},
			{"id":"2","text":"Software Engineer","applyUrl":"https://example.test/role?source=feed","categories":{"location":"India"}}]`, "ambiguous_identity", 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			line := verifyFixture(t, tc.system, true, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			})
			if line.Requests != 2 || line.India != tc.india || line.Tech != tc.tech || line.AdmissionReason(time.Now()) != tc.reason {
				t.Fatalf("line=%+v sample=%+v", line, line.Sample)
			}
		})
	}
}

func TestAdmissionFinalLocation(t *testing.T) {
	line := verifyFixture(t, "greenhouse", true, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/jobs") {
			_, _ = io.WriteString(w, `{"jobs":[
				{"id":1,"title":"Software Engineer","location":{"name":"India"}},
				{"id":2,"title":"Account Executive","location":{"name":"India"}},
				{"id":3,"title":"Software Engineer","location":{"name":"London, UK"}}]}`)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/jobs/1") {
			t.Errorf("extra detail %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"id":1,"content":"Build APIs.","location":{"name":"London, UK"}}`)
	})
	if line.Requests != 3 || !line.Sample.Complete || line.India != 1 || line.Tech != 0 || line.Sample.OutsideIndia != 2 {
		t.Fatalf("line=%+v sample=%+v", line, line.Sample)
	}
}
