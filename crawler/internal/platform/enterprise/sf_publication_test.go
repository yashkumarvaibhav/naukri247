package enterprise

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestSFDateBoundaries(t *testing.T) {
	const prop = `<span data-careersite-propertyid="jobPostingDate">2023-06-04</span>`
	const label = `<span class="joblayouttoken-label">Posting Start Date:</span>`
	const script = `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","datePosted":"2023-06-04",`
	for _, tc := range []struct{ name, html string }{
		{"hidden descendant", `<span itemprop="datePosted"><b hidden>2023-06-04</b></span>`},
		{"hidden value", label + `<span aria-hidden="true">2023-06-04</span>`},
		{"hidden label", `<span hidden class="joblayouttoken-label">Posting Start Date:</span><span>2023-06-04</span>`},
		{"hidden script", `<div style="display: none !important">` + script + `"jobId":"7"}</script></div>`},
		{"related label", `<section class="recommended-jobs">` + label + `<span>2023-06-04</span></section>`},
		{"related heading", `<h2>Similar jobs</h2>` + prop},
		{"competing heading", `<h2>Data Engineer</h2>` + prop},
		{"related script", `<aside>` + script + `"jobId":"7"}</script></aside>`},
		{"other card", `<article><a href="/job/Software-Engineer/99/">Software Engineer</a>` + prop + `</article>`},
		{"other id", `<div data-job-id="99"><time itemprop="datePosted" datetime="2023-06-04"></time></div>`},
		{"different host", script + `"url":"https://elsewhere.test/job/Software-Engineer/7/"}</script>`},
		{"url and id disagree", script + `"url":"/job/Software-Engineer/7/","jobId":99}</script>`},
		{"identifier object", script + `"identifier":{"@type":"PropertyValue","value":"R99"}}</script>`},
		{"conflicting requisition", script + `"jobReqId":"R99","jobId":"7"}</script>`},
		{"matching id different job title", script + `"jobTitle":"Data Analyst","jobId":"7"}</script>`},
		{"embedded other job", `<script>window.data={"job":{"jobId":99,"dates":{"jobTitle":"Software Engineer","publishedAt":"2023-06-04"}}}</script>`},
		{"graph alias", `<script type="application/ld+json">{"@graph":[{"@type":"JobPosting","title":"Software Engineer","url":"/job/Engineer/99/","firstPublishedAt":"2023-06-04"}]}</script>`},
		{"anonymous conflict", `<script type="application/ld+json">{"@type":"JobPosting","url":"/job/Engineer/99/","datePosted":"2023-06-04"}</script>`},
		{"ambiguous scripts", `<script type="application/ld+json">{"@type":"JobPosting","datePosted":"2023-06-04"}</script><script type="application/ld+json">{"@type":"JobPosting","datePosted":"2023-06-05"}</script>`},
		{"embedded conflict", `<script>window.data={"jobTitle":"Software Engineer","jobId":99,"url":"/job/Software-Engineer/7/","publishedAt":"2023-06-04"}</script>`},
		{"embedded related", `<script>window.data={"relatedJobs":[{"@type":"JobPosting","title":"Software Engineer","jobId":7,"datePosted":"2023-06-04"}]}</script>`},
		{"ambiguous anonymous graph", `<script type="application/ld+json">[{"@type":"JobPosting","datePosted":"2023-06-04"},{"@type":"JobPosting","title":"Other"}]</script>`},
		{"related markup and label", `<div class="related-jobs"><span itemprop="title">Data Engineer</span><p>Posted on 2023-06-04</p></div>`},
		{"unmatched page title", `<script type="application/ld+json">{"@type":"JobPosting","title":"Data Engineer","jobId":"7","datePosted":"2023-06-04"}</script>`},
		{"canonical conflict", `<link rel="canonical" href="/job/Engineer/99/">` + prop},
		{"hidden locale", `<link hidden rel="canonical" href="/job/Engineer/7-en_IN/"><span data-careersite-propertyid="postingStartDate">03/04/2023</span>`},
		{"other card member", `<article itemscope itemtype="https://schema.org/JobPosting"><link itemprop="url" href="/job/Engineer/99/">` + prop + `</article>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{SourceJobID: "7", Title: "Software Engineer", RequisitionID: "R7", ApplyURL: "https://jobs.fable.test/job/Software-Engineer/7/"}
			p.OfferDate("sf.jobDate", "2024-01-15")
			if err := htmlDetail([]byte(`<h1>Software Engineer</h1><p itemprop="description">Build APIs</p>`+tc.html), &p); err != nil {
				t.Fatal(err)
			}
			f := p.ResolveDate(time.Time{})
			if f == nil || f.Source != "sf.jobDate" || f.Date != "2024-01-15" || p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != f.Date {
				t.Errorf("foreign evidence altered list date: %+v %v", f, p.PostedAt)
			}
		})
	}
}

func TestSFVerifiedDateFields(t *testing.T) {
	for _, tc := range []struct{ name, html, want, precision string }{
		{"year content", `<meta data-careersite-propertyid="jobPostingDate" content="2023">`, "2023", "year"},
		{"month datetime", `<time data-careersite-propertyid="postingStartDate" datetime="2023-09"></time>`, "2023-09", "month"},
		{"full before period", `<time data-careersite-propertyid="postingStartDate" content="2023" datetime="2023-09-04"></time>`, "2023-09-04", "day"},
		{"visible beside hidden", `<span hidden itemprop="datePosted">2020-01-01</span><span itemprop="datePosted" lang="en-US">03/04/2024</span>`, "2024-03-04", "day"},
		{"single anonymous month", `<script type="application/ld+json">{"@type":"JobPosting","datePosted":"2023-10"}</script>`, "2023-10", "month"},
		{"unique matching title", `<script type="application/ld+json">[{"@type":"JobPosting","title":"Software Engineer","datePosted":"2024-06-01"},{"@type":"JobPosting","title":"Data Analyst","datePosted":"2023-01-03"}]</script>`, "2024-06-01", "day"},
		{"title and requisition", `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","identifier":"R7","datePosted":"2024-02-12"}</script>`, "2024-02-12", "day"},
		{"visible metadata", `<meta property="article:published_time" content="2024-06-01">`, "2024-06-01", "day"},
		{"matching graph", `<script type="application/ld+json">{"@graph":[{"@type":"JobPosting","title":"Software Engineer","url":"/job/Engineer/99/","datePosted":"2020-02-01"},{"@type":"JobPosting","title":"Software Engineer","url":"/job/Engineer/7-en_GB/","identifier":{"value":"R7"},"datePosted":"2024-06-01"}]}</script>`, "2024-06-01", "day"},
		{"matched state", `<script>window.data={"jobTitle":"Software Engineer","jobId":7,"publishedAt":"2024-06-01"}</script>`, "2024-06-01", "day"},
		{"visible label", `<div>Posted on 2024-06-01</div>`, "2024-06-01", "day"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{SourceJobID: "7", Title: "Software Engineer", RequisitionID: "R7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/"}
			if err := htmlDetail([]byte(`<h1>Software Engineer</h1>`+tc.html+`<p itemprop="description">Build tools</p>`), &p); err != nil {
				t.Fatal(err)
			}
			f := p.ResolveDate(time.Time{})
			if f == nil || f.Date != tc.want || f.Precision != tc.precision || f.Kind != "posted" || f.Approximate || f.ObservedAt != "" ||
				(p.PostedAt != nil) != (tc.precision == "day") {
				t.Fatalf("stamp %v fact %+v", p.PostedAt, f)
			}
		})
	}
}

func TestSFForwardPublicationIdentity(t *testing.T) {
	b := platform.Board{Token: "jobs.fable.test"}
	p := platform.Posting{SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Pune-Software-Engineer/7/"}
	final := "https://jobs.fable.test/brand/job/Software-Engineer/88-en_GB/"
	err := sfDetail(b, &p, func(string, []byte) ([]byte, error) {
		return []byte(`<h1>Software Engineer</h1><p itemprop="description">Build tools</p>
		<script type="application/ld+json">[{"@type":"JobPosting","title":"Software Engineer","url":"/brand/job/Software-Engineer/88/","jobId":88,"datePosted":"02/03/2024"},
		{"@type":"JobPosting","title":"Software Engineer","url":"/job/Software-Engineer/99/","datePosted":"2020-02-03"}]</script>`), nil
	}, &final)
	f := p.ResolveDate(time.Time{})
	if err != nil || p.ApplyURL != final || p.SourceJobID != "7" || p.RequisitionID != "88" || f == nil || f.Date != "2024-03-02" {
		t.Fatalf("forward err %v, job %s, req %s, date %+v", err, p.SourceJobID, p.RequisitionID, f)
	}
}

func TestSFClassicDateScope(t *testing.T) {
	for _, extra := range []string{`<span class="jobDate" hidden>Jan 2, 2020</span>`,
		`<span class="related-jobs"><span class="jobDate">Jan 2, 2020</span></span>`,
		`<a href="/job/Other/88/"><span class="jobDate">Jan 2, 2020</span></a>`} {
		result, err := classic([]byte(`Results 1 - 1 of 1<table><tr><td><a href="/job/Engineer/7/">Software Engineer</a>
			<span class="jobDate">Jan 2, 2024</span>`+extra+`</td></tr></table>`), "https://jobs.fable.test", 0)
		if err != nil || len(result.rows) != 1 || result.rows[0].PostedAt == nil || result.rows[0].PostedAt.Format(time.DateOnly) != "2024-01-02" {
			t.Errorf("%s: got %+v %v", extra, result.rows, err)
		}
	}
}

func TestSFDateContainers(t *testing.T) {
	const title = `<h1>Software Engineer</h1>`
	const day = `<time itemprop="datePosted" datetime="2024-05-16"></time>`
	const other = `<a href="/job/Analyst/99/">Data Analyst</a>`
	const earlier = `<span data-careersite-propertyid="postingStartDate">2020-01-01</span>`
	const matching = `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","url":"/job/Engineer/7/","datePosted":"2024-05-16"}</script>`
	for _, tc := range []struct{ name, body string }{
		{"later job navigation", `<div>` + title + day + other + earlier + `</div>`},
		{"earlier navigation", `<section>` + other + earlier + title + day + `</section>`},
		{"nested main", `<div>` + other + earlier + `<main>` + title + day + `</main></div>`},
		{"same role after related", `<div><h2>Related jobs</h2>` + earlier + title + day + `</div>`},
		{"hiring manager", title + `<h2>Meet the hiring manager</h2>` + day},
		{"description heading", title + `<section><h3>What you will do as an engineer</h3><p>Posted on 2024-05-16</p></section>`},
		{"hidden heading", title + `<div><h2 hidden>Data Engineer</h2>` + day + `</div>`},
		{"nested other card", title + day + `<article><h3>` + other + `</h3>` + earlier + `</article>`},
		{"independent script", title + `<h2>Related jobs</h2>` + earlier + matching},
		{"matching sibling", title + `<section><h2>Data Engineer</h2>` + earlier + `</section>` + day},
		{"hidden link", title + `<div><a hidden href="/job/Analyst/99/">Data Analyst</a>` + day + `</div>`},
		{"other wrapper ID", title + `<script>window.state={"id":"page","job":{"jobTitle":"Software Engineer","jobId":"7","datePosted":"2024-05-16"}}</script>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{Title: "Software Engineer", SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/"}
			if err := htmlDetail([]byte(tc.body+`<p itemprop="description">Build tools</p>`), &p); err != nil {
				t.Fatal(err)
			}
			f := p.ResolveDate(time.Time{})
			if f == nil || f.Date != "2024-05-16" || f.Precision != "day" || p.PostedAt == nil || p.PostedAt.Format(time.DateOnly) != f.Date {
				t.Fatalf("selected day lost or contaminated: %+v %v", f, p.PostedAt)
			}
		})
	}
}

func TestSFNestedSameTitleCard(t *testing.T) {
	const title = `<h1>Software Engineer</h1>`
	const selected = `<time itemprop="datePosted" datetime="2024-05-16"></time>`
	const link = `<a href="/job/Software-Engineer/99/">Software Engineer</a>`
	const heading = `<h3><span>` + link + `</span></h3>`
	const field = `<span data-careersite-propertyid="postingStartDate">2020-01-02</span>`
	const card = `<article>` + heading + field + `</article>`
	const current = `<article><h3><a href="/job/Engineer/7-en_GB/">Software Engineer</a></h3>` + selected + `</article>`
	for _, tc := range []struct {
		name, body string
		dated      bool
	}{
		{"missing selected day", title + card, false},
		{"present selected day", title + selected + card, true},
		{"field before link", title + `<article>` + field + heading + `</article>`, false},
		{"nested card label", title + `<div class="job-card"><div><strong>` + link + `</strong></div><p>Posted on 2020-01-02</p></div>`, false},
		{"list item period", title + `<ul><li><div>` + link + `</div><meta itemprop="datePosted" content="2020-01"></li></ul>`, false},
		{"heading and sibling field", title + `<div>` + heading + field + `</div>`, false},
		{"wrapped heading", title + `<section><div>` + heading + `</div>` + field + `</section>`, false},
		{"wrapped link", title + `<div><span>` + link + `</span>` + field + `</div>`, false},
		{"card title with icon", title + `<article><div><i></i>` + link + `</div>` + field + `</article>`, false},
		{"card title with location", title + `<article><div>` + heading + `<span>Pune</span></div>` + field + `</article>`, false},
		{"nested same title h1", title + `<article><h1>` + link + `</h1>` + field + `</article>`, false},
		{"card script", title + `<article>` + heading + `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","datePosted":"2020-01-02"}</script></article>`, false},
		{"next to selected card", title + `<section>` + card + current + `</section>`, true},
		{"selected after card", title + card + selected, true},
		{"navigation in wrapper", `<article>` + title + `<nav>` + heading + `</nav>` + selected + `</article>`, true},
		{"navigation before heading", `<div><div>` + link + `</div>` + title + selected + `</div>`, true},
		{"navigation after heading", `<article>` + title + selected + `<div>` + link + `</div></article>`, true},
		{"nested navigation", title + `<div><div role="navigation">` + link + `</div>` + selected + `</div>`, true},
		{"next job navigation", title + `<div>` + selected + `<span><a rel="next" href="/job/Software-Engineer/99/">Next job</a></span></div>`, true},
		{"nearby link", title + `<div>` + selected + `<a href="/job/Analyst/99/">Other vacancy</a></div>`, true},
		{"named next link", title + `<div>` + selected + `<span><a rel="next" href="/job/Software-Engineer/99/">Software Engineer</a></span></div>`, true},
		{"separate cards in main article", `<article>` + title + selected + `<div class="job-card">` + heading + field + `</div></article>`, true},
		{"independent sibling wrappers", title + `<div><div>` + heading + field + `</div><div>` + selected + `</div></div>`, true},
		{"hidden link", title + `<article><h3 hidden>` + link + `</h3>` + selected + `</article>`, true},
		{"separate heading", title + `<h2>Meet the hiring manager</h2>` + selected + card, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{Title: "Software Engineer", SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/"}
			if err := htmlDetail([]byte(tc.body+`<p itemprop="description">Build tools</p>`), &p); err != nil {
				t.Fatal(err)
			}
			f := p.ResolveDate(time.Time{})
			if !tc.dated {
				if f != nil || p.PostedAt != nil {
					t.Errorf("job 7 borrowed job 99 evidence: %+v %v", f, p.PostedAt)
				}
				return
			}
			want := platform.DateFact{Kind: "posted", Source: "sf.datePosted", Date: "2024-05-16", Precision: "day"}
			if f == nil || *f != want || p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-05-16T00:00:00Z" {
				t.Errorf("job 7 date lost or changed: %+v %v", f, p.PostedAt)
			}
		})
	}
}

func TestSFPlainLocationWrapper(t *testing.T) {
	const title = `<h1>Software Engineer</h1>`
	const own = `<time itemprop="datePosted" datetime="2024-05-16"></time>`
	const link = `<a href="/job/Software-Engineer/99/">Software Engineer</a>`
	const group = `<div>` + link + `<span>Pune</span></div>`
	const field = `<span data-careersite-propertyid="postingStartDate">2020-01-02</span>`
	const after = `<div>` + group + field + `</div>`
	const before = `<div>` + field + group + `</div>`
	const current = `<div><div><a href="/job/Engineer/7-en_GB/">Software Engineer</a><span>Delhi</span></div>` + own + `</div>`
	for _, tc := range []struct {
		name, body string
		dated      bool
	}{
		{"missing date after group", title + after, false},
		{"missing date before group", title + before, false},
		{"selected first date after group", title + own + after, true},
		{"selected first date before group", title + own + before, true},
		{"selected last date after group", title + after + own, true},
		{"selected last date before group", title + before + own, true},
		{"location before nested title", title + `<section><div><div>Pune</div><h3>` + link + `</h3></div><div><p>Posted on 2020-01-02</p></div></section>`, false},
		{"month", title + `<div>` + group + `<meta itemprop="datePosted" content="2020-01"></div>`, false},
		{"separate cards selected first", title + `<section>` + current + after + `</section>`, true},
		{"separate cards selected last", title + `<section>` + before + current + `</section>`, true},
		{"separate undated card", title + `<section>` + group + current + `</section>`, true},
		{"navigation", title + `<div><nav>` + group + `</nav>` + own + `</div>`, true},
		{"navigation after", title + `<div>` + own + `<div role="navigation">` + group + `</div></div>`, true},
		{"heading after group", `<div>` + group + title + own + `</div>`, true},
		{"hidden group", title + `<div><div hidden>` + group + `</div>` + own + `</div>`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{Title: "Software Engineer", SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/"}
			if err := htmlDetail([]byte(tc.body+`<p itemprop="description">Build tools</p>`), &p); err != nil {
				t.Fatal(err)
			}
			f := p.ResolveDate(time.Time{})
			if !tc.dated {
				if f != nil || p.PostedAt != nil {
					t.Errorf("job 7 borrowed job 99 evidence: %+v %v", f, p.PostedAt)
				}
				return
			}
			want := platform.DateFact{Kind: "posted", Source: "sf.datePosted", Date: "2024-05-16", Precision: "day"}
			if f == nil || *f != want || p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-05-16T00:00:00Z" {
				t.Errorf("selected day lost or contaminated: %+v %v", f, p.PostedAt)
			}
		})
	}
}

// Adding a non-publication node cannot change who owns the adjacent field.
func TestSFWrapperDateOwnership(t *testing.T) {
	const title = `<h1>Software Engineer</h1>`
	const link = `<a href="/job/Software-Engineer/99/">Software Engineer</a><span>Pune</span>`
	const foreign = `<span data-careersite-propertyid="postingStartDate">2020-01-02</span>`
	const own = `<time itemprop="datePosted" datetime="2024-05-16"></time>`
	const current = `<div><a href="/job/Engineer/7-en_GB/">Software Engineer</a>` + own + `</div>`
	const structured = `<script type="application/ld+json">{"@type":"JobPosting","jobId":7,"title":"Software Engineer","datePosted":"2024-05-16"}</script>`
	check := func(t *testing.T, body, source string) {
		t.Helper()
		p := platform.Posting{Title: "Software Engineer", SourceJobID: "7", ApplyURL: "https://jobs.fable.test/job/Engineer/7/"}
		if err := htmlDetail([]byte(title+body+`<p itemprop="description">Build tools</p>`), &p); err != nil {
			t.Fatal(err)
		}
		f := p.ResolveDate(time.Time{})
		if source == "" {
			if f != nil || p.PostedAt != nil || p.DateConflict {
				t.Errorf("foreign evidence reached job 7: %+v %v conflict=%t", f, p.PostedAt, p.DateConflict)
			}
			return
		}
		want := platform.DateFact{Kind: "posted", Source: source, Date: "2024-05-16", Precision: "day"}
		if f == nil || *f != want || p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-05-16T00:00:00Z" {
			t.Errorf("selected evidence changed: %+v %v, want %+v", f, p.PostedAt, want)
		}
	}
	for _, extra := range []struct{ name, html string }{
		{"baseline", ""},
		{"metadata", `<meta itemprop="employmentType" content="FULL_TIME">`},
		{"edit", `<meta itemprop="dateModified" content="2023-04-05">`},
		{"script", `<script type="application/json">{"department":"Engineering"}</script>`},
		{"organization", `<script type="application/ld+json">{"@type":"Organization","name":"Fable"}</script>`},
		{"description", `<p>Keep the release date up to date and track published reports.</p>`},
		{"style class", `<span class="posting-location">India</span>`},
		{"deadline", `<time itemprop="validThrough" datetime="2025-06-01"></time>`},
	} {
		group := `<div>` + link + extra.html + `</div>`
		for _, order := range []struct{ name, fields string }{
			{"before", foreign + group}, {"after", group + foreign},
		} {
			card := `<div>` + order.fields + `</div>`
			t.Run(extra.name+"/"+order.name+"/missing", func(t *testing.T) { check(t, card, "") })
			t.Run(extra.name+"/"+order.name+"/present", func(t *testing.T) { check(t, own+card, "sf.datePosted") })
		}
	}
	const noise = `<meta itemprop="jobLocation" content="Pune"><script>window.page={"theme":"blue"}</script>`
	const group = `<div>` + link + noise + `</div>`
	const card = `<div>` + group + foreign + `</div>`
	for _, tc := range []struct{ name, body, source string }{
		{"separate first", `<section>` + current + card + `</section>`, "sf.datePosted"},
		{"separate last", `<section>` + card + current + `</section>`, "sf.datePosted"},
		{"navigation", `<div><nav>` + group + `</nav>` + own + `</div>`, "sf.datePosted"},
		{"structured sibling", card + structured, "datePosted"},
		{"label", `<section>` + group + `<p>Posted on 2020-01-02</p></section>`, ""},
		{"period", `<section><meta itemprop="datePosted" content="2020-01">` + group + `</section>`, ""},
		{"anonymous script", `<div>` + group + `<script type="application/ld+json">{"@type":"JobPosting","title":"Software Engineer","datePosted":"2020-01-02"}</script></div>`, ""},
		{"selected script beside group", `<div>` + group + structured + `</div>`, "datePosted"},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.body, tc.source) })
	}
}
