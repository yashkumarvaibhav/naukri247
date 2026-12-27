package careerpage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func actionCard(title, link, label string) string {
	return fmt.Sprintf(`<article><div><h3>%s</h3><p>Location: Pune</p><p>Full time</p><p>Maintain the bronze queue.</p></div><div><a href="%s">%s</a></div></article>`, title, link, label)
}

func TestPageActionDetails(t *testing.T) {
	const origin = "https://jobs.lilac.example"
	for _, label := range []string{"Apply", "Apply now", "View &amp; Apply", "View and apply", "Apply →"} {
		for _, path := range []string{"/careers/data-engineer", "/job-detail/34", "/careers/HCM-AI-2026-12-2532/", "/vacancy?id=243"} {
			inline := parse(t, "page", actionCard("Data Engineer", "#", label), nil).Postings[0]
			body := strings.Replace(actionCard("Data Engineer", path, label), "<article>", `<article><a href="`+path+`"><img src="/logo.png"></a>`, 1)
			r := parse(t, "page", body, map[string]string{origin + path: fullRole("Data Engineer")})
			if r.Truncated || len(r.Postings) != 1 {
				t.Fatal(label, path, r)
			}
			p := r.Postings[0]
			if p.SharedApply || p.ApplyURL != origin+path || p.SourceJobID != inline.SourceJobID || p.PostedAt == nil || p.ListSignature == "" || !strings.Contains(p.DescriptionPlain, "payment systems") || !strings.Contains(p.Experience, "4-6") || len(p.Locations) != 1 || p.Locations[0].Text != "Mumbai" {
				t.Fatalf("%s %s %+v", label, path, p)
			}
		}
	}
}

func TestWholeLinkedCard(t *testing.T) {
	const body = `<a href="/jobs/test-lead/"><h3>Test Lead</h3><span>6 - 10 Years</span><span>Full time</span></a>`
	const target = "https://jobs.lilac.example/jobs/test-lead/"
	r := parse(t, "page", body, map[string]string{target: fullRole("Test Lead")})
	if r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Test Lead" || r.Postings[0].ApplyURL != target || r.Postings[0].SharedApply || !strings.Contains(r.Postings[0].DescriptionPlain, "payment systems") {
		t.Fatal(r)
	}
	r = parse(t, "page", body, map[string]string{target: "<h1>Test Lead</h1><form>Apply</form>"})
	if r.Truncated || len(r.Postings) != 1 || r.Postings[0].ApplyURL != base || !strings.Contains(r.Postings[0].DescriptionPlain, "6 - 10 Years") {
		t.Fatal(r)
	}
}

func TestAvoidApplicationDestinations(t *testing.T) {
	var list strings.Builder
	paths := []string{"/apply", "/apply.html?role=PHP%20Developer", "/careers/application-form", "/login?role=34", "mailto:jobs@lilac.example", "https://third.example/jobs/12", "/handoff", "/handoff", "#apply", "javascript:void(0)"}
	for i, path := range paths {
		list.WriteString(actionCard(fmt.Sprintf("Software Engineer %d", i), path, "Apply now"))
	}
	r, err := (Source{}).read(board("page"), func(url string) ([]byte, error) {
		if url != base {
			t.Fatalf("unnecessary request %s", url)
		}
		return []byte(list.String()), nil
	})
	if err != nil || r.Truncated || len(r.Postings) != len(paths) {
		t.Fatal(err, r)
	}
	for _, p := range r.Postings {
		if !p.SharedApply || p.ApplyURL != base || !strings.Contains(p.DescriptionPlain, "bronze queue") {
			t.Fatal(p)
		}
	}
}

func TestOptionalDetailProofAndCache(t *testing.T) {
	const target = "https://jobs.lilac.example/careers/data-engineer"
	for _, tc := range []struct {
		detail string
		err    error
		proved bool
		calls  int
	}{
		{fullRole("Data Engineer"), nil, true, 1},
		{"<form><input type=file>Apply now</form>", nil, false, 1},
		{"<h1>Data Engineer</h1><h2>Job Description</h2><form><label>Requirements</label><input type=file></form>", nil, false, 1},
		{"<h1>Data Engineer</h1><p>Responsibilities: Operate the river pipeline.</p>", nil, true, 1},
		{"<h1>Data Engineer</h1><button>Apply</button>", nil, false, 1},
		{fullRole("Data Engineer II"), nil, false, 1},
		{"", errors.New("temporary failure"), false, 2},
	} {
		calls := 0
		var saved platform.Posting
		src := Source{Known: func(p *platform.Posting) bool {
			if p.ListSignature == "" || p.ListSignature != saved.ListSignature {
				return false
			}
			p.ApplyURL, p.SharedApply = saved.ApplyURL, saved.SharedApply
			return true
		}}
		for pass := 0; pass < 2; pass++ {
			r, err := src.read(board("page"), func(url string) ([]byte, error) {
				if url == base {
					return []byte(actionCard("Data Engineer", "/careers/data-engineer", "Apply")), nil
				}
				if url != target {
					t.Fatal(url)
				}
				calls++
				return []byte(tc.detail), tc.err
			})
			if err != nil || r.Truncated || len(r.Postings) != 1 {
				t.Fatalf("pass=%d %+v %v", pass, r, err)
			}
			p := r.Postings[0]
			if tc.proved {
				if p.ApplyURL != target || p.SharedApply || pass == 1 && !p.NeedsDetail {
					t.Fatal(p)
				}
			} else if p.ApplyURL != base || !p.SharedApply || !strings.Contains(p.DescriptionPlain, "bronze queue") || p.PostedAt != nil {
				t.Fatal(p)
			}
			saved = p
		}
		if calls != tc.calls {
			t.Errorf("detail %q calls=%d want %d", tc.detail, calls, tc.calls)
		}
	}
}
func TestProtectionStopsDetailsOnly(t *testing.T) {
	for _, blocked := range []error{httpclient.ErrForbidden, httpclient.ErrRobotsDisallowed, &httpclient.StatusError{Status: 429}} {
		calls := 0
		list := actionCard("Data Engineer", "/jobs/1", "Apply") + vacancy("Cloud Analyst", 2)
		for i := range 25 {
			list += fmt.Sprintf(`<a href="/jobs/%d"><div><h3>Network Engineer %d</h3><div><span>12+ Years</span><span>Full time</span><span>Kochi</span></div></div><div><img></div></a>`, i+3, i)
		}
		r, err := (Source{}).read(board("page"), func(url string) ([]byte, error) {
			if url == base {
				return []byte(list), nil
			}
			calls++
			return nil, blocked
		})
		if err != nil || calls != 1 || r.Truncated || len(r.Postings) != 27 {
			t.Fatalf("%v err=%v calls=%d partial=%v rows=%d", blocked, err, calls, r.Truncated, len(r.Postings))
		}
		for i, p := range r.Postings {
			if i < 2 && (!p.SharedApply || p.ApplyURL != base) || i >= 2 && (p.SharedApply || !strings.HasSuffix(p.ApplyURL, fmt.Sprintf("/jobs/%d", i+1)) || !strings.Contains(p.DescriptionPlain, "Kochi")) {
				t.Error(p)
			}
		}
	}
}
func TestWordPressPublication(t *testing.T) {
	const endpoint = "https://jobs.lilac.example/wp-json/wp/v2/openings?per_page=50"
	const published = `[{"id":83,"title":{"rendered":"Backend Engineer"},"content":{"rendered":"Requirements: Go. Apply now"},"location":"Pune","type":"openings","status":"publish","link":"https://jobs.lilac.example/openings/83","date":"2026-08-20T01:01:00","date_gmt":"2026-08-19T19:31:00","modified":"2026-11-08T00:00:00"}]`
	for _, tc := range []struct{ token, body, want string }{
		{endpoint, published, "2026-08-19T19:31:00Z"},
		{endpoint, strings.Replace(published, "2026-08-19T19:31:00", "0000-00-00T00:00:00", 1), "2026-08-20T00:00:00Z"},
		{base, published, ""},
		{endpoint, strings.Replace(published, "publish", "draft", 1), ""},
		{endpoint, strings.Replace(published, "modified", "edited", 1), ""},
		{endpoint, strings.Replace(published, `"link"`, `"other"`, 1), ""},
	} {
		b := board("json")
		b.Token = tc.token
		r, err := Read(b, func(string) ([]byte, error) { return []byte(tc.body), nil })
		if err != nil || len(r.Postings) != 1 {
			t.Fatal(err, r)
		}
		got := ""
		if p := r.Postings[0]; p.PostedAt != nil {
			got = p.PostedAt.UTC().Format(time.RFC3339)
		}
		if got != tc.want {
			t.Errorf("%s got %s want %s", tc.body, got, tc.want)
		}
	}
}
func TestDeepPublicationPair(t *testing.T) {
	const label = `<div><div><div><h2>Posted date:</h2></div></div></div>`
	const value = `<div><div><ul><li><span><time>July 21, 2026</time></span></li></ul></div></div>`
	for _, between := range []string{"", "<div>Closing date</div>"} {
		r := parse(t, "page", "<h2>QA Engineer</h2>"+label+between+value+"<p>"+proof+"</p>", nil)
		got := r.Postings[0].PostedAt
		if between == "" && (got == nil || got.Format(time.DateOnly) != "2026-07-21") || between != "" && got != nil {
			t.Error(between, got)
		}
	}
}

func TestOptionalProgressAndMixedPage(t *testing.T) {
	var list strings.Builder
	for i := 0; i < 42; i++ {
		list.WriteString(actionCard(fmt.Sprintf("Software Engineer %d", i), fmt.Sprintf("/job-detail/%d", i), "Apply"))
	}
	list.WriteString(`<article><h2>QA Engineer</h2><p>Requirements: Run integration tests.</p><a href="/apply">Apply now</a></article>`)
	known := map[string]platform.Posting{}
	s := Source{Known: func(p *platform.Posting) bool {
		old, ok := known[p.SourceJobID]
		if !ok || old.ListSignature == "" || old.ListSignature != p.ListSignature {
			return false
		}
		p.ApplyURL, p.SharedApply = old.ApplyURL, old.SharedApply
		return true
	}}
	for pass, want := range []int{40, 2, 0} {
		calls := 0
		r, err := s.read(board("page"), func(url string) ([]byte, error) {
			if url == base {
				return []byte(list.String()), nil
			}
			calls++
			_, id, _ := strings.Cut(url, "/job-detail/")
			if id == "3" {
				return []byte("<form><input type=file></form>"), nil
			}
			return []byte(fullRole("Software Engineer " + id)), nil
		})
		if err != nil || len(r.Postings) != 43 || r.Truncated || calls != want {
			t.Fatalf("pass=%d err=%v rows=%d partial=%v calls=%d", pass, err, len(r.Postings), r.Truncated, calls)
		}
		for i, p := range r.Postings {
			if i == 42 && !strings.Contains(p.DescriptionPlain, "integration tests") {
				t.Fatal(p)
			}
			if (i == 3 || i == 42 || pass == 0 && i >= 40) != p.SharedApply {
				t.Fatalf("%d %+v", i, p)
			}
			known[p.SourceJobID] = p
		}
	}
}
func TestSameLabelDifferentActionURLs(t *testing.T) {
	list := actionCard("Data Engineer", "/job-detail/1", "Apply") + actionCard("Data Engineer", "/job-detail/2", "Apply")
	r := parse(t, "page", list, map[string]string{
		"https://jobs.lilac.example/job-detail/1": fullRole("Data Engineer"),
		"https://jobs.lilac.example/job-detail/2": fullRole("Data Engineer"),
	})
	if len(r.Postings) != 2 || r.Truncated || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID {
		t.Fatal(r)
	}
}

func TestOfflineCardRequestErrors(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		list := actionCard("Data Engineer", "/jobs/1", "Apply") +
			actionCard("Backend Engineer", "/jobs/2", "Apply") +
			actionCard("Software Engineer", "/jobs/3", "Apply")
		lists, details := 0, 0
		r, err := Read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				lists++
				return []byte(list), nil
			}
			details++
			if details == 2 {
				return nil, fmt.Errorf("second job: %w", cause)
			}
			return []byte("<h1>Data Engineer</h1>"), nil
		})
		if err != nil || lists != 1 || details != 3 || r.Truncated || len(r.Postings) != 3 {
			t.Fatalf("request error %v, read error %v lists=%d details=%d jobs=%d", cause, err, lists, details, len(r.Postings))
		}
	}
}

func TestCardTimeoutBudgetAcrossLists(t *testing.T) {
	budget := new(DetailBudget)
	for i, want := range []int{1, 1, 0, 2} {
		src := Source{Budget: budget}
		if i == 3 {
			// A fresh crawl can retry both unchanged cards.
			src.Budget = new(DetailBudget)
		}
		calls := 0
		list := actionCard("Data Engineer", "/jobs/1", "Apply")
		if i > 0 {
			list += actionCard("Backend Engineer", "/jobs/2", "Apply")
		}
		r, err := src.read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(list), nil
			}
			calls++
			if i < 3 {
				return nil, fmt.Errorf("host pacing wait: %w", context.DeadlineExceeded)
			}
			return []byte("<p>unproved</p>"), nil
		})
		if err != nil || calls != want || r.Truncated || (i == 1) != errors.Is(r.DetailStop, context.DeadlineExceeded) {
			t.Fatalf("pass %d: calls=%d stop=%v err=%v", i, calls, r.DetailStop, err)
		}
		if i < 3 && r.Postings[0].ListSignature != "" {
			t.Fatal("cached a timed out or deferred detail")
		}
	}
}
