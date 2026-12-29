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
	checkReadDay(t, want.Postings[0], "2024-01-02")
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
	checkReadDay(t, p, "2024-01-02")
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
