package crawl

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

type fakeApply struct {
	mu        sync.Mutex
	failed    []string
	failMsg   []string
	applyErr  error
	saveErr   error
	known     map[string]store.SourceInfo
	excluded  []string
	applied   int
	effortN   int
	effortFor time.Duration
	postings  []store.Posting
	last      store.ApplyInput
	run       store.RunRecord
	runs      int
	ladder    *extract.CompanyLadder
	loads     int
}

func (f *fakeApply) LoadEmployerBoilerplate(context.Context, int64, int64, []string) (jd.Boilerplate, error) {
	return jd.Boilerplate{}, nil
}

func (f *fakeApply) LoadCompanyLadder(_ context.Context, started time.Time) (*extract.CompanyLadder, error) {
	f.loads++
	f.ladder = extract.NewCompanyLadder(started)
	return f.ladder, nil
}

func (f *fakeApply) EnsureBoard(context.Context, string, string, string, string, string, string, string, bool) (int64, int64, error) {
	return 1, 7, nil
}
func (f *fakeApply) BoardETag(context.Context, int64) (string, string, error) {
	return "", filter.RulesVersion, nil
}
func (f *fakeApply) KnownSources(context.Context, int64) (map[string]store.SourceInfo, error) {
	if f.known != nil {
		return f.known, nil
	}
	return map[string]store.SourceInfo{"2": {}}, nil
}
func (f *fakeApply) ListExclusions(context.Context, int64) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.excluded, nil
}
func (f *fakeApply) ApplyBoard(_ context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.applyErr != nil {
		return store.ApplyResult{}, f.applyErr
	}
	f.applied++
	if !in.NotModified && in.Ladder != f.ladder {
		return store.ApplyResult{}, errors.New("missing run company ladder")
	}
	f.postings = append(f.postings, in.Postings...)
	f.last = in
	f.excluded = in.ListExcluded
	return store.ApplyResult{New: len(in.Postings)}, nil
}
func (f *fakeApply) MarkBoardFailure(_ context.Context, _ int64, status, msg string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed = append(f.failed, status)
	f.failMsg = append(f.failMsg, msg)
	return nil
}
func (f *fakeApply) NoteBoardEffort(_ context.Context, _ int64, d time.Duration, n int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.effortFor = d
	f.effortN = n
	return nil
}
func (f *fakeApply) SaveRun(_ context.Context, r store.RunRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.run = r
	f.runs++
	return f.saveErr
}

func testClient() *httpclient.Client {
	return httpclient.New(httpclient.Options{
		UserAgent: version.UserAgent, GlobalConcurrency: 2, HostConcurrency: 2,
		HostRPS: 1000, MaxRetries: 3, EightfoldGap: time.Millisecond,
	})
}

func TestForbiddenDoesNotApply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	fake := &fakeApply{}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum.BoardsFailed != 1 || sum.BoardsOK != 0 || fake.applied != 0 || len(fake.failed) != 1 || fake.failed[0] != "forbidden" {
		t.Fatalf("sum=%s applied=%d failed=%v", sum, fake.applied, fake.failed)
	}
}

func TestApplyErrorIsRecorded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}}]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{applyErr: errors.New("duplicate source")}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum.BoardsFailed != 1 || sum.BoardsOK != 0 || fake.applied != 0 {
		t.Fatalf("sum=%s applied=%d", sum, fake.applied)
	}
	if len(fake.failed) != 1 || fake.failed[0] != "error" || len(fake.failMsg) != 1 || !strings.Contains(fake.failMsg[0], "apply: duplicate source") {
		t.Fatalf("failed=%v msg=%v", fake.failed, fake.failMsg)
	}
	if fake.effortN < 2 {
		t.Fatalf("requests=%d duration=%s", fake.effortN, fake.effortFor)
	}
}

func TestSaveRunErrorIsLoggedAndReturned(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}}]}`))
	}))
	defer srv.Close()
	saveErr := errors.New("run record unavailable")
	fake := &fakeApply{saveErr: saveErr}
	var log bytes.Buffer
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: &log,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if !errors.Is(err, saveErr) {
		t.Fatalf("Run error = %v, want %v", err, saveErr)
	}
	if !strings.Contains(log.String(), "save crawl run: "+saveErr.Error()) {
		t.Fatalf("crawl log lacks the save error: %s", log.String())
	}
	if fake.runs != 1 || fake.applied != 1 || sum.BoardsOK != 1 || sum.BoardsFailed != 0 {
		t.Fatalf("sum=%s applied=%d save attempts=%d", sum, fake.applied, fake.runs)
	}
}

func TestWorkdayUnknownTypeReadsDetail(t *testing.T) {
	var details int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/job/") {
			details++
			_, _ = w.Write([]byte(`{"jobPostingInfo":{"title":"Software Engineer","jobDescription":"<p>Build</p>","location":"Bengaluru","timeType":"Full time","country":{"descriptor":"India"}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/Engineer_JR1","locationsText":"Bengaluru","postedOn":"Posted Today","bulletFields":["JR1"]}]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{known: map[string]store.SourceInfo{
		"/job/Bengaluru/Engineer_JR1": {JobType: "unknown"},
	}}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workday", Tenant: "acme", Site: "Careers", WD: "wd5"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if details != 1 || len(fake.postings) != 1 || fake.postings[0].JobType != "full-time" {
		t.Fatalf("details=%d postings=%+v", details, fake.postings)
	}
}

func TestWorkdayWarmCrawlOnlyFetchesChangedDetails(t *testing.T) {
	var details, phase atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/job/") {
			details.Add(1)
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<p>Build Go APIs.</p>","location":"Bengaluru","timeType":"Full time","country":{"descriptor":"India"}}}`)
			return
		}
		data := `{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/Engineer_JR1","locationsText":"Bengaluru","postedOn":"Posted Today","bulletFields":["JR1"]}]}`
		if phase.Load() > 0 {
			data = strings.Replace(data, "Posted Today", "Posted Yesterday", 1)
		}
		if phase.Load() > 1 {
			data = strings.Replace(data, "Software Engineer", "Senior Software Engineer", 1)
		}
		_, _ = io.WriteString(w, data)
	}))
	defer srv.Close()
	var signature string
	cache := t.TempDir()
	for run, requests := range []int{3, 1, 2} {
		phase.Store(int32(run)) // #nosec G115 -- three test passes.
		fake := &fakeApply{known: map[string]store.SourceInfo{}}
		if run > 0 {
			fake.known["/job/Bengaluru/Engineer_JR1"] = store.SourceInfo{Stored: true, JobType: "full-time", ListSignature: signature}
		}
		sum, err := Run(context.Background(), Options{
			Client:  httpclient.New(httpclient.Options{HostRPS: 1000, RobotsCacheDir: cache}),
			Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workday", Tenant: "acme", Site: "Careers", WD: "wd5"}},
		})
		if err != nil || len(sum.BoardEffort) != 1 || sum.BoardEffort[0].Requests != requests || len(fake.postings) != 1 || fake.postings[0].JobType != "full-time" {
			t.Fatalf("run=%d effort=%+v postings=%+v err=%v", run, sum.BoardEffort, fake.postings, err)
		}
		if run != 1 {
			if fake.postings[0].ListSignature == "" || fake.postings[0].ListSignature == signature {
				t.Fatalf("run=%d signature did not change", run)
			}
			signature = fake.postings[0].ListSignature
		}
	}
	if details.Load() != 2 {
		t.Fatalf("detail requests=%d", details.Load())
	}
}

func TestWorkdayWarmCrawlReusesDetailExclusions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
		case strings.Contains(r.URL.Path, "/job/"):
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<p>This position is for internal candidates only.</p>","location":"Bengaluru"}}`)
		default:
			_, _ = io.WriteString(w, `{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/JR1","locationsText":"Bengaluru"}]}`)
		}
	}))
	defer srv.Close()
	cache := t.TempDir()
	fake := &fakeApply{}
	for _, want := range []int{3, 1} {
		sum, err := Run(context.Background(), Options{
			Client:  httpclient.New(httpclient.Options{HostRPS: 1000, RobotsCacheDir: cache}),
			Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workday", Tenant: "acme", Site: "Careers", WD: "wd5"}},
		})
		if err != nil || sum.Kept != 0 || sum.DropTech != 1 || len(fake.excluded) != 1 || len(sum.BoardEffort) != 1 || sum.BoardEffort[0].Requests != want {
			t.Fatalf("expected %d requests, summary=%+v exclusions=%v err=%v", want, sum, fake.excluded, err)
		}
	}
}

func TestStoredLabelsSurviveWithoutDetail(t *testing.T) {
	var details int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			details++
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1?utm_source=x","location":{"name":"Pune"},"requisition_id":"LIST"}]}`))
	}))
	defer srv.Close()
	exp := int16(3)
	fake := &fakeApply{known: map[string]store.SourceInfo{
		"1": {
			Stored: true, JobType: "full-time",
			Domains: []string{"software_it"}, Subdomains: []string{"ai_ml", "software_general"},
			Department: "Engineering", ExpMin: &exp,
			Locations: []string{"Bengaluru"}, CountryCodes: []string{"IN"}, WorkMode: "onsite",
			RequisitionID: "JR9",
			ApplyURL:      "https://example.com/1", ApplyNorm: "https://example.com/1",
		},
	}}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if details != 0 || len(fake.postings) != 1 {
		t.Fatalf("details=%d postings=%d", details, len(fake.postings))
	}
	got := fake.postings[0]
	if !hasSub(got.Subdomains, "ai_ml") || !hasSub(got.Subdomains, "software_general") || got.Department != "Engineering" || got.ExpMin == nil || *got.ExpMin != 3 {
		t.Fatalf("%+v", got)
	}
	if len(got.Locations) != 1 || got.Locations[0] != "Bengaluru" || got.RequisitionID != "JR9" || got.ApplyNorm != "https://example.com/1" {
		t.Fatalf("list fields overwrote stored detail: %+v", got)
	}
}

func TestDetailDepartmentReclassifies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			_, _ = w.Write([]byte(`{"id":9,"title":"Analyst","content":"<h2>Requirements</h2><p>Java, Go, and Kubernetes.</p>","departments":[{"name":"Engineering"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"id":9,"title":"Analyst","absolute_url":"https://example.com/9","location":{"name":"Bengaluru"}}]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := fake.postings[0]
	if len(fake.postings) != 1 || got.Department != "Engineering" || !hasSub(got.Subdomains, "backend") {
		t.Fatalf("%+v", fake.postings)
	}
	if len(fake.last.PresentSourceIDs) == 0 {
		t.Fatal("kept posting was not recorded present")
	}
}

func hasSub(subs []string, want string) bool {
	for _, s := range subs {
		if s == want {
			return true
		}
	}
	return false
}

func TestDetailOnlyForNewFiltered(t *testing.T) {
	var detail []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			detail = append(detail, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","content":"<p>Go in Bengaluru</p>","location":{"name":"Bengaluru"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[
			{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}},
			{"id":2,"title":"Software Engineer","absolute_url":"https://example.com/2","location":{"name":"Bengaluru"}},
			{"id":3,"title":"Account Executive","absolute_url":"https://example.com/3","location":{"name":"Bengaluru"}},
			{"id":4,"title":"Software Engineer","absolute_url":"https://example.com/4","location":{"name":"Singapore"}}
		]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(detail) != 1 || !strings.Contains(detail[0], "/jobs/1") {
		t.Fatalf("detail calls: %v", detail)
	}
	if len(fake.postings) != 2 {
		t.Fatalf("stored %d", len(fake.postings))
	}
}

func TestExplicitInternalOnlyIsDropped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/jobs/1") {
				_, _ = w.Write([]byte(`{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","content":"<p>This position is for internal candidates only. Go in Bengaluru.</p>","location":{"name":"Bengaluru"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":2,"title":"Software Engineer","absolute_url":"https://example.com/2","content":"<p>Open to internal and external candidates. Go in Bengaluru.</p>","location":{"name":"Bengaluru"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[
			{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}},
			{"id":2,"title":"Software Engineer","absolute_url":"https://example.com/2","location":{"name":"Bengaluru"}}
		]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.postings) != 1 || fake.postings[0].SourceJobID != "2" {
		ids := make([]string, len(fake.postings))
		for i, p := range fake.postings {
			ids[i] = p.SourceJobID
		}
		t.Fatalf("stored %v", ids)
	}
}

func TestRepeatedSourceIDStoredOnce(t *testing.T) {
	var detail int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			detail++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","content":"<p>Go in Bengaluru</p>","location":{"name":"Bengaluru"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[
			{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}},
			{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}}
		]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{}
	_, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if detail != 1 || len(fake.postings) != 1 {
		t.Fatalf("detail=%d stored=%d", detail, len(fake.postings))
	}
}

func TestTruncatedBoardIsReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = w.Write([]byte(`{"total":100,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Austin/Software-Engineer_JR1","locationsText":"Austin","postedOn":"Posted Today"}]}`))
	}))
	defer srv.Close()
	sum, err := Run(context.Background(), Options{
		Client: testClient(), BaseURL: srv.URL, Out: io.Discard, WorkdayPages: 1,
		Seeds: []seed.Board{{
			Company: "Acme", Domain: "acme.test", Platform: "workday",
			Tenant: "acme", Site: "Careers", WD: "wd5",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum.BoardsTruncated != 1 || len(sum.Truncated) != 1 || sum.Truncated[0] != "workday/acme" {
		t.Fatalf("sum=%s truncated=%v", sum, sum.Truncated)
	}
	if sum.BoardsOK != 1 {
		t.Fatalf("ok %d", sum.BoardsOK)
	}
}

func TestDecisionsFileAndEmptyAttachment(t *testing.T) {
	var details []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") && !strings.HasSuffix(r.URL.Path, "/jobs") {
			details = append(details, r.URL.Path)
			_, _ = w.Write([]byte(`{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","content":"<p>See attached <a href=\"https://cdn.example.com/jd.pdf\">JD</a></p>","location":{"name":"Bengaluru"},"departments":[{"name":"Engineering"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[
			{"id":1,"title":"Software Engineer","absolute_url":"https://example.com/1","location":{"name":"Bengaluru"}},
			{"id":3,"title":"Account Executive","absolute_url":"https://example.com/3","location":{"name":"Bengaluru"}},
			{"id":5,"title":"Mechanical Engineer","absolute_url":"https://example.com/5","location":{"name":"Bengaluru"}},
			{"id":4,"title":"Software Engineer","absolute_url":"https://example.com/4","location":{"name":"Singapore"}}
		]}`))
	}))
	defer srv.Close()
	path := t.TempDir() + "/decisions.csv"
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Decisions: path,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 || !strings.Contains(details[0], "/jobs/1") {
		t.Fatalf("details %v", details)
	}
	if sum.DecisionRows != 3 || sum.EmptyJDAttachment != 1 || len(fake.postings) != 1 {
		t.Fatalf("rows=%d attach=%d stored=%d", sum.DecisionRows, sum.EmptyJDAttachment, len(fake.postings))
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("csv rows %d", len(rows))
	}
	var kept, dropped int
	for _, row := range rows[1:] {
		if row[4] == "true" {
			kept++
			if !strings.Contains(row[10], "See attached") {
				t.Fatalf("requirements %q", row[10])
			}
		} else {
			dropped++
		}
	}
	if kept != 1 || dropped != 2 {
		t.Fatalf("kept=%d dropped=%d", kept, dropped)
	}
}

func TestConvertSalary(t *testing.T) {
	row := toStore(platform.Posting{
		Title: "Software Engineer Intern", DescriptionPlain: "0-1 yrs. 20-40 LPA",
		ApplyURL: "https://Example.com/jobs/1/?utm_source=x",
	}, filter.Place{Cities: []string{"Bengaluru"}, CountryCodes: []string{"IN"}, WorkMode: "onsite"}, filter.Decision{Domains: []string{"software_it"}, Subdomains: []string{"software_general"}}, true)
	if !row.Fresher || row.JobType != "internship" {
		t.Fatalf("fresher=%v type=%s", row.Fresher, row.JobType)
	}
	if row.SalaryMin == nil || *row.SalaryMin != 2_000_000 || row.SalaryCurrency != "INR" {
		t.Fatalf("salary %+v %s", row.SalaryMin, row.SalaryCurrency)
	}
	if row.ExpMin == nil || *row.ExpMin != 0 || row.ExpMax == nil || *row.ExpMax != 1 {
		t.Fatalf("exp %v %v", row.ExpMin, row.ExpMax)
	}
	if row.ApplyNorm != "https://example.com/jobs/1" {
		t.Fatalf("norm %s", row.ApplyNorm)
	}
}

func TestSuggestedYearsStayOutOfExperienceColumns(t *testing.T) {
	row := toStore(platform.Posting{
		Title: "Senior Backend Engineer", DescriptionPlain: "Pay is 20-40 LPA.",
		ApplyURL: "https://example.com/jobs/2",
	}, filter.Place{}, filter.Decision{}, true)
	if row.ExpMin != nil || row.ExpMax != nil || row.Seniority != "senior" {
		t.Fatalf("exp %v %v seniority %s", row.ExpMin, row.ExpMax, row.Seniority)
	}
	if row.SalaryCurrency != "INR" || row.SalaryPeriod != "year" || row.SalaryMin == nil || *row.SalaryMin != 2_000_000 {
		t.Fatalf("pay %s %s %v", row.SalaryCurrency, row.SalaryPeriod, row.SalaryMin)
	}
	details := string(row.Details)
	if !strings.Contains(details, `"label":"Naukri24x7 suggested"`) || strings.Contains(details, `"exp_min"`) {
		t.Fatal(details)
	}
	stated := toStore(platform.Posting{
		Title: "Sr. Engineer", DescriptionPlain: "Minimum 4 years of experience.",
	}, filter.Place{}, filter.Decision{}, true)
	if stated.ExpMin == nil || *stated.ExpMin != 4 || stated.ExpMax != nil {
		t.Fatalf("explicit %+v %+v", stated.ExpMin, stated.ExpMax)
	}
	if strings.Contains(string(stated.Details), "suggested_experience") {
		t.Fatal(string(stated.Details))
	}
}

func TestEmployerNumericExperienceArchive(t *testing.T) {
	for _, tc := range []struct {
		text               string
		yearMin, yearMax   *int16
		monthMin, monthMax *int
		stated             bool
	}{
		{text: "Freshers welcome.", yearMin: new(int16(0)), yearMax: new(int16(1))},
		{text: "0-1 years of experience.", yearMin: new(int16(0)), yearMax: new(int16(1)), stated: true},
		{text: "6 months of experience.", yearMin: new(int16(0)), yearMax: new(int16(1)), monthMin: new(6), monthMax: new(6), stated: true},
		{text: "18+ months of experience.", yearMin: new(int16(1)), monthMin: new(18), stated: true},
		{text: "Minimum of 18 months of experience.", yearMin: new(int16(1)), yearMax: new(int16(2)), monthMin: new(18), stated: true},
		{text: "Up to 6 months of experience.", yearMin: new(int16(0)), yearMax: new(int16(1)), monthMax: new(6), stated: true},
		{text: "0 months of experience.", yearMin: new(int16(0)), yearMax: new(int16(1)), monthMin: new(0), monthMax: new(0), stated: true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			row := toStore(platform.Posting{Title: "Backend Engineer", DescriptionPlain: tc.text}, filter.Place{}, filter.Decision{}, true)
			var details struct {
				Stated   bool `json:"employer_numeric_experience"`
				MonthMin *struct {
					Value int `json:"value"`
				} `json:"exp_months_min"`
				MonthMax *struct {
					Value int `json:"value"`
				} `json:"exp_months_max"`
			}
			if err := json.Unmarshal(row.Details, &details); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(row.ExpMin, tc.yearMin) || !reflect.DeepEqual(row.ExpMax, tc.yearMax) {
				t.Fatalf("filter years changed for %q", tc.text)
			}
			if details.Stated != tc.stated ||
				(details.MonthMin == nil) != (tc.monthMin == nil) || (details.MonthMin != nil && details.MonthMin.Value != *tc.monthMin) ||
				(details.MonthMax == nil) != (tc.monthMax == nil) || (details.MonthMax != nil && details.MonthMax.Value != *tc.monthMax) {
				t.Fatal(string(row.Details))
			}
		})
	}
}

func TestVerifyRequiresTechWitnessAndReportsFailures(t *testing.T) {
	for _, tc := range []struct {
		name, body, status string
		code               int
		tech               int
	}{
		{"nontech", `[{"id":"1","text":"Account Executive","categories":{"location":"India"}}]`, "empty", 200, 0},
		{"unsure", `[{"id":"1","text":"Coordinator","categories":{"location":"India"}}]`, "empty", 200, 0},
		{"tech", `[{"id":"1","text":"Software Engineer","categories":{"location":"India"}}]`, "ok", 200, 1},
		{"foreign", `[{"id":"1","text":"Software Engineer","categories":{"location":"London"}}]`, "empty", 200, 0},
		{"forbidden", ``, "forbidden", 403, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			calls := 0
			lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL,
				Seeds:    []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "lever", Token: "acme"}},
				OnVerify: func(VerifyLine) { calls++ },
			})
			if err != nil || len(lines) != 1 || calls != 1 || lines[0].Status != tc.status || lines[0].Tech != tc.tech {
				t.Fatalf("lines=%+v calls=%d err=%v", lines, calls, err)
			}
		})
	}
}

func TestProtectedDetailStopsBoardWithoutApplying(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		if strings.Contains(r.URL.Path, "/jobs/") {
			calls++
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer","location":{"name":"India"}},{"id":2,"title":"Software Engineer","location":{"name":"India"}}]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	sum, err := Run(context.Background(), Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}}})
	if err != nil || calls != 1 || sum.BoardsFailed != 1 || fake.applied != 0 || len(fake.failed) != 1 || fake.failed[0] != "forbidden" {
		t.Fatalf("sum=%+v calls=%d applied=%d failed=%v err=%v", sum, calls, fake.applied, fake.failed, err)
	}
}

func TestCoverageSourcesUseExistingIndiaTechFilters(t *testing.T) {
	for _, name := range []string{"workable", "jsonld"} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					return
				}
				if r.URL.Path == "/sitemap.xml" {
					w.WriteHeader(404)
					return
				}
				if name == "workable" {
					_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"1","title":"Software Engineer","country":"India","description":"Go APIs"},{"shortcode":"2","title":"Account Executive","country":"India","description":"Sales quotas"},{"shortcode":"3","title":"Software Engineer","country":"United States","description":"Go APIs"},{"shortcode":"4","title":"RTL Design Engineer","country":"India","telecommuting":true,"description":"Verilog UVM"},{"shortcode":"5","title":"Software Engineer","telecommuting":true,"description":"Go APIs"}]}`))
				} else {
					_, _ = w.Write([]byte(`<script type="application/ld+json">[{"@type":"JobPosting","identifier":"1","title":"Software Engineer","description":"Go APIs","jobLocation":{"address":{"addressCountry":"India"}}},{"@type":"JobPosting","identifier":"2","title":"Account Executive","description":"Sales quotas","jobLocation":{"address":{"addressCountry":"India"}}},{"@type":"JobPosting","identifier":"3","title":"Software Engineer","description":"Go APIs","jobLocation":{"address":{"addressCountry":"United States"}}},{"@type":"JobPosting","identifier":"4","title":"RTL Design Engineer","description":"Verilog UVM","jobLocationType":"TELECOMMUTE","applicantLocationRequirements":{"name":"India"}},{"@type":"JobPosting","identifier":"5","title":"Software Engineer","description":"Go APIs","jobLocationType":"TELECOMMUTE"}]</script>`))
				}
			}))
			defer srv.Close()
			token := "acme"
			if name == "jsonld" {
				token = "https://acme.test/careers"
			}
			fake := &fakeApply{known: map[string]store.SourceInfo{}}
			sum, err := Run(context.Background(), Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: name, Token: token}}})
			if err != nil || sum.Kept != 2 || sum.DropLocation != 2 || sum.DropTech != 1 || len(fake.postings) != 2 {
				t.Fatalf("sum=%+v postings=%+v err=%v", sum, fake.postings, err)
			}
		})
	}
}

func TestWorkableForeignFirstCityDoesNotHideIndiaOrOtherCities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		_, _ = w.Write([]byte(`{"jobs":[{"shortcode":"A","title":"Software Engineer","country":"United States","city":"Boston","description":"Go APIs"},{"shortcode":"A","title":"Software Engineer","country":"India","city":"Bengaluru","description":"Go APIs"},{"shortcode":"A","title":"Software Engineer","country":"India","city":"Pune","description":"Go APIs"}]}`))
	}))
	defer srv.Close()
	fake := &fakeApply{known: map[string]store.SourceInfo{}}
	sum, err := Run(context.Background(), Options{Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard, Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workable", Token: "acme"}}})
	if err != nil || sum.Kept != 1 || len(fake.postings) != 1 || !hasSub(fake.postings[0].Locations, "Bengaluru") || !hasSub(fake.postings[0].Locations, "Pune") {
		t.Fatalf("sum=%+v rows=%+v err=%v", sum, fake.postings, err)
	}
	lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "workable", Token: "acme"}}})
	if err != nil || len(lines) != 1 || lines[0].Status != "ok" {
		t.Fatalf("verify=%+v err=%v", lines, err)
	}
}

func TestFailureSummaryAndInactiveSeeds(t *testing.T) {
	for _, tc := range []struct {
		robotsStatus, jobsStatus, wantJobs int
		reason                             string
	}{
		{403, 200, 0, "challenged"},
		{429, 200, 0, "challenged"},
		{503, 200, 0, "robots_503"},
		{200, 401, 1, "http_401"},
		{200, 404, 1, "http_404"},
		{200, 410, 1, "http_410"},
		{200, 429, 4, "http_429"},
		{200, 503, 2, "http_503"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			var jobs atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					w.WriteHeader(tc.robotsStatus)
					return
				}
				jobs.Add(1)
				w.WriteHeader(tc.jobsStatus)
			}))
			defer srv.Close()
			client := httpclient.New(httpclient.Options{
				HostRPS: 1000, MaxRetries: 1,
				Sleep: func(context.Context, time.Duration) error { return nil },
			})
			fake := &fakeApply{}
			sum, err := Run(context.Background(), Options{Client: client, Applier: fake, BaseURL: srv.URL, Out: io.Discard,
				Seeds: []seed.Board{
					{Platform: "ashby", Token: "acme", Company: "Acme"},
					{Platform: "ashby", Token: "other", InactiveReason: "http_401"},
				}})
			want := []BoardFailure{{Company: "Acme", Platform: "ashby", Board: "acme", Reason: tc.reason}}
			if err != nil || sum.BoardsFailed != 1 || !reflect.DeepEqual(sum.Failures, want) || int(jobs.Load()) != tc.wantJobs || fake.applied != 0 {
				t.Fatalf("summary=%+v jobs=%d applied=%d err=%v", sum, jobs.Load(), fake.applied, err)
			}
		})
	}
}

func TestLate429RetryHonorsRetryAfterForUnchallengedJobs(t *testing.T) {
	var robotsHits, jobHits atomic.Int32
	var firstJobAt atomic.Pointer[time.Time]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			robotsHits.Add(1)
			return
		}
		if robotsHits.Load() != 1 {
			t.Error("jobs requested before a usable robots policy")
		}
		if jobHits.Add(1) <= 2 {
			now := time.Now()
			firstJobAt.CompareAndSwap(nil, &now)
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if time.Since(*firstJobAt.Load()) < time.Second {
			t.Error("retried jobs before Retry-After")
		}
		_, _ = io.WriteString(w, `{"total":0,"jobPostings":[]}`)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	fake := &fakeApply{}
	sum, err := Run(ctx, Options{
		Client:  httpclient.New(httpclient.Options{HostRPS: 1000, MaxRetries: 0, RobotsCacheDir: t.TempDir()}),
		Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{
			{Platform: "workday", Company: "First", Tenant: "first", WD: "wd1", Site: "Careers"},
			{Platform: "workday", Company: "Second", Tenant: "second", WD: "wd5", Site: "Careers"},
		},
	})
	want := PlatformSummary{Scheduled: 2, OK: 2, Deferred429: 2, LateRetried: 2, LateRecovered: 2}
	if err != nil || sum.BoardsOK != 2 || len(sum.Deferred429) != 2 || sum.BoardsFailed != 0 ||
		sum.Platforms["workday"] != want || robotsHits.Load() != 1 || jobHits.Load() != 4 ||
		fake.applied != 2 || fake.loads != 1 || len(fake.failed) != 0 || !fake.run.CatalogRefresh {
		t.Fatalf("summary=%+v robots=%d jobs=%d applied=%d loads=%d failed=%v err=%v",
			sum, robotsHits.Load(), jobHits.Load(), fake.applied, fake.loads, fake.failed, err)
	}
}

func TestChallengedDetailStopsLatePassOnSameHost(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case r.URL.Path == "/robots.txt":
		case strings.Contains(r.URL.Path, "/first/"):
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		case strings.Contains(r.URL.Path, "/job/"):
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "<html><title>Just a moment...</title></html>")
		default:
			_, _ = io.WriteString(w, `{"total":1,"jobPostings":[{"title":"Software Engineer","externalPath":"/job/Bengaluru/one","locationsText":"Bengaluru"}]}`)
		}
	}))
	defer srv.Close()
	fake := &fakeApply{}
	sum, err := Run(context.Background(), Options{
		Client:  httpclient.New(httpclient.Options{HostRPS: 1000}),
		Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{
			{Platform: "workday", Company: "First", Tenant: "first", WD: "wd1", Site: "Careers"},
			{Platform: "workday", Company: "Second", Tenant: "second", WD: "wd5", Site: "Careers"},
		},
	})
	want := PlatformSummary{Scheduled: 2, Failed: 2, Deferred429: 1, Challenged: 2}
	if err != nil || sum.Challenged != 2 || sum.Platforms["workday"] != want || hits.Load() != 4 || fake.applied != 0 ||
		!strings.HasSuffix(sum.String(), " challenged=2") {
		t.Fatalf("summary=%+v requests=%d applied=%d err=%v", sum, hits.Load(), fake.applied, err)
	}
}

func TestLate429RetrySkipsWhenRetryAfterExceedsRemainingBudget(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		hits.Add(1)
		w.Header().Set("Retry-After", "20")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fake := &fakeApply{}
	sum, err := Run(ctx, Options{
		Client:  httpclient.New(httpclient.Options{MaxRetries: 0}),
		Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Platform: "workday", Company: "First", Tenant: "first", WD: "wd1", Site: "Careers"}},
	})
	want := PlatformSummary{Scheduled: 1, Failed: 1, Deferred429: 1}
	if err != nil || sum.BoardsFailed != 1 || sum.Failures[0].Reason != "http_429" ||
		sum.Platforms["workday"] != want || hits.Load() != 1 || fake.applied != 0 ||
		!reflect.DeepEqual(fake.failed, []string{"http_429"}) || fake.run.CatalogRefresh {
		t.Fatalf("summary=%+v requests=%d applied=%d failed=%v err=%v", sum, hits.Load(), fake.applied, fake.failed, err)
	}
}

func TestDetail429LateRetryDoesNotDuplicateDiagnosticRows(t *testing.T) {
	var secondDetail, listHits, robotsHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			robotsHits.Add(1)
		case strings.HasSuffix(r.URL.Path, "/jobs"):
			listHits.Add(1)
			_, _ = io.WriteString(w, `{"total":2,"jobPostings":[
				{"title":"Software Engineer","externalPath":"/job/Bengaluru/one","locationsText":"Bengaluru"},
				{"title":"Backend Engineer","externalPath":"/job/Bengaluru/two","locationsText":"Bengaluru"}]}`)
		case strings.HasSuffix(r.URL.Path, "/two") && secondDetail.Add(1) == 1:
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<p>Build Go APIs.</p>","location":"Bengaluru","country":{"descriptor":"India"}}}`)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	dir := t.TempDir()
	opt := Options{
		Client:  httpclient.New(httpclient.Options{HostRPS: 1000, MaxRetries: 0}),
		BaseURL: srv.URL, Out: io.Discard, JSONL: dir + "/jobs.jsonl", Decisions: dir + "/decisions.csv",
		Seeds: []seed.Board{{Platform: "workday", Company: "Acme", Tenant: "acme", WD: "wd1", Site: "Careers"}},
	}
	sum, err := Run(ctx, opt)
	if err != nil || sum.BoardsOK != 1 || sum.DecisionRows != 2 ||
		sum.Platforms["workday"].LateRecovered != 1 || listHits.Load() != 2 ||
		secondDetail.Load() != 2 || robotsHits.Load() != 1 {
		t.Fatalf("summary=%+v lists=%d second details=%d robots=%d err=%v", sum, listHits.Load(), secondDetail.Load(), robotsHits.Load(), err)
	}
	jobs, err := os.ReadFile(opt.JSONL)
	if err != nil || strings.Count(string(jobs), "\n") != 2 {
		t.Fatalf("JSONL %s err=%v", jobs, err)
	}
}

func TestDeadlineReportsEveryUnstartedBoard(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	fake := &fakeApply{}
	sum, err := Run(ctx, Options{Applier: fake, Out: io.Discard, Seeds: []seed.Board{
		{Platform: "workday", Tenant: "a", Site: "Careers"},
		{Platform: "workday", Tenant: "a", Site: "University"},
		{Platform: "ashby", Token: "test"},
	}})
	if err != nil || sum.BoardsFailed != 3 || fake.applied != 0 || len(fake.failed) != 0 {
		t.Fatalf("summary=%+v err=%v", sum, err)
	}
	if sum.Failures[1].Board != "a/Careers" || sum.Failures[2].Board != "a/University" {
		t.Fatalf("tenant sites not distinguished: %+v", sum.Failures)
	}
	for _, failure := range sum.Failures {
		if failure.Reason != "timeout" {
			t.Fatalf("reason=%+v", failure)
		}
	}
}

func TestWorkdayCohorts(t *testing.T) {
	boards := []seed.Board{{Platform: "workday", Tenant: "a", Domain: "a.test", Site: "Careers"},
		{Platform: "workday", Tenant: "extra", Domain: "a.test", Site: "University"},
		{Platform: "workday", Tenant: "b"}, {Platform: "workday", Tenant: "c"}, {Platform: "greenhouse", Token: "regular"},
		{Platform: "keka", Token: "keka"}, {Platform: "zohorecruit", Token: "zoho.zohorecruit.in"}}
	seen := make(map[seed.Board]int)
	for i := range 3 {
		started := time.Date(2026, 12, 3, 8*i, 0, 0, 0, time.UTC)
		regular, workday, keka, zoho, _ := splitBoards(selectScheduledCohorts(boards, started))
		if len(regular) != 1 || len(workday) == 0 {
			t.Fatalf("slot %d regular=%v workday=%v", i, regular, workday)
		}
		if len(keka) != 1 || keka[0].Token != "keka" || len(zoho) != 1 || zoho[0].Token != "zoho.zohorecruit.in" {
			t.Fatalf("slot %d keka=%v zoho=%v", i, keka, zoho)
		}
		for _, board := range workday {
			if _, duplicate := seen[board]; duplicate {
				t.Fatalf("duplicate board %v", board)
			}
			seen[board] = i
		}
	}
	if len(seen) != 4 || seen[boards[0]] != seen[boards[1]] {
		t.Fatalf("assignments: %v", seen)
	}
}

func TestEightfoldScheduledCompaniesSpreadAcrossSlots(t *testing.T) {
	boards := []seed.Board{
		{Platform: platform.Eightfold, Domain: "astrazeneca.com", Token: "https://astrazeneca.eightfold.ai"},
		{Platform: platform.Eightfold, Domain: "eightfold.ai", Token: "https://app.eightfold.ai"},
		{Platform: platform.Eightfold, Domain: "fortive.com", Token: "https://fortive.eightfold.ai"},
		{Platform: platform.Eightfold, Domain: "fortive.com", Token: "https://careers.fortive.com"},
		{Platform: platform.Greenhouse, Domain: "acme.test", Token: "acme"},
	}
	seen := make(map[seed.Board]int)
	for slot := range 3 {
		started := time.Date(2026, 12, 5, 8*slot, 0, 0, 0, time.UTC)
		regular, _, _, _, eightfold := splitBoards(selectScheduledCohorts(boards, started))
		if len(regular) != 1 || len(eightfold) == 0 {
			t.Fatalf("slot %d regular=%v eightfold=%v", slot, regular, eightfold)
		}
		for _, board := range eightfold {
			if _, duplicate := seen[board]; duplicate {
				t.Fatalf("duplicate assignment: %+v", board)
			}
			seen[board] = slot
		}
	}
	if len(seen) != 4 || seen[boards[2]] != seen[boards[3]] {
		t.Fatalf("Eightfold cohort assignments: %v", seen)
	}
}

func TestVerifyCountsAllIndiaTechJobTypes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			return
		}
		_, _ = w.Write([]byte(`[
			{"id":"1","text":"Software Engineer","categories":{"location":"India","commitment":"Full-time"}},
			{"id":"2","text":"Software Engineer Intern","categories":{"location":"India"}},
			{"id":"2","text":"Software Engineer Intern","categories":{"location":"India"}},
			{"id":"3","text":"Data Engineer","categories":{"location":"India"}},
			{"id":"4","text":"Software Engineer","categories":{"location":"London"}},
			{"id":"5","text":"Account Executive","categories":{"location":"India"}}
		]`))
	}))
	defer srv.Close()
	lines, err := Verify(context.Background(), Options{Client: testClient(), BaseURL: srv.URL, CountTech: true,
		Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "lever", Token: "acme"}}})
	if err != nil || len(lines) != 1 {
		t.Fatalf("lines=%+v err=%v", lines, err)
	}
	got := lines[0]
	if got.Status != "ok" || got.India != 4 || got.Tech != 3 || got.Requests != 2 ||
		got.JobTypes["full-time"] != 1 || got.JobTypes["internship"] != 1 || got.JobTypes["unknown"] != 1 {
		t.Fatalf("verification receipt = %+v", got)
	}
}

func TestEightfoldFetchesOnlyNewOrChangedIndiaDetails(t *testing.T) {
	var revision, details atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /api/pcsx/\n")
		case "/api/pcsx/search":
			data := `{"data":{"count":2,"positions":[{"id":1,"atsJobId":"JR1","name":"Software Engineer","locations":["Bengaluru, India"],"updatedTs":1},{"id":2,"atsJobId":"JR2","name":"Software Engineer","locations":["London, United Kingdom"]}]}}`
			if revision.Load() == 2 {
				data = strings.Replace(data, `"updatedTs":1`, `"updatedTs":2`, 1)
			}
			_, _ = io.WriteString(w, data)
		case "/api/pcsx/position_details":
			details.Add(1)
			if r.URL.Query().Get("position_id") != "1" {
				t.Error("non-India job was fetched")
			}
			_, _ = io.WriteString(w, `{"data":{"id":1,"atsJobId":"JR1","jobDescription":"<p>Build Go APIs.</p>","efcustomTextTimeType":["Full time"]}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	c := testClient()
	history := map[string]store.SourceInfo{}
	for run, want := range []int{3, 1, 2} {
		revision.Store(int32(run)) // #nosec G115 -- three fixture passes.
		fake := &fakeApply{known: history}
		summary, err := Run(context.Background(), Options{
			Client: c, Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "eightfold", Token: "https://careers.acme.test", Site: "acme.test"}},
		})
		if err != nil || len(summary.BoardEffort) != 1 || summary.BoardEffort[0].Requests != want || len(fake.postings) != 1 {
			t.Fatalf("run=%d summary=%+v postings=%+v err=%v", run, summary, fake.postings, err)
		}
		if signature := fake.postings[0].ListSignature; run != 1 {
			if signature == "" || signature == history["1"].ListSignature {
				t.Fatalf("run=%d signature did not change", run)
			}
			history["1"] = store.SourceInfo{Stored: true, JobType: "full-time", ListSignature: signature}
		}
	}
	if details.Load() != 2 {
		t.Fatalf("detail requests=%d", details.Load())
	}
}

func TestPhenomOnlyFetchesChangedIndiaDetails(t *testing.T) {
	var phase, detailCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: */apply\n")
		case "/us/en/search-results":
			list := `<script>phApp.ddo={"eagerLoadRefineSearch":{"status":200,"totalHits":3,"hits":3,"data":{
				"ui_selections":{"country":["India"]},"jobs":[
				{"jobId":"R-1","reqId":"R-1","title":"Software Engineer","location":"Singapore","country":"Singapore","multi_location":["Singapore","Pune, India"],"descriptionTeaser":"Build APIs."},
				{"jobId":"R-2","reqId":"R-2","title":"Software Engineer","location":"Remote - Canada","country":"Canada","remote":true},
				{"jobId":"R-3","reqId":"R-3","title":"Software Engineer","location":"Remote - India","country":"India","remote":true}
			]}}};</script>`
			if phase.Load() == 2 {
				list = strings.Replace(list, "Build APIs.", "Build and operate APIs.", 1)
			}
			_, _ = io.WriteString(w, list)
		case "/us/en/job/R-1", "/us/en/job/R-3":
			detailCalls.Add(1)
			id := strings.TrimPrefix(r.URL.Path, "/us/en/job/")
			_, _ = fmt.Fprintf(w, `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","description":"<p>Build Go and PostgreSQL services.</p>","identifier":{"value":%q},"employmentType":"FULL_TIME"}</script>`, id)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := testClient()
	history := map[string]store.SourceInfo{}
	for run, requests := range []int{4, 1, 2} {
		phase.Store(int32(run)) // #nosec G115 -- three fixture passes.
		fake := &fakeApply{known: history}
		summary, err := Run(context.Background(), Options{
			Client: client, Applier: fake, BaseURL: server.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "phenom",
				Token: "https://careers.acme.test/us/en/search-results?qcountry=India"}},
		})
		if err != nil || summary.DropLocation != 1 || len(summary.BoardEffort) != 1 ||
			summary.BoardEffort[0].Requests != requests || len(fake.postings) != 2 {
			t.Fatalf("run=%d summary=%+v postings=%+v err=%v", run, summary, fake.postings, err)
		}
		first, remote := fake.postings[0], fake.postings[1]
		if first.SourceJobID != "R-1" || !slices.Contains(first.Locations, "Pune") ||
			remote.SourceJobID != "R-3" || remote.RemoteScope != "india" {
			t.Fatalf("wrong India selection: %+v", fake.postings)
		}
		if run == 2 && (first.ListSignature == "" || first.ListSignature == history["R-1"].ListSignature) {
			t.Fatal("edited list teaser did not refresh the detail signature")
		}
		if run == 0 {
			for _, posting := range fake.postings {
				history[posting.SourceJobID] = store.SourceInfo{
					Stored: true, JobType: "full-time", ListSignature: posting.ListSignature,
					Locations: posting.Locations, CountryCodes: posting.CountryCodes,
					WorkMode: posting.WorkMode, RemoteScope: posting.RemoteScope,
				}
			}
		}
	}
	if detailCalls.Load() != 3 {
		t.Fatalf("detail requests=%d", detailCalls.Load())
	}
}

func TestRadancyReadsIndiaPagesAndOnlyFetchesNewOrChangedDetails(t *testing.T) {
	const list = "/en/location/india-jobs/87/1269750/2/"
	var phase, detailCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("expected a signed-out request from the crawler")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /search-jobs\nDisallow: /job/blocked\n")
		case list + "1":
			_, _ = fmt.Fprintf(w, `<section data-search-results-module-name="Search Results" data-total-job-results="3" data-total-pages="2" data-current-page="1">
				<ul><li><a data-job-id="11" href="/job/pune/software-engineer/87/11"><h3>Software Engineer, Pune</h3>
				<span>Pune update %d</span></a></li></ul><a class="next" href="%s2">Next</a></section>`, phase.Load()/2, list)
		case list + "2":
			_, _ = io.WriteString(w, `<section data-search-results-module-name="Search Results" data-total-job-results="3" data-total-pages="2" data-current-page="2">
				<ul><li><a data-job-id="12" href="/job/delhi/finance-manager/87/12"><h3>Finance Manager</h3></a></li>
				<li><a data-job-id="13" href="/job/boston/software-engineer/87/13"><h3>Software Engineer</h3></a></li></ul></section>`)
		case "/job/pune/software-engineer/87/11":
			detailCalls.Add(1)
			_, _ = io.WriteString(w, `<meta name="search-analytics-currentJobId" content="11">
				<a href="https://acme.wd1.myworkdayjobs.com/Careers/job/Pune/Engineer_R-11/apply">Apply</a>
				<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer",
				"description":"<p>Build	Go services.</p>","identifier":{"value":"R-11"},
				"jobLocation":{"address":{"addressLocality":"Pune","addressCountry":"IN"}}}</script>`)
		case "/job/boston/software-engineer/87/13":
			detailCalls.Add(1)
			_, _ = io.WriteString(w, `<meta name="search-analytics-currentJobId" content="13">
				<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer",
				"description":"<p>Build Go services.</p>","identifier":{"value":"R-13"},
				"jobLocation":{"address":{"addressLocality":"Boston","addressCountry":"US"}}}</script>`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := testClient()
	history := map[string]store.SourceInfo{}
	var excluded []string
	for run, requests := range []int{5, 2, 3} {
		phase.Store(int32(run)) // #nosec G115 -- three fixture passes.
		fake := &fakeApply{known: history, excluded: excluded}
		summary, err := Run(context.Background(), Options{
			Client: client, Applier: fake, BaseURL: server.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: platform.JSONLD,
				Token: "https://careers.acme.test" + list + "1", Site: platform.RadancySite}},
		})
		if err != nil || summary.BoardsTruncated != 0 || summary.DropLocation != 1 || len(summary.BoardEffort) != 1 ||
			summary.BoardEffort[0].Requests != requests || len(fake.postings) != 1 {
			t.Fatalf("run=%d summary=%+v postings=%+v err=%v", run, summary, fake.postings, err)
		}
		p := fake.postings[0]
		if p.SourceJobID != "11" || p.RequisitionID != "R-11" || p.Title != "Software Engineer" || !slices.Contains(p.Locations, "Pune") ||
			p.ApplyURL != "https://careers.acme.test/job/pune/software-engineer/87/11" {
			t.Fatalf("wrong career posting: %+v", p)
		}
		if run == 0 {
			history[p.SourceJobID] = store.SourceInfo{
				Stored: true, Title: p.Title, ListSignature: p.ListSignature, RequisitionID: p.RequisitionID,
				ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm, Locations: p.Locations, CountryCodes: p.CountryCodes,
			}
		}
		excluded = fake.excluded
	}
	if detailCalls.Load() != 3 {
		t.Fatalf("detail requests=%d", detailCalls.Load())
	}
}

func TestParadoxPreservesIndiaAcrossPagesAndOnlyReadsChangedDetails(t *testing.T) {
	var revision, details atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: /apply\n")
		case "/jobs", "/jobs/page/2":
			if got := r.URL.Query().Get("filter[country][0]"); got != "India" {
				t.Errorf("list lost India selection: %q", got)
			}
			page, next, job, title := 1, `<a class="page-link-next selectable" href="/jobs/page/2">next</a>`, "R11", "Software Engineer"
			if r.URL.Path == "/jobs/page/2" {
				page, next, job, title = 2, "", "R12", "Finance Manager"
			}
			_, _ = fmt.Fprintf(w, `<div class="results-header">Showing %d - %d of 2 jobs</div>
				<span class="jobs-current-searches__tag-label">India</span>
				<ul class="results-list front"><li class="results-list__item">
				<a class="results-list__item-title--link" href="/en/engineer/job/%s">%s</a><span>Pune %d</span>
				</li></ul>%s`, page, page, job, title, revision.Load(), next)
		case "/en/engineer/job/R11":
			details.Add(1)
			_, _ = io.WriteString(w, `<a href="https://acme.wd1.myworkdayjobs.com/Acme/job/Engineer_R11/apply">Apply</a>
				<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer",
				"url":"https://careers.acme.example/engineer/job/R11","description":"<p>Build Go services.</p>",
				"identifier":{"value":"R11"},"jobLocation":{"address":{"addressLocality":"Pune","addressCountry":"IN"}}}</script>`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := testClient()
	history := map[string]store.SourceInfo{}
	for run, expected := range []int{4, 2, 3} {
		if run == 2 {
			revision.Add(1)
		}
		fake := &fakeApply{known: history}
		summary, err := Run(context.Background(), Options{
			Client: client, Applier: fake, BaseURL: server.URL, Out: io.Discard,
			Seeds: []seed.Board{{Company: "Acme", Domain: "acme.example", Platform: platform.JSONLD, Site: platform.ParadoxSite,
				Token: "https://careers.acme.example/jobs?filter%5Bcountry%5D%5B0%5D=India"}},
		})
		if err != nil || summary.BoardsTruncated != 0 || len(summary.BoardEffort) != 1 ||
			summary.BoardEffort[0].Requests != expected || len(fake.postings) != 1 {
			t.Fatalf("run=%d summary=%+v postings=%+v err=%v", run, summary, fake.postings, err)
		}
		p := fake.postings[0]
		if p.SourceJobID != "R11" || p.RequisitionID != "R11" || !slices.Contains(p.Locations, "Pune") {
			t.Fatalf("unexpected posting %+v", p)
		}
		if run == 0 {
			history[p.SourceJobID] = store.SourceInfo{Stored: true, Title: p.Title,
				ListSignature: p.ListSignature, RequisitionID: p.RequisitionID, Locations: p.Locations,
				CountryCodes: p.CountryCodes, ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm}
		}
	}
	if details.Load() != 2 {
		t.Fatalf("detail requests=%d", details.Load())
	}
}

func TestFreshteamFetchesOnlyNewOrChangedIndiaDetails(t *testing.T) {
	var revision, details atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = io.WriteString(w, "User-agent: *\nAllow: /jobs\nDisallow: /\n")
		case "/jobs":
			_, _ = fmt.Fprintf(w, `<div class="job-role-list">
				<div class="job-list"><a href="/jobs/IND123/software-engineer" data-portal-title="Software Engineer">
					<div class="job-title">Software Engineer</div>
					<div class="location-info">Pune, India</div><div class="job-desc">Job update %d</div>
				</a></div>
				<div class="job-list"><a href="/jobs/GBR456/software-engineer" data-portal-title="Software Engineer">
					<div class="job-title">Software Engineer</div>
					<div class="location-info">London, United Kingdom</div>
				</a></div>
			</div>`, revision.Load())
		case "/jobs/IND123/software-engineer":
			details.Add(1)
			_, _ = io.WriteString(w, `<script type="application/ld+json">
				{"@type":"JobPosting","url":"/jobs/IND123/software-engineer","title":"Software Engineer","description":"<p>Build Go services.</p>","employmentType":"FULL_TIME"}
			</script>`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := testClient()
	boards := []seed.Board{{Company: "Acme", Domain: "acme.example", Platform: platform.Freshteam, Token: "acme.freshteam.com"}}
	history := map[string]store.SourceInfo{}
	for run, want := range []int{3, 1, 2} {
		if run == 2 {
			revision.Add(1)
		}
		fake := &fakeApply{known: history}
		summary, err := Run(context.Background(), Options{
			Client: client, Applier: fake, BaseURL: server.URL, Out: io.Discard, Seeds: boards,
		})
		if err != nil || len(summary.BoardEffort) != 1 || summary.BoardEffort[0].Requests != want ||
			summary.DropLocation != 1 || len(fake.postings) != 1 || fake.postings[0].SourceJobID != "IND123" {
			t.Fatalf("pass %d: summary %+v, postings %+v, error %v", run, summary, fake.postings, err)
		}
		if run != 1 {
			signature := fake.postings[0].ListSignature
			if signature == "" || signature == history["IND123"].ListSignature {
				t.Fatalf("pass %d must persist a new signature", run)
			}
			history["IND123"] = store.SourceInfo{Stored: true, JobType: "full-time", ListSignature: signature, PostedMissing: true}
		}
	}
	if details.Load() != 2 {
		t.Fatalf("detail requests=%d", details.Load())
	}
	// A stored null date does not add a detail on a normal crawl. The explicit
	// recovery pass reads it once, and the next normal crawl does not repeat it.
	summary, err := Run(context.Background(), Options{
		Client: client, Applier: &fakeApply{known: history}, BaseURL: server.URL, Out: io.Discard,
		Seeds: boards, RecoverPublicationDates: true,
	})
	if err != nil || summary.BoardsTruncated != 0 || summary.BoardsFailed != 0 ||
		len(summary.BoardEffort) != 1 || summary.BoardEffort[0].Requests != 2 || details.Load() != 3 {
		t.Fatalf("recovery summary=%+v details=%d err=%v", summary, details.Load(), err)
	}
	summary, err = Run(context.Background(), Options{
		Client: client, Applier: &fakeApply{known: history}, BaseURL: server.URL, Out: io.Discard, Seeds: boards,
	})
	if err != nil || summary.BoardsTruncated != 0 || summary.BoardEffort[0].Requests != 1 || details.Load() != 3 {
		t.Fatalf("ordinary crawl after recovery summary=%+v details=%d err=%v", summary, details.Load(), err)
	}
}

type pauseApplier struct{ leaseFake }

func (p *pauseApplier) CrawlScheduledPaused(context.Context) (bool, error) { return true, nil }

func TestScheduledRunHonorsCrawlPause(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("paused crawl requested %s", r.URL.Path)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	fake := &pauseApplier{}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		ScheduledCohorts: true,
		Seeds:            []seed.Board{{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"}},
	})
	if err != nil || !sum.Paused || sum.BoardsOK != 0 || sum.BoardsFailed != 0 {
		t.Fatalf("sum=%+v err=%v", sum, err)
	}
	if starts, _, ends := fake.counts(); starts != 0 || ends != 0 || fake.runs != 0 || fake.applied != 0 {
		t.Fatalf("paused run started=%d ended=%d runs=%d applied=%d", starts, ends, fake.runs, fake.applied)
	}
}

type stopApplier struct {
	leaseFake
	mu     sync.Mutex
	claims int
	doneID int64
	detail string
}

func (f *stopApplier) ClaimGracefulStop(context.Context) (int64, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims++
	if f.claims == 1 {
		return 0, false, nil
	}
	return 42, true, nil
}

func (f *stopApplier) FinishControl(_ context.Context, id int64, status, detail string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if status != "done" {
		return errors.New(status)
	}
	f.doneID = id
	f.detail = detail
	return nil
}

func TestGracefulStopFinishesTheBoardInFlight(t *testing.T) {
	hold := make(chan struct{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			return
		}
		hits.Add(1)
		select {
		case <-hold:
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	fake := &stopApplier{}
	errCh := make(chan error, 1)
	go func() {
		sum, err := Run(context.Background(), Options{
			Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
			Seeds: []seed.Board{
				{Company: "Acme", Domain: "acme.test", Platform: "greenhouse", Token: "acme"},
				{Company: "Beta", Domain: "beta.test", Platform: "greenhouse", Token: "beta"},
			},
		})
		if err != nil || !sum.Partial || sum.BoardsFailed != 1 {
			errCh <- fmt.Errorf("sum=%+v err=%v", sum, err)
			return
		}
		errCh <- nil
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		fake.mu.Lock()
		claims := fake.claims
		fake.mu.Unlock()
		if claims >= 2 && hits.Load() >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("stop did not land claims=%d hits=%d", claims, hits.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hits.Load() != 1 {
		t.Fatalf("boards already in flight=%d, want 1", hits.Load())
	}
	close(hold)
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.doneID != 42 || fake.detail != "partial" || fake.runs != 1 || !fake.run.Partial || len(fake.run.Boards) != 1 {
		t.Fatalf("finish=%d detail=%s runs=%d partial=%v boards=%d", fake.doneID, fake.detail, fake.runs, fake.run.Partial, len(fake.run.Boards))
	}
	if _, _, ends := fake.counts(); ends != 1 {
		t.Fatalf("lease releases=%d", ends)
	}
}

func TestWorkdayReadsMixedCommercialEngineeringDetail(t *testing.T) {
	var engineeringReads, sellingReads, hybridReads, pureSalesReads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			w.WriteHeader(http.StatusOK)
		case strings.HasSuffix(r.URL.Path, "JR103810"):
			engineeringReads.Add(1)
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<h3>Responsibilities</h3><p>Build Selenium test suites and maintain regression tests. Integrate test frameworks into CI/CD pipelines.</p>","location":"Remote, India","timeType":"Full time","country":{"descriptor":"India"}}}`)
		case strings.HasSuffix(r.URL.Path, "JR2"):
			sellingReads.Add(1)
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<h3>Responsibilities</h3><p>Run product demos, manage client accounts, and meet sales quotas.</p>","location":"Remote, India","timeType":"Full time","country":{"descriptor":"India"}}}`)
		case strings.HasSuffix(r.URL.Path, "JR3"):
			hybridReads.Add(1)
			_, _ = io.WriteString(w, `{"jobPostingInfo":{"jobDescription":"<h3>Responsibilities</h3><p>Meet sales quotas and close deals.</p>","location":"Remote, India"}}`)
		case strings.HasSuffix(r.URL.Path, "JR4"):
			pureSalesReads.Add(1)
			w.WriteHeader(http.StatusNotFound)
		default:
			_, _ = io.WriteString(w, `{"total":4,"jobPostings":[
				{"title":"SDE - Customer Engineering - Automation Testing - Selenium - Pre-sales - Post-sales","externalPath":"/job/India-Remote/SDE_JR103810","locationsText":"Remote, India","postedOn":"Posted Today","bulletFields":["JR103810"]},
				{"title":"SDE - Pre-sales","externalPath":"/job/India-Remote/SDE_JR2","locationsText":"Remote, India","postedOn":"Posted Today","bulletFields":["JR2"]},
				{"title":"Pre-sales Solutions Engineer","externalPath":"/job/India-Remote/Sales_JR3","locationsText":"Remote, India","postedOn":"Posted Today","bulletFields":["JR3"]},
				{"title":"Sales Manager","externalPath":"/job/India-Remote/Sales_JR4","locationsText":"Remote, India","postedOn":"Posted Today","bulletFields":["JR4"]}
			]}`)
		}
	}))
	defer srv.Close()

	fake := &fakeApply{}
	sum, err := Run(context.Background(), Options{
		Client: testClient(), Applier: fake, BaseURL: srv.URL, Out: io.Discard,
		Seeds: []seed.Board{{Company: "Example", Domain: "example.test", Platform: "workday", Tenant: "example", Site: "Careers", WD: "wd5"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if engineeringReads.Load() != 1 || sellingReads.Load() != 1 || hybridReads.Load() != 1 || pureSalesReads.Load() != 0 ||
		sum.DropTech != 3 || len(fake.postings) != 1 {
		t.Fatalf("engineering=%d selling=%d hybrid=%d pure sales=%d drop tech=%d stored=%d",
			engineeringReads.Load(), sellingReads.Load(), hybridReads.Load(), pureSalesReads.Load(), sum.DropTech, len(fake.postings))
	}
	job := fake.postings[0]
	if !strings.HasSuffix(job.SourceJobID, "JR103810") || !slices.Equal(job.Domains, []string{"software_it"}) ||
		!slices.Equal(job.Subdomains, []string{"qa_test"}) {
		t.Fatalf("unexpected stored job %s domains=%v subdomains=%v", job.SourceJobID, job.Domains, job.Subdomains)
	}
}

type robotsRetrySource struct{ url string }

func (robotsRetrySource) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	p := platform.Posting{SourceJobID: "one", Title: "Software Engineer", Locations: []platform.Location{{Text: "Bengaluru, India"}}, DescriptionPlain: "Build Go APIs."}
	q := p
	p.NeedsDetail, q.SourceJobID, q.NeedsDetail = true, "two", true
	return platform.Result{Postings: []platform.Posting{p, q}}, nil
}

func (s robotsRetrySource) Detail(ctx context.Context, c *httpclient.Client, _ platform.Board, p *platform.Posting) error {
	if p.SourceJobID == "one" {
		// Ordinary detail errors emit an immediate decision before the
		// second detail interrupts the board.
		return errors.New("missing detail")
	}
	_, err := c.Get(ctx, s.url, nil)
	return err
}

func TestRobotsRetryDiscardsPartialDecisions(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // Connection refused while checking robots for the second detail.
	log, err := newDecisionLog(t.TempDir() + "/decisions.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = log.Close() }()
	opt := Options{Client: httpclient.New(httpclient.Options{MaxRetries: 0}), Out: io.Discard, decLog: log}
	b := seed.Board{Company: "Acme", Platform: platform.Workday}
	var buf bytes.Buffer
	enc := &lockedJSON{enc: json.NewEncoder(&buf)}
	r := finish(context.Background(), opt, b, robotsRetrySource{srv.URL}, platform.Board{}, 0, 0, sourceHistory{}, enc)
	if r.retryErr == nil || !r.retryAt.IsZero() || log.N() != 0 || buf.Len() != 0 {
		t.Fatalf("retry=%v at=%v decisions=%d output=%s", r.retryErr, r.retryAt, log.N(), buf.String())
	}
	opt.latePass = true
	finish(context.Background(), opt, b, robotsRetrySource{srv.URL}, platform.Board{}, 0, 0, sourceHistory{}, enc)
	if log.N() != 1 {
		t.Fatalf("expected exactly one final decision, got %d", log.N())
	}
}

func TestOwnPageKnownPlaces(t *testing.T) {
	b := seed.Board{Platform: platform.CareerPage, Site: "links"}
	for _, tc := range []struct {
		name, raw, fresh, scope string
		cities, countries       []string
		keep                    bool
	}{
		{"foreign", "Anywhere in UK", "", "worldwide", nil, nil, false},
		{"fresh restriction", "Remote worldwide", "Anywhere in UK", "worldwide", nil, nil, false},
		{"worldwide", "Remote worldwide", "", "", nil, nil, true},
		{"detail city", "London, UK", "", "", []string{"Pune"}, nil, true},
		{"detail country", "London, UK", "", "", nil, []string{"IN"}, true},
		{"offices", "London, UK | Pune | Berlin, Germany", "", "", nil, nil, true},
		{"cut", "London, UK | " + strings.Repeat("界", 2024) + " | Anywhere", "", "worldwide", nil, nil, false},
		{"full prefix", "Pune | " + strings.Repeat("界", 2041), "", "", nil, nil, true},
		{"legacy", "", "", "worldwide", nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := store.SourceInfo{
				Stored: true, ListSignature: "same", RawLocation: tc.raw, RemoteScope: tc.scope,
				Locations: tc.cities, CountryCodes: tc.countries, WorkMode: "hybrid",
			}
			src := Options{}.ownPage(b, sourceHistory{sources: map[string]store.SourceInfo{"id": info}})
			p := platform.Posting{SourceJobID: "id", ListSignature: "same", Title: "Software Engineer"}
			if tc.fresh != "" {
				p.Locations = []platform.Location{{Text: tc.fresh}}
			}
			if !src.Known(&p) || p.Workplace != "hybrid" || postingPlace(b, p).Keep != tc.keep {
				t.Fatalf("locations %+v mode %q decision %+v", p.Locations, p.Workplace, postingPlace(b, p))
			}
		})
	}
}

func TestReuseListCities(t *testing.T) {
	for text, city := range map[string]string{
		"Chennai, TN":                       "Chennai",
		"India (Noida) Austin Texas USA":    "Noida",
		"Sanand - 303A - AT/SSD/MOD, India": "Sanand",
	} {
		p := platform.Posting{Locations: []platform.Location{{Text: text}}}
		place := postingPlace(seed.Board{}, p)
		row := reuseStoredBody(toStore(p, place, filter.Decision{}, false), store.SourceInfo{Stored: true})
		if len(row.Locations) != 1 || row.Locations[0] != city {
			t.Errorf("%s parsed %v stored %v", text, place.Cities, row.Locations)
		}
	}
}

func TestOwnPageLocalityKeepsWorkMode(t *testing.T) {
	list := []platform.Location{{Text: "Remote, Andheri, India"}}
	known := ownPagePlaces(list, store.SourceInfo{Locations: []string{"Mumbai"}, CountryCodes: []string{"IN"}})
	p := filter.Decide(toLocs(known), false)
	if !p.Keep || p.WorkMode != "remote" || !slices.Equal(p.Cities, []string{"Mumbai"}) {
		t.Fatalf("reused locality %+v", p)
	}
}
