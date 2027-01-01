package platform

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

func ownDay(t *testing.T, body, title, addr string) *DateFact {
	t.Helper()
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	p := Posting{Title: title, ApplyURL: addr}
	p.CareerDates(root)
	return p.ResolveDate(time.Now())
}

func checkOwnDay(t *testing.T, body, want string) {
	t.Helper()
	checkOwnSource(t, body, want, "label")
}

func checkOwnSource(t *testing.T, body, want, source string) {
	t.Helper()
	f := ownDay(t, body, "Cloud Engineer", "https://example.org/jobs/cloud")
	if want == "" && f == nil {
		return
	}
	if f == nil || f.Date != want || f.Source != source || f.Kind != "posted" || f.Approximate {
		t.Errorf("%.165s got %+v want %q %q", body, f, want, source)
	}
}

func TestOwnDayLabels(t *testing.T) {
	defer publicationFailure(t)
	const title = "<h1>Cloud Engineer</h1>"
	const closing = "<p>Closing date: 2024-12-30</p>"
	for _, label := range []string{"Posted", "Posted on", "Posted date", "Date posted", "Published"} {
		for _, v := range []struct{ pattern, day string }{
			{`<div><i class="calendar"></i>%s : 2024-05-06</div>`, "2024-05-06"},
			{`<div>📅 %s</div><span>9th December, 2024</span>`, "2024-12-09"},
			{`<p>🗓️ <b>%s:</b> Sep 09, 2024</p>`, "2024-09-09"},
			{`<table><tr><th>%s</th><td>15/10/2024</td></tr></table>`, "2024-10-15"},
			{`<p>%s</p><p>2024-10-08</p>`, "2024-10-08"},
			{`<div>%s <span>Dec 11, 2024</span></div>`, "2024-12-11"},
		} {
			fact := fmt.Sprintf(v.pattern, label)
			checkOwnDay(t, "<article>"+title+fact+closing+"</article><article><h2>Sales Manager</h2><p>Posted 2021-01-01</p></article>", v.day)
			checkOwnDay(t, "<article>"+title+closing+"</article><article><h2>Buyer</h2>"+fact+"</article>", "")
			checkOwnDay(t, title+`<div class="closing-date">`+fact+"</div>", "")
		}
	}
	for _, name := range []string{"event", "blog", "news", "copyright", "last-date", "start-date", "updated", "deadline", "related-jobs", "hidden"} {
		checkOwnDay(t, title+`<section class="`+name+`"><p>Posted on: 2024-02-01</p></section>`, "")
	}
	for _, v := range []string{"2098-01-01", "11st May, 2024", "03/04/2024", "Dec 9", "2024-02-30", "April 2024", "Last date 2024-01-02"} {
		checkOwnDay(t, title+"<p>Posted: "+v+"</p>", "")
	}
	checkOwnDay(t, title+`<div><i aria-hidden="true"></i>📆 Posted</div><div>9th December, 2024</div>`, "2024-12-09")
	checkOwnDay(t, title+`<div>Posted</div><div class="event">2024-12-09</div>`, "")
	checkOwnDay(t, title+`<div>Posted</div><div class="job-card">2024-12-09</div>`, "")
	checkOwnDay(t, title+`<h2>News</h2><p>Posted: 2024-12-09</p>`, "")
	checkOwnDay(t, `<html lang="en-IN">`+title+"<p>Posted: 03/04/2024</p>", "2024-04-03")
}

func TestOwnDayIdentity(t *testing.T) {
	defer publicationFailure(t)
	const posted = "<div>Posted on: 2024-01-02</div>"
	for _, h := range []string{
		`<div class="job-card-title">Cloud Engineer</div>`,
		`<div role="heading">Cloud Engineer</div>`,
		`<h1>Career Details</h1><h1 class="job-title">Cloud Engineer</h1>`,
		`<h2>Cloud Engineer(2–4 Years Experience)</h2><h3>Job Title: Cloud Engineer(2–4 Years Experience)</h3>`,
		`<meta property="og:title" content="Apply for Cloud Engineer — Example"><main><div>Cloud Engineer</div>`,
	} {
		checkOwnDay(t, h+posted, "2024-01-02")
	}
	for _, h := range []string{`<h1>Sales Manager</h1>`, `<h2>Cloud Engineer (Sales)</h2>`, `<div>Cloud Engineer</div>`, `<h1>Cloud Engineer</h1><h2>Buyer</h2>`, `<div class="job-title" hidden>Cloud Engineer</div>`} {
		checkOwnDay(t, h+posted, "")
	}
	checkOwnSource(t, `<script>{"@graph":[{"@type":"JobPosting","title":"Cloud  Engineer","datePosted":"2024-01-02T00:01:02+0530"}]}</script>`, "2024-01-02", "state.datePosted")
}

func TestOwnDayState(t *testing.T) {
	defer publicationFailure(t)
	const clocks = `"createdAt":"2024-01-02T01:00:00Z","updatedAt":"2024-01-02T01:01:00Z","publishedAt":"2024-01-02T01:01:01Z"`
	script := func(row string) string {
		return fmt.Sprintf(`<script>self.__next_f.push([1,%q])</script>`, `1:{"jobs":[{"title":"Buyer","postedAt":"2024-03-04"},{"closedDate":"2024-05-09",`+row+`}]}`)
	}
	checkOwnSource(t, script(`"JobTitle":"Cloud Engineer ","Slug":"cloud",`+clocks), "2024-01-02", "state.publishedAt")
	for _, row := range []string{`"title":"Buyer","slug":"cloud"`, `"title":"Cloud Engineer","slug":"other"`, `"id":"cloud"`, `"title":"Cloud Engineer"`} {
		checkOwnDay(t, script(row+","+clocks), "")
	}
	const identity = `"title":"Cloud Engineer","url":"/jobs/cloud",`
	checkOwnDay(t, script(identity+strings.ReplaceAll(clocks, "02T01:01", "22T01:01")), "")
	for _, k := range []string{"postedAt", "datePosted"} {
		checkOwnSource(t, script(identity+`"`+k+`":"2024-01-02T11:00:00+0530"`), "2024-01-02", "state."+k)
		checkOwnDay(t, script(identity+`"`+k+`":"2098-01-02"`), "")
		checkOwnDay(t, script(`"title":"Cloud Engineer","url":"/jobs/other","`+k+`":"2024-01-02"`), "")
	}
	checkOwnSource(t, `<script>{"job":{"title":"Cloud Engineer","url":"/jobs/cloud","datePosted":"2024-02-03"},"news":{"title":"Cloud Engineer","url":"/jobs/cloud","postedAt":"2022-02-01"}}</script>`, "2024-02-03", "state.datePosted")
	checkOwnDay(t, `<script>{"settings":{"id":1,`+clocks+`}}</script>`, "")
}

// Optional offline inspection. Never emit the saved body or require it in CI.
func TestSavedOwnDays(t *testing.T) {
	dir := os.Getenv("NAUKRI247_OWN_DAYS")
	if dir == "" {
		t.Skip("no local input")
	}
	root, err := os.OpenRoot(filepath.Clean(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	index, err := root.Open("index.tsv")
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
		b, err := root.ReadFile(row[0])
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s requested %s got %+v", row[0], row[4], ownDay(t, string(b), row[2], row[3]))
	}
}

func TestCareerLabelBeforeRepost(t *testing.T) {
	checkOwnSource(t, `<h1>Cloud Engineer</h1><p>Posted: 2024-02-01</p><script type="application/ld+json">{"@type":"JobPosting","title":"Cloud Engineer","datePosted":"2024-04-01"}</script>`, "2024-02-01", "label+reposted")
}

func TestSplitPostingBeforeSchema(t *testing.T) {
	const body = `<h1>Database Engineer</h1><div class="paragraph caption">Posted:</div><div id="time-ago" class="paragraph value">2026-10-30</div>
<p>Build replication tools and monitor database performance.</p>
<script type="application/ld+json">{"@type":"JobPosting","title":"Database Engineer","datePosted":"2026-11-02T06:31:19.207Z"}</script>`
	f := ownDay(t, body, "Database Engineer", "https://example.org/jobs/database")
	if f == nil || f.Date != "2026-10-30" || f.Source != "label+reposted" {
		t.Errorf("split posting: got %+v, want 2026-10-30 label+reposted", f)
	}
}

func TestNewGapOnlyFillsMissingDay(t *testing.T) {
	const body = `<h1>Cloud Engineer</h1><div>Posted:</div><br><div>2024-02-01</div><script type="application/ld+json">{"@type":"JobPosting","title":"Cloud Engineer","datePosted":"2024-04-01"}</script>`
	f := ownDay(t, body, "Cloud Engineer", "https://example.org/jobs/cloud")
	if f == nil || f.Date != "2024-04-01" || f.Source != "state.datePosted" {
		t.Errorf("gap displaced schema: %+v", f)
	}
}
