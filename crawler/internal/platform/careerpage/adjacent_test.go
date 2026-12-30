package careerpage

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestPersonalStoriesAdjacentToJobs(t *testing.T) {
	const first = `<h3>Backend Developer</h3><p>Location: Pune</p><p>Posted on: 2024-01-02</p><p>Responsibilities: Build the order service.</p><button>Apply</button>`
	const second = `<article><h3>Frontend Developer</h3><p>Location: Delhi</p><a href="/job?id=34">View details</a></article>`
	const personal = `<h3>Backend Developer</h3><p>Location: Pune</p><p>Posted on: 2020-02-01</p><p>I started my career here as an intern. Today I mentor new colleagues.</p>`
	const quote = `<blockquote>I’ve been with the team for six years and found my first mentor here.</blockquote>`
	details := map[string]string{cardHost + "/job?id=34": fullRole("Frontend Developer")}
	want := parse(t, "page", first+second, details)
	if len(want.Postings) != 2 || want.Truncated {
		t.Fatalf("control: %+v", want)
	}
	for name, html := range map[string]string{
		"flat":               first + personal + second,
		"story control":      first + personal + `<a href="/journal/123">Read my story</a>` + second,
		"before":             personal + first + second,
		"after":              first + second + personal,
		"nested quote":       first + `<div><h3>Mobile Developer</h3><p>Location: Mumbai</p>` + quote + `</div>` + second,
		"two employees":      first + `<section><h2>Employee stories</h2><article><h3>Java Developer</h3><p>Location: Pune</p></article><article><h3>Go Developer</h3><p>Location: Delhi</p></article></section>` + second,
		"summary":            first + `<details><summary>Backend Developer</summary><p>Location: Mumbai</p><p>I joined this team as a trainee.</p></details>` + second,
		"two adjacent cards": first + `<article><h3>Backend Developer</h3><p>Location: Pune</p><p>My first role here was in testing.</p><a href="/job?id=35">Read more</a></article>` + second,
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			got, err := Read(board("page"), func(url string) ([]byte, error) {
				if url == base {
					return []byte(html), nil
				}
				calls++
				return []byte(details[url]), nil
			})
			if err != nil || got.Truncated || calls != 1 || !reflect.DeepEqual(got.Postings, want.Postings) {
				t.Errorf("story changed openings: err=%v partial=%v requests=%d count=%d", err, got.Truncated, calls, len(got.Postings))
			}
		})
	}
	// Keep a genuine neighboring vacancy with shared application and no
	// duties section, and keep a quotation inside a real description.
	for _, body := range []string{
		`<section><article>` + personal + `</article><div><h3>Java Developer</h3><p>Location: Delhi</p></div></section><button>Apply</button>`,
		`<article><h3>Java Developer</h3><p>Location: Delhi</p><p>Requirements: Java.</p>` + quote + `<button>Apply</button></article>`,
	} {
		if r := parse(t, "page", body, nil); r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Java Developer" {
			t.Errorf("lost genuine vacancy: %+v", r)
		}
	}
}

func TestCareerPriorDecisions(t *testing.T) {
	const title = "Functional Consultant"
	const url = cardHost + "/job?id=21"
	const work = "Configure purchasing and inventory. Test integrated flows to the general ledger. Troubleshoot failed interfaces."
	const detail = `<h1>Functional Consultant</h1><p>Location: Pune</p><p>Posted on: 2024-02-19</p><h2>Responsibilities</h2><p>` + work + `</p><button>Apply</button>`
	for _, mode := range []string{"page", "links"} {
		list := `<a href="/job?id=21">Functional Consultant</a>`
		if mode == "page" {
			list = `<article><h3>Functional Consultant</h3><p>Location: Pune</p><a href="/job?id=21">Apply</a></article>`
		}
		control := parse(t, mode, list, map[string]string{url: detail}).Postings[0]
		// Reconstruct the cache keys written by the previous reader, independent
		// of any new signature. The old decision and the source ID are distinct.
		legacy := digest(url, title, "", title)
		if mode == "page" {
			summary := parse(t, mode, list, nil).Postings[0]
			legacy = digest("optional-v2", url, summary.SourceJobID, title+" Location: Pune Apply", summary.DescriptionPlain)
		}
		for _, kind := range []string{"summary", "exclusion", "inline"} {
			if kind == "inline" && mode == "links" {
				continue
			}
			t.Run(mode+"/"+kind, func(t *testing.T) {
				old := legacy
				if kind == "inline" {
					old = digest("inline", old)
				}
				var saved platform.Posting
				src := Source{Known: func(p *platform.Posting) bool {
					if p.ListSignature == old {
						if kind == "summary" {
							p.ApplyURL = url
							p.Locations = []platform.Location{{Text: "Kochi"}}
						}
						return true
					}
					return saved.ListSignature != "" && p.ListSignature == saved.ListSignature
				}}
				calls := 0
				for pass := range 2 {
					r, err := src.read(board(mode), func(u string) ([]byte, error) {
						if u == base {
							return []byte(list), nil
						}
						if u != url {
							t.Fatal(u)
						}
						calls++
						return []byte(detail), nil
					})
					if err != nil || r.Truncated || len(r.Postings) != 1 || calls != 1 {
						t.Fatalf("pass=%d stale decision: err=%v partial=%v rows=%d requests=%d", pass, err, r.Truncated, len(r.Postings), calls)
					}
					p := r.Postings[0]
					if p.SourceJobID != control.SourceJobID || p.ApplyURL != url || p.SharedApply || p.ListSignature == old || p.NeedsDetail != (pass == 1) {
						t.Fatalf("identity or reuse: %+v", p)
					}
					if pass == 0 {
						checkReadDay(t, p, "2024-02-19")
						d := filter.ClassifyWithBoilerplate(p.Title, "", p.DescriptionPlain, nil)
						if !strings.Contains(p.DescriptionPlain, work) || !d.Keep || d.Unsure || !reflect.DeepEqual(d.Subdomains, []string{"it_systems"}) {
							t.Errorf("fresh duties: %+v", d)
						}
					}
					saved = p
				}
			})
		}
	}
}

func TestStoryNavigationBesideRealLinks(t *testing.T) {
	const cards = `<article><h3>Data Engineer</h3><p>Location: Pune</p><a href="/job?id=46">View details</a></article><article><h3>Java Developer</h3><p>Location: Delhi</p><a href="/job?id=47">Read more</a></article>`
	const navigation = `<a href="/journal/team">Read my story</a>`
	const account = `<article><h3>Java Developer</h3><p>Location: Delhi</p><p>I joined this team as a trainee.</p></article>`
	details := map[string]string{cardHost + "/job?id=46": fullRole("Data Engineer"), cardHost + "/job?id=47": fullRole("Java Developer")}
	for _, mode := range []string{"page", "links"} {
		want := parse(t, mode, cards, details)
		if len(want.Postings) != 2 || want.Truncated {
			t.Fatalf("%s control: %+v", mode, want)
		}
		for _, body := range []string{
			"<div>" + navigation + cards + "</div>",
			"<section><h2>Employee stories</h2>" + account + cards + "</section>",
			"<div>" + cards + navigation + "</div>",
		} {
			r, err := Read(board(mode), func(u string) ([]byte, error) {
				if u == base {
					return []byte(body), nil
				}
				if _, ok := details[u]; !ok {
					t.Fatalf("unexpected detail %s", u)
				}
				return []byte(details[u]), nil
			})
			if err != nil || r.Truncated || !reflect.DeepEqual(r.Postings, want.Postings) {
				t.Errorf("%s: err=%v count=%d partial=%v", mode, err, len(r.Postings), r.Truncated)
			}
		}
	}
}
