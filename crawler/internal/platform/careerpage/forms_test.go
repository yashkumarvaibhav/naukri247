package careerpage

import (
	"strings"
	"testing"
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
		})
	}
	if jobs := (Source{}).jobLinks([]byte(cards), base); len(jobs.jobs) != 0 || jobs.partial {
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
				if mode == "page" {
					// Optional detail proof removes forms. The original inline listing survives.
					id := []string{"6000330a26149572ac0cac69e92c7c7c38fc0f9b8e6682743c107249e9ce65d0", "380c64e59032bc48f88bfbed2813853fbf28cb5be93e12ae41f15004158e5ec6"}[i]
					if !p.SharedApply || p.ApplyURL != base || p.SourceJobID != id ||
						p.Title != []string{"Data Engineer", "Backend Developer"}[i] ||
						len(p.Locations) != 1 || p.Locations[0].Text != []string{"Pune", "Delhi"}[i] ||
						strings.Contains(p.DescriptionPlain, "Build lilac") {
						t.Errorf("inline fallback: %+v", p)
					}
					continue
				}
				if p.SharedApply || p.ApplyURL != []string{cardHost + "/jobs/41", cardHost + "/jobs/42"}[i] || !strings.Contains(p.DescriptionPlain, "Build lilac") {
					t.Errorf("%+v", p)
				}
			}
		})
	}
}

func TestListingsWithPageControls(t *testing.T) {
	const job = `<article><h3>Data Engineer</h3><p>Location: Pune</p><p>Responsibilities: Build lilac pipelines.</p><button>Apply</button></article>`
	const second = `<article><h3>Data Engineer</h3><p>Location: Delhi</p><p>Responsibilities: Maintain cedar streams.</p><button>Apply</button></article>`
	const search = `<input type="search"><button>Search</button>`
	for name, body := range map[string]string{
		"search results": `<form role="search" class="search-box"><label>Search jobs</label>` + search + job + second + `</form>`,
		"cookie policy":  job + second + `<div><p>Cookie Policy</p></div>`,
		"footer":         job + second + `<footer>Cookie Policy</footer>`,
		"header address": `<header><p>Office address: Mumbai</p><div role="search">` + search + `</div></header>` + job + second,
		"same title":     job + second,
	} {
		t.Run(name, func(t *testing.T) {
			r := parse(t, "page", body, nil)
			if r.Truncated || len(r.Postings) != 2 {
				t.Fatal(r)
			}
			for i, p := range r.Postings {
				city := []string{"Pune", "Delhi"}[i]
				if p.Title != "Data Engineer" || len(p.Locations) != 1 || p.Locations[0].Text != city || p.SourceJobID != digest("data engineer", strings.ToLower(city), "") || !p.SharedApply || p.ApplyURL != base || !strings.Contains(p.DescriptionPlain, []string{"lilac pipelines", "cedar streams"}[i]) {
					t.Errorf("job %d: %+v", i, p)
				}
			}
		})
	}
}
