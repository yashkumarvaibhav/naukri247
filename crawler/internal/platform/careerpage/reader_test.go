package careerpage

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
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

// Exercise expansion rules independently of the live-first selection tests.
func parseExpanded(t *testing.T, body string) platform.Result {
	t.Helper()
	r, err := (Source{expanded: true}).read(board("page"), func(u string) ([]byte, error) {
		if u != base {
			return nil, ErrMissingFile
		}
		return []byte(body), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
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
	if r.Postings[1].Title != "Platform Engineer" || r.Postings[1].ApplyURL != "https://lilac.example/careers" || !r.Postings[1].SharedApply || r.Postings[1].PostedAt != nil || r.Postings[1].Locations[0].Text != "Pune" || r.Postings[1].Locations[0].Country != "India" {
		t.Fatalf("posting 1: %+v", r.Postings[1])
	}
	if r.Postings[2].Department != "Cloud, Infra" || len(r.Postings[2].Locations) != 2 || r.Postings[2].ApplyURL != "https://lilac.example/careers" || !r.Postings[2].SharedApply {
		t.Fatalf("posting 2: %+v", r.Postings[2])
	}
	if r.Postings[3].ApplyURL != "https://lilac.example/careers" || !r.Postings[3].SharedApply || r.Postings[3].PostedAt != nil {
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

func readPortal(t *testing.T, mode, listURL, tenant, body string, details map[string]string) platform.Result {
	t.Helper()
	b := platform.Board{Token: listURL, Tenant: tenant, Site: mode}
	r, err := Read(b, func(u string) ([]byte, error) {
		if u == listURL {
			return []byte(body), nil
		}
		if v, ok := details[u]; ok {
			return []byte(v), nil
		}
		return nil, fmt.Errorf("unexpected request %s", u)
	})
	if err != nil {
		t.Fatalf("%s %s: %v", mode, listURL, err)
	}
	return r
}

func locationTexts(p platform.Posting) []string {
	out := make([]string, 0, len(p.Locations))
	for _, loc := range p.Locations {
		if loc.Text != "" {
			out = append(out, loc.Text)
		}
	}
	return out
}

func TestLiveFixTitlesAndCutMetadata(t *testing.T) {
	pageBody := `
		<h3>Senior Mobile Tester- (5 to 8 years)</h3><p>Requirements: Appium</p>
		<h3>Senior Mobile Tester- (5 to</h3><p>Location: Chennai</p><p>Requirements: Espresso</p>
		<h3>Actimize Developer- (4-6 years)</h3><p>Requirements: Actimize</p>
		<h3>Actimize Developer- (4</h3><p>Location: Chennai</p><p>Requirements: SQL</p>
		<h3>Salesforce Senior Developer – Service Cloud (6-8 years)</h3><p>Requirements: Apex</p>
		<h3>Salesforce Senior Developer – Service Cloud (6</h3><p>Location: Chennai</p><p>Requirements: LWC</p>
		<h3>Senior Physical Design Engineer (5–10 yrs)</h3><p>Requirements: Synopsys</p>
		<h3>Sr. Engineer / Tech Lead (Systems Integration) | Experience: 4</h3><p>Requirements: Linux</p>
		<h3>Apprenticeship Trainee | Experience: Fresher | Bengaluru</h3><p>Requirements: Basics</p>
		<h3>Apprenticeship Trainee | Experience: Fresher | Bengaluru</h3><p>Location: Pune</p><p>Requirements: Java</p>
		<h3>04 Full Stack Developer (SaaS / Compliance Platform) Bangalore (Work from Office) 3</h3><p>Requirements: TypeScript</p>
		<h3>Project Manager– Technology license,Hardware and Access Control Systems Goa - India</h3><p>Requirements: Delivery</p>
		<h3>Frontend Developer (Angular)</h3><p>Requirements: Angular</p>
		<h3>Full Stack Engineer (Python/React)</h3><p>Requirements: Python</p>
		<h3>Tester (QA)</h3><p>Requirements: Selenium</p>
		<h3>Platform Engineer</h3><p>Requirements: Go and 5+ years of building APIs</p>
		<form class="apply-form"><button>Apply</button></form>
	`
	pr := readPortal(t, "page", "https://careers.meridian.example/openings", "", pageBody, nil)
	wantTitles := []string{
		"Senior Mobile Tester",
		"Senior Mobile Tester",
		"Actimize Developer",
		"Actimize Developer",
		"Salesforce Senior Developer – Service Cloud",
		"Salesforce Senior Developer – Service Cloud",
		"Senior Physical Design Engineer",
		"Sr. Engineer / Tech Lead (Systems Integration)",
		"Apprenticeship Trainee",
		"Apprenticeship Trainee",
		"Full Stack Developer (SaaS / Compliance Platform)",
		"Project Manager– Technology license,Hardware and Access Control Systems",
		"Frontend Developer (Angular)",
		"Full Stack Engineer (Python/React)",
		"Tester (QA)",
		"Platform Engineer",
	}
	wantExp := []string{
		"5 to 8 years", "", "4-6 years", "", "6-8 years", "", "5–10 yrs", "4",
		"Fresher", "Fresher", "", "", "", "", "", "",
	}
	wantLocs := [][]string{
		nil, {"Chennai"}, nil, {"Chennai"}, nil, {"Chennai"}, nil, nil,
		{"Bengaluru"}, {"Pune"}, {"Bangalore"}, {"Goa - India"}, nil, nil, nil, nil,
	}
	if len(pr.Postings) != len(wantTitles) {
		t.Fatalf("page postings: got %d, want %d: %+v", len(pr.Postings), len(wantTitles), pr.Postings)
	}
	for i, p := range pr.Postings {
		if p.Title != wantTitles[i] {
			t.Errorf("page[%d] title = %q, want %q", i, p.Title, wantTitles[i])
		}
		if p.Experience != wantExp[i] {
			t.Errorf("page[%d] (%s) experience = %q, want %q", i, p.Title, p.Experience, wantExp[i])
		}
		if gotLocs := locationTexts(p); !slices.Equal(gotLocs, wantLocs[i]) {
			t.Errorf("page[%d] (%s) locs = %v, want %v", i, p.Title, gotLocs, wantLocs[i])
		}
	}

	const linksBase = "https://jobs.copperleaf.example/list"
	const linksOrigin = "https://jobs.copperleaf.example"
	linksBody := `
		<a href="/roles/1">Senior Mobile Tester- (5 to 8 years)</a>
		<a href="/roles/2">Actimize Developer- (4</a>
		<a href="/roles/3">Salesforce Senior Developer – Service Cloud (6</a>
		<a href="/roles/4">Senior Physical Design Engineer (5–10 yrs)</a>
		<a href="/roles/5">Sr. Engineer / Tech Lead (Systems Integration) | Experience: 4</a>
		<a href="/roles/6">Apprenticeship Trainee | Experience: Fresher | Bengaluru</a>
		<a href="/roles/7">04 Full Stack Developer (SaaS / Compliance Platform) Bangalore (Work from Office) 3</a>
		<a href="/roles/8">Project Manager– Technology license,Hardware and Access Control Systems Goa - India</a>
		<a href="/roles/9">Frontend Developer (Angular)</a>
		<a href="/roles/10">Full Stack Engineer (Python/React)</a>
		<a href="/roles/11">Tester (QA)</a>
		<a href="/roles/12">Platform Engineer</a>
	`
	linksDetails := map[string]string{
		linksOrigin + "/roles/1":  `<h1>Senior Mobile Tester- (5 to 8 years)</h1><p>Requirements: Appium</p><button>Apply</button>`,
		linksOrigin + "/roles/2":  `<h1>Actimize Developer- (4</h1><p>Requirements: SQL</p><button>Apply</button>`,
		linksOrigin + "/roles/3":  `<h1>Salesforce Senior Developer – Service Cloud (6</h1><p>Requirements: Apex</p><button>Apply</button>`,
		linksOrigin + "/roles/4":  `<h1>Senior Physical Design Engineer (5–10 yrs)</h1><p>Requirements: RTL</p><button>Apply</button>`,
		linksOrigin + "/roles/5":  `<script type="application/ld+json">{"@type":"JobPosting","title":"Sr. Engineer / Tech Lead (Systems Integration) | Experience: 4","description":"Requirements: Linux","url":"/roles/5"}</script><button>Apply</button>`,
		linksOrigin + "/roles/6":  `<h1>Apprenticeship Trainee | Experience: Fresher | Bengaluru</h1><p>Requirements: Basics</p><button>Apply</button>`,
		linksOrigin + "/roles/7":  `<h1>04 Full Stack Developer (SaaS / Compliance Platform) Bangalore (Work from Office) 3</h1><p>Requirements: TypeScript</p><button>Apply</button>`,
		linksOrigin + "/roles/8":  `<h1>Project Manager– Technology license,Hardware and Access Control Systems Goa - India</h1><p>Requirements: Delivery</p><button>Apply</button>`,
		linksOrigin + "/roles/9":  `<h1>Frontend Developer (Angular)</h1><p>Requirements: Angular</p><button>Apply</button>`,
		linksOrigin + "/roles/10": `<h1>Full Stack Engineer (Python/React)</h1><p>Requirements: Python</p><button>Apply</button>`,
		linksOrigin + "/roles/11": `<h1>Tester (QA)</h1><p>Requirements: Selenium</p><button>Apply</button>`,
		linksOrigin + "/roles/12": `<h1>Platform Engineer</h1><p>Requirements: Go and 5+ years of distributed systems</p><button>Apply</button>`,
	}
	lr := readPortal(t, "links", linksBase, "", linksBody, linksDetails)
	wantLinksTitles := []string{
		"Senior Mobile Tester",
		"Actimize Developer",
		"Salesforce Senior Developer – Service Cloud",
		"Senior Physical Design Engineer",
		"Sr. Engineer / Tech Lead (Systems Integration)",
		"Apprenticeship Trainee",
		"Full Stack Developer (SaaS / Compliance Platform)",
		"Project Manager– Technology license,Hardware and Access Control Systems",
		"Frontend Developer (Angular)",
		"Full Stack Engineer (Python/React)",
		"Tester (QA)",
		"Platform Engineer",
	}
	wantLinksExp := []string{"5 to 8 years", "", "", "5–10 yrs", "4", "Fresher", "", "", "", "", "", ""}
	wantLinksLocs := [][]string{nil, nil, nil, nil, nil, {"Bengaluru"}, {"Bangalore"}, {"Goa - India"}, nil, nil, nil, nil}
	if len(lr.Postings) != len(wantLinksTitles) {
		t.Fatalf("links postings: got %d, want %d: %+v", len(lr.Postings), len(wantLinksTitles), lr.Postings)
	}
	for i, p := range lr.Postings {
		if p.Title != wantLinksTitles[i] {
			t.Errorf("links[%d] title = %q, want %q", i, p.Title, wantLinksTitles[i])
		}
		if p.Experience != wantLinksExp[i] {
			t.Errorf("links[%d] (%s) experience = %q, want %q", i, p.Title, p.Experience, wantLinksExp[i])
		}
		if gotLocs := locationTexts(p); !slices.Equal(gotLocs, wantLinksLocs[i]) {
			t.Errorf("links[%d] (%s) locs = %v, want %v", i, p.Title, gotLocs, wantLinksLocs[i])
		}
	}

	jsonBody := `{"jobs":[
		{"title":"Senior Mobile Tester- (5 to 8 years)","description":"Requirements: Appium","applyUrl":"/apply/1"},
		{"title":"Actimize Developer- (4","description":"Requirements: SQL","applyUrl":"/apply/2"},
		{"title":"Salesforce Senior Developer – Service Cloud (6","description":"Requirements: Apex","applyUrl":"/apply/3"},
		{"id":"pd-1","title":"Senior Physical Design Engineer (5–10 yrs)","description":"Requirements: RTL","applyUrl":"/apply/4"},
		{"id":"pd-2","title":"Senior Physical Design Engineer (5–10 yrs)","experience":"2-4 years","description":"Requirements: RTL","applyUrl":"/apply/5"},
		{"title":"Sr. Engineer / Tech Lead (Systems Integration) | Experience: 4","description":"Requirements: Linux","applyUrl":"/apply/6"},
		{"title":"Apprenticeship Trainee | Experience: Fresher | Bengaluru","description":"Requirements: Basics","applyUrl":"/apply/7"},
		{"title":"04 Full Stack Developer (SaaS / Compliance Platform) Bangalore (Work from Office) 3","description":"Requirements: TypeScript","applyUrl":"/apply/8"},
		{"title":"Project Manager– Technology license,Hardware and Access Control Systems Goa - India","description":"Requirements: Delivery","applyUrl":"/apply/9"},
		{"title":"Frontend Developer (Angular)","description":"Requirements: Angular","applyUrl":"/apply/10"},
		{"title":"Full Stack Engineer (Python/React)","description":"Requirements: Python","applyUrl":"/apply/11"},
		{"title":"Tester (QA)","description":"Requirements: Selenium","applyUrl":"/apply/12"},
		{"title":"Platform Engineer","description":"Requirements: Go and 5+ years of distributed systems","applyUrl":"/apply/13"}
	]}`
	jr := readPortal(t, "json", "https://kestrel.example/api/jobs.json", "https://kestrel.example/careers", jsonBody, nil)
	wantJSONTitles := []string{
		"Senior Mobile Tester",
		"Actimize Developer",
		"Salesforce Senior Developer – Service Cloud",
		"Senior Physical Design Engineer",
		"Senior Physical Design Engineer",
		"Sr. Engineer / Tech Lead (Systems Integration)",
		"Apprenticeship Trainee",
		"Full Stack Developer (SaaS / Compliance Platform)",
		"Project Manager– Technology license,Hardware and Access Control Systems",
		"Frontend Developer (Angular)",
		"Full Stack Engineer (Python/React)",
		"Tester (QA)",
		"Platform Engineer",
	}
	wantJSONExp := []string{"5 to 8 years", "", "", "5–10 yrs", "2-4 years", "4", "Fresher", "", "", "", "", "", ""}
	wantJSONLocs := [][]string{nil, nil, nil, nil, nil, nil, {"Bengaluru"}, {"Bangalore"}, {"Goa - India"}, nil, nil, nil, nil}
	if len(jr.Postings) != len(wantJSONTitles) {
		t.Fatalf("json postings: got %d, want %d: %+v", len(jr.Postings), len(wantJSONTitles), jr.Postings)
	}
	for i, p := range jr.Postings {
		if p.Title != wantJSONTitles[i] {
			t.Errorf("json[%d] title = %q, want %q", i, p.Title, wantJSONTitles[i])
		}
		if p.Experience != wantJSONExp[i] {
			t.Errorf("json[%d] (%s) experience = %q, want %q", i, p.Title, p.Experience, wantJSONExp[i])
		}
		if gotLocs := locationTexts(p); !slices.Equal(gotLocs, wantJSONLocs[i]) {
			t.Errorf("json[%d] (%s) locs = %v, want %v", i, p.Title, gotLocs, wantJSONLocs[i])
		}
	}
}

func TestLiveFixNotJobs(t *testing.T) {
	notJobs := []string{
		"Let's Shape the Future of Technology with Developers Innovators Creators Designers",
		"Category Select Category Business Development Design Development Marketing Network Quality",
		"roles of Business Analyst",
	}
	pageHTML := `
		<div class="filters">
			<label>Category</label>
			<select><option>Select Category</option><option>Business Development</option><option>Design</option><option>Development</option><option>Marketing</option><option>Network</option><option>Quality</option></select>
		</div>
	`
	for _, s := range notJobs {
		pageHTML += `<h3>` + s + `</h3><p>Requirements: Go</p><button>Apply</button>`
	}
	pageHTML += `<h3>Backend Engineer</h3><p>Requirements: Go</p><button>Apply</button>`
	pr := readPortal(t, "page", "https://veridian.example/careers", "", pageHTML, nil)
	if len(pr.Postings) != 1 || pr.Postings[0].Title != "Backend Engineer" {
		t.Fatalf("page accepted non-jobs: %+v", pr.Postings)
	}

	var linksHTML strings.Builder
	details := map[string]string{
		"https://veridian.example/jobs/ok": `<h1>Backend Engineer</h1><p>Requirements: Go</p><button>Apply</button>`,
	}
	for i, s := range notJobs {
		u := fmt.Sprintf("https://veridian.example/jobs/bad%d", i)
		fmt.Fprintf(&linksHTML, `<a href="/jobs/bad%d">%s</a>`, i, s)
		details[u] = `<h1>` + s + `</h1><p>Requirements: Go</p><button>Apply</button>`
	}
	linksHTML.WriteString(`<a href="/jobs/ok">Backend Engineer</a>`)
	lr := readPortal(t, "links", "https://veridian.example/jobs", "", linksHTML.String(), details)
	if len(lr.Postings) != 1 || lr.Postings[0].Title != "Backend Engineer" {
		t.Fatalf("links accepted non-jobs: %+v", lr.Postings)
	}

	jsonBody := fmt.Sprintf(`{"jobs":[
		{"title":%q,"description":"Requirements: Go","applyUrl":"/apply/1"},
		{"title":%q,"description":"Requirements: Go","applyUrl":"/apply/2"},
		{"title":%q,"description":"Requirements: Go","applyUrl":"/apply/3"},
		{"title":"Backend Engineer","description":"Requirements: Go","applyUrl":"/apply/4"}
	]}`, notJobs[0], notJobs[1], notJobs[2])
	jr := readPortal(t, "json", "https://veridian.example/open.json", "https://veridian.example/careers", jsonBody, nil)
	if len(jr.Postings) != 1 || jr.Postings[0].Title != "Backend Engineer" {
		t.Fatalf("json accepted non-jobs: %+v", jr.Postings)
	}
}

func TestLiveFixPlaces(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"Chennai, Tamil Nadu, India (KCPL_004)", []string{"Chennai, Tamil Nadu, India"}},
		{"Singapore Singapore | Kuala Lumpur Malaysia | Colombo Sri Lanka | Manila Philippines", []string{"Singapore Singapore", "Kuala Lumpur Malaysia", "Colombo Sri Lanka", "Manila Philippines"}},
		{"Bengaluru, Pune, Hyderabad, Mumbai, Delhi and Gujarat", []string{"Bengaluru", "Pune", "Hyderabad", "Mumbai", "Delhi", "Gujarat"}},
		{"Govt. Cyberpark, Kozhikode", []string{"Govt. Cyberpark, Kozhikode"}},
		{"Bengalore", []string{"Bengaluru"}},
	}

	var pageHTML strings.Builder
	for i, tc := range cases {
		fmt.Fprintf(&pageHTML, `<h3>Software Engineer</h3><p>Location: %s</p><p>Requirements: Go</p><button>Apply</button>`, tc.raw)
		_ = i
	}
	pageHTML.WriteString(`<h3>Data Engineer</h3><p>Bengaluru, Pune, Hyderabad, Mumbai, Delhi and Gujarat</p><p>Requirements: SQL</p><button>Apply</button>`)
	pageHTML.WriteString(`<h3>Backend Developer</h3><p>Singapore Singapore | Kuala Lumpur Malaysia | Colombo Sri Lanka | Manila Philippines</p><p>Requirements: Go</p><button>Apply</button>`)
	pageHTML.WriteString(`<h3>QA Engineer</h3><p>Govt. Cyberpark, Kozhikode</p><p>Requirements: Testing</p><button>Apply</button>`)
	pageHTML.WriteString(`<h3>DevOps Engineer</h3><p>Bengalore</p><p>Requirements: Docker</p><button>Apply</button>`)

	pr := readPortal(t, "page", "https://meridian.example/places", "", pageHTML.String(), nil)
	wantPage := [][]string{
		cases[0].want, cases[1].want, cases[2].want, cases[3].want, cases[4].want,
		cases[2].want, cases[1].want, cases[3].want, cases[4].want,
	}
	if len(pr.Postings) != len(wantPage) {
		t.Fatalf("page places count = %d, want %d: %+v", len(pr.Postings), len(wantPage), pr.Postings)
	}
	for i, p := range pr.Postings {
		if got := locationTexts(p); !slices.Equal(got, wantPage[i]) {
			t.Errorf("page place[%d] = %v, want %v", i, got, wantPage[i])
		}
	}

	var linksHTML strings.Builder
	details := map[string]string{}
	for i, tc := range cases {
		u := fmt.Sprintf("https://copperleaf.example/place/%d", i)
		fmt.Fprintf(&linksHTML, `<a href="/place/%d"><h3>Software Engineer</h3><span>%s</span></a>`, i, tc.raw)
		details[u] = fmt.Sprintf(`<h1>Software Engineer</h1><p>Location: %s</p><p>Requirements: Go</p><button>Apply</button>`, tc.raw)
	}
	lr := readPortal(t, "links", "https://copperleaf.example/places", "", linksHTML.String(), details)
	if len(lr.Postings) != len(cases) {
		t.Fatalf("links places count = %d, want %d", len(lr.Postings), len(cases))
	}
	for i, p := range lr.Postings {
		if got := locationTexts(p); !slices.Equal(got, cases[i].want) {
			t.Errorf("links place[%d] = %v, want %v", i, got, cases[i].want)
		}
	}

	var jsonItems []string
	for i, tc := range cases {
		jsonItems = append(jsonItems, fmt.Sprintf(`{"title":"Software Engineer","location":%q,"description":"Requirements: Go","applyUrl":"/apply/%d"}`, tc.raw, i))
	}
	jr := readPortal(t, "json", "https://kestrel.example/places.json", "https://kestrel.example/careers", `{"jobs":[`+strings.Join(jsonItems, ",")+`]}`, nil)
	if len(jr.Postings) != len(cases) {
		t.Fatalf("json places count = %d, want %d", len(jr.Postings), len(cases))
	}
	for i, p := range jr.Postings {
		if got := locationTexts(p); !slices.Equal(got, cases[i].want) {
			t.Errorf("json place[%d] = %v, want %v", i, got, cases[i].want)
		}
	}

	kozhikode := filter.Decide([]filter.Loc{{Text: "Govt. Cyberpark, Kozhikode"}}, false)
	if !kozhikode.Keep || !slices.Equal(kozhikode.Cities, []string{"Kozhikode"}) {
		t.Fatalf("kozhikode filter = %+v", kozhikode)
	}
	bengalore := filter.Decide([]filter.Loc{{Text: "Bengalore"}}, false)
	if !bengalore.Keep || !slices.Equal(bengalore.Cities, []string{"Bengaluru"}) {
		t.Fatalf("bengalore filter = %+v", bengalore)
	}
}

func TestLiveFix2Places(t *testing.T) {
	pageBody := `
		<h3>Backend Engineer</h3>
		<ul>
			<li>Team spirit; strong communication skills to collaborate with various stakeholders</li>
			<li>Monitor KPIs and operational dashboards; identify gaps</li>
			<li>Willingness to travel frequently across India.</li>
		</ul>
		<p>Senior Individual Contributor | Functional Consultant</p>
		<p>Remote actions (wipe, retire, sync, restart)</p>
		<p>Built for India</p>
		<p>Requirements: Go</p><button>Apply</button>

		<h3>Implementation Manager</h3>
		<p>Location: Warrenville, IL (hybrid)</p>
		<p>Requirements: Delivery</p><button>Apply</button>

		<h3>Cloud Engineer</h3>
		<h2><span>5 to 8 years</span><span>Hyderabad</span></h2>
		<p>Requirements: AWS</p><button>Apply</button>

		<h3>QA Engineer</h3>
		<p>3+ Years Exp | On-site | Calicut</p>
		<p>Requirements: Testing</p><button>Apply</button>

		<h3>Platform Engineer</h3>
		<p><i class="material-icons">location_on</i><span>Gurugram, Haryana</span></p>
		<p>Requirements: Kubernetes</p><button>Apply</button>

		<h3>Security Analyst</h3>
		<p>Noida | Flexibility to Work from Anywhere till Office Reopens</p>
		<p>Requirements: SIEM</p><button>Apply</button>

		<h3>Support Engineer</h3>
		<p>WITH US</p>
		<p>Work From Home</p>
		<p>Requirements: Linux</p><button>Apply</button>
	`
	pr := readPortal(t, "page", "https://careers.harborline.example/jobs", "", pageBody, nil)
	if len(pr.Postings) != 7 {
		t.Fatalf("got %d postings, want 7: %+v", len(pr.Postings), pr.Postings)
	}
	wantLocs := [][]string{
		nil,
		{"Warrenville, IL (hybrid)"},
		{"Hyderabad"},
		{"Calicut"},
		{"Gurugram, Haryana"},
		{"Noida"},
		{"Work From Home"},
	}
	for i, p := range pr.Postings {
		if got := locationTexts(p); !slices.Equal(got, wantLocs[i]) {
			t.Errorf("posting[%d] (%s) locs = %v, want %v", i, p.Title, got, wantLocs[i])
		}
	}

	jr := parse(t, "json", `{"jobs":[{"title":"Business Manager","location":"Koratty/ Hybrid","description":"Requirements: Sales","applyUrl":"/apply/1"}]}`, nil)
	if len(jr.Postings) != 1 || !slices.Equal(locationTexts(jr.Postings[0]), []string{"Koratty/ Hybrid"}) {
		t.Fatalf("json named location = %+v", jr.Postings)
	}
}

func TestLiveFix2CellBordersAndRowIdentity(t *testing.T) {
	pageBody := `
		<article class="cr-job">
			<h3>
				<button class="cr-job-btn" type="button">
					<span class="cr-job-n">15</span>
					<span class="cr-job-head">
						<span class="cr-job-title">Network Security Specialist</span>
						<span class="cr-job-meta">
							<span>Bangalore (Onsite)</span>
							<span>4 -5 Years</span>
							<span class="cr-job-team">Offensive Security</span>
						</span>
					</span>
				</button>
			</h3>
			<div><p>Requirements: Pentesting</p><a href="mailto:jobs@shieldgrid.example">Apply</a></div>
		</article>
		<article class="cr-job">
			<h3>
				<button class="cr-job-btn" type="button">
					<span class="cr-job-n">11</span>
					<span class="cr-job-head">
						<span class="cr-job-title">Quality Assurance Analyst (Cybersecurity Compliance Reports)</span>
						<span class="cr-job-meta">
							<span>Bangalore</span>
							<span>3–4 years in QA for cybersecurity compliance reports</span>
							<span class="cr-job-team">Compliance &amp; Consulting</span>
						</span>
					</span>
				</button>
			</h3>
			<div><p>Requirements: PCI DSS</p><a href="mailto:jobs@shieldgrid.example">Apply</a></div>
		</article>
		<article class="tq-job">
			<button class="tq-job__head" type="button">
				<span><span class="tq-job__dept">Engineering</span><span class="tq-job__title">DevOps &amp; Cloud Architect</span></span>
				<span class="tq-job__meta"><span>Remote (US/Europe)</span><span>Full-time</span></span>
			</button>
			<div><p>Design and implement CI/CD pipelines.</p><a href="/apply">Apply Now</a></div>
		</article>
		<table>
			<tr><td>01</td><td>Cloud Security Engineer</td><td>Pune</td><td>3-5 Years</td><td>Platform</td><td><a href="#apply">Apply</a></td></tr>
		</table>
	`
	pr := readPortal(t, "page", "https://careers.shieldgrid.example/openings", "", pageBody, nil)
	wantTitles := []string{
		"Network Security Specialist",
		"Quality Assurance Analyst (Cybersecurity Compliance Reports)",
		"DevOps & Cloud Architect",
		"Cloud Security Engineer",
	}
	wantLocs := [][]string{
		{"Bangalore (Onsite)"},
		{"Bangalore"},
		{"Remote (US/Europe)"},
		{"Pune"},
	}
	wantExp := []string{"4 -5 Years", "", "", "3-5 Years"}
	if len(pr.Postings) != len(wantTitles) {
		t.Fatalf("got %d postings, want %d: %+v", len(pr.Postings), len(wantTitles), pr.Postings)
	}
	for i, p := range pr.Postings {
		if p.Title != wantTitles[i] {
			t.Errorf("row[%d] title = %q, want %q", i, p.Title, wantTitles[i])
		}
		if got := locationTexts(p); !slices.Equal(got, wantLocs[i]) {
			t.Errorf("row[%d] (%s) locs = %v, want %v", i, p.Title, got, wantLocs[i])
		}
		if wantExp[i] != "" && p.Experience != wantExp[i] {
			t.Errorf("row[%d] (%s) exp = %q, want %q", i, p.Title, p.Experience, wantExp[i])
		}
	}

	// Point 3: same title and location with different years stay distinct when no number/URL is given.
	sameTitleBody := `
		<h2>Senior Staff Engineer (10–16 yrs)</h2><p>Bangalore</p><p>Requirements: Signoff</p><button>Apply</button>
		<h2>Senior Staff Engineer (10–15 yrs)</h2><p>Bangalore</p><p>Requirements: SRAM layout</p><button>Apply</button>
	`
	sr := readPortal(t, "page", "https://careers.siliconbay.example/openings", "", sameTitleBody, nil)
	if len(sr.Postings) != 2 {
		t.Fatalf("same title different years: got %d postings, want 2: %+v", len(sr.Postings), sr.Postings)
	}
	if sr.Postings[0].Experience != "10–16 yrs" || sr.Postings[1].Experience != "10–15 yrs" {
		t.Fatalf("experiences = %q, %q", sr.Postings[0].Experience, sr.Postings[1].Experience)
	}
	if sr.Postings[0].SourceJobID == sr.Postings[1].SourceJobID {
		t.Fatalf("expected distinct SourceJobID for different years")
	}

	sjr := readPortal(t, "json", "https://careers.siliconbay.example/jobs.json", "https://careers.siliconbay.example/careers", `{"jobs":[
		{"title":"Senior Staff Engineer","location":"Bangalore","experience":"10-16 yrs","description":"Requirements: Signoff"},
		{"title":"Senior Staff Engineer","location":"Bangalore","experience":"10-15 yrs","description":"Requirements: SRAM"}
	]}`, nil)
	if len(sjr.Postings) != 2 {
		t.Fatalf("json same title different years: got %d postings, want 2", len(sjr.Postings))
	}
}

func TestLiveFix2TitlesAndNotJobs(t *testing.T) {
	pageBody := `
		<h3>Test Architect- (7 to 10+ Years)</h3><p>Requirements: Automation</p>
		<h3>Senior Embedded Software Engineer (experience not mentioned)</h3><p>Location: Hyderabad</p><p>Requirements: C</p>
		<h3>Flutter Developer (1</h3><p>Requirements: Dart</p>
		<h3>Junior Software Tester (1</h3><p>Requirements: QA</p>
		<h3>CA Trainee (Tax and Regulatory Compliance</h3><p>Location: Gurgaon</p><p>Requirements: Tax</p>
		<h3>Embedded Firmware Engineer Fatorda, Margao</h3><p>Requirements: Embedded C</p>
		<h3>Frontend/UI Developer(Angular) • ` + "\u200b" + `New York` + "\u200b" + `</h3><p>Requirements: Angular</p>
		<h3>(Sr.) SQA Automation Engineer (Python)- Hsinchu</h3><p>Requirements: Python</p>
		<h3>React.js Developer - Commerce - Bangalore, India, or Remote</h3><p>Requirements: React</p>
		<h3>Dotnet Developer having handson experience in C#,Asp.net and custom module development</h3><p>Requirements: C#</p>
		<p><strong>UI/UX Designer responsibilities include:</strong></p><p>Requirements: Figma</p>
		<p><b>Qualification of Leads</b></p><p>Requirements: CRM</p>
		<p><b>Lead Generation</b></p><p>Requirements: Outreach</p>
		<p>Full stack development experience or understanding</p><p>Requirements: Web</p>
		<p>Reporting to: Technical Lead</p><p>Requirements: Java</p>
		<p>2+ years in lead generation / business development / inside sales (B2B)</p><p>Requirements: Sales</p>
		<p>Bangalore 3–4 years in QA for cybersecurity compliance reports</p><p>Requirements: Audit</p>
		<h4>WordPress Developer</h4><p>Full Time | Part Time | Internship</p><a href="#apply">Apply</a>
		<form class="apply-form"><button>Apply</button></form>
	`
	pr := readPortal(t, "page", "https://careers.quartzworks.example/roles", "", pageBody, nil)
	want := []struct {
		title string
		exp   string
		locs  []string
	}{
		{"Test Architect", "7 to 10+ Years", nil},
		{"Senior Embedded Software Engineer", "", []string{"Hyderabad"}},
		{"Flutter Developer", "", nil},
		{"Junior Software Tester", "", nil},
		{"CA Trainee (Tax and Regulatory Compliance)", "", []string{"Gurgaon"}},
		{"Embedded Firmware Engineer", "", []string{"Fatorda", "Margao"}},
		{"Frontend/UI Developer(Angular)", "", []string{"New York"}},
		{"(Sr.) SQA Automation Engineer (Python)", "", []string{"Hsinchu"}},
		{"React.js Developer - Commerce", "", []string{"Bangalore, India", "Remote"}},
		{"Dotnet Developer", "", nil},
		{"WordPress Developer", "", nil},
	}
	if len(pr.Postings) != len(want) {
		t.Fatalf("got %d postings, want %d: %+v", len(pr.Postings), len(want), pr.Postings)
	}
	for i, w := range want {
		p := pr.Postings[i]
		if p.Title != w.title {
			t.Errorf("posting[%d] title = %q, want %q", i, p.Title, w.title)
		}
		if p.Experience != w.exp {
			t.Errorf("posting[%d] (%s) exp = %q, want %q", i, p.Title, p.Experience, w.exp)
		}
		if got := locationTexts(p); !slices.Equal(got, w.locs) {
			t.Errorf("posting[%d] (%s) locs = %v, want %v", i, p.Title, got, w.locs)
		}
	}
}

func TestJobPostingStringControls(t *testing.T) {
	const prefix = `{"@type":"JobPosting","title":"Software Engineer",`
	const desc = `"description":"Requirements: Go`
	const end = `SQL. Apply now"}`
	for _, tc := range []struct{ name, script, want string }{
		{"tab", prefix + desc + "\t" + end, "\t"},
		{"line feed", prefix + desc + "\n" + end, "\n"},
		{"carriage return", prefix + desc + "\r" + end, "\n"}, // HTML normalizes CR to LF.
		{"escaped newline", prefix + desc + `\n` + end, "\n"},
		{"escaped quote", prefix + desc + `\"` + "\t" + end, "\"\t"},
		{"between fields", prefix + "\x01" + desc + " " + end, ""},
		{"cut off", prefix + desc + "\t" + `SQL. Apply now"`, ""},
		{"invalid escape", prefix + desc + `\q` + end, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`<script type="application/ld+json">` + tc.script + `</script>`)
			p := platform.Posting{Title: "Software Engineer", SourceJobID: "91", ApplyURL: "https://jobs.petal.test/en/job/pune/developer/77/91"}
			ok := (Source{}).proveDetail(&p, body, false)
			if ok != (tc.want != "") || ok && p.DescriptionHTML != "Requirements: Go"+tc.want+"SQL. Apply now" {
				t.Fatalf("accepted=%v description=%q", ok, p.DescriptionHTML)
			}
		})
	}
}

func TestJSONReviewDoesNotTrustDerivedIdentity(t *testing.T) {
	const id = "https://lilac.example/jobs/42"
	const fallback = `{"url":"/jobs/42","title":"Software Engineer","datePosted":"2024-01-02"}`
	const explicit = `{"id":"` + id + `","title":"Software Engineer","url":"/jobs/42","datePosted":"2024-01-02"}`
	for _, tc := range []struct {
		body      string
		duplicate bool
	}{
		{fallback, false}, {explicit + "," + fallback, true}, {fallback + "," + explicit, true},
	} {
		review := JSONReview{Selected: map[string]bool{id: true}}
		result, err := (Source{JSONReview: &review}).read(board("json"), func(string) ([]byte, error) {
			return []byte(`{"hasMore":true,"jobs":[` + tc.body + `]}`), nil
		})
		if err != nil || len(result.Postings) != 1 || !result.Truncated || result.Postings[0].SourceJobID != id || review.Direct(id) || review.Duplicate(id) != tc.duplicate {
			t.Fatalf("derived ID accepted or reader changed: %+v, %v", result, err)
		}
	}
}

func TestJSONLandingProof(t *testing.T) {
	stage := "positive"
	defer func() {
		if t.Failed() {
			fmt.Printf("::error title=%s::Landing reader assertion failed during %s\n", t.Name(), stage)
		}
	}()
	const row = `{"id":"ENG-7341","requisition_id":"R-234","title":"Software Engineer","location":"Pune","description":"Build our platform.","url":"https://lilac.example/careers","publishedAt":"2024-01-02T00:00:00Z"}`
	read := func(raw, id string) (JSONReview, platform.Posting) {
		t.Helper()
		review := JSONReview{Selected: map[string]bool{id: true}, CheckLanding: true}
		result, err := (Source{JSONReview: &review}).read(board("json"), func(url string) ([]byte, error) {
			if url != base {
				t.Fatalf("unexpected detail %s", url)
			}
			return []byte(`{"hasMore":true,"datePosted":"2024-01-02T00:00:00Z","jobs":[` + raw + `]}`), nil
		})
		if err != nil || !result.Truncated || len(result.Postings) != 1 || !result.Postings[0].SharedApply || result.Postings[0].RequisitionID != "" {
			t.Fatal("reader changed", result, err)
		}
		return review, result.Postings[0]
	}
	const id = "ENG-7341"
	landing := board("json").Tenant
	review, p := read(row, id)
	if review.LandingRequisition(p, landing) != "R-234" || !review.LandingInstant(p) {
		t.Fatal("lost direct evidence")
	}
	for _, pair := range [][2]string{
		{"publishedAt", "updatedAt"}, {"publishedAt", "date"},
		{"00:00:00Z", "00:00:00.0000001Z"}, {"00:00:00Z", "00:00:00.0000000001Z"},
		{"2024-01-02T00:00:00Z", "Yesterday"}, {"2024-01-02T00:00:00Z", "02/01/2024"},
		{"publishedAt", `postedAt":"Yesterday","publishedAt`},
		{"publishedAt", `modifiedAt":"2024-01-02T00:00:00Z","publishedAt`},
		{"publishedAt", `createdAt":"2024-01-01T00:00:00Z","publishedAt`},
		{`"2024-01-02T00:00:00Z"`, `{"value":"2024-01-02T00:00:00Z"}`},
		{"Build our platform.", "Posted: 2024-01-03"},
		{`,"publishedAt":"2024-01-02T00:00:00Z"`, ""},
	} {
		stage = "date " + pair[1]
		review, p = read(strings.Replace(row, pair[0], pair[1], 1), id)
		if review.LandingInstant(p) {
			t.Fatal("non-direct or ambiguous evidence", pair)
		}
	}
	for _, pair := range [][2]string{
		{`"url":"https://lilac.example/careers",`, ""}, {"careers", "careers?utm_source=other"},
		{`"requisition_id":"R-234",`, ""}, {"R-234", "ENG-7341"},
		{"publishedAt", `publishedAt":"2024-01-31","publishedAt`},
		{"publishedAt", `published_at":"2024-01-31","publishedAt`},
	} {
		stage = "identity " + pair[0]
		review, p = read(strings.Replace(row, pair[0], pair[1], 1), id)
		if review.LandingRequisition(p, landing) != "" {
			t.Fatal("unreliable record accepted", pair)
		}
	}
	stage = "derived key"
	generated := strings.Replace(row, `"id":"ENG-7341","requisition_id":"R-234",`, "", 1)
	_, p = read(generated, id)
	review, p = read(generated, p.SourceJobID)
	if review.LandingRequisition(p, landing) != "" || review.Direct(p.SourceJobID) {
		t.Fatal("generated key accepted")
	}
	for _, key := range []string{p.SourceJobID, "software-engineer", "SoftwareEngineer", "software-engineer-1", "software_engineer_1", "job-software-engineer-71204", landing, "R-234"} {
		review, p = read(strings.Replace(row, id, key, 1), key)
		if review.LandingRequisition(p, landing) != "" {
			t.Fatal("reusable key accepted", key)
		}
	}
}

func TestPublicationTextDoesNotAdmitRowsOrChangeCardKeys(t *testing.T) {
	thin := map[string]any{"title": "Software Engineer", "description": "Posted on:\n21st July, 2024"}
	if _, ok := row(thin, base, false); ok {
		t.Fatal("a text fallback admitted a thin record")
	}
	const first = "<h2>Software Engineer</h2><p>Requirements: Java. Apply now</p>"
	const second = "<h2>Software Engineer</h2><p>Requirements: Go. Apply now</p><p>Posted on: 21st July, 2024</p>"
	r := parse(t, "page", first+second, nil)
	reportRoster(t, &r)
	if len(r.Postings) != 2 {
		t.Fatal(r)
	}
	a, b := r.Postings[0], r.Postings[1]
	if !a.SharedApply || !b.SharedApply || b.SourceJobID != digest(a.SourceJobID, clean(b.DescriptionPlain)) {
		t.Fatal("date text changed the existing key", a.SourceJobID, b.SourceJobID)
	}
}

func TestClosedDetailOwnership(t *testing.T) {
	for body, want := range map[string]bool{
		"<h1>Backend Engineer</h1>" + proof + "<p>Applications open</p><p>Other jobs</p><p>Position Closed View job openings</p>":        false,
		"<h1>Backend Engineer</h1>" + proof + "<p>Other jobs</p><p>Position Closed</p>":                                                  false,
		"<h1>Backend Engineer</h1>" + proof + "<span class='badge'>Closed</span>":                                                        false,
		"<h1>Backend Engineer</h1><p>Applications closed</p>":                                                                            true,
		"<h1>Backend Engineer</h1><p>Ahmedabad · Full time Closed</p>":                                                                   true,
		"<h1>Backend Engineer</h1><p>Requirements: Go. Apply on LinkedIn</p><span>Position Closed</span><a>View job openings</a><p></p>": true,
		"<h1>Backend Engineer</h1>" + proof + "<h2><a href='/job/b'>Frontend Engineer</a></h2>Applications closed":                       false,
		"<h1>Backend Engineer</h1>" + proof + "<p>Closed on Sundays</p>":                                                                 false,
		"<h1>Backend Engineer</h1>" + proof + "<p>Closed-loop control</p>":                                                               false,
	} {
		p := platform.Posting{Title: "Backend Engineer", ApplyURL: base + "/job/a"}
		if !(Source{}).proveDetail(&p, []byte(body), false) || p.Closed != want {
			t.Errorf("closed=%v for %s", p.Closed, body)
		}
	}
}

func TestSharedJSONRowMarks(t *testing.T) {
	body := `[{"id":"1","title":"Backend Developer","location":"Pune","description":"Requirements: Go. Closing date: 16/11/2026"},
 {"id":"2","title":"Frontend Developer","location":"Delhi","description":"Requirements: JavaScript.","status":"Applications closed"},
 {"id":"3","title":"Software Engineer","location":"Mumbai","description":"Build closed-loop systems.","status":"Open"}]`
	r := parse(t, "json", body, nil)
	if len(r.Postings) != 3 || !r.Postings[0].SharedApply || !strings.Contains(r.Postings[0].ClosingText, "16/11/2026") || r.Postings[0].Closed || !r.Postings[1].Closed || r.Postings[2].Closed {
		t.Fatalf("rows: %+v", r.Postings)
	}
}

func TestStatusOwnershipBothOrders(t *testing.T) {
	const open = "<h3>Backend Developer</h3><p>Location: Pune</p><p>Requirements: Go</p><button>Apply</button>"
	for _, tail := range []string{"<p>Support contract closed</p>", "<div>Office hours</div><div>Sunday</div><div>Closed</div>", "<p>Doors closed</p>"} {
		for _, status := range []string{"This role is closed.", "Applications are now closed.", "Ahmedabad · Full time Closed", "Applications closed", "<span class='status'>Closed</span>"} {
			closed := "<h3>Frontend Developer</h3><p>Location: Delhi</p><p>" + status + "</p>"
			for _, body := range []string{open + tail + closed, closed + open + tail} {
				r := parse(t, "page", body, nil)
				if len(r.Postings) != 2 || r.Truncated {
					t.Fatalf("incomplete %s", body)
				}
				for _, p := range r.Postings {
					if p.Closed != (p.Title == "Frontend Developer") {
						t.Errorf("%s closed=%v for %s", p.Title, p.Closed, body)
					}
				}
			}
		}
	}
}

func TestLiveFirst(t *testing.T) {
	const role = `<details><summary><h3>Backend Developer</h3></summary><ul><li>Build APIs</li><li>Write tests</li><li>Review code</li></ul><button>Apply now</button></details>`
	for _, tc := range []struct{ body, title string }{
		{role, "Backend Developer"},
		{`<h3>Accountant</h3><p>Requirements: Prepare monthly accounts.</p><button>Apply now</button>` + role, "Accountant"},
	} {
		calls := 0
		r, err := Read(board("page"), func(url string) ([]byte, error) {
			calls++
			return []byte(tc.body), nil
		})
		if err != nil || calls != 1 || len(r.Postings) != 1 || r.Postings[0].Title != tc.title {
			t.Errorf("want %s, got %v calls=%d err=%v", tc.title, r.Postings, calls, err)
		}
	}
}

func TestEmptyLinksReuseDetail(t *testing.T) {
	budget := new(DetailBudget)
	calls := 0
	_, err := (Source{Budget: budget}).read(board("links"), func(url string) ([]byte, error) {
		calls++
		if url == base {
			return []byte(`<a href="/job/a">Backend Engineer</a>`), nil
		}
		return []byte("<p>Welcome</p>"), nil
	})
	if !errors.Is(err, platform.ErrInvalidPortal) || calls != 2 || budget.used.Load() != 1 {
		t.Fatalf("got err=%v calls=%d budget=%d", err, calls, budget.used.Load())
	}
}
