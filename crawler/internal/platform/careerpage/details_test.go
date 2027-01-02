package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func vacancy(title string, id int) string {
	return fmt.Sprintf(`<div><div><div class="bold uppercase">%s</div><div><span>Location</span> Pune, India</div></div><div><span>Full Time</span><a href="/openings/detail?id=%d">View More <i></i></a></div></div>`, title, id)
}

func fullRole(title string) string {
	return `<main><h1>` + title + `</h1><div class="metadata"><span>2024-01-02</span><span>Full time</span></div><p>Location: Mumbai</p><p>Experience: 4-6 years</p><p>Responsibilities: Build reliable payment systems and maintain Go services.</p><a href="/apply">Apply now</a></main><footer>Posted on 2025-10-09</footer>`
}

func TestCousinCards(t *testing.T) {
	list := vacancy("Cloud Application Engineer", 73) + vacancy("Python", 74) + `<a href="/apply">Apply now</a>`
	details := map[string]string{"https://jobs.lilac.example/openings/detail?id=73": fullRole("Cloud Application Engineer"), "https://jobs.lilac.example/openings/detail?id=74": fullRole("Python")}
	for _, mode := range []string{"page", "links"} {
		r := parse(t, mode, list, details)
		if r.Truncated || len(r.Postings) != 2 {
			t.Fatalf("%s %+v", mode, r)
		}
		for i, p := range r.Postings {
			if !strings.HasSuffix(p.ApplyURL, fmt.Sprintf("?id=%d", 73+i)) || p.SharedApply || p.ListSignature == "" || !strings.Contains(p.DescriptionPlain, "payment systems") || !strings.Contains(p.Experience, "4-6") || len(p.Locations) != 1 || p.Locations[0].Text != "Mumbai" || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2024-01-02" {
				t.Errorf("%s %+v", mode, p)
			}
		}
		if mode == "page" {
			stub := parse(t, "page", strings.ReplaceAll(vacancy("Cloud Application Engineer", 73), "View More", "Apply now"), nil)
			if r.Postings[0].SourceJobID != stub.Postings[0].SourceJobID {
				t.Fatal("changed inline identity")
			}
		}
	}
}

func TestMixedCardFailure(t *testing.T) {
	list := vacancy("Data Engineer", 7) + `<section><h2>Backend Developer</h2><p>Posted on: 14 March 2020</p><p>Requirements: Go and SQL</p><button>Apply now</button></section>`
	r := parse(t, "page", list, map[string]string{"https://jobs.lilac.example/openings/detail?id=7": fullRole("Network Engineer")})
	if r.Truncated || len(r.Postings) != 2 || !r.Postings[0].SharedApply || r.Postings[0].ApplyURL != base || r.Postings[0].PostedAt != nil || r.Postings[1].Title != "Backend Developer" || r.Postings[1].PostedAt == nil || r.Postings[1].PostedAt.Year() != 2020 {
		t.Fatal(r)
	}
}

func TestCardProgress(t *testing.T) {
	var list strings.Builder
	for i := 0; i < 42; i++ {
		list.WriteString(vacancy(fmt.Sprintf("Software Engineer %d", i), i))
	}
	list.WriteString("<button>Apply now</button>")
	known := map[string]string{}
	s := Source{Known: func(p *platform.Posting) bool {
		return known[p.SourceJobID] != "" && known[p.SourceJobID] == p.ListSignature
	}}
	for pass, want := range []int{40, 2, 0} {
		calls := 0
		r, err := s.read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(list.String()), nil
			}
			calls++
			_, id, _ := strings.Cut(u, "?id=")
			return []byte(fullRole("Software Engineer " + id)), nil
		})
		if err != nil || calls != want || r.Truncated || len(r.Postings) != 42 {
			t.Fatalf("pass %d err=%v calls=%d rows=%d partial=%v", pass, err, calls, len(r.Postings), r.Truncated)
		}
		for _, p := range r.Postings {
			known[p.SourceJobID] = p.ListSignature
		}
	}
	if len(known) != 42 {
		t.Fatal(len(known))
	}
}

func TestJobDateBoundaries(t *testing.T) {
	for _, bad := range []string{"updatedAt", "startDate", "modified", "date", "created", "createdOn"} {
		r := parse(t, "json", fmt.Sprintf(`[{"title":"Data Engineer","description":"Requirements: Go and SQL. Apply now","%s":"2025-04-02"}]`, bad), nil)
		if r.Postings[0].PostedAt != nil {
			t.Error(bad)
		}
	}
	for _, body := range []string{`<p>Posted: 03/04/2024</p>`, `<p>Apply by <time datetime="2024-04-03"></time></p>`} {
		r := parse(t, "page", "<h2>Data Engineer</h2>"+body+"<p>"+proof+"</p>", nil)
		if r.Postings[0].PostedAt != nil {
			t.Error(body)
		}
	}
}

func TestRepeatedTitleAndIsolatedProof(t *testing.T) {
	const title = "Backend Engineer"
	const origin = "https://jobs.lilac.example/openings/detail?id="
	list := vacancy(title, 7) + vacancy(title, 8) + vacancy("Data Engineer", 9)
	r := parse(t, "page", list, map[string]string{
		origin + "7": fullRole(title),
		origin + "8": fullRole(title),
		origin + "9": "<h1>Data Engineer</h1><p>Location: Pune</p>" + fullRole("Other Engineer"),
	})
	if r.Truncated || len(r.Postings) != 3 || !r.Postings[2].SharedApply || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID || r.Postings[1].ApplyURL != origin+"8" {
		t.Fatalf("%+v", r)
	}
}

func TestDatesStayInInlineJob(t *testing.T) {
	r := parse(t, "page", `<div><h2>Backend Engineer</h2><span itemprop="datePosted" content="2017-02-03"></span><p>Requirements: Go. Apply now</p></div><div><h2>Frontend Engineer</h2><p>Requirements: React. Apply now</p></div><footer>Posted on 2026-01-01</footer>`, nil)
	if len(r.Postings) != 2 || r.Postings[0].PostedAt == nil || r.Postings[0].PostedAt.Year() != 2017 || r.Postings[1].PostedAt != nil {
		t.Fatal(r)
	}
}

func TestLocalActionsStayInline(t *testing.T) {
	for _, href := range []string{"#", base, "javascript:void(0)"} {
		body := strings.Replace(vacancy("Data Engineer", 7), "/openings/detail?id=7", href, 1) + "<button>Apply now</button>"
		r := parse(t, "page", body, nil)
		if r.Truncated || len(r.Postings) != 1 || r.Postings[0].ApplyURL != base || !r.Postings[0].SharedApply {
			t.Fatal(r)
		}
	}
}

func TestReorderedEqualCards(t *testing.T) {
	const title = "Software Engineer"
	const prefix = "https://jobs.lilac.example/openings/detail?id="
	s := Source{}
	get := func(u string) ([]byte, error) {
		if u == base {
			return []byte(vacancy(title, 8) + vacancy(title, 7)), nil
		}
		return []byte(fullRole(title)), nil
	}
	s.Remember("seven", prefix+"7")
	s.Remember("eight", prefix+"8")
	r, err := s.read(board("page"), get)
	if err != nil || r.Truncated || len(r.Postings) != 2 || r.Postings[0].SourceJobID != "eight" || r.Postings[1].SourceJobID != "seven" {
		t.Fatal(r, err)
	}
}

func TestSiblingListDates(t *testing.T) {
	r := parse(t, "links", `<article><a href="/job/1">Backend Engineer</a><time itemprop="datePosted" datetime="2021-03-02"></time></article><article><a href="/job/2">Data Scientist</a></article>`, map[string]string{"https://jobs.lilac.example/job/1": proof, "https://jobs.lilac.example/job/2": proof})
	if len(r.Postings) != 2 || r.Postings[0].PostedAt == nil || r.Postings[0].PostedAt.Year() != 2021 || r.Postings[1].PostedAt != nil {
		t.Fatal(r)
	}
}

func TestOwnCreationFallback(t *testing.T) {
	for _, key := range []string{"createdAt", "created_at"} {
		for _, publication := range []bool{false, true} {
			extra, want := "", "2015-08-06"
			if publication {
				extra = `,"datePosted":"2016-03-04"`
				want = "2016-03-04"
			}
			obj := fmt.Sprintf(`{"title":"Data Engineer","slug":"data-engineer","location":"Pune","description":"Requirements: Go. Apply now","%s":"2015-08-06","updated_at":"2026-01-01"%s}`, key, extra)
			for _, r := range []platform.Result{
				parse(t, "json", "["+obj+"]", nil),
				parse(t, "links", `<a href="/jobs/data-engineer">Data Engineer</a>`, map[string]string{"https://jobs.lilac.example/jobs/data-engineer": "<h1>Data Engineer</h1><p>" + proof + "</p>" + `<script type="application/json">` + obj + "</script>"}),
			} {
				p := r.Postings[0]
				if p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != want || strings.Contains(p.DateEvidence, "created") == publication || strings.Contains(p.DateEvidence, "reposted") {
					t.Errorf("%s %+v", key, p)
				}
			}
		}
	}
}
func TestNeighbourDatesStayLocal(t *testing.T) {
	body := `<article><h2>Data Engineer</h2><div><h5>Job Post Date</h5><p>August 6, 2015</p></div><p>Requirements: Go. Apply now</p></article>
 <article><h2>Backend Engineer</h2><div class="w"><h2>Posted date:</h2></div><div class="w"><span>21 July 2026</span></div><p>Requirements: Java. Apply now</p></article>
 <article><h2>QA Engineer</h2><p>Requirements: tests. Apply now</p><span>Posted:</span></article>
 <article><h2>Software Engineer</h2><p>2025-02-04</p><p>Requirements: SQL. Apply now</p></article>`
	r := parse(t, "page", body, nil)
	if len(r.Postings) != 4 || r.Truncated {
		t.Fatal(r)
	}
	for i, want := range []string{"2015-08-06", "2026-07-21", "", "2025-02-04"} {
		p := r.Postings[i]
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format("2006-01-02")
		}
		if got != want {
			t.Errorf("%d %s got %s want %s", i, p.Title, got, want)
		}
	}
}

func TestEmptyLabelCannotBorrowDeadline(t *testing.T) {
	for _, body := range []string{
		`<span>Posted:</span><time itemprop="validThrough" datetime="2026-12-10">2026-12-10</time>`,
		`<p>Posted:</p><span class="closing-date">22-Dec-2026</span>`,
		`<div class="posted"><span>Published:</span><span>Joining date</span><time datetime="2025-02-02">2025-02-02</time></div>`,
		`<p>Last posted on 10/22/2026</p>`,
		`<p>Post date:</p><p>Last date: 20/03/2026</p>`,
		`<p>Posted:</p><p>Walk-in: 20/03/2026</p>`,
		`<span>Job post date:</span><span>Updated</span><span>22-Dec-2026</span>`,
		`<p>Valid through: 10/22/2026</p>`,
	} {
		p := parse(t, "page", "<h2>Data Engineer</h2>"+body+"<p>"+proof+"</p>", nil).Postings[0]
		if p.PostedAt != nil {
			t.Errorf("%s borrowed %v", body, p.PostedAt)
		}
	}
}

func TestInlineJobStateFallback(t *testing.T) {
	body := `<article><h2>Data Engineer</h2><p>Requirements: SQL. Apply now</p>
 <script type="application/json">{"job":{"title":"Data Engineer","created_at":"2018-02-03"},"related":[{"title":"Data Engineer","created_at":"2010-05-06"}]}</script></article>
 <article><h2>QA Engineer</h2><p>Requirements: automation. Apply now</p>
 <script type="application/json">{"job":{"title":"Other Engineer","createdAt":"2024-02-03"}}</script></article>`
	r := parse(t, "page", body, nil)
	if len(r.Postings) != 2 || r.Postings[0].PostedAt == nil || r.Postings[0].PostedAt.Year() != 2018 || r.Postings[1].PostedAt != nil {
		t.Fatal(r)
	}
}

func TestLegacyJSONEditOnlyForComparison(t *testing.T) {
	for _, alias := range []string{"updated_at", "modified", "lastModified", "modified_at", "updatedOn", "last_updated", "updated"} {
		for _, explicit := range []bool{false, true} {
			data := map[string]any{"id": "42", "title": "Data Engineer", "location": "Pune", "description": "Build APIs and SQL pipelines", alias: "2024-01-02T12:00:00Z"}
			if explicit {
				data["postingDate"] = "2024-03-04"
			}
			p, ok := row(data, base, false)
			if !ok || p.LegacyDate == nil || p.LegacyDate.Day() != 2 || explicit != (p.PostedAt != nil) || explicit && p.PostedAt.Day() != 4 {
				t.Errorf("%s %+v", alias, p)
			}
			data["datePosted"] = "2023-10-01"
			p, _ = row(data, base, false)
			if p.LegacyDate != nil || p.PostedAt == nil || p.PostedAt.Year() != 2023 {
				t.Fatal(alias, p)
			}
		}
	}
}

func TestLinksDetailScope(t *testing.T) {
	const url = "https://jobs.lilac.example/openings/cloud-engineer"
	const titleLink = `<h3><a href="/openings/cloud-engineer">Cloud Engineer</a></h3>`
	const job = `<h1>Cloud Engineer</h1><p>Requirements: Linux. Apply now</p>`
	for _, tc := range []struct{ name, list, detail string }{
		{"whole card", `<a href="/openings/cloud-engineer"><span>Infrastructure</span><h2>Cloud Engineer</h2></a>`,
			`<article><h1>Cloud Engineer | Pune</h1><p>Requirements: Linux. Apply now</p></article>`},
		{"action", `<div><h3>Cloud Engineer</h3><a href="/openings/cloud-engineer">View job</a></div>`,
			`<header role="banner"><h3>Executive Team</h3></header><main>` + job + `</main>`},
		{"linked title", titleLink, job + `<h3><a href="/openings/sales">Sales Executive</a></h3>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(t, "links", tc.list, map[string]string{url: tc.detail})
			if r.Truncated || len(r.Postings) != 1 || r.Postings[0].SourceJobID != url ||
				!strings.Contains(r.Postings[0].DescriptionPlain, "Linux") || strings.Contains(r.Postings[0].DescriptionPlain, "Sales Executive") {
				t.Fatal(r)
			}
		})
	}
	for _, detail := range []string{
		`<h1>Cloud Engineer</h1><h3><a href="/openings/sales">Sales Executive</a></h3><p>Requirements: CRM. Apply now</p>`,
		job + `<h2>Sales Executive</h2><p>Requirements: CRM. Apply now</p>`,
		`<h1>Cloud Engineer</h1><section class="related-jobs"><h2>Sales Executive</h2><p>Requirements: CRM. Apply now</p></section>`,
	} {
		p := platform.Posting{Title: "Cloud Engineer", ApplyURL: url}
		if (Source{}).proveDetail(&p, []byte(detail), false) {
			t.Fatal("accepted competing vacancy or borrowed its proof")
		}
	}
}

func TestLinksVisibleCardTitle(t *testing.T) {
	const url = "https://jobs.lilac.example/openings/cloud-engineer"
	const job = "<p>Responsibilities: Maintain Linux systems. Apply now</p>"
	const named = `<a href="/openings/cloud-engineer">Cloud Engineer</a>`
	for _, tc := range []struct{ name, list, detail string }{
		{"paragraph", `<div><p class="title-normal">Cloud Engineer</p><p>2-5 years of experience</p><a href="/openings/cloud-engineer">View job</a></div>`,
			`<section><p class="section-heading">Cloud Engineer</p>` + job + "</section>"},
		{"fourth level", `<div><ul><li>Pune</li></ul><h4>Cloud Engineer</h4><h6><a href="/openings/cloud-engineer">Know more</a></h6></div>`,
			`<div><h4>Cloud Engineer</h4>` + job + `</div><div><h4>Related Jobs</h4><h4>Sales Executive</h4></div>`},
		{"apply with slug", `<div><h3>Cloud Engineer, Platform</h3><div><span>Pune, India</span><a href="/openings/cloud-engineer-platform">Apply Now</a></div></div>`,
			`<div><h3>Cloud Engineer, Platform</h3></div>` + job},
		{"navigation", `<a href="/openings/cloud-engineer"><span>Tech</span><h3>Cloud Engineer</h3></a>`,
			`<header><ul class="nav"><li><div><h3>QA Advisory</h3></div></li></ul></header><h1>Cloud Engineer</h1>` + job},
		{"employment section", `<article><h3>Cloud Engineer</h3><a href="/openings/cloud-engineer">View Role -&gt;</a><a href="/openings/cloud-engineer#apply">Apply Now -&gt;</a></article>`,
			`<h1>Cloud Engineer</h1>` + job + `<article><h3>Internship-to-Full-Time Opportunity</h3><p>Conversion depends on performance.</p></article>`},
		{"assistant", named, `<h1>Cloud Engineer</h1>` + job + `<div role="dialog"><div><h3>Help Assistant</h3></div></div>`},
		{"article link", named, `<h1>Cloud Engineer</h1>` + job + `<a href="/articles/interview"><div><span>Interview</span><h3>Life as a Product Manager</h3></div></a>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := url
			if tc.name == "apply with slug" {
				target += "-platform"
			}
			r := parse(t, "links", tc.list, map[string]string{target: tc.detail})
			if len(r.Postings) != 1 || r.Postings[0].ApplyURL != target || !strings.Contains(r.Postings[0].DescriptionPlain, "Linux") {
				t.Fatal(r)
			}
		})
	}
}

func TestLinksUnprovenCard(t *testing.T) {
	const action = `<a href="/openings/cloud-engineer">View job</a>`
	for _, tc := range []struct{ list, detail string }{
		{action, "<p>Requirements: Go. Apply now</p>"},
		{vacancy("Python", 7), "<p>Requirements: Go. Apply now</p>"},
		{`<div><p class="title">Cloud Engineer</p>` + action + "</div>", "<h1>Sales Executive</h1><p>Requirements: CRM. Apply now</p>"},
	} {
		r, err := Read(board("links"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(tc.list), nil
			}
			return []byte(tc.detail), nil
		})
		if err != platform.ErrInvalidPortal || len(r.Postings) != 0 {
			t.Fatal("accepted unproven link", err, r)
		}
	}
}

func TestInlineLabelPrecedenceAndBoundaries(t *testing.T) {
	const first = "<h2>Backend Engineer</h2><p>Location: Pune</p><p>Requirements: Go. Apply now</p>"
	const second = "<h2>Frontend Engineer</h2><p>Location: Pune</p><p>Requirements: React. Apply now</p><p>Posted: 2024-05-09</p>"
	const early = "<p>Posted: 2024-02-01</p>"
	for _, tc := range []struct{ fields, want string }{
		{early + "<p>Posted: 2024-02-02</p>", ""},
		{early + early, "2024-02-01"},
		{"<section class='news'>" + early + "</section>", ""},
		{"<p>Similar jobs</p>" + early, ""},
		{early + `<span itemprop="datePosted" content="2024-04-01"></span>`, "2024-02-01"},
		{`<div>Posted:</div><br><div>2024-02-01</div><span itemprop="datePosted" content="2024-04-01"></span>`, "2024-04-01"},
	} {
		r := parse(t, "page", first+tc.fields+second, nil)
		if len(r.Postings) != 2 {
			t.Fatalf("%s: got %d jobs", tc.fields, len(r.Postings))
		}
		for i, want := range []string{tc.want, "2024-05-09"} {
			got := ""
			if d := r.Postings[i].PostedAt; d != nil {
				got = d.Format("2006-01-02")
			}
			if got != want {
				t.Errorf("%s job %d got %q want %q", tc.fields, i, got, want)
			}
		}
	}
}

func TestInlinePostedTime(t *testing.T) {
	const first = `<div><h3 class="role">Platform Engineer</h3><span class="stamp">Posted on <time dateTime="2026-09-18">September 18, 2026</time></span></div><div>Location: Pune, India</div><div>Experience: 3-5 years</div><p>Responsibilities: Maintain data pipelines and build monitoring tools. Apply now</p>`
	const second = `<div><h3 class="role">Frontend Developer</h3></div><div>Location: Mumbai, India</div><p>Requirements: Build dashboards in React. Apply now</p>`
	for _, class := range []string{"grid", "hidden md:grid"} {
		for i, next := range []string{"", second} {
			r := parse(t, "page", `<div class="`+class+`">`+first+"</div>"+next, nil)
			if len(r.Postings) != i+1 {
				t.Fatalf("%s: got %d jobs, want %d", class, len(r.Postings), i+1)
			}
			p := r.Postings[0]
			if p.Title != "Platform Engineer" || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-09-18" || p.DateEvidence != "label" {
				t.Errorf("%s, %d neighbours: %s got %v %q", class, i, p.Title, p.PostedAt, p.DateEvidence)
			}
			if i == 1 && r.Postings[1].PostedAt != nil {
				t.Error("undated neighbour borrowed a day")
			}
		}
	}
}

func TestJSONPostingProvenance(t *testing.T) {
	for _, tc := range []struct{ description, day, source string }{
		{"Posted: 2024-02-01", "2024-02-01", "label+reposted"},
		{"Posted: 2024-05-01", "2024-04-01", "dateposted+reposted"},
		{"Company News<br>Posted: 2024-02-01", "2024-04-01", "dateposted"},
	} {
		for _, url := range []string{"/jobs/17", ""} {
			p, ok := row(map[string]any{"id": "17", "title": "Cloud Engineer", "location": "Pune", "url": url, "datePosted": "2024-04-01", "description": tc.description}, base, false)
			if !ok || p.SharedApply != (url == "") || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != tc.day || p.DateEvidence != tc.source {
				t.Errorf("%s: got %v %q", tc.description, p.PostedAt, p.DateEvidence)
			}
		}
	}
}

func TestDetailSplitLabelBeforeJSONLD(t *testing.T) {
	const url = "https://jobs.lilac.example/jobs/database"
	const body = `<h1>Database Engineer</h1><div class="paragraph caption">Posted:</div><div id="time-ago" class="paragraph value">2026-10-30</div><p>Requirements: Monitor database replication. Apply now</p>
<script type="application/ld+json">{"@type":"JobPosting","title":"Database Engineer","description":"Monitor database replication.","datePosted":"2026-11-02T06:31:19.207Z"}</script>`
	r := parse(t, "links", `<a href="/jobs/database">Database Engineer</a>`, map[string]string{url: body})
	if len(r.Postings) != 1 {
		t.Fatalf("got %d jobs", len(r.Postings))
	}
	p := r.Postings[0]
	if p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-10-30" || p.DateEvidence != "label+reposted" {
		t.Errorf("detail got %v %q", p.PostedAt, p.DateEvidence)
	}
}

func TestInlineHiddenJobWrapper(t *testing.T) {
	const card = `<article><div><h3>Cloud Engineer</h3><span>Posted on <time dateTime="2026-08-14">August 14, 2026</time></span></div><div>Location: Pune, India</div><p>Responsibilities: Monitor cloud services. Apply now</p></article>`
	const next = `<li><article><h3>Frontend Developer</h3><div hidden><span>Posted on <time dateTime="2026-08-15">August 15, 2026</time></span></div><p>Location: Mumbai, India</p><p>Requirements: Build accessible forms. Apply now</p></article></li>`
	for _, wrapper := range []string{`<li>`, `<li hidden="">`, `<li aria-hidden="true">`, `<li style="display:none">`} {
		r := parse(t, "page", "<ul>"+wrapper+card+"</li>"+next+"</ul>", nil)
		if len(r.Postings) != 2 {
			t.Fatalf("%s: got %d jobs", wrapper, len(r.Postings))
		}
		p := r.Postings[0]
		if p.Title != "Cloud Engineer" || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-08-14" || p.DateEvidence != "label" {
			t.Errorf("%s: %s got %v %q", wrapper, p.Title, p.PostedAt, p.DateEvidence)
		}
		checkReadDay(t, r.Postings[1], "")
	}
}
