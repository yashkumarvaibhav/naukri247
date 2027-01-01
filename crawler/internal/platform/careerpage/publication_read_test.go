package careerpage

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func checkReadDay(t *testing.T, p platform.Posting, want string) {
	t.Helper()
	checkReadSource(t, p, want, "label")
}

func checkReadSource(t *testing.T, p platform.Posting, want, source string) {
	t.Helper()
	f := p.ResolveDate(time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC))
	if want == "" {
		if f == nil && p.PostedAt == nil {
			return
		}
	} else if f != nil && f.Date == want && f.Source == source && f.Precision == "day" && f.Kind == "posted" &&
		!f.Approximate && f.ObservedAt == "" && p.PostedAt != nil && p.PostedAt.UTC().Format(time.RFC3339) == want+"T00:00:00Z" {
		return
	}
	fmt.Printf("::error title=%s::wanted day %q, got %+v\n", t.Name(), want, f)
	t.Errorf("publication %v, fact %+v, want %q %q", p.PostedAt, f, want, source)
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
	const ref = "JOB-123-45-678"
	const posted = "Posted on: 21-07-2024"
	const line = "<p>" + ref + " · " + posted + "</p>"
	pad := "\n" + strings.Repeat(" \t", 1024)
	disclosure := func(value string) string {
		return `<details><summary>Overview</summary><div>Publication Date:</div><div>` + pad + value + pad + `</div></details>`
	}
	indented := disclosure("21-Jul-2024")
	for _, tc := range []struct{ name, body, day string }{
		{"indented disclosure", brand + indented, "2024-07-21"},
		{"indented wrapper", brand + disclosure("<span>21-07-2024</span>"), "2024-07-21"},
		{"over budget padding", brand + disclosure(strings.Repeat(" ", 128<<10)+"21-Jul-2024"), ""},
		{"over budget nodes", brand + disclosure(strings.Repeat("<span></span>", 70)+"21-Jul-2024"), ""},
		{"long punctuation", brand + disclosure("21-Jul-2024"+strings.Repeat(".", 181)), ""},
		{"huge value", brand + disclosure("21-Jul-2024"+strings.Repeat("x", 128<<10)), ""},
		{"multiline value", brand + disclosure("21 July\n2024"), ""},
		{"fragmented value", brand + disclosure("<span>21 July</span>\n<span>2024</span>"), ""},
		{"extra value", brand + disclosure("21-Jul-2024\n22-Jul-2024"), ""},
		{"indented edit", brand + disclosure(`<span itemprop="dateModified">21-Jul-2024</span>`), ""},
		{"indented hidden", brand + disclosure(`<span hidden>21-Jul-2024</span>`), ""},
		{"indented ambiguous", brand + disclosure("03-04-2024"), ""},
		{"indented invalid", brand + disclosure("31-Feb-2024"), ""},
		{"bare job reference", brand + "<p>Posted yesterday</p>" + line, "2024-07-21"},
		{"attached job reference", brand + "<div>JOB123-456 | Posted: 21-07-2024</div>", "2024-07-21"},
		{"missing separator", brand + "<p>" + ref + " " + posted + "</p>", ""},
		{"other prefix", brand + "<p>CASE-123-45-678 · " + posted + "</p>", ""},
		{"bare numbers", brand + "<p>123-45-678 · " + posted + "</p>", ""},
		{"single number", brand + "<p>JOB-123 · " + posted + "</p>", ""},
		{"too many parts", brand + "<p>JOB-1-2-3-4-5 · " + posted + "</p>", ""},
		{"oversized part", brand + "<p>JOB-123-123456789012345678901 · " + posted + "</p>", ""},
		{"prose prefix", brand + "<p>See " + ref + " · " + posted + "</p>", ""},
		{"prose suffix", brand + "<p>" + ref + " · " + posted + " for candidates</p>", ""},
		{"split after label", brand + "<p>" + ref + " · Posted:\n21-07-2024</p>", ""},
		{"split date nodes", brand + "<p>" + ref + " · Posted: 21 July<span>2024</span></p>", ""},
		{"split after reference", brand + "<div>" + ref + " · Posted:</div><div>21-07-2024</div>", ""},
		{"ambiguous reference day", brand + "<p>" + ref + " · Posted: 03-04-2024</p>", ""},
		{"month first reference", brand + "<p>" + ref + " · Posted: 07/21/2024</p>", ""},
		{"day first reference", brand + "<p>" + ref + " · Posted: 21/07/2024</p>", "2024-07-21"},
		{"invalid reference day", brand + "<p>" + ref + " · Posted: 31-02-2024</p>", ""},
		{"edited reference", brand + "<p>" + ref + " · Updated: 21-07-2024</p>", ""},
		{"hidden reference", brand + `<div style="display:none">` + line + "</div>", ""},
		{"no identity", generic + line + indented, ""},
		{"competing roles", brand + line + indented + "<h3>Senior Data Engineer</h3>", ""},
		{"nested card", brand + "<article><h3>Cloud Architect</h3>" + line + indented + "</article>", ""},
		{"other table", generic + "<table>" + other + "<tr><td>" + line + indented + "</td></tr></table>", ""},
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
				r.Postings[0].ApplyURL != url || r.Postings[0].SourceJobID != url || r.Postings[0].SharedApply || !r.Postings[0].ScopedDates {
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
		p.DescriptionPlain = "Job Code: 123-45-678 | Posted on: 21-07-2024\nJOB-123-45-678 · Posted on: 21-07-2024"
		checkReadDay(t, p, "")
	}
}
