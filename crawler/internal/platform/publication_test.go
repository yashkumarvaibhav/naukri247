package platform

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

func TestPublicationEvidence(t *testing.T) {
	defer publicationFailure(t)
	for _, raw := range []string{"03/04/2025", "March 2024", "2025-12", "0001-01-01T00:00:00", "1970-01-01T00:00:00Z", "9999-12-31", "2025-02-29"} {
		if PublicationTime(raw) != nil {
			t.Error(raw)
		}
	}
	p := Posting{}
	p.OfferDate("posted", "2024-03-01T00:30:00+05:30")
	if p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-02-29T19:00:00Z" {
		t.Fatal(p)
	}
	p.LabelledDates("Posted: 2024-03-04")
	if p.DateConflict || p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2024-03-01" || !strings.Contains(p.DateEvidence, "reposted") {
		t.Fatal(p)
	}
	p.OfferDate("original.firstPublished", "2016-02-29")
	if p.DateConflict || p.PostedAt == nil || p.PostedAt.UTC().Format(time.DateOnly) != "2016-02-29" {
		t.Fatal(p)
	}
}

func TestScopedHTMLDates(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ body, day string }{
		{`<meta itemprop="datePosted" content="2022-01-03">`, "2022-01-03"},
		{`<span class="posted"><time datetime="2022-01-04"></time></span>`, "2022-01-04"},
		{`<script type="application/json">{"jobs":[{"id":"44","datePosted":"2021-12-01"},{"id":"42","datePosted":"2022-01-05"}]}</script>`, "2022-01-05"},
		{`<script>window.job = {"jobId":"42","postedOn":"2023-01-06"};</script>`, "2023-01-06"},
		{`<aside>Posted on 2023-01-01</aside><p>Closing date: 2023-11-01</p><time datetime="2023-06-01">Apply by</time>`, ""},
		{`<h1>Other Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, ""},
		{`<h1>Data Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, "2022-03-04"},
		{`<meta name="datePosted" content="2024-10-01"><p>Posted: 2023-10-03</p>`, "2023-10-03"},
	} {
		p := Posting{Title: "Data Engineer", SourceJobID: "42", ApplyURL: "https://jobs.example/jobs/42"}
		p.DetailDates([]byte(tc.body))
		day := ""
		if p.PostedAt != nil {
			day = p.PostedAt.Format(time.DateOnly)
		}
		if day != tc.day {
			t.Errorf("%q got %s want %s", tc.body, day, tc.day)
		}
	}
}

func TestJobPageSources(t *testing.T) {
	defer publicationFailure(t)
	const h = `<h1 class="text-2xl">Data Engineer</h1>`
	const pushes = `<script>self.__next_f.push([1,"7:{\"title\":\"Data Engineer\",\"slug\":\"data-engineer\",\"publish_"])</script><script>self.__next_f.push([1,"date\":\"2026-08-19\",\"updated_at\":\"2026-11-01\"}\n"])</script>`
	for _, tc := range []struct{ body, want string }{
		{h + `<p class="text-sm mb-6">2026-08-19</p><div>Category</div>`, "2026-08-19"},
		{h + "<p>Starts 2026-08-19</p><p>2026-08-19</p>", ""},
		{h + `<p>Published: 2020-01-01</p><p>Posted: 2020-02-03</p><meta property="article:published_time" content="2022-03-04">`, "2020-01-01"},
		{h + pushes, "2026-08-19"},
		{h + strings.ReplaceAll(pushes, "data-engineer", "other-job"), ""},
		{h + `<section><h2>Recent jobs</h2><h3>QA Engineer</h3><p>Posted: 2026-01-01</p></section>`, ""},
		{h + `<section><h2>QA Engineer</h2><time itemprop="datePosted" datetime="2026-01-01"></time></section>`, ""},
		{`<meta property="article:published_time" content="2025-01-05">` + h + `<p>Posted: 2024-01-01</p>`, "2024-01-01"},
		{`<meta property="article:published_time" content="2025-01-05">` + h, "2025-01-05"},
		{h + `<script type="application/json">{"job":{"title":"Data Engineer","slug":"data-engineer","publishDate":"2021-05-11"}}</script>`, "2021-05-11"},
	} {
		p := Posting{Title: "Data Engineer", ApplyURL: "https://jobs.example/vacancy/data-engineer"}
		p.DetailDates([]byte(tc.body))
		day := ""
		if p.PostedAt != nil {
			day = p.PostedAt.Format(time.DateOnly)
		}
		if day != tc.want {
			t.Errorf("%q got %s want %s", tc.body, day, tc.want)
		}
	}
}
func TestAdjacentPublicationDays(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ a, b, want string }{
		{"2025-03-01", "2025-02-28", "2025-02-28"},
		{"2025-03-01T00:30:00+05:30", "2025-02-28T21:00:00Z", "2025-02-28"},
		{"2025-03-01T02:30:00Z", "2025-02-28T21:00:00Z", "2025-02-28"},
		{"2025-03-01", "2025-02-27", "2025-02-27"},
	} {
		p := Posting{}
		p.OfferDate("label", tc.a)
		p.OfferDate("label", tc.b)
		if p.DateConflict || p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != tc.want {
			t.Errorf("%+v got %+v", tc, p)
		}
	}
}

func TestExplicitAliases(t *testing.T) {
	defer publicationFailure(t)
	for _, key := range []string{"publish_date", "publishDate", "published_at", "posted_on", "publicationDate", "date_posted"} {
		var row PublicationAliases
		if err := json.Unmarshal([]byte(`{"`+key+`":"2024-01-03","updated_at":"2025-01-06","created_at":"2023-03-04","startDate":"2025-01-01"}`), &row); err != nil {
			t.Fatal(err)
		}
		p := Posting{}
		row.ApplyDates(&p)
		if p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2024-01-03" {
			t.Errorf("%s %+v", key, p)
		}
	}
}

func TestUnboundPageCannotDateJob(t *testing.T) {
	defer publicationFailure(t)
	for _, body := range []string{
		`<meta property="article:published_time" content="2024-04-12"><h1>News</h1>`,
		`<h1>Data Engineer</h1><section><div>Similar jobs</div><p>Posted: 2022-02-02</p></section>`,
		`<h1>Data Engineer</h1><section><h2>Related vacancies</h2><meta name="datePosted" content="2022-02-02"></section>`,
	} {
		p := Posting{Title: "Data Engineer"}
		p.DetailDates([]byte(body))
		if p.PostedAt != nil {
			t.Errorf("borrowed %v from %s", p.PostedAt, body)
		}
	}
}

func TestLocalPublicationLabels(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ body, day string }{
		{`<h5>Job Post Date</h5><p>August 6, 2015</p>`, "2015-08-06"},
		{`<div class="w"><h2>Posted date:</h2></div><div class="w"><span>21 July 2026</span></div>`, "2026-07-21"},
		{`<div class="posted"><i class="icon"></i> Posted date : 2026-11-25</div>`, "2026-11-25"},
		{`<span><svg></svg>Post Date: <!-- -->22-Dec-2026</span>`, "2026-12-22"},
		{`<p><span>Petal Park, Kochi</span><span>Posted on 2026-11-19</span></p>`, "2026-11-19"},
		{`<p>Posted On: 28/10/2026</p>`, "2026-10-28"},
		{`<p>Published On - 10/28/2026</p>`, "2026-10-28"},
		{`<p>Publication date 08/08/2026</p>`, "2026-08-08"},
		{`<p>Posted on 10/09/2026</p>`, ""},
		{`<p>Posted on 10/09/2026</p><time itemprop="datePosted" datetime="2026-09-10"></time>`, "2026-09-10"},
		{`<p>Posted on 31/02/2026</p>`, ""},
	} {
		p := Posting{Title: "Data Engineer"}
		p.DetailDates([]byte("<h1>Data Engineer</h1>" + tc.body))
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format(time.DateOnly)
		}
		if got != tc.day {
			t.Errorf("%s got %s want %s", tc.body, got, tc.day)
		}
	}
	for _, label := range []string{"post date", "posting date", "posted date", "date posted", "posted", "posted on", "published", "published on", "publication date", "advertised on"} {
		for _, prefix := range []string{"", "Job "} {
			for _, sep := range []string{" : ", " - ", " "} {
				p := Posting{}
				p.LabelledDates(prefix + label + sep + "22-Dec-2026")
				if p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != "2026-12-22" {
					t.Errorf("%s%s%s", prefix, label, sep)
				}
			}
		}
	}
	for _, label := range []string{"closing date", "last date", "updated", "joining date", "walk-in", "valid through", "last posted", "last updated", "application deadline"} {
		p := Posting{}
		p.DetailDates([]byte(`<h1>Data Engineer</h1><div class="posted"><span>Posted:</span><span>` + label + `</span><time datetime="2026-01-02">2026-01-02</time></div>`))
		if p.PostedAt != nil {
			t.Errorf("%s borrowed %v", label, p.PostedAt)
		}
	}
}

func TestRepostOrderAndFallback(t *testing.T) {
	defer publicationFailure(t)
	for _, reverse := range []bool{true, false} {
		a, b := Posting{}, Posting{}
		a.OfferDate("original.firstPublished", "2026-03-01")
		b.OfferDate("label", "2021-03-01")
		if reverse {
			a, b = b, a
		}
		a.MergeDate(b)
		a.OfferDate("careerpage.createdAt", "2010-03-02")
		a.OfferDate("page.datePublished", "2019-03-01")
		a.MergeDate(b)
		if a.PostedAt == nil || a.PostedAt.Year() != 2021 || a.DateConflict || a.DateEvidence != "label+reposted" {
			t.Fatal(a)
		}
	}
}

func TestCreationIsNotGenericPublication(t *testing.T) {
	defer publicationFailure(t)
	p := Posting{Title: "QA Engineer", SourceJobID: "2"}
	p.DetailDates([]byte(`<script type="application/json">{"jobId":"2","title":"QA Engineer","createdAt":"2016-04-02"}</script>`))
	if p.PostedAt != nil {
		t.Fatal(p)
	}
}

func TestAmbiguousPageMetadata(t *testing.T) {
	defer publicationFailure(t)
	for _, body := range []string{
		`<meta property="article:published_time" content="2024-04-12"><h1>Data Engineer</h1><h2>QA Engineer</h2><p>Posted: 2022-02-02</p>`,
		`<h1>Data Engineer</h1><meta itemprop="datePublished" content="2024-04-12"><meta property="article:published_time" content="2024-04-13">`,
	} {
		p := Posting{Title: "Data Engineer"}
		p.DetailDates([]byte(body))
		if p.PostedAt != nil {
			t.Error(body, p)
		}
	}
}

func TestObservedAgesAndJobText(t *testing.T) {
	defer publicationFailure(t)
	now := time.Date(2025, 3, 9, 20, 10, 0, 0, time.UTC)
	for _, tc := range []struct{ text, kind, day, precision string }{
		{"Posted 2 days ago", "posted", "2025-03-08", "day"},
		{"Published 2 weeks ago", "posted", "2025-02-24", "week"},
		{"Posted 30+ Days Ago", "online_since", "2025-02-08", "day"},
		{"Posted 4 hours ago", "posted", "2025-03-09", "day"},
		{"Posted Yesterday", "posted", "2025-03-09", "day"},
		{"Updated 4 days ago", "", "", ""}, {"Posted 99999 days ago", "", "", ""},
		{"Posted 3 days ago\nPosted 8 days ago", "", "", ""},
		{"Posted: 2024-04-10\nPosted: 2024-05-11", "", "", ""}, {"Joining date: 2025-02-01", "", "", ""}, {"Posted: 04/05/2024", "", "", ""},
	} {
		p := Posting{Title: "Engineer", DescriptionPlain: tc.text}
		fact := p.ResolveDate(now)
		if p.PostedAt != nil || tc.kind == "" && fact != nil || tc.kind != "" && (fact == nil || fact.Kind != tc.kind || fact.Date != tc.day || fact.Precision != tc.precision || !fact.Approximate) {
			t.Errorf("%s: %+v", tc.text, fact)
		}
	}
	p := Posting{Title: "Engineer | Posted on 2025-01-02", DescriptionPlain: "Apply by 2025-02-01"}
	if f := p.ResolveDate(now); f == nil || f.Source != "title.label" || f.Date != "2025-01-02" || f.Approximate || p.PostedAt == nil {
		t.Fatalf("%+v", f)
	}
}

func TestCreationOnlyOnJobRecord(t *testing.T) {
	defer publicationFailure(t)
	for _, field := range []string{"createdAt", "created_at"} {
		var a PublicationAliases
		if err := json.Unmarshal([]byte(`{"`+field+`":"2024-02-02","updated_at":"2025-01-01"}`), &a); err != nil {
			t.Fatal(err)
		}
		var p Posting
		a.ApplyDates(&p)
		if f := p.ResolveDate(time.Time{}); p.PostedAt == nil || f == nil || !f.Creation || f.Date != "2024-02-02" {
			t.Fatal(field, f)
		}
		p.OfferDate("datePosted", "2024-02-02")
		if f := p.ResolveDate(time.Time{}); f == nil || f.Creation || f.Source != "datePosted" {
			t.Fatal(field, f)
		}
	}
}

func TestSingleJobMetadataAndUnrelatedCreation(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ body, want string }{
		{`<meta property="article:published_time" content="2023-04-05"><h1>Data Engineer</h1>`, "2023-04-05"},
		{`<meta itemprop="datePublished" content="2023-04-05"><h1>Data Engineer</h1>`, "2023-04-05"},
		{`<meta property="article:modified_time" content="2023-04-05"><h1>Data Engineer</h1>`, ""},
		{`<h1>Data Engineer</h1><script>{"company":{"id":"42","createdAt":"2011-01-02"},"template":{"id":"42","createdAt":"2012-01-02"}}</script>`, ""},
		{`<h1>Data Engineer</h1><script>{"job":{"id":"42","title":"Data Engineer","created_at":"2021-11-20"}}</script>`, "2021-11-20"},
		{`<h1>Data Engineer</h1><script>{"job":{"id":"43","title":"Data Engineer","created_at":"2021-11-20"}}</script>`, ""},
	} {
		p := Posting{Title: "Data Engineer", SourceJobID: "42", ApplyURL: "https://jobs.example/jobs/42"}
		doc, err := html.Parse(strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		p.CareerDates(doc)
		got := ""
		if f := p.ResolveDate(time.Time{}); f != nil {
			got = f.Date
		}
		if got != tc.want {
			t.Errorf("%s got %s want %s", tc.body, got, tc.want)
		}
	}
}

func TestReaderPrecisionPreservesClockAndCalendar(t *testing.T) {
	defer publicationFailure(t)
	for _, tc := range []struct{ raw, precision string }{
		{"2023-08-02", "day"}, {"2023-08-02T15:02:11", "day"}, {"2023-08-02T00:00:00Z", "instant"},
		{"Wed, 02 Aug 2023 00:00:00 GMT", "instant"}, {"1700000000000", "instant"},
	} {
		var p Posting
		p.OfferParsedDate("job.datePosted", tc.raw, PublicationTime(tc.raw))
		if fact := p.ResolveDate(time.Time{}); fact == nil || fact.Precision != tc.precision || fact.Approximate {
			t.Errorf("%s: %+v", tc.raw, fact)
		}
	}
}

func TestCoarseAgesAndStrongerLocalLabels(t *testing.T) {
	defer publicationFailure(t)
	observed := time.Date(2025, 12, 31, 20, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ body, period, precision, kind string }{
		{"Posted 3 years ago", "2023", "year", "posted"},
		{"Posted 3+ years ago", "2023", "year", "online_since"},
		{"Published 2 months ago", "2025-11", "month", "posted"},
	} {
		p := Posting{DescriptionPlain: tc.body}
		fact := p.ResolveDate(observed)
		if fact == nil || p.PostedAt != nil || fact.Date != tc.period || fact.Precision != tc.precision || !fact.Approximate || fact.Kind != tc.kind {
			t.Errorf("%s: %+v", tc.body, fact)
		}
		if f := p.ResolveDate(time.Time{}); f != nil {
			t.Error("unanchored", f)
		}
	}
	for _, source := range []string{"lever.createdAt", "careerpage.createdAt", "created_at"} {
		p := Posting{Title: "Data Engineer", DescriptionPlain: "Posted on 2024-04-02"}
		p.OfferDate(source, "2024-01-22")
		f := p.ResolveDate(observed)
		if f == nil || f.Creation || f.Source != "text.label" || f.Date != "2024-04-02" {
			t.Error(source, f)
		}
	}
}

func publicationFailure(t *testing.T) {
	if t.Failed() {
		fmt.Printf("::error title=%s::Synthetic publication fixture failed\n", t.Name())
	}
}

func TestHeadingDayRespectsFieldSemantics(t *testing.T) {
	for _, tc := range []struct {
		attrs  string
		accept bool
	}{
		{"", true}, {`data-careersite-propertyid="postingStartDate"`, true},
		{`data-careersite-propertyid="postingEndDate"`, false},
		{`itemprop="dateModified"`, false}, {`itemprop="validThrough"`, false},
		{`data-careersite-propertyid="lastModified"`, false},
		{`class="posting-end-date"`, false}, {`class="joining-date"`, false},
	} {
		for _, wrapper := range []bool{false, true} {
			fact := "<span " + tc.attrs + ">2026-08-19</span>"
			if wrapper {
				fact = `<div class="metadata">` + fact + "<span>India</span></div>"
			}
			p := Posting{Title: "Engineer"}
			p.DetailDates([]byte("<h1>Engineer</h1>" + fact))
			if (p.PostedAt != nil) != tc.accept {
				t.Errorf("%s: %v", fact, p.PostedAt)
			}
		}
	}
}

func TestCalendarPublicationLines(t *testing.T) {
	defer publicationFailure(t)
	for _, line := range []string{"📅 Posted on: 21 July 2024", "📆Published — 2024-07-21", "🗓️ Job Posting Date: 21-Jul-2024", "🗓 Date Posted 21/07/2024"} {
		for _, body := range []string{line, line + "\nPosted yesterday", "Published 2 days ago\n" + line} {
			p := Posting{DescriptionPlain: body}
			f := p.ResolveDate(time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC))
			if f == nil || f.Approximate || f.Precision != "day" || f.Date != "2024-07-21" || p.PostedAt == nil {
				t.Errorf("%q: %+v", body, f)
			}
		}
	}
	for _, line := range []string{
		"📅 Last updated: 2024-07-21", "📅 Application deadline: 2024-07-21", "📅 Posted on: 03/04/2024",
		"See 📅 Posted: 2024-07-21", "📅 2024-07-21", "Related jobs\n📅 Posted: 2024-07-21",
		"📅 Posted: 2024-07-21 at another company", "📅 Posted: 2024-07-21 12:30:00Z",
		"📅📅 Posted: 2024-07-21", "📅 Posted: 2024-02-31",
	} {
		p := Posting{DescriptionPlain: line}
		if f := p.ResolveDate(time.Now()); f != nil {
			t.Errorf("%q: %+v", line, f)
		}
	}
	p := Posting{Title: "Software Engineer"}
	p.DetailDates([]byte(`<h1>Software Engineer</h1><p>Posted yesterday</p><p>🗓️ Posted on: 21 July 2024</p>
		<aside>📅 Posted: 2020-01-01</aside><section class="related-jobs"><p>📅 Posted: 2019-01-01</p></section>`))
	if f := p.ResolveDate(time.Now()); f == nil || f.Date != "2024-07-21" || f.Approximate {
		t.Errorf("detail: %+v", f)
	}
}

func TestCalendarNeedsJobScope(t *testing.T) {
	for _, body := range []string{
		"<p>📅 Posted: 2024-07-21</p><h1>Engineer</h1>",
		"<h1>Other</h1><p>📅 Posted: 2024-07-21</p>",
		"<h1>Engineer</h1><h1>Manager</h1><p>📅 Posted: 2024-07-21</p>",
		"<h1>Engineer</h1><h2>Related jobs</h2><p>📅 Posted: 2024-07-21</p>",
		"<h1>Engineer</h1><div class='deadline'>📅 Posted: 2024-07-21</div>",
	} {
		p := Posting{Title: "Engineer"}
		p.DetailDates([]byte(body))
		if f := p.ResolveDate(time.Now()); f != nil {
			t.Errorf("%s: %+v", body, f)
		}
	}
}
