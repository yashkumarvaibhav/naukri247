package zohorecruit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/postingtest"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

// Zoho Recruit careers hosts allow /jobs and disallow everything else that is
// not a public portal page (shortened from the live file, 2026-11-06).
const accountRobots = "User-agent: *\nAllow: /recruit/Portal.na\nAllow: /careers\nAllow: /jobs\nAllow: /jobs/\nAllow: /jobs/*\nDisallow: /\n"

const pageJSON = `{"detail":{"advsettings":{"meta":{"title":"Jobs at Acme Labs"}},"section":{"data":[{"blocktype":"jobs"}]}}}`

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func client() *httpclient.Client {
	return httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000})
}

func serve(t *testing.T, wantPath string, status int, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Error("missing honest UA")
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(accountRobots))
			return
		}
		if r.URL.Path != wantPath {
			t.Errorf("path %s want %s", r.URL.Path, wantPath)
		}
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func page(jobsJSON string) []byte {
	return []byte(`<html><body><input type="hidden" value="` + html.EscapeString(pageJSON) + `" id="pageJson"><input value="` + html.EscapeString(jobsJSON) + `" type="hidden" id="jobs"></body></html>`)
}

func TestParseFixtureMapsFields(t *testing.T) {
	res, err := Parse(read(t, "careers.html"), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || res.Truncated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	// Six rows; the unpublished one is skipped. The fake input inside <script> is ignored.
	if len(res.Postings) != 5 || res.BoardName != "Jobs at Acme Labs" {
		t.Fatalf("n=%d name=%q", len(res.Postings), res.BoardName)
	}
	postingtest.Days(t, res.Postings, "Date_Opened", "2026-11-04", "2026-11-03", "2026-11-02", "2026-11-02", "2026-11-01")
	p := res.Postings[0]
	if p.SourceJobID != "900000000000001" || p.RequisitionID != "900000000000001" || p.Title != "Senior Software Engineer" || p.Employment != "Permanent" || p.Experience != "4-6 years" {
		t.Fatalf("fields %+v", p)
	}
	if p.ApplyURL != "https://acme.zohorecruit.in/jobs/Careers/900000000000001/Senior-Software-Engineer?source=CareerSite" {
		t.Fatalf("apply %s", p.ApplyURL)
	}
	if p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-11-04" || p.NeedsDetail {
		t.Fatalf("posted %v", p.PostedAt)
	}
	// A raw '>' inside the attribute value survives the tokenizer.
	if !strings.Contains(p.DescriptionPlain, "Team size > 5 engineers") {
		t.Fatalf("description %q", p.DescriptionPlain)
	}
	if len(p.Locations) != 1 || p.Locations[0].City != "Bengaluru" || p.Locations[0].Region != "Karnataka" || p.Locations[0].Country != "India" || p.Locations[0].Remote == nil || *p.Locations[0].Remote || p.Workplace != "" {
		t.Fatalf("location %+v", p.Locations)
	}
	if got := res.Postings[1].Employment; got != "Internship" {
		t.Fatalf("intern employment %q", got)
	}
	remote := res.Postings[2]
	if remote.Workplace != "remote" || remote.Employment != "Contract" || len(remote.Locations) != 1 || !*remote.Locations[0].Remote || remote.Locations[0].Country != "India" {
		t.Fatalf("remote %+v", remote)
	}
}

func TestFetchPortalPathAnd304(t *testing.T) {
	body := read(t, "careers.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(accountRobots))
			return
		}
		if r.URL.Path != "/jobs/Jobs-India" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("If-None-Match") == `"p1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"p1"`)
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	b := platform.Board{Token: "acme.zohorecruit.com", Site: "Jobs-India"}
	res, err := Source{}.Fetch(ctx, client(), b)
	if err != nil || len(res.Postings) != 5 || res.ETag != `"p1"` || !strings.HasPrefix(res.Postings[0].ApplyURL, "https://acme.zohorecruit.com/jobs/Jobs-India/") {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	b.ETag = `"p1"`
	res, err = Source{}.Fetch(ctx, client(), b)
	if err != nil || !res.NotModified {
		t.Fatalf("304 %+v %v", res, err)
	}
}

func TestClosedOrBrokenPagesAreFailuresNotEmptyBoards(t *testing.T) {
	noJobs := []byte(`<html><body><input type="hidden" value="` + html.EscapeString(pageJSON) + `" id="pageJson"></body></html>`)
	for name, tc := range map[string]struct {
		status int
		body   []byte
	}{
		"page does not exist 200": {200, read(t, "missing.html")},
		"portal without jobs":     {200, noJobs},
		"jobs not a list":         {200, page(`{"jobs":[]}`)},
		"broken jobs json":        {200, page(`[{"id":"1",`)},
		"job without id":          {200, page(`[{"Posting_Title":"Software Engineer"}]`)},
		"job without title":       {200, page(`[{"id":"1"}]`)},
		"not found":               {404, []byte(`gone`)},
		"server error":            {503, []byte(`busy`)},
	} {
		t.Run(name, func(t *testing.T) {
			srv := serve(t, "/jobs/Careers", tc.status, tc.body)
			_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000, MaxRetries: 1}), platform.Board{Token: "acme.zohorecruit.in"})
			if err == nil {
				t.Fatal("accepted a broken page as a board")
			}
		})
	}
	t.Run("forbidden stops the board", func(t *testing.T) {
		srv := serve(t, "/jobs/Careers", 403, []byte(`blocked`))
		_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme.zohorecruit.in"})
		if !errors.Is(err, httpclient.ErrForbidden) {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("a published empty list is a real empty board", func(t *testing.T) {
		srv := serve(t, "/jobs/Careers", 200, page(`[]`))
		res, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme.zohorecruit.in"})
		if err != nil || len(res.Postings) != 0 || res.Truncated || res.BoardName != "Jobs at Acme Labs" {
			t.Fatalf("res=%+v err=%v", res, err)
		}
	})
}

func TestMalformedPortalIsNotAnEmptyBoard(t *testing.T) {
	for _, pageJSON := range []string{
		`{`, `{}`, `{"detail":"page"}`, `{"detail":null}`, `{"detail":[]}`, `{"detail":{}}`,
		`{"detail":{"advsettings":{"meta":{"title":"Jobs at Acme Labs"}}}}`,
		`{"detail":{"section":{"data":[]}}}`,
		`{"detail":{"section":{"data":[{"blocktype":"header"}]}}}`,
		`[]`,
	} {
		_, err := Parse(portalPage(pageJSON, `[]`), "https://acme.zohorecruit.in", DefaultPortal)
		if err == nil {
			t.Fatalf("accepted portal %s as an empty board", pageJSON)
		}
	}
	res, err := Parse(page(`[]`), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || len(res.Postings) != 0 || res.Truncated || res.BoardName != "Jobs at Acme Labs" {
		t.Fatalf("confirmed empty %+v %v", res, err)
	}
	res, err = Parse(portalPage(`{"detail":{"section":{"data":[{"blocktype":"jobs"}]}}}`, `[]`), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || len(res.Postings) != 0 || res.Truncated || res.BoardName != "" {
		t.Fatalf("untitled empty portal %+v %v", res, err)
	}
}

func TestUnrecognizedPublishIsNotAnEmptyBoard(t *testing.T) {
	for _, jobs := range []string{
		`[{"id":"1","Posting_Title":"Software Engineer","Publish":"maybe"}]`,
		`[{"id":"1","Posting_Title":"Software Engineer","Publish":1}]`,
		`[{"id":"1","Posting_Title":"Software Engineer","Publish":"yes"}]`,
		`[{"id":"1","Posting_Title":"Software Engineer","Publish":false},{"id":"2","Posting_Title":"QA Engineer","Publish":"maybe"}]`,
	} {
		_, err := Parse(page(jobs), "https://acme.zohorecruit.in", DefaultPortal)
		if err == nil {
			t.Fatalf("accepted %s", jobs)
		}
	}
	res, err := Parse(page(`[{"id":"1","Posting_Title":"Software Engineer","Publish":false}]`), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || len(res.Postings) != 0 || res.BoardName != "Jobs at Acme Labs" {
		t.Fatalf("explicit false %+v %v", res, err)
	}
	res, err = Parse(page(`[{"id":"1","Posting_Title":"Software Engineer","Publish":null},{"id":"2","Posting_Title":"QA Engineer"}]`), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || len(res.Postings) != 2 {
		t.Fatalf("null or missing %+v %v", res, err)
	}
}

func portalPage(pageJSON, jobsJSON string) []byte {
	return []byte(`<html><body><input type="hidden" id="pageJson" value="` + html.EscapeString(pageJSON) + `"><input type="hidden" id="jobs" value="` + html.EscapeString(jobsJSON) + `"></body></html>`)
}

func TestTooManyRequestsDoesNotBecomeAnEmptyBoard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(accountRobots))
			return
		}
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`<html></html>`))
	}))
	defer srv.Close()
	c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000, MaxRetries: 0})
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "acme.zohorecruit.in"})
	if !errors.Is(err, httpclient.ErrRetriesExhausted) {
		t.Fatalf("err=%v", err)
	}
}

func TestRobotsDisallowIsRespected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
			return
		}
		t.Errorf("fetched disallowed %s", r.URL.Path)
	}))
	defer srv.Close()
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "acme.zohorecruit.in"})
	if !errors.Is(err, httpclient.ErrRobotsDisallowed) {
		t.Fatalf("err=%v", err)
	}
}

func TestCapMarksTruncated(t *testing.T) {
	jobs := make([]map[string]any, 0, MaxJobs+1)
	for i := 0; i <= MaxJobs; i++ {
		jobs = append(jobs, map[string]any{"id": fmt.Sprint(i + 1), "Posting_Title": "Software Engineer", "Country": "India"})
	}
	data, err := json.Marshal(jobs)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Parse(page(string(data)), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || !res.Truncated || len(res.Postings) != MaxJobs {
		t.Fatalf("n=%d truncated=%v err=%v", len(res.Postings), res.Truncated, err)
	}
}

func TestEmploymentAndSlug(t *testing.T) {
	for _, tc := range []struct{ in, title, want string }{
		{"Full time", "Engineer", "Full time"},
		{"Permanent", "Engineer", "Permanent"},
		{"Parmanent", "Engineer", "Permanent"},
		{"Apprenticeship / Internship", "Software Intern", "Internship"},
		{"Apprenticeship / Internship", "Electrical Apprentice", "Apprenticeship"},
		{"Freelance On-Field", "Engineer", "Contract"},
		{"", "Engineer", ""},
	} {
		if got := Employment(tc.in, tc.title); got != tc.want {
			t.Errorf("Employment(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
	for in, want := range map[string]string{"Senior Software Engineer": "Senior-Software-Engineer", "Asset Movement || SME/SPE": "Asset-Movement-SME-SPE", "  ": "job", "C++ Developer (Remote)": "C-Developer-Remote"} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q)=%q want %q", in, got, want)
		}
	}
}

func TestOmittedListDescriptionNeedsDetail(t *testing.T) {
	res, err := Parse(page(`[
		{"id":"248544000265927930","Posting_Title":"Senior Full Stack Engineer","Country":"India","City":"Bengaluru","Job_Description":""},
		{"id":"126521000007364873","Posting_Title":"Internship UI/UX Designer","Country":"India","City":"Pune"},
		{"id":"900000000000009","Posting_Title":"Software Engineer","Country":"India","Job_Description":"<script>alert(1)</script>"}
	]`), "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil || len(res.Postings) != 3 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	for _, p := range res.Postings {
		if !p.NeedsDetail || strings.TrimSpace(p.DescriptionPlain) != "" {
			t.Fatalf("missing text was treated as present: %+v", p)
		}
	}
}

func TestDetailPayloadBecomesPlainText(t *testing.T) {
	for _, tc := range []struct {
		host, id, title, sentence string
	}{
		{"northwind.zohorecruit.com", "248544000265927930", "Senior Full Stack Engineer", "Build Go & PostgreSQL services for the synthetic Northwind board."},
		{"harbor.zohorecruit.in", "126521000007364873", "Internship UI/UX Designer", "Design accessible interface flows for the synthetic Harbor board."},
	} {
		t.Run(tc.host, func(t *testing.T) {
			var hits atomicPath
			body := detailPage(t, `[{"id":"`+tc.id+`","Posting_Title":"`+tc.title+`","Job_Description":"<p>`+html.EscapeString(tc.sentence)+`</p><script>alert(1)</script>"}]`)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("User-Agent") != version.UserAgent {
					t.Errorf("user agent %q", r.Header.Get("User-Agent"))
				}
				if r.URL.Path == "/robots.txt" {
					_, _ = w.Write([]byte(accountRobots))
					return
				}
				hits.add(r.URL.Path)
				if r.URL.RawQuery != "" {
					t.Errorf("detail query %q", r.URL.RawQuery)
				}
				_, _ = w.Write(body)
			}))
			defer srv.Close()
			p := platform.Posting{SourceJobID: tc.id, Title: tc.title, NeedsDetail: true, DescriptionPlain: "must be replaced"}
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: tc.host}, &p)
			wantPath := "/jobs/Careers/" + tc.id + "/" + Slug(tc.title)
			if err != nil || p.NeedsDetail || p.DescriptionPlain != tc.sentence || !strings.Contains(p.DescriptionHTML, "<p>") || strings.Contains(p.DescriptionPlain, "alert") {
				t.Fatalf("detail path %v plain %q html %q err %v", hits.paths(), p.DescriptionPlain, p.DescriptionHTML, err)
			}
			if len(hits.paths()) != 1 || hits.paths()[0] != wantPath {
				t.Fatalf("paths %v want %s", hits.paths(), wantPath)
			}
		})
	}
}

func TestDetailPublicationDate(t *testing.T) {
	const id = "7826000000090105"
	known := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, records, listPlain, wantPlain, wantDate string
		needs                                         bool
		keepKnown                                     bool
	}{
		{
			name:      "list text keeps description and takes the detail date",
			records:   `[{"id":"7826000000090105","Date_Opened":"2024-05-16","Job_Description":"<p>Detail text that must not replace the list.</p>"}]`,
			listPlain: "List description stays.", wantPlain: "List description stays.", wantDate: "2024-05-16",
		},
		{
			name:      "missing date stays unknown",
			records:   `[{"id":"7826000000090105","Job_Description":"<p>Detail text that must not replace the list.</p>"}]`,
			listPlain: "List description stays.", wantPlain: "List description stays.",
		},
		{
			name:      "malformed date stays unknown",
			records:   `[{"id":"7826000000090105","Date_Opened":"16 May 2024","Job_Description":"<p>Detail text.</p>"}]`,
			listPlain: "List description stays.", wantPlain: "List description stays.",
		},
		{
			name: "earlier detail corrects later observation", keepKnown: true,
			records:   `[{"id":"7826000000090105","Date_Opened":"2024-05-16","Job_Description":"<p>Detail text.</p>"}]`,
			listPlain: "List description stays.", wantPlain: "List description stays.", wantDate: "2024-05-16",
		},
		{
			name: "empty list description copies both", needs: true,
			records:   `[{"id":"7826000000090105","Date_Opened":"2024-05-16","Job_Description":"<p>Recovered detail.</p>"}]`,
			wantPlain: "Recovered detail.", wantDate: "2024-05-16",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := serve(t, "/jobs/Careers/"+id+"/"+Slug("Senior Full Stack Engineer"), 200, detailPage(t, tc.records))
			p := platform.Posting{SourceJobID: id, Title: "Senior Full Stack Engineer", DescriptionPlain: tc.listPlain, NeedsDetail: tc.needs}
			if tc.keepKnown {
				p.PostedAt = &known
			}
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "bcssarl.zohorecruit.in"}, &p)
			if err != nil || p.DescriptionPlain != tc.wantPlain || p.NeedsDetail {
				t.Fatalf("plain %q needs %v err %v", p.DescriptionPlain, p.NeedsDetail, err)
			}
			switch {
			case tc.wantDate == "" && p.PostedAt != nil:
				t.Fatalf("stored %v", p.PostedAt)
			case tc.wantDate != "" && (p.PostedAt == nil || p.PostedAt.UTC().Format("2006-01-02") != tc.wantDate):
				t.Fatalf("posted %v want %s", p.PostedAt, tc.wantDate)
			}
		})
	}
}

func TestDetailKeepsPostingOnBadPayload(t *testing.T) {
	const id = "248544000265927930"
	original := platform.Posting{SourceJobID: id, Title: "Senior Full Stack Engineer", DescriptionPlain: "Saved description.", DescriptionHTML: "<p>Saved description.</p>", NeedsDetail: true}
	for name, body := range map[string][]byte{
		"other listing":     detailPage(t, `[{"id":"999","Job_Description":"<p>Someone else's role.</p>"}]`),
		"repeated id":       detailPage(t, `[{"id":"`+id+`","Job_Description":"<p>One.</p>"},{"id":"`+id+`","Job_Description":"<p>Two.</p>"}]`),
		"empty description": detailPage(t, `[{"id":"`+id+`","Job_Description":"<script>alert(1)</script>"}]`),
		"not a list":        []byte(`<script>var jobs = JSON.parse('{"id":"` + id + `"}');</script>`),
		"two payloads": []byte(string(detailPage(t, `[{"id":"`+id+`","Job_Description":"<p>First.</p>"}]`)) +
			string(detailPage(t, `[{"id":"`+id+`","Job_Description":"<p>Second.</p>"}]`))),
		"lone surrogate":  []byte(`<script>var jobs = JSON.parse('[{"id":"` + id + `","Job_Description":"<p>Caf\uD800</p>"}]');</script>`),
		"low surrogate":   []byte(`<script>var jobs = JSON.parse('[{"id":"` + id + `","Job_Description":"<p>\uDE00</p>"}]');</script>`),
		"split surrogate": []byte(`<script>var jobs = JSON.parse('[{"id":"` + id + `","Job_Description":"<p>\uD83D\u0041</p>"}]');</script>`),
		"truncated hex":   []byte(`<script>var jobs = JSON.parse('[{"id":"` + id + `","Job_Description":"<p>Caf\xE</p>"}]');</script>`),
	} {
		t.Run(name, func(t *testing.T) {
			srv := serve(t, "/jobs/Careers/"+id+"/Senior-Full-Stack-Engineer", 200, body)
			p := original
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "northwind.zohorecruit.com"}, &p)
			if !errors.Is(err, platform.ErrInvalidPortal) || p.DescriptionPlain != original.DescriptionPlain || p.DescriptionHTML != original.DescriptionHTML || !p.NeedsDetail {
				t.Fatalf("posting changed or wrong error: %+v err=%v", p, err)
			}
		})
	}
}

func TestDetailChallengeAndRobotsStop(t *testing.T) {
	t.Run("challenge closes the host", func(t *testing.T) {
		var jobs atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(accountRobots))
				return
			}
			jobs.Add(1)
			w.Header().Set("cf-mitigated", "challenge")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><title>Just a moment</title></html>`))
		}))
		defer srv.Close()
		ctx := platform.WithBaseURL(context.Background(), srv.URL)
		c := client()
		p := platform.Posting{SourceJobID: "248544000265927930", Title: "Senior Full Stack Engineer", DescriptionPlain: "Saved description."}
		err := (Source{}).Detail(ctx, c, platform.Board{Token: "northwind.zohorecruit.com"}, &p)
		var challenge *httpclient.ChallengeError
		if !errors.As(err, &challenge) || p.DescriptionPlain != "Saved description." {
			t.Fatalf("err=%v plain=%q", err, p.DescriptionPlain)
		}
		err = (Source{}).Detail(ctx, c, platform.Board{Token: "northwind.zohorecruit.com"}, &p)
		if !errors.As(err, &challenge) || jobs.Load() != 1 {
			t.Fatalf("second request jobs=%d err=%v", jobs.Load(), err)
		}
	})
	t.Run("disallowed detail is not fetched", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte("User-agent: *\nAllow: /jobs/Careers\nDisallow: /jobs/Careers/\nDisallow: /\n"))
				return
			}
			t.Errorf("fetched %s", r.URL.Path)
		}))
		defer srv.Close()
		p := platform.Posting{SourceJobID: "126521000007364873", Title: "Internship UI/UX Designer", DescriptionPlain: "Saved description."}
		err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: "harbor.zohorecruit.in"}, &p)
		if !errors.Is(err, httpclient.ErrRobotsDisallowed) || p.DescriptionPlain != "Saved description." {
			t.Fatalf("err=%v plain=%q", err, p.DescriptionPlain)
		}
	})
	t.Run("transient detail status leaves the posting", func(t *testing.T) {
		srv := serve(t, "/jobs/Careers/126521000007364873/Internship-UI-UX-Designer", http.StatusServiceUnavailable, []byte(`busy`))
		c := httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000, MaxRetries: 0})
		p := platform.Posting{SourceJobID: "126521000007364873", Title: "Internship UI/UX Designer", DescriptionPlain: "Saved description."}
		err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), c, platform.Board{Token: "harbor.zohorecruit.in"}, &p)
		if !errors.Is(err, httpclient.ErrRetriesExhausted) || p.DescriptionPlain != "Saved description." {
			t.Fatalf("err=%v plain=%q", err, p.DescriptionPlain)
		}
	})
}

func TestJavaScriptDetailLiteral(t *testing.T) {
	// A doubled backslash keeps the JSON unicode escape for the decoder's second pass.
	body := []byte(`<script>var jobs = JSON.parse('[{\x22id\x22:\x2242\x22,\x22Job_Description\x22:\x22Range \\u2013 five years.\x22}]');</script>`)
	got, err := detailRecord(body, "42")
	if err != nil || got.Description != "Range \u2013 five years." {
		t.Fatalf("got %q err %v", got.Description, err)
	}
	pair := []byte(`<script>var jobs = JSON.parse('[{\x22id\x22:\x2242\x22,\x22Job_Description\x22:\x22Smile \\uD83D\\uDE00.\x22}]');</script>`)
	got, err = detailRecord(pair, "42")
	if err != nil || got.Description != "Smile \U0001F600." {
		t.Fatalf("json surrogate %q err %v", got.Description, err)
	}
	if _, err := detailRecord([]byte(`<script>var jobs = JSON.parse('[{"id":"42"');</script>`), "42"); err == nil {
		t.Fatal("accepted a broken payload")
	}
}

func TestDetailUnicodeEscapes(t *testing.T) {
	const wantPlain = "Caf\u00e9 \u2013 team \U0001F600"
	const wantHTML = "<p>Caf\u00e9\u00a0\u2013 team \U0001F600</p><script>alert(1)</script>"
	for _, tc := range []struct{ host, id, title string }{
		{"northwind.zohorecruit.com", "248544000265927930", "Senior Full Stack Engineer"},
		{"harbor.zohorecruit.in", "126521000007364873", "Internship UI/UX Designer"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			body := unicodeDetailPage(tc.id, tc.title)
			srv := serve(t, "/jobs/Careers/"+tc.id+"/"+Slug(tc.title), http.StatusOK, body)
			p := platform.Posting{SourceJobID: tc.id, Title: tc.title, NeedsDetail: true, DescriptionPlain: "must be replaced", DescriptionHTML: "<p>must be replaced</p>"}
			err := (Source{}).Detail(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: tc.host}, &p)
			if err != nil || p.NeedsDetail || p.DescriptionPlain != wantPlain || p.DescriptionHTML != wantHTML {
				t.Fatalf("plain %q html %q err %v", p.DescriptionPlain, p.DescriptionHTML, err)
			}
			if strings.Contains(p.DescriptionPlain, "alert") || strings.Contains(p.DescriptionPlain, "<") || strings.Contains(p.DescriptionPlain, "\u00a0") {
				t.Fatalf("plain text kept markup or a raw NBSP: %q", p.DescriptionPlain)
			}
			if !utf8.ValidString(p.DescriptionPlain) || !utf8.ValidString(p.DescriptionHTML) {
				t.Fatal("description is not valid Unicode")
			}
		})
	}
}

// unicodeDetailPage is a public job page whose single-quoted JSON uses
// JavaScript escapes: \xE9 is é, \xA0 is a non-breaking space, \u2013 is an
// en dash, and \uD83D\uDE00 is one supplementary character.
func unicodeDetailPage(id, title string) []byte {
	raw := `[{"id":"` + id + `","Posting_Title":"` + title + `","Job_Description":"<p>Caf\xE9\xA0\u2013 team \uD83D\uDE00</p><script>alert(1)<\/script>"}]`
	return []byte("<!DOCTYPE html><html><body><script>var decoy = \"not the payload\";</script><script>var jobs = JSON.parse('" + raw + `');</script></body></html>`)
}

func detailPage(t *testing.T, records string) []byte {
	t.Helper()
	return []byte(`<!DOCTYPE html><html><body><script>var decoy = "not the payload";</script><script>var jobs = JSON.parse('` + jsEscape(records) + `');</script></body></html>`)
}

func jsEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '\'':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			if c < 0x20 || c >= 0x7f || c == '"' || c == '<' || c == '>' || c == '&' {
				fmt.Fprintf(&b, `\x%02X`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

type atomicPath struct {
	mu    sync.Mutex
	items []string
}

func (p *atomicPath) add(path string) {
	p.mu.Lock()
	p.items = append(p.items, path)
	p.mu.Unlock()
}

func (p *atomicPath) paths() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.items...)
}

func TestBoardIdentity(t *testing.T) {
	for _, b := range []platform.Board{{Token: "acme.zohorecruit.in"}, {Token: "acme-labs.zohorecruit.com", Site: "Careers"}} {
		if !b.Valid(platform.ZohoRecruit) {
			t.Errorf("rejected %+v", b)
		}
	}
	for _, b := range []platform.Board{{Token: "acme"}, {Token: "acme.zohorecruit.eu"}, {Token: "evil.test/acme.zohorecruit.in"}, {Token: "ACME.zohorecruit.in"}, {Token: "acme.zohorecruit.in", Site: "../x"}} {
		if b.Valid(platform.ZohoRecruit) {
			t.Errorf("accepted %+v", b)
		}
	}
}

func TestDateOpenedPrecision(t *testing.T) {
	for _, tc := range []struct{ raw, value, precision string }{
		{"2024", "2024", "year"}, {"2024-09", "2024-09", "month"},
		{"2024-09-13", "2024-09-13", "day"}, {"2024-09-13T18:30:00Z", "2024-09-14", "instant"},
		{"0001", "", ""}, {"2024-13", "", ""}, {"2024-2", "", ""}, {"02/03/2024", "", ""},
		{"16 May 2024", "", ""}, {"3 days ago", "", ""}, {"", "", ""},
	} {
		p := platform.Posting{}
		job{DateOpened: tc.raw}.dates(&p)
		f := p.ResolveDate(p.Observation())
		if tc.value == "" {
			if f != nil || p.PostedAt != nil {
				t.Errorf("%q supplied %+v %v", tc.raw, f, p.PostedAt)
			}
			continue
		}
		if f == nil || f.Source != "Date_Opened" || f.Kind != "posted" || f.Date != tc.value || f.Precision != tc.precision ||
			f.Approximate || f.ObservedAt != "" || (p.PostedAt != nil) != (tc.precision == "day" || tc.precision == "instant") {
			t.Errorf("%q got %+v %v", tc.raw, f, p.PostedAt)
		}
	}
}

func TestTeaserBoundaries(t *testing.T) {
	for body, want := range map[string]bool{"Build APIs...": true, "<p>Build APIs…</p>": true, "Build APIs.": false, "Go... and SQL.": false, "<ul><li>Design systems</li></ul>": false} {
		p := (job{Description: body}).posting("100", "Software Engineer", "https://acme.zohorecruit.in", DefaultPortal)
		if p.NeedsDetail != want || p.DescriptionPlain == "" {
			t.Errorf("%s needs detail %v", body, p.NeedsDetail)
		}
	}
}

func TestEmbeddedFullRecord(t *testing.T) {
	for _, records := range []string{
		`[{"id":"42","Job_Description":"Build backend APIs in Go."}]`,
		`[{"id":"43","Job_Description":"Build backend APIs in Go."}]`,
		`[{"id":"42","Job_Description":"Build backend APIs..."}]`,
		`[{"id":"42","Job_Description":"Build backend APIs in Go."},{"id":"42"}]`,
	} {
		body := append(page(`[{"id":"42","Posting_Title":"Backend Engineer","Job_Description":"Build backend APIs..."}]`), detailPage(t, records)...)
		r, err := Parse(body, "https://acme.zohorecruit.in", DefaultPortal)
		if err != nil || len(r.Postings) != 1 {
			t.Fatal(err)
		}
		p := r.Postings[0]
		full := strings.HasPrefix(records, `[{"id":"42","Job_Description":"Build backend APIs in Go."}]`)
		if p.NeedsDetail == full || (p.DescriptionPlain == "Build backend APIs in Go.") != full {
			t.Errorf("%s -> %s", records, p.DescriptionPlain)
		}
	}
}

func TestEmbeddedDateWithCompleteListText(t *testing.T) {
	for _, tc := range []struct{ records, day string }{
		{`[{"id":"42","Date_Opened":"2024-05-16"}]`, "2024-05-16"},
		{`[{"id":"43","Date_Opened":"2024-05-16"}]`, ""},
		{`[{"id":"42","Date_Opened":"2024-05-16"},{"id":"42"}]`, ""},
	} {
		body := append(page(`[{"id":"42","Posting_Title":"Backend Engineer","Job_Description":"Build backend APIs in Go."}]`), detailPage(t, tc.records)...)
		r, err := Parse(body, "https://acme.zohorecruit.in", DefaultPortal)
		if err != nil || len(r.Postings) != 1 {
			t.Fatal(err)
		}
		p := r.Postings[0]
		got := ""
		if f := p.ResolveDate(time.Time{}); f != nil {
			got = f.Date
		}
		if got != tc.day || p.NeedsDetail || p.DescriptionPlain != "Build backend APIs in Go." {
			t.Errorf("%s got %s", tc.records, got)
		}
	}
}

func TestListPostingBeforeEmbeddedOpening(t *testing.T) {
	body := append(page(`[{"id":"42","Posting_Title":"Platform Engineer","Date_Opened":"2024-05-16","Job_Description":"<p>Posted: 2024-04-01</p><p>Run our cloud infrastructure.</p>"}]`), detailPage(t, `[{"id":"42","Date_Opened":"2024-03-01"}]`)...)
	r, err := Parse(body, "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil {
		t.Fatal(err)
	}
	postingtest.Days(t, r.Postings, "label+reposted", "2024-04-01")
}

func TestRepeatedListDayBeforeEmbeddedOpening(t *testing.T) {
	body := append(page(`[{"id":"42","Posting_Title":"Database Engineer","Job_Description":"Maintain our database cluster."},{"id":"42","Posting_Title":"Database Engineer","Date_Opened":"2024-05-16"}]`), detailPage(t, `[{"id":"42","Date_Opened":"2024-03-01"}]`)...)
	r, err := Parse(body, "https://acme.zohorecruit.in", DefaultPortal)
	if err != nil {
		t.Fatal(err)
	}
	postingtest.Days(t, r.Postings, "Date_Opened", "2024-05-16")
}

func TestColruytPublicRoutes(t *testing.T) {
	b := platform.Board{Token: "careers.in.colruytgroup.com", Site: "Careers"}
	const list = "/jobs/Careers"
	const path = list + "/123/AS400---RPGLE-Developer?source=CareerSite"
	for _, bad := range []platform.Board{{Token: b.Token + ".example"}, {Token: b.Token, Site: "Other"}, {Token: b.Token + list}} {
		if bad.Valid(platform.ZohoRecruit) {
			t.Errorf("accepted %+v", bad)
		}
	}
	body := detailPage(t, `[{"id":"123","Posting_Title":"AS400 - RPGLE Developer","Job_Description":"Build systems"}]`)
	for _, deny := range []string{"", list, path, "redirect"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.RequestURI {
			case "/robots.txt":
				_, _ = fmt.Fprint(w, "User-agent: *\nDisallow: "+deny+"\n")
			case list:
				if deny == list {
					t.Error("denied list reached")
				}
				_, _ = w.Write(page(`[{"id":"123","Posting_Title":"AS400 - RPGLE Developer"}]`))
			case path:
				if deny == path {
					t.Error("denied detail reached")
				}
				if deny == "redirect" {
					http.Redirect(w, r, "/other", http.StatusFound)
					return
				}
				_, _ = w.Write(body)
			default:
				t.Errorf("unexpected request %s", r.RequestURI)
			}
		}))
		t.Cleanup(srv.Close)
		ctx := platform.WithBaseURL(context.Background(), srv.URL)
		c := client()
		out, err := (Source{}).Fetch(ctx, c, b)
		if deny == list {
			if !errors.Is(err, httpclient.ErrRobotsDisallowed) {
				t.Errorf("list denial: %v", err)
			}
			continue
		}
		if err != nil || len(out.Postings) != 1 || out.Postings[0].ApplyURL != "https://"+b.Token+path {
			t.Fatalf("custom portal: %+v %v", out, err)
		}
		p := out.Postings[0]
		bad := p
		bad.ApplyURL = "https://other.example" + path
		if err := (Source{}).Detail(ctx, c, b, &bad); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Fatalf("foreign identity: %v", err)
		}
		err = (Source{}).Detail(ctx, c, b, &p)
		if deny == "" && (err != nil || p.DescriptionPlain != "Build systems") ||
			deny == path && !errors.Is(err, httpclient.ErrRobotsDisallowed) ||
			deny == "redirect" && !errors.Is(err, httpclient.ErrCareerRequest) {
			t.Errorf("case %q: %v", deny, err)
		}
	}
}

func TestColruytRejectsUnusableRoutes(t *testing.T) {
	b := platform.Board{Token: "careers.in.colruytgroup.com"}
	for _, jobs := range []string{
		`[{"id":"../other","Posting_Title":"Engineer"}]`,
		`[{"id":"123","Posting_Title":"---"}]`,
	} {
		srv := serve(t, "/jobs/Careers", http.StatusOK, page(jobs))
		ctx := platform.WithBaseURL(context.Background(), srv.URL)
		if _, err := (Source{}).Fetch(ctx, client(), b); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("accepted unproved route: %v", err)
		}
	}
}
