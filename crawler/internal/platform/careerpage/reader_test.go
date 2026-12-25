package careerpage

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const base = "https://jobs.lilac.example/work?lang=en"
const proof = "Requirements: Go and SQL. Apply now"

func board(mode string) platform.Board {
	b := platform.Board{Token: base, Site: mode}
	if mode == "json" {
		b.Tenant = "https://lilac.example/careers"
	}
	return b
}

func parse(t *testing.T, mode, body string, details map[string]string) platform.Result {
	t.Helper()
	r, e := Read(board(mode), func(u string) ([]byte, error) {
		if u == base {
			return []byte(body), nil
		}
		if v, ok := details[u]; ok {
			return []byte(v), nil
		}
		return nil, fmt.Errorf("unexpected request %s", u)
	})
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func TestSeeds(t *testing.T) {
	for _, m := range []string{"links", "page", "json"} {
		b := board(m)
		if !b.Valid(platform.CareerPage) {
			t.Fatal(m)
		}
		b.Tenant = "http://bad.example"
		if b.Valid(platform.CareerPage) {
			t.Fatal(b)
		}
	}
	for _, h := range strings.Fields("linkedin.com indeed.com naukri.com ycombinator.com workatastartup.com glassdoor.co.in wellfound.com foundit.in freshersworld.com internshala.com shine.com timesjobs.com apna.co hirist.tech instahyre.com cutshort.io localhost 127.0.0.1") {
		b := board("links")
		b.Token = "https://" + h + "/"
		if b.Valid(platform.CareerPage) {
			t.Fatal(h)
		}
	}
}

func TestSections(t *testing.T) {
	body := "<nav><b>Java Developer</b>" + proof + "</nav><h3>Backend Engineer</h3><p>Location: London, UK</p>" + proof + "<summary>Data Scientist</summary>You will train models. Send your CV<footer>Location: Pune</footer>"
	r := parse(t, "page", body, nil)
	if r.Truncated || len(r.Postings) != 2 || r.Postings[0].Locations[0].Text != "London, UK" || len(r.Postings[1].Locations) != 0 || strings.Contains(r.Postings[0].DescriptionPlain, "models") {
		t.Fatal(r)
	}
	if parse(t, "page", body, nil).Postings[1].SourceJobID != r.Postings[1].SourceJobID {
		t.Fatal("unstable")
	}
	if len(parse(t, "page", "No current openings", nil).Postings) != 0 {
		t.Fatal("empty")
	}
}

func TestReject(t *testing.T) {
	bad := map[string][]string{"page": {"", "Loading", "<h2>Backend Engineer</h2>Apply", "<h2>Backend Engineer</h2>Requirements: Go", "<h2>Backend Engineer</h2>Requirements: Go<h2>Data Engineer</h2>Apply"}, "json": {"[]", "{}", "[{\"title\":\"Data Engineer\"}]"}}
	for _, s := range []string{"Hire React developers", "Java Developer Training", "Developer Course", "Meet our Engineers", "Engineer Stories", "Designer Blog", "Software Engineer Services", "Engineer Certification"} {
		bad["page"] = append(bad["page"], "<h3>"+s+"</h3>"+proof)
	}
	for _, k := range []string{"menu", "employees", "staff", "courses", "products", "emoji", "templates", "testimonials", "blog", "contactForm"} {
		bad["json"] = append(bad["json"], fmt.Sprintf(`{"%s":[{"title":"Software Engineer","description":"%s"}]}`, k, proof))
	}
	for mode, all := range bad {
		for _, s := range all {
			_, e := Read(board(mode), func(string) ([]byte, error) { return []byte(s), nil })
			if !errors.Is(e, platform.ErrInvalidPortal) {
				t.Errorf("%s accepted %s", mode, s)
			}
		}
	}
}

func TestRows(t *testing.T) {
	body := `{"totalCount":3,"data":{"items":[{"id":42,"fields":{"job_title":{"rendered":"Go Developer"},"city":"Pune","experience":"2 years","jobDescription":"You will build APIs","applyUrl":"/apply/42","datePosted":"2026-01-01"}}]}}`
	r := parse(t, "json", body, nil)
	p := r.Postings[0]
	if !r.Truncated || p.SourceJobID != "42" || p.Title != "Go Developer" || p.Locations[0].Text != "Pune" || p.Experience != "2 years" || p.PostedAt == nil || p.ApplyURL != "https://lilac.example/apply/42" {
		t.Fatal(r)
	}
}

func TestLinks(t *testing.T) {
	body := `<a href="/other/a">Project Manager</a><a href="/job/a">Backend Engineer</a><a href="/job/b">Data Scientist</a><a rel="next" href="?page=2">Next</a>`
	const origin = "https://jobs.lilac.example"
	d := map[string]string{origin + "/job/a": "<h1>Backend Engineer</h1>Location: Pune<br>" + proof, origin + "/job/b": `<script type="application/ld+json">{"@type":"JobPosting","title":"Data Scientist","description":"Requirements: Python","url":"/job/b","identifier":"AB"}</script>`, origin + "/work?page=2": `<a href="/job/c">Java Developer</a>`, origin + "/job/c": proof}
	r := parse(t, "links", body, d)
	if r.Truncated || len(r.Postings) != 3 || r.Postings[1].RequisitionID != "AB" || r.Postings[0].Locations[0].Text != "Pune" {
		t.Fatal(r)
	}
	delete(d, origin+"/job/c")
	if !parse(t, "links", body, d).Truncated {
		t.Fatal("missing detail")
	}
}

func TestLimits(t *testing.T) {
	pages, jobs := 0, 0
	r, e := Read(board("links"), func(u string) ([]byte, error) {
		if strings.Contains(u, "/work") {
			pages++
			s := fmt.Sprintf(`<a href="?page=%d">Next</a>`, pages+1)
			for i := range 10 {
				s += fmt.Sprintf(`<a href="/jobs/%d">Software Engineer</a>`, pages*10+i)
			}
			return []byte(s), nil
		}
		jobs++
		return []byte(proof), nil
	})
	if e != nil || pages != 6 || jobs != 40 || !r.Truncated {
		t.Fatal(e, pages, jobs)
	}
}

func TestLocalEvidence(t *testing.T) {
	for _, tc := range []struct{ mode, body string }{
		{"page", "<h1>React Training Course</h1><h2>Frontend Developer</h2>Requirements: HTML. Apply now"},
		{"page", "<article class='team-member'><h2>Backend Engineer</h2>Requirements: Go. Apply</article>"},
		{"page", "<h2>Software Engineer</h2><p>Requirements: Python</p><footer>Apply now</footer>"},
		{"json", `{"jobs":[{"title":"Software Engineer","location":"Delhi","description":"Requirements: SQL"},{"title":"Data Engineer","applyUrl":"/apply"}]}`},
		{"json", `[{"title":"Backend Engineer","price":1,"description":"You will learn Go. Apply"}]`},
		{"json", `{"jobs":[{"title":"Software Engineer","applyUrl":"/apply","description":"Requirements: Go"}]} trailing`},
	} {
		_, err := Read(board(tc.mode), func(string) ([]byte, error) { return []byte(tc.body), nil })
		if !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("accepted %s", tc.body)
		}
	}
	body := `<h2>Software Engineer</h2><span class="location">Oslo</span><p>Requirements: SQL</p><button>Apply</button><button>Load more</button>`
	r := parse(t, "page", body, nil)
	if !r.Truncated || len(r.Postings[0].Locations) != 1 || r.Postings[0].Locations[0].Text != "Oslo" {
		t.Fatal(r)
	}
	body = `{"pagination":{"totalPages":3},"jobs":[{"title":"Backend Engineer","responsibilities":["Write Go"],"apply_url":"/go","country":"Canada"}]}`
	r = parse(t, "json", body, nil)
	if !r.Truncated || r.Postings[0].Locations[0].Country != "Canada" {
		t.Fatal(r)
	}
}

func TestNoSlugOrPortalHandoff(t *testing.T) {
	for _, link := range []string{`<a href="/jobs/go-developer">Details</a>`, `<a href="https://other.example/jobs/1">Go Developer</a>`, `<a href="/blog/jobs/1">Go Developer</a>`} {
		_, err := Read(board("links"), func(u string) ([]byte, error) {
			if u != base {
				t.Fatal(u)
			}
			return []byte(link), nil
		})
		if !errors.Is(err, platform.ErrInvalidPortal) {
			t.Fatal(err)
		}
	}
}

func TestMarkupNeedsApplicationEvidence(t *testing.T) {
	const orphan = `<script type="application/ld+json">{"@type":"JobPosting","title":"Data Engineer","description":"Requirements: Python"}</script>`
	_, err := Read(board("links"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(`<a href="/job/1">Data Engineer</a>`), nil
		}
		return []byte(orphan), nil
	})
	if !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatal("missing application route", err)
	}
}
func TestSharedFormAndPartialRows(t *testing.T) {
	const body = `{"jobs":[{"title":"Software Engineer","location":"Delhi","description":"Requirements: SQL","applyUrl":"/apply"},{"title":"Software Engineer","location":"Pune","description":"Requirements: Go","applyUrl":"/apply"},{"title":"Data Engineer"}]}`
	r := parse(t, "json", body, nil)
	if len(r.Postings) != 2 || !r.Truncated || !r.Postings[0].SharedApply || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID {
		t.Fatal(r)
	}
}
