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

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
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
	if _, err := detailRecord([]byte(`<script>var jobs = JSON.parse('[{"id":"42"');</script>`), "42"); err == nil {
		t.Fatal("accepted a broken payload")
	}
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
