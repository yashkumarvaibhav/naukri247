package careerpage

import (
	"fmt"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func checkReadDay(t *testing.T, p platform.Posting, want string) {
	t.Helper()
	f := p.ResolveDate(time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC))
	if want == "" {
		if f == nil && p.PostedAt == nil {
			return
		}
	} else if f != nil && f.Date == want && f.Precision == "day" && f.Kind == "posted" &&
		!f.Approximate && f.ObservedAt == "" && p.PostedAt != nil && p.PostedAt.UTC().Format(time.RFC3339) == want+"T00:00:00Z" {
		return
	}
	fmt.Printf("::error title=%s::wanted day %q, got %+v\n", t.Name(), want, f)
	t.Errorf("publication %v, fact %+v, want %q", p.PostedAt, f, want)
}

func TestReadDetailPublicationFields(t *testing.T) {
	const list = `<a href="/jobs/data-engineer">Data Engineer</a>`
	const url = "https://jobs.lilac.example/jobs/data-engineer"
	const brand = `<h1>Careers</h1><h2>Data Engineer</h2>`
	const field = `<details><summary>Overview</summary><div>Publication Date:</div><div>21-Jul-2024</div></details>`
	const generic = `<h1>Job Details</h1>`
	const title = `<tr><th>Job Title</th><td>Data Engineer</td></tr>`
	const other = `<tr><td>Job Title:</td><td>Cloud Architect</td></tr>`
	const dateRow = `<tr><td>Posting Date</td><td>21-07-2024</td></tr>`
	for _, tc := range []struct{ name, body, day string }{
		{"disclosure", brand + field, "2024-07-21"},
		{"secondary heading", `<h1>Careers</h1><h4>Data Engineer</h4><details><summary>Details</summary><div>Posted on</div><div>21-Sept-2024</div></details>`, "2024-09-21"},
		{"split reference", brand + `<div>Job Code: 123-45-678 | Published on:</div><div>21-07-2024</div>`, "2024-07-21"},
		{"text month", brand + `<details open><summary>Details</summary><div>Published on</div><div>21st-July-2024</div></details>`, "2024-07-21"},
		{"table", generic + "<table>" + title + dateRow + "</table>", "2024-07-21"},
		{"reference", brand + `<p>Posted 3 months ago</p><p>Job Code: 123-45-678 | Posted on: 21-07-2024</p>`, "2024-07-21"},
		{"order", brand + `<p>Job Code: 123-45-678 | Posted: 03-04-2024</p>`, ""},
		{"invalid ordinal", brand + `<p>Published on: 11st-July-2024</p>`, ""},
		{"no delimiter", brand + `<p>Job Code: 123-45-678 Posted: 21-07-2024</p>`, ""},
		{"unrelated ID", brand + `<p>Customer ID: 123-45-678 | Posted: 21-07-2024</p>`, ""},
		{"wrong title", generic + "<table>" + other + dateRow + "</table>", ""},
		{"competing rows", generic + "<table>" + title + dateRow + other + "</table>", ""},
		{"distinct tables", generic + "<table>" + title + "</table><table>" + dateRow + "</table>", ""},
		{"hidden title", generic + `<table><tbody hidden>` + title + "</tbody><tbody>" + dateRow + "</tbody></table>", ""},
		{"related", brand + `<section class="related-jobs">` + field + "</section>", ""},
		{"hidden", brand + `<div aria-hidden="true">` + field + "</div>", ""},
		{"deadline", brand + `<details><div>Published on</div><div class="deadline">21-Jul-2024</div></details>`, ""},
		{"competing heading", brand + `<h3>Senior Data Engineer</h3>` + field, ""},
		{"unmatched", generic + field, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(t, "links", list, map[string]string{url: "<main>" + tc.body + "<p>" + proof + "</p></main>"})
			reportRoster(t, &r)
			if r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Data Engineer" ||
				r.Postings[0].ApplyURL != url || r.Postings[0].SharedApply || !r.Postings[0].ScopedDates {
				t.Fatal("detail selection changed")
			}
			checkReadDay(t, r.Postings[0], tc.day)
		})
	}
}

func TestReadInlinePublicationFields(t *testing.T) {
	const card = `<article><h2>Data Engineer</h2><p>Requirements: Go. Apply now</p><strong>Posted on:</strong></article>`
	const next = `<article><h2>Data Engineer</h2><p>Requirements: SQL. Apply now</p><p>Published yesterday</p><p><strong>Job Posting Date:</strong> 21 July, 2024</p></article>`
	const last = `<article><h2>Backend Engineer</h2><p>Requirements: Java. Apply now</p><div hidden><strong>Posted:</strong> 22 July, 2024</div></article>`
	r := parse(t, "page", card+next+last, nil)
	reportRoster(t, &r)
	if r.Truncated || len(r.Postings) != 3 {
		t.Fatal("inline roster")
	}
	a, b, c := r.Postings[0], r.Postings[1], r.Postings[2]
	if !a.SharedApply || !b.SharedApply || !c.SharedApply || a.ApplyURL != base || b.ApplyURL != base || c.ApplyURL != base ||
		a.Title != "Data Engineer" || a.Title != b.Title || c.Title != "Backend Engineer" ||
		b.SourceJobID != digest(a.SourceJobID, clean(b.DescriptionPlain)) {
		t.Error("changed section identity or shared link")
	}
	checkReadDay(t, a, "")
	checkReadDay(t, b, "2024-07-21")
	checkReadDay(t, c, "")
}

func TestReadCachedInlineBodyCannotSupplyDay(t *testing.T) {
	list := actionCard("Data Engineer", "/careers/data-engineer", "Apply")
	const detail = "<h1>Data Engineer</h1><p>Responsibilities: Operate the river pipeline.</p>"
	var saved platform.Posting
	calls := 0
	src := Source{Known: func(p *platform.Posting) bool {
		if p.ListSignature == "" || p.ListSignature != saved.ListSignature {
			return false
		}
		p.ApplyURL, p.SharedApply = saved.ApplyURL, saved.SharedApply
		return true
	}}
	for pass := range 2 {
		r, err := src.read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(list), nil
			}
			calls++
			return []byte(detail), nil
		})
		if err != nil || r.Truncated || len(r.Postings) != 1 || calls != 1 {
			t.Fatal(pass, err, calls)
		}
		p := r.Postings[0]
		if p.SharedApply || p.NeedsDetail != (pass == 1) {
			t.Fatal("expected a verified detail then signature reuse")
		}
		saved = p
		// A reused description has lost all its HTML job boundaries.
		p.DescriptionPlain = "Job Code: 123-45-678 | Posted on: 21-07-2024"
		checkReadDay(t, p, "")
	}
}
