package careerpage

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestEmployeeStoryBesideOpenings(t *testing.T) {
	const role = "Backend Developer"
	const path = "/openings/view?id=27"
	const story = `<article class="employee-story"><h3>Backend Developer</h3>
		<p>Location: Pune</p><p>Posted on: 2021-05-19</p>
		<p>I joined as an intern and now mentor the payments team.</p>
		<a href="/openings/view?id=94">Read more</a></article>`
	const inline = `<section><h2>Career stories</h2><div><h3>Frontend Developer</h3>
		<p>Location: Kochi</p><p>My journey began here five years ago.</p></div></section>`
	const second = `<h3>Data Engineer</h3><p>Location: Mumbai</p><p>Responsibilities: Build the data lake.</p><button>Apply now</button>`
	real := actionCard(role, path, "Read more")
	details := map[string]string{cardHost + path: fullRole(role)}
	want := parse(t, "page", real+second, details)
	if want.Truncated || len(want.Postings) != 2 || want.Postings[0].ApplyURL != cardHost+path || !want.Postings[1].SharedApply {
		t.Fatalf("control openings: %+v", want)
	}
	checkReadSource(t, want.Postings[0], "2024-01-02", "heading.date")
	for name, body := range map[string]string{
		"same title and location": story + real + second,
		"shared action":           second + inline + real,
		"middle":                  real + inline + second,
	} {
		t.Run(name, func(t *testing.T) {
			var reads []string
			got, err := Read(board("page"), func(u string) ([]byte, error) {
				if u == base {
					return []byte(body), nil
				}
				reads = append(reads, u)
				if u == cardHost+path {
					return []byte(details[u]), nil
				}
				return []byte(`<h1>Backend Developer</h1><p>My responsibilities grew as we expanded.</p>`), nil
			})
			expected := want.Postings
			if strings.HasPrefix(body, second) {
				expected = []platform.Posting{expected[1], expected[0]}
			}
			for _, p := range got.Postings {
				if d := filter.ClassifyWithBoilerplate(p.Title, "", p.DescriptionPlain, nil); !d.Keep || d.Unsure {
					t.Errorf("lost vacancy %q: %+v", p.Title, d)
				}
			}
			if err != nil || got.Truncated || !reflect.DeepEqual(reads, []string{cardHost + path}) || !reflect.DeepEqual(got.Postings, expected) {
				t.Fatalf("err=%v partial=%v reads=%v postings=%+v", err, got.Truncated, reads, got.Postings)
			}
		})
	}
	if r := parse(t, "page", "<p>3 openings</p>"+story+real+second, details); !r.Truncated || len(r.Postings) != 2 {
		t.Errorf("missing opening masked by story: count=%d partial=%v", len(r.Postings), r.Truncated)
	}
	if _, err := Read(board("page"), func(string) ([]byte, error) { return []byte(inline), nil }); err == nil {
		t.Error("story alone certified a complete list")
	}
}

func TestStoryCannotProveDetail(t *testing.T) {
	const story = `<article class="career-story"><h1>Backend Developer</h1>
		<p>Posted on: 2020-01-01</p><p>My responsibilities include mentoring colleagues in our first office.</p></article>`
	card := actionCard("Backend Developer", "/position", "Apply")
	r := parse(t, "page", card, map[string]string{cardHost + "/position": story})
	p := r.Postings[0]
	if r.Truncated || !p.SharedApply || p.ApplyURL != base || p.PostedAt != nil || !strings.Contains(p.DescriptionPlain, "bronze queue") {
		t.Errorf("lost inline fallback: %+v", p)
	}
	r = parse(t, "page", card, map[string]string{cardHost + "/position": fullRole("Backend Developer") + story})
	p = r.Postings[0]
	checkReadSource(t, p, "2024-01-02", "heading.date")
	if p.SharedApply || !strings.Contains(p.DescriptionPlain, "payment systems") || strings.Contains(p.DescriptionPlain, "mentoring") {
		t.Errorf("story contaminated detail: %+v", p)
	}
}

func TestEnterpriseDutiesFromCard(t *testing.T) {
	const role = "Functional Consultant"
	for _, tc := range []struct {
		duties  string
		systems bool
	}{
		{"Implement and configure Dynamics 365 Business Central for clients. Integrate accounts payable with the general ledger and test interfaces before go-live.", true},
		{"Use Dynamics 365 Business Central to process invoices. Reconcile accounts payable with the general ledger and close the books.", false},
	} {
		card := actionCard(role, "/position?id=42", "View details")
		detail := "<h1>" + role + "</h1><p>Posted on: 2024-04-16</p><p>Location: Pune</p><h2>Responsibilities</h2><p>" + tc.duties + "</p>"
		r := parse(t, "page", card, map[string]string{cardHost + "/position?id=42": detail})
		if r.Truncated || len(r.Postings) != 1 {
			t.Fatalf("incomplete: %+v", r)
		}
		p := r.Postings[0]
		checkReadDay(t, p, "2024-04-16")
		if p.Title != role || p.SharedApply || p.ApplyURL != cardHost+"/position?id=42" || !strings.Contains(p.DescriptionPlain, tc.duties) {
			t.Fatalf("lost detail: %+v", p)
		}
		d := filter.ClassifyWithBoilerplate(p.Title, "", p.DescriptionPlain, nil)
		if d.Keep != tc.systems || d.Unsure || tc.systems && (d.Stage != filter.StageJD ||
			!reflect.DeepEqual(d.Domains, []string{"software_it"}) || !reflect.DeepEqual(d.Subdomains, []string{"it_systems"})) {
			t.Errorf("systems=%v: %+v", tc.systems, d)
		}
	}
}

func TestLocalStoryBoundaries(t *testing.T) {
	const opening = `<article><h3>Frontend Developer</h3><p>Location: Chennai</p>
		<p>Responsibilities: Build a portal for employee career stories.</p><button>Apply</button></article>`
	const title = `<h3>Software Developer</h3><p>Location: Mumbai</p>`
	for _, story := range []string{
		`<article>` + title + `<div><a href="/journal/7">Read her story</a></div></article>`,
		`<div><span>Employee career story</span>` + title + `<p>Five years on the team.</p></div>`,
		`<div class="career-stories"><div>` + title + `<p>I started here as an intern.</p></div></div>`,
		`<article>` + title + `<p>My career journey started in testing.</p><a href="/journal/12">Read my story</a></article>`,
		`<section><h1>Employee spotlight</h1>` + title + `<blockquote>I joined this team last year.</blockquote></section>`,
		`<a href="/journal/12">` + title + `<p>I joined as a trainee and now lead this team.</p><span>Read the full story</span></a>`,
		`<article>` + title + `<blockquote>I joined as a graduate. My journey here has been rewarding.</blockquote></article>`,
	} {
		r := parse(t, "page", "<main>"+story+opening+"</main>", nil)
		if r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Frontend Developer" ||
			!strings.Contains(r.Postings[0].DescriptionPlain, "employee career stories") {
			t.Errorf("story=%s: %+v", story, r)
		}
	}
	// Story navigation alone must not erase an independently advertised opening.
	mixed := `<section><h2>Employee stories</h2><article>` + title + `<p>My journey started here.</p></article><h2>Open positions</h2>` + opening + `</section>`
	if r := parse(t, "page", mixed, nil); r.Truncated || len(r.Postings) != 1 || r.Postings[0].Title != "Frontend Developer" {
		t.Errorf("lost opening after stories: %+v", r)
	}
}

func TestStoryAmongRequiredLinks(t *testing.T) {
	const real = `<a href="/openings/1">Data Engineer</a>`
	const story = `<article class="employee-story"><a href="/openings/2">Go Developer</a></article>`
	details := map[string]string{cardHost + "/openings/1": fullRole("Data Engineer")}
	want := parse(t, "links", real, details)
	r := parse(t, "links", story+real, details)
	if r.Truncated || len(r.Postings) != 1 || !reflect.DeepEqual(r.Postings, want.Postings) {
		t.Fatalf("story influenced required list: %+v", r)
	}
	details[cardHost+"/openings/2"] = `<article class="employee-story"><h1>Go Developer</h1><p>My responsibilities have changed.</p><a href="/apply">Apply</a></article>`
	r = parse(t, "links", real+`<a href="/openings/2">Go Developer</a>`, details)
	if !r.Truncated || !reflect.DeepEqual(r.Postings, want.Postings) {
		t.Fatalf("required detail failure lost: %+v", r)
	}
}

func TestVacancyWithEmployeeQuote(t *testing.T) {
	const body = `<article><h3>Backend Developer</h3><p>Location: Pune</p>
		<h4>Responsibilities</h4><p>Build our payment service.</p>
		<blockquote>I joined as a trainee and grew with the team.</blockquote>
		<button>Apply</button></article>`
	r := parse(t, "page", body, nil)
	if r.Truncated || len(r.Postings) != 1 || !strings.Contains(r.Postings[0].DescriptionPlain, "payment service") {
		t.Fatal(r)
	}
}

func TestStoryDoesNotSpendLastDetailOrClaimKnownID(t *testing.T) {
	const role = "Backend Developer"
	const path = "/openings/view?id=27"
	const story = `<article class="employee-story"><h3>Backend Developer</h3>
		<p>Location: Pune</p><a href="/openings/view?id=94">Read more</a></article>`
	src := Source{Budget: new(DetailBudget)}
	src.Budget.used.Store(MaxDetails - 1)
	src.Remember("established", cardHost+path)
	var saved platform.Posting
	src.Known = func(p *platform.Posting) bool {
		return saved.ListSignature != "" && p.ListSignature == saved.ListSignature
	}
	var reads int
	for pass := range 2 {
		r, err := src.read(board("page"), func(url string) ([]byte, error) {
			if url == base {
				return []byte(story + actionCard(role, path, "View details")), nil
			}
			if url != cardHost+path {
				t.Fatal(url)
			}
			reads++
			return []byte(fullRole(role)), nil
		})
		if err != nil || r.Truncated || len(r.Postings) != 1 || reads != 1 {
			t.Fatalf("pass=%d reads=%d err=%v result=%+v", pass, reads, err, r)
		}
		p := r.Postings[0]
		if p.SourceJobID != "established" || p.ApplyURL != cardHost+path || p.SharedApply || p.ListSignature == "" || p.NeedsDetail != (pass == 1) {
			t.Fatalf("pass=%d posting=%+v", pass, p)
		}
		saved = p
	}
}
