package platform

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

func TestEmployerDateLayout(t *testing.T) {
	defer publicationFailure(t)
	const h = "<h1>Cloud Engineer</h1>"
	const metadata = `<meta property="article:published_time" content="2024-05-12">`
	for _, tc := range []struct{ body, source string }{
		{h + `<h3>Basic Information</h3><details class="article"><div>Date Published</div><div>May 12, 2024</div></details>`, "label"},
		{h + `<div class="full-blog"><h5>Job Post Date</h5><p>2024-05-12</p></div>`, "label"},
		{metadata + `<body class="theme-blog-layout">` + h, "page.article:published_time"},
		{metadata + `<div class="blog-single"><article>` + h + `</article></div>`, "page.article:published_time"},
		{`<body class="old-blog-grid"><script type="application/ld+json">{"@type":"JobPosting","title":"Cloud Engineer","datePosted":"2024-05-12"}</script>`, "state.datePosted"},
		{`<div hidden id="S:3"><h1>Cloud Engineer (4+ years Exp)</h1><div>Published Date: <!-- -->12 May 2024</div></div><script>$RC("B:3","S:3")</script>`, "label"},
	} {
		checkOwnSource(t, tc.body, "2024-05-12", tc.source)
	}
	for _, body := range []string{
		h + `<h2>Apply for this position</h2><h2>Quick Summary</h2><h3>Posted</h3><p>4 months ago</p>`,
		`<h2>Cloud Engineer – 7+ Years</h2><div>Posted 4 months ago</div>`,
	} {
		f := ownDay(t, body, "Cloud Engineer", "https://example.org/jobs/cloud")
		if f == nil || !f.Approximate || f.Precision != "month" {
			t.Errorf("%s: %+v", body, f)
		}
	}
	for _, body := range []string{
		`<div hidden id="S:3">` + h + `<p>Posted: 2024-05-12</p></div>`,
		h + `<div class="blog-post">Posted: 2024-05-12</div>`,
		h + `<section class="news-list">Posted: 2024-05-12</section>`,
	} {
		checkOwnDay(t, body, "")
	}
}

func TestEmployerPostingIdentity(t *testing.T) {
	defer publicationFailure(t)
	job := func(title, extra, day string) string {
		return fmt.Sprintf(`{"@type":"JobPosting","title":%q,"datePosted":%q%s}`, title, day, extra)
	}
	ld := func(rows ...string) string {
		return `<script type="application/ld+json">{"@graph":[` + strings.Join(rows, ",") + `]}</script>`
	}
	const day = "2024-05-12"
	const addr = `,"url":"https://example.org/jobs/cloud"`
	const other = `,"url":"/jobs/other"`
	one := job("Cloud Engineer", "", "2024-05-12")
	two := job("Cloud Engineer", "", "2024-02-01")
	wrong := job("Security Engineer", other, "2024-03-11")
	for _, body := range []string{
		ld(wrong, one), ld(one, wrong), ld(one, one), ld(one) + ld(one),
		ld(job("Cloud Engineer", `,"validThrough":"2024-06-10"`, day)),
		ld(job("Cloud Engineer", `,"url":"/jobs/cloud#apply"`, day), job("Sales", `,"url":"/jobs/cloud#apply"`, "2024-02-01")),
		ld(job("Cloud Engineer", `,"mainEntityOfPage":{"@id":"/jobs/cloud#webpage"}`, day)),
		ld(job("Cloud Engineer", addr, day)) + `<script type="application/ld+json">{"@type":"WebPage","datePublished":"2021-02-03"}</script>`,
		ld(job("Cloud Engineer II", addr, day)),
	} {
		checkOwnSource(t, body, day, "state.datePosted")
	}
	for _, body := range []string{ld(one, two), ld(two) + ld(one), ld(one, two) + `<h1>Cloud Engineer</h1><p>Posted 2024-04-01</p>`, ld(wrong), ld(job("Cloud Engineer", other, day)), ld(job("Cloud Engineer", addr, "2098-02-01")), ld(job("Cloud Engineer", addr, "2024-02-31")), ld(job("Cloud Engineer", addr, "2024-02")), ld(job("Cloud Engineer II", "", day)), ld(job("Cloud Engineer – Security", "", day))} {
		checkOwnDay(t, body, "")
	}
	for _, tc := range []struct{ title, raw, extra string }{
		{"Cloud Engineer · Infrastructure", "Cloud Engineer", ""},
		{"Cloud Engineer Pune, Delhi", "Cloud Engineer", `,"jobLocation":[{"address":{"addressLocality":"Pune"}},{"address":{"addressLocality":"Delhi"}}]`},
		{"Cloud & Security - Engineer", "Cloud &amp; Security – Engineer", ""},
		{"Cloud Engineer (Level 2)", "Cloud Engineer", ""},
	} {
		f := ownDay(t, ld(wrong, job(tc.raw, tc.extra, day)), tc.title, "https://example.org/jobs/cloud")
		if f == nil || f.Date != day || f.Source != "state.datePosted" {
			t.Errorf("%q: %+v", tc.title, f)
		}
	}
}

func TestScopedEmployerBlocks(t *testing.T) {
	defer publicationFailure(t)
	const a = "<h3>Cloud Engineer</h3>"
	const b = "<h3>Security Engineer</h3>"
	const other = "<p>Posted on 2022-01-01</p>"
	for _, fact := range []string{
		"<span>Date posted:</span><span>May 12th, 2024</span>",
		"<p>Job Posted Date: 12/May/2024</p>",
		"<span>Posted on <time>May 12, 2024</time></span>",
		"<div>Published Date: 12 May 2024</div>",
		"<p>Posted On 12-05-2024</p>",
	} {
		for _, body := range []string{a + fact + b + other, b + other + a + fact, `<article class="overflow-hidden">` + a + fact + "</article><article>" + b + other + "</article>"} {
			checkOwnDay(t, `<html lang="en-IN">`+body, "2024-05-12")
		}
		checkOwnDay(t, a+b+fact, "")
		checkOwnDay(t, b+fact+a, "")
	}
	checkOwnDay(t, a+"<p>Posted On 12-05-2024</p>", "")
	checkOwnDay(t, `<h3>Jobs in India</h3><table><tr><td>Job Title</td><td>Cloud Engineer</td></tr><tr><td>Posted On</td><td>12-05-2024</td></tr></table>`, "2024-05-12")
	const pair = `<p><strong>Job Posted Date:</strong> 12/May/2024</p><p><b>Job Title:</b> Cloud Engineer</p>`
	checkOwnDay(t, "<section>"+pair+"</section><section>"+strings.ReplaceAll(strings.ReplaceAll(pair, "Cloud", "Data"), "2024", "2023")+"</section>", "2024-05-12")
	checkOwnDay(t, strings.ReplaceAll(pair, "Cloud", "Data"), "")
}

func TestSavedOwnDaysSecond(t *testing.T) {
	dir := os.Getenv("NAUKRI247_OWN_DAYS")
	if dir == "" {
		t.Skip("no local input")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	index, err := root.Open("index-2.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()
	r := csv.NewReader(index)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		raw, err := root.ReadFile(row[0])
		if err != nil {
			t.Fatal(err)
		}
		doc, err := html.Parse(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		p := Posting{Title: row[2], ApplyURL: row[3]}
		p.CareerDates(doc)
		found := "none"
		if f := p.ResolveDate(time.Now()); f != nil {
			found = f.Date + " (" + f.Source + ")"
		}
		t.Logf("%s wanted %s found %s", row[0], row[4], found)
	}
}

func TestEmployerSchemaAddress(t *testing.T) {
	defer publicationFailure(t)
	const head = `<link rel="canonical" href="https://example.org/jobs/cloud"><h1>Data Operations</h1><div><span><strong>Job Category:</strong></span><span>Cloud Engineer</span></div>`
	const job = `<script type="application/ld+json">{"@type":"JobPosting","title":"Data Operations","datePosted":"2024-02-01"}</script>`
	checkOwnSource(t, head+job, "2024-02-01", "state.datePosted")
	for _, change := range []string{"Data Operations", "Cloud Engineer", "/jobs/cloud"} {
		checkOwnDay(t, strings.Replace(head, change, "different", 1)+job, "")
	}
	const different = `<script type="application/ld+json">{"@type":"JobPosting","title":"Operations II","url":"/jobs/cloud","datePosted":"2024-03-01"}</script>`
	checkOwnSource(t, different+strings.Replace(job, `"title"`, `"url":"/jobs/other","title"`, 1), "2024-03-01", "state.datePosted")
	checkOwnSource(t, different+strings.Replace(different, "2024-03-01", "2024-01-01", 1), "", "state.datePosted")
	checkOwnDay(t, strings.Replace(different, "/jobs/cloud", "/jobs/cloud#apply", 1), "")
}

func TestNestedJobCardsKeepOwnDates(t *testing.T) {
	defer publicationFailure(t)
	const one = `<article><div><h3>Security Engineer</h3><p>Posted on 2022-01-01</p></div></article>`
	const two = `<article><div><h3>Cloud Engineer</h3><span>Posted on <time>April 2, 2024</time></span></div></article>`
	checkOwnDay(t, one+two, "2024-04-02")
	checkOwnDay(t, two+one, "2024-04-02")
	checkOwnDay(t, one+strings.ReplaceAll(two, "Posted on", "Apply by"), "")
	checkOwnDay(t, `<section class="related-jobs">`+two+one+"</section>", "")
}
