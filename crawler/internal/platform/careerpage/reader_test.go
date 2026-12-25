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
	bad := map[string][]string{"page": {"", "Loading", "<h2>Backend Engineer</h2>Apply", "<h2>Backend Engineer</h2>Requirements: Go"}, "json": {"[]", "{}", "[{\"title\":\"Data Engineer\"}]", "[{\"title\":\"Data Engineer\",\"createdAt\":\"2026-01-01\"}]"}}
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
		{"page", "<div><span>Join our Training &amp; Internship Program</span><br><a href='/course'>Apply now</a></div><form id='job-filter-form'></form><h3>Embedded Engineer</h3><p>Experience: 3-5 years</p><p>Hyderabad</p>"},
		{"json", `[{"title":"Backend Engineer","price":1,"description":"You will learn Go. Apply"}]`},
		{"json", `{"jobs":[{"title":"Software Engineer","applyUrl":"/apply","description":"Requirements: Go"}]} trailing`},
	} {
		_, err := Read(board(tc.mode), func(string) ([]byte, error) { return []byte(tc.body), nil })
		if !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("accepted %s", tc.body)
		}
	}
	r := parse(t, "json", `{"jobs":[{"title":"Software Engineer","location":"Delhi","description":"Requirements: SQL"},{"title":"Data Engineer","applyUrl":"/apply"}]}`, nil)
	if !r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Software Engineer" || !r.Postings[0].SharedApply || r.Postings[0].ApplyURL != "https://lilac.example/careers" {
		t.Fatal(r)
	}
	body := `<h2>Software Engineer</h2><span class="location">Oslo</span><p>Requirements: SQL</p><button>Apply</button><button>Load more</button>`
	r = parse(t, "page", body, nil)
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
	for _, link := range []string{`<a href="https://other.example/jobs/1">Go Developer</a>`, `<a href="/blog/jobs/1">Go Developer</a>`} {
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
	// Address-only link finds the page, rejects if the title is not on the page, and shows the page's title when proved.
	_, err := Read(board("links"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(`<a href="/jobs/go-developer">Details</a>`), nil
		}
		return []byte(proof), nil
	})
	if !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatal(err)
	}
	r := parse(t, "links", `<a href="/jobs/go-developer"></a>`, map[string]string{
		"https://jobs.lilac.example/jobs/go-developer": `<h1>Senior Go Developer</h1>` + proof,
	})
	if len(r.Postings) != 1 || r.Postings[0].Title != "Senior Go Developer" {
		t.Fatal(r)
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

func TestLinksTitleMatchingAndMarkupFallback(t *testing.T) {
	const origin = "https://jobs.lilac.example"
	body := `<body class="has-menu-search page-template-elementor_header_footer">
		<a href="/jobs/1">Data Engineer Location Pune 3-5 years</a>
		<a href="/jobs/2">Sr System Engineer Team Leader</a>
		<a href="/jobs/3">Human Resource Executive</a>
		<a href="/jobs/4">QA Engineer</a>
	</body>`
	details := map[string]string{
		origin + "/jobs/1": `<script type="application/ld+json">{"@type":"JobPosting","title":"Data Engineer","description":"Requirements: SQL","validThrough":"0000000000"}</script><h1>Data Engineer</h1><p>Location: Pune</p><p>Requirements: SQL</p><form><input type="file" name="cv"></form>`,
		origin + "/jobs/2": `<script type="application/ld+json">[{"@type":"JobPosting","title":"Other"},{"@type":"JobPosting","title":"Senior System Engineer - Team Leader"}]</script><h1>Senior System Engineer - Team Leader</h1><p>Requirements: Linux</p><a href="mailto:hr@lilac.example">Email</a>`,
		origin + "/jobs/3": `<h1>Human Resource Executive</h1><p>5+ years of experience</p><p>Location: Kochi</p><input type="file" name="resume">`,
		origin + "/jobs/4": `<script type="application/ld+json">{"@type":"JobPosting","title":"QA Engineer","datePosted":"2026-01-01"}</script><h1>QA Engineer</h1><p>Requirements: Testing</p><button>Apply now</button>`,
	}
	r := parse(t, "links", body, details)
	if r.Truncated || len(r.Postings) != 4 {
		t.Fatalf("got %d postings (truncated=%v): %+v", len(r.Postings), r.Truncated, r.Postings)
	}
	if r.Postings[0].Title != "Data Engineer" || r.Postings[1].Title != "Senior System Engineer - Team Leader" || r.Postings[2].Title != "Human Resource Executive" || r.Postings[3].Title != "QA Engineer" {
		t.Fatalf("titles: %+v", r.Postings)
	}
}

func TestPageSectionsPageWideApplyAndEvidence(t *testing.T) {
	body := `<body class="fixed-footer">
		<div class="testi-box"><h3>Lead Software Engineer</h3><p>Working here is an enriching experience.</p></div>
		<h3>Backend Engineer</h3><p>Experience: 3-5 years</p>
		<h3>Frontend Developer</h3><p>Full-time</p>
		<h3>Data Analyst</h3><p>Pune</p>
		<form class="apply-form"><input type="file" name="resume"><button>Send application</button></form>
	</body>`
	r := parse(t, "page", body, nil)
	if r.Truncated || len(r.Postings) != 3 {
		t.Fatalf("got %d postings (truncated=%v): %+v", len(r.Postings), r.Truncated, r.Postings)
	}
	if r.Postings[2].Locations[0].Text != "Pune" {
		t.Fatalf("expected Pune, got %+v", r.Postings[2].Locations)
	}
}

func TestJSONTwoFieldsWithoutDuties(t *testing.T) {
	const body = `{"data":[
		{"title":"Backend Engineer","location":"Bengaluru","created_at":"2026-12-18T11:52:28.917500"},
		{"title":"Product Designer","department":"Design","employmentType":"Full-time","openings":2,"description":"Shape UI systems"},
		{"title":"Data Engineer","createdAt":"2026-01-01"}
	]}`
	r := parse(t, "json", body, nil)
	if !r.Truncated || len(r.Postings) != 2 {
		t.Fatalf("got %d postings (truncated=%v): %+v", len(r.Postings), r.Truncated, r.Postings)
	}
	if r.Postings[0].ApplyURL != "https://lilac.example/careers" || !r.Postings[0].SharedApply || r.Postings[0].PostedAt == nil {
		t.Fatalf("posting 0: %+v", r.Postings[0])
	}
}

func TestLocationCleaning(t *testing.T) {
	body := `
		<h3>Backend Engineer</h3><p>Location: ×</p><p>Requirements: Go</p><button>Apply</button>
		<h3>Frontend Engineer</h3><p>Location: Across India</p><p>Requirements: React</p><button>Apply</button>
		<h3>Data Engineer</h3><p>Location: Bengaluru ×</p><p>Requirements: SQL</p><button>Apply</button>
	`
	r := parse(t, "page", body, nil)
	if len(r.Postings) != 3 {
		t.Fatal(r)
	}
	if len(r.Postings[0].Locations) != 0 || len(r.Postings[1].Locations) != 0 {
		t.Fatalf("expected noisy locations rejected: %+v %+v", r.Postings[0].Locations, r.Postings[1].Locations)
	}
	if len(r.Postings[2].Locations) != 1 || r.Postings[2].Locations[0].Text != "Bengaluru" {
		t.Fatalf("expected Bengaluru, got %+v", r.Postings[2].Locations)
	}
	jr := parse(t, "json", `{"jobs":[{"title":"ML Engineer","location":"Infopark, Kochi • 3-6 Years","openings":1}]}`, nil)
	if len(jr.Postings) != 1 || len(jr.Postings[0].Locations) != 1 || jr.Postings[0].Locations[0].Text != "Infopark, Kochi" {
		t.Fatalf("json cleaned location: %+v", jr.Postings)
	}
}

func TestJSONExtendedPatterns(t *testing.T) {
	longDesc := strings.Repeat("Build scalable backend services with Go and Postgres. ", 4) + "Experience with distributed systems and cloud skills required."
	if len(longDesc) < 200 {
		t.Fatalf("expected >=200 chars, got %d", len(longDesc))
	}
	nested := fmt.Sprintf(`{"pageData":{"sections":[{"content":{"job_openings":[
		{"title":"REQ-901","positionName":"Backend &#8211; Engineer","description":%q},
		{"title":"Notice","jobTitle":"Platform Engineer","location":{"city":"Pune","country":{"name":"India"}},"post date":"Dec 2025","applyUrl":"mailto:hr@lilac.example"},
		{"title":"DevOps Engineer","department":[{"name":"Cloud"},{"name":"Infra"}],"category":{"name":"Products"},"locations":[{"name":"Bengaluru"},{"name":"Mumbai"}],"updatedAt":"2026-01-15T10:00:00","applyUrl":"applyForm"},
		{"title":"QA Engineer","department":{"name":"Engineering"},"updated":"Dec 2025","applyUrl":"http://other.example/jobs/qa"}
	]}}]}}`, longDesc)
	r := parse(t, "json", nested, nil)
	if r.Truncated || len(r.Postings) != 4 {
		t.Fatalf("got %d postings (truncated=%v): %+v", len(r.Postings), r.Truncated, r.Postings)
	}
	if r.Postings[0].Title != "Backend – Engineer" {
		t.Fatalf("expected decoded entity title, got %q", r.Postings[0].Title)
	}
	if r.Postings[1].Title != "Platform Engineer" || r.Postings[1].ApplyURL != "https://lilac.example/careers" || !r.Postings[1].SharedApply || r.Postings[1].PostedAt == nil || r.Postings[1].Locations[0].Text != "Pune" || r.Postings[1].Locations[0].Country != "India" {
		t.Fatalf("posting 1: %+v", r.Postings[1])
	}
	if r.Postings[2].Department != "Cloud, Infra" || len(r.Postings[2].Locations) != 2 || r.Postings[2].ApplyURL != "https://lilac.example/careers" || !r.Postings[2].SharedApply {
		t.Fatalf("posting 2: %+v", r.Postings[2])
	}
	if r.Postings[3].ApplyURL != "https://lilac.example/careers" || !r.Postings[3].SharedApply || r.Postings[3].PostedAt == nil {
		t.Fatalf("posting 3: %+v", r.Postings[3])
	}

	// Menus, staff, products, courses, emoji, and 200+ char fluff without duties/skills/experience remain rejected.
	fluff := strings.Repeat("We collaborate together across teams to deliver value every day. ", 4)
	for _, body := range []string{
		fmt.Sprintf(`{"menu":[{"title":"Software Engineer","description":%q}]}`, longDesc),
		fmt.Sprintf(`{"staff":[{"title":"Backend Engineer","description":%q}]}`, longDesc),
		fmt.Sprintf(`{"products":[{"title":"Developer Portal","description":%q}]}`, longDesc),
		fmt.Sprintf(`{"courses":[{"title":"Python Developer","description":%q}]}`, longDesc),
		fmt.Sprintf(`{"emoji":[{"title":"Software Engineer","description":%q}]}`, longDesc),
		fmt.Sprintf(`{"jobs":[{"title":"Software Engineer","description":%q}]}`, fluff),
	} {
		if _, err := Read(board("json"), func(string) ([]byte, error) { return []byte(body), nil }); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("expected rejection for %s", body)
		}
	}
}

func TestPageTitlesPrefixesEntitiesAndServices(t *testing.T) {
	body := `
		<h3>16265 - Team lead/Junior Project Manager</h3><p>Experience: 2-4 years</p>
		<h3>↡ Python Developer</h3><p>Location: Bengaluru</p>
		<h3>Developers</h3><p>Full-time</p>
		<h3>Tester (QA)</h3><p>Location: Pune</p>
		<h3>Associate Engineer ( ASET )</h3><p>Full-time</p>
		<h3>Senior Engineer &amp;#8211; Backend</h3><p>Location: Hyderabad</p>
		<h3>Software Engineering Internship</h3><p>Location: Noida</p>
		<h3>website designers in Hyderabad</h3><p>Experience: 2+ years</p>
		<h3>web designers in Vizag</h3><p>Location: Vizag</p>
		<h3>Internship</h3><p>Location: Delhi</p>
		<form class="apply-form"><button>Apply</button></form>
	`
	r := parse(t, "page", body, nil)
	var got []string
	for _, p := range r.Postings {
		got = append(got, p.Title)
	}
	want := []string{
		"Team lead/Junior Project Manager",
		"Python Developer",
		"Developers",
		"Tester (QA)",
		"Associate Engineer ( ASET )",
		"Senior Engineer – Backend",
		"Software Engineering Internship",
	}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("title[%d]: got %q, want %q", i, got[i], want[i])
		}
	}

	// JSON-LD detail title entity decoding.
	const origin = "https://jobs.lilac.example"
	lr := parse(t, "links", `<a href="/job/1">Senior Engineer – Backend</a>`, map[string]string{
		origin + "/job/1": `<script type="application/ld+json">{"@type":"JobPosting","title":"Senior Engineer &#8211; Backend","description":"Requirements: Go","url":"/job/1"}</script><button>Apply</button>`,
	})
	if len(lr.Postings) != 1 || lr.Postings[0].Title != "Senior Engineer – Backend" {
		t.Fatalf("links JSON-LD decoded title: %+v", lr.Postings)
	}
}
