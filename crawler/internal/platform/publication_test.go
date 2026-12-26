package platform

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPublicationEvidence(t *testing.T) {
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
	if !p.DateConflict || p.PostedAt != nil {
		t.Fatal(p)
	}
	p.OfferDate("original.firstPublished", "2016-02-29")
	if p.DateConflict || p.PostedAt == nil || p.PostedAt.UTC().Format(time.DateOnly) != "2016-02-29" {
		t.Fatal(p)
	}
}

func TestScopedHTMLDates(t *testing.T) {
	for _, tc := range []struct{ body, day string }{
		{`<meta itemprop="datePosted" content="2022-01-03">`, "2022-01-03"},
		{`<span class="posted"><time datetime="2022-01-04"></time></span>`, "2022-01-04"},
		{`<script type="application/json">{"jobs":[{"id":"44","datePosted":"2021-12-01"},{"id":"42","datePosted":"2022-01-05"}]}</script>`, "2022-01-05"},
		{`<script>window.job = {"jobId":"42","postedOn":"2023-01-06"};</script>`, "2023-01-06"},
		{`<aside>Posted on 2023-01-01</aside><p>Closing date: 2023-11-01</p><time datetime="2023-06-01">Apply by</time>`, ""},
		{`<h1>Other Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, ""},
		{`<h1>Data Engineer</h1><div class="metadata"><span>2022-03-04</span></div>`, "2022-03-04"},
		{`<meta name="datePosted" content="2024-10-01"><p>Posted: 2023-10-03</p>`, ""},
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
	const h = `<h1 class="text-2xl">Data Engineer</h1>`
	const pushes = `<script>self.__next_f.push([1,"7:{\"title\":\"Data Engineer\",\"slug\":\"data-engineer\",\"publish_"])</script><script>self.__next_f.push([1,"date\":\"2026-08-19\",\"updated_at\":\"2026-11-01\"}\n"])</script>`
	for _, tc := range []struct{ body, want string }{
		{h + `<p class="text-sm mb-6">2026-08-19</p><div>Category</div>`, "2026-08-19"},
		{h + "<p>Starts 2026-08-19</p><p>2026-08-19</p>", ""},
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
	for _, tc := range []struct{ a, b, want string }{
		{"2025-03-01", "2025-02-28", "2025-02-28"},
		{"2025-03-01T00:30:00+05:30", "2025-02-28T21:00:00Z", "2025-02-28"},
		{"2025-03-01T02:30:00Z", "2025-02-28T21:00:00Z", ""},
		{"2025-03-01", "2025-02-27", ""},
	} {
		p := Posting{}
		p.OfferDate("label", tc.a)
		p.OfferDate("label", tc.b)
		if tc.want == "" && (!p.DateConflict || p.PostedAt != nil) || tc.want != "" && (p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != tc.want) {
			t.Errorf("%+v got %+v", tc, p)
		}
	}
}

func TestExplicitAliases(t *testing.T) {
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
	for _, body := range []string{
		`<meta property="article:published_time" content="2024-04-12"><h1>News</h1>`,
		`<h1>Data Engineer</h1><section><div>Similar jobs</div><p>Posted: 2022-02-02</p></section>`,
		`<h1>Data Engineer</h1><section><h2>Related vacancies</h2><meta name="datePosted" content="2022-02-02"></section>`,
		`<h1>Data Engineer</h1><p>Published: 2020-01-01</p><p>Posted: 2020-02-03</p><meta property="article:published_time" content="2022-03-04">`,
	} {
		p := Posting{Title: "Data Engineer"}
		p.DetailDates([]byte(body))
		if p.PostedAt != nil {
			t.Errorf("borrowed %v from %s", p.PostedAt, body)
		}
	}
}
