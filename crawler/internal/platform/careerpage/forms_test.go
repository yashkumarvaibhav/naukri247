package careerpage

import (
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const formRows = `<table>
<tr><td class="title">Data Engineer</td><td>Pune</td><td><a href="/jobs/41">Apply</a></td></tr>
<tr><td class="title">Backend Developer</td><td>Delhi</td><td><a href="/jobs/42">Apply</a></td></tr>
</table>`

func pageForm(content string) string {
	return `<body><form method="post"><input type="hidden" name="__VIEWSTATE"><header>Lilac Works</header>` + content + `<footer>Footer</footer></form></body>`
}

func TestFormJobLists(t *testing.T) {
	const filters = `<form class="job-search-form" role="search"><h2>Search jobs</h2>
 <label>Enter keywords</label><input type="search" aria-describedby="tip"><span id="tip">Try a skill</span>
 <select><option>Security Engineer</option></select><select><option>Mumbai</option></select><button>Reset filters</button>`
	const cards = `<article><h3><form><input type="hidden" value="41"><a href="javascript:this.closest('form').submit()">Data Engineer</a></form></h3>
 <p>Pune</p><p>Posted on: 2025-05-04</p><form><input type="hidden" value="41"><button>View details / Apply</button></form></article>
 <article><h3><form><input type="hidden" value="42"><a href="#" onclick="submitJob()">Backend Developer</a></form></h3>
 <p>Delhi</p><p>Posted on: 2025-05-05</p><form><input type="hidden" value="42"><button>View details / Apply</button></form></article>`
	// 25c87cb8 identify: SHA-256 of lower-case title, place, experience separated by NULs.
	ids := []string{"6000330a26149572ac0cac69e92c7c7c38fc0f9b8e6682743c107249e9ce65d0", "380c64e59032bc48f88bfbed2813853fbf28cb5be93e12ae41f15004158e5ec6"}
	for name, body := range map[string]string{"page": pageForm(formRows), "filters": filters + formRows + "</form>", "titles": cards} {
		t.Run(name, func(t *testing.T) {
			r, err := Read(board("page"), func(u string) ([]byte, error) {
				if u == base {
					return []byte(body), nil
				}
				if name == "titles" {
					t.Errorf("unexpected script request %s", u)
				}
				return []byte("<p>Application unavailable</p>"), nil
			})
			if err != nil || r.Truncated || len(r.Postings) != 2 {
				t.Fatalf("%v %+v", err, r)
			}
			for i, p := range r.Postings {
				if p.SourceJobID != ids[i] || p.Title != []string{"Data Engineer", "Backend Developer"}[i] || len(p.Locations) != 1 || p.Locations[0].Text != []string{"Pune", "Delhi"}[i] {
					t.Errorf("identity %d: %+v", i, p)
				}
				if name == "titles" && (!p.SharedApply || p.ApplyURL != base || p.PostedAt == nil) {
					t.Errorf("script card %+v", p)
				}
			}
			root, err := parseCareerHTML([]byte(body))
			if err != nil {
				t.Fatal(err)
			}
			for _, noise := range []string{"Enter keywords", "Try a skill", "Security Engineer", "Reset filters", "Search jobs"} {
				if strings.Contains(visible(root), noise) {
					t.Errorf("visible %q", visible(root))
				}
			}
		})
	}
	if jobs := jobLinks([]byte(cards), base); len(jobs.jobs) != 0 || jobs.partial {
		t.Fatalf("script destinations %+v", jobs)
	}
}

func TestFormDetails(t *testing.T) {
	details := map[string]string{
		cardHost + "/jobs/41": pageForm(`<h1>Data Engineer</h1><p>Responsibilities: Build lilac pipelines.</p><a href="/apply">Apply</a>`),
		cardHost + "/jobs/42": pageForm(`<h1>Backend Developer</h1><p>Responsibilities: Build lilac APIs.</p><a href="/apply">Apply</a>`),
	}
	for _, mode := range []string{"links", "page"} {
		t.Run(mode, func(t *testing.T) {
			r := parse(t, mode, pageForm(formRows), details)
			if r.Truncated || len(r.Postings) != 2 {
				t.Fatal(r)
			}
			for i, p := range r.Postings {
				if p.SharedApply || p.ApplyURL != []string{cardHost + "/jobs/41", cardHost + "/jobs/42"}[i] || !strings.Contains(p.DescriptionPlain, "Build lilac") {
					t.Errorf("%+v", p)
				}
			}
		})
	}
}

func TestCollectionForms(t *testing.T) {
	const job = `<h1>Data Engineer</h1><p>Location: Pune</p><p>Responsibilities: Build lilac pipelines.</p><a href="/apply">Apply</a>`
	for name, form := range map[string]string{
		"application": `<form><h2>Data Engineer</h2><p>Private prompt</p><label>First name</label><input><input type="file"><button>Apply</button></form>`,
		"choices":     `<form><p>Private prompt</p><select><option>Data Engineer</option><option>Backend Developer</option></select><button>Apply</button></form>`,
		"search":      `<form><p>Private prompt</p><input type="search"><button>Find jobs</button></form>`,
		"newsletter":  `<form><p>Private prompt</p><input type="email"><button>Subscribe</button></form>`,
		"login":       `<form><p>Private prompt</p><input type="password"><button>Login</button></form>`,
		"chat":        `<form><p>Private prompt</p><textarea>Type here</textarea><button>Send</button></form>`,
		"dialog":      `<dialog><h2>Backend Developer</h2><p>Private prompt</p><input type="file"></dialog>`,
	} {
		t.Run(name, func(t *testing.T) {
			for _, body := range []string{job + form, pageForm(job + form)} {
				r := parse(t, "page", body, nil)
				if r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Data Engineer" || strings.Contains(r.Postings[0].DescriptionPlain, "Private prompt") {
					t.Fatalf("%+v", r)
				}
				p := platform.Posting{Title: "Data Engineer", ApplyURL: cardHost + "/jobs/41"}
				if !proveDetail(&p, []byte(body), true) || strings.Contains(p.DescriptionPlain, "Private prompt") {
					t.Errorf("%+v", p)
				}
			}
		})
	}
}

func TestFormEvidenceBoundaries(t *testing.T) {
	const application = `<form><h2><a href="/jobs/99">Backend Developer</a></h2><p>Requirements: Upload resume</p><input type="file"><button>Apply</button></form>`
	if l := jobLinks([]byte(application), base); len(l.jobs) != 0 || l.partial {
		t.Fatalf("application claimed a job link: %+v", l)
	}
	p := platform.Posting{Title: "Backend Developer", ApplyURL: cardHost + "/jobs/99"}
	if proveDetail(&p, []byte(application), true) {
		t.Fatalf("application proved duties: %+v", p)
	}
	const body = `<form><input type="hidden"><h1>Data Engineer</h1><p>Responsibilities: Build lilac pipelines.</p>
 <label>Keyword</label><input type="search"><small>Use a short phrase</small><button>Apply filters</button>
 <div role="dialog"><h2>Backend Developer</h2><p>Private dialog</p></div>
 <button>Apply now</button></form>`
	r := parse(t, "page", body, nil)
	if r.Truncated || len(r.Postings) != 1 || clean(r.Postings[0].DescriptionPlain) != "Responsibilities: Build lilac pipelines. Apply now" {
		t.Fatalf("controls in job: %+v", r)
	}
}
