package careerpage

import (
	"fmt"
	"strings"
	"testing"
)

const cardHost = "https://jobs.lilac.example"

func TestCardLayouts(t *testing.T) {
	for _, tc := range []struct{ name, card, detail, exp, place string }{
		{"repeated overlay", `<a href="/r"><div><h3>Map Developer</h3><div><span>Pune</span><span>3 -5 yrs Exp.</span></div></div><div>Full-time</div><div><h3>Map Developer</h3></div></a>`, `<h1>Map Developer</h1><div><span>3 -5 yrs</span><span>Mumbai</span><span>Full-time</span></div><h3>Responsibilities</h3><p>Build atlas tiles.</p>`, "3 -5", "Mumbai"},
		{"related section", `<div><span>Studio</span><h2>Map Writer</h2><p>We are looking for a Map Writer.</p><div><ul><li>Full-time</li></ul><a href="/r">Apply</a></div></div>`, `<main><h1>Map Writer</h1><p>2–5 Years Experience</p><p>Key Skills: atlas design</p><section><div><div><h2>Related Job Openings</h2></div><h3>Other Developer</h3><p>Location: Berlin</p></div></section></main>`, "2–5", ""},
		{"nested prose", `<div><h4><span><span>Map Developer</span></span></h4><h4>Remote | India</h4><div><a href="/r"><span>Apply Now</span></a></div></div>`, `<h1>Map Developer</h1><p>Design the atlas backend with a small team of cartographers. Maintain reliable delivery pipelines and automate the release process for each regional edition.</p><p>Location: India</p><p>Bring 3+ years of experience with spatial indexes.</p>`, "3+", "India"},
		{"title and read more", `<div><h5><a href="/r">Map Developer</a></h5><div><p>Location: Pune</p><p>Requirements: maps</p><strong>Map Developer</strong><a href="/r">Read More</a></div></div>`, `<h1>Map Developer</h1><p>Location: Mumbai (candidates from Mumbai preferred)</p><p>Experience: 2-4 years</p><p>Requirements: atlas tools.</p>`, "2-4", "Mumbai"},
		{"details beside apply", `<div><h4>Map Analyst</h4><p>Location: Pune</p><div><a href="/r">Details</a><a href="/apply-online/map">Apply Now</a></div></div>`, `<h3>Apply To:</h3><h4>Map Analyst</h4><h5>location</h5><div>Hyderabad</div><h5>Key Skills</h5><p>atlas tools, SQL</p>`, "", "Hyderabad"},
		{"title and more details", `<div><div><h2><a href="/r">Map Architect</a></h2></div><div><div>Full Time</div><a href="/r">More Details<span></span></a></div></div>`, `<h1>Map Architect</h1><div><span>Job Location:</span><span>Kochi</span></div><div><span>Experience:</span><span>3-5</span></div><p>Job description</p><p>Design atlas indexes.</p>`, "3-5", "Kochi"},
		{"custom elements", `<job-item><item-link><a href="/r"><span>Map Analyst</span></a></item-link><div><p><a href="/r">Learn More and Apply</a></p></div><item-body><h3><span>Map Analyst</span></h3><p>Location: Pune</p></item-body></job-item>`, `<article><h1>Map Analyst</h1><p>Location: India - Karnataka - Bangalore</p><h2>Who You Are:</h2><p>7-10 years in atlas publishing</p></article>`, "7-10", "Bangalore"},
		{"hero and editorial headings", actionCard("Map Architect", "/r", "Apply now"), `<header><h1>Map Architect</h1><div>Chennai</div><div>10+ years</div></header><h3>Architect the next generation of maps</h3><h3>What you'll actually do</h3><p>Maintain the atlas cache.</p>`, "10+", "Chennai"},
		{"remote chip", `<div><div><h3>Map Engineer</h3><div>Remote (Australia / India) · Full-time</div></div><a href="/r">Apply →</a></div>`, `<h1>Map Engineer</h1><div>Remote (Australia / India) · Full-time</div><h3>Must-haves</h3><p>Experience: 5+ years of professional atlas work.</p>`, "5+", "India"},
		{"featured and empty row", `<article><h3>Cloud Consultant – “Maps &amp; Data”</h3><p>Experience: 6+ Years</p><a href="/r">Apply</a></article><li><a href="/r/"></a><div><h3>Cloud Consultant – “Maps &amp; Data”</h3><span>6+ Years</span></div><span>Apply</span></li>`, `<main><div><h1>CLOUD Consultant-Maps and Data</h1></div><div>Location: Pune</div><p>Key Skills: atlas tools</p></main>`, "6+", "Pune"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			r, err := (Source{}).read(board("page"), func(u string) ([]byte, error) {
				if u == base {
					return []byte(tc.card), nil
				}
				calls++
				if strings.TrimSuffix(u, "/") != cardHost+"/r" {
					t.Fatal(u)
				}
				return []byte(tc.detail), nil
			})
			if err != nil || calls != 1 || len(r.Postings) != 1 || r.Truncated {
				t.Fatalf("err=%v calls=%d result=%+v", err, calls, r)
			}
			p := r.Postings[0]
			if p.SharedApply || !strings.Contains(p.DescriptionPlain, "atlas") || strings.Contains(p.DescriptionPlain, "Other Developer") || !strings.Contains(p.Experience, tc.exp) || !strings.Contains(fmt.Sprint(p.Locations), tc.place) {
				t.Error(p)
			}
		})
	}
}

func TestQueryCards(t *testing.T) {
	var list strings.Builder
	pages := map[string]string{}
	for i := range 24 {
		title := fmt.Sprintf("Atlas Engineer %d", i)
		if i == 3 {
			title = "Quartz JS"
		}
		path := fmt.Sprintf("/vacancy?id=%d", 123+i)
		fmt.Fprintf(&list, `<div><div><img></div><div><div class="bold uppercase">%s</div><div><span>Location:</span> 100%% Remote</div></div><div><span>Full time/ Contract</span><a href="%s">View More<i></i></a></div></div>`, title, path)
		evidence := []string{`<nav class="breadcrumb"><a>Home</a><span>%s</span></nav>`, `<title>%s | Opal</title>`, `<h5>%s</h5>`}[i%3]
		pages[cardHost+path] = fmt.Sprintf(evidence, title) + `<h1>Career</h1><h3>Job Details</h3><ul><li>Location <span>100% Remote</span></li><li>Experience <span>3 to 5 Years</span></li></ul><h3>Roles &amp; Responsibilities</h3><p>Build the atlas tools.</p>`
	}
	r := parse(t, "page", list.String(), pages)
	if r.Truncated || len(r.Postings) != 24 {
		t.Fatalf("partial=%v count=%d", r.Truncated, len(r.Postings))
	}
	for i, p := range r.Postings {
		if p.SharedApply || p.ApplyURL != fmt.Sprintf("%s/vacancy?id=%d", cardHost, 123+i) || !strings.Contains(p.DescriptionPlain, "atlas") || !strings.Contains(p.Experience, "3 to 5") || !strings.Contains(fmt.Sprint(p.Locations), "Remote") {
			t.Errorf("row %d %+v", i, p)
			break
		}
	}
}

func TestRejectNonDetails(t *testing.T) {
	for _, detail := range []string{
		`<title>Map Developer</title><h1>Map Developer II</h1><p>Requirements: Go.</p>`,
		`<h1>Map Developer</h1><p>Requirements: Go.</p><h2>Map Developer II</h2><button>Apply</button>`,
		`<h1>Map Developer</h1><p>Get a free quote. Hire our dedicated developers today.</p><p>Key Skills: Go and SQL.</p>`,
		`<h1>Map Developer</h1><form><h2>Requirements</h2><p>Submit your resume.</p></form>`,
		`<h1>Map Developer</h1><p>Sorry! This job has expired.</p><div>Our website uses cookies to remember your settings and improve your browsing experience. Read more about our privacy policy.</div>`,
	} {
		r := parse(t, "page", actionCard("Map Developer", "/r", "Apply"), map[string]string{cardHost + "/r": detail})
		if r.Truncated || len(r.Postings) != 1 || !r.Postings[0].SharedApply || !strings.Contains(r.Postings[0].DescriptionPlain, "bronze queue") {
			t.Error(detail, r)
		}
	}
	for _, path := range []string{"/download/atlas.pdf", "/apply.html?role=atlas", "/services/map-development"} {
		r, err := (Source{}).read(board("page"), func(u string) ([]byte, error) {
			if u != base {
				t.Fatal(u)
			}
			return []byte(actionCard("Map Developer", path, "Apply")), nil
		})
		if err != nil || len(r.Postings) != 1 || !r.Postings[0].SharedApply {
			t.Error(path, r, err)
		}
	}
}
func TestRepeatedDetailBody(t *testing.T) {
	list := actionCard("Map Developer", "/role/1", "Apply") + actionCard("Tile Designer", "/role/2", "Apply")
	body := fullRole("Map Developer")
	r := parse(t, "page", list, map[string]string{cardHost + "/role/1": body, cardHost + "/role/2": body})
	if len(r.Postings) != 2 || r.Truncated || !r.Postings[0].SharedApply || !r.Postings[1].SharedApply {
		t.Fatal(r)
	}
}

func TestSharedAddressAcrossWorksites(t *testing.T) {
	one := actionCard("Map Analyst", "/roles/common", "Apply")
	two := strings.Replace(one, "Pune", "Mumbai", 1)
	r, err := (Source{}).read(board("page"), func(u string) ([]byte, error) {
		if u != base {
			t.Fatal(u)
		}
		return []byte(one + two), nil
	})
	if err != nil || r.Truncated || len(r.Postings) != 2 || !r.Postings[0].SharedApply || !r.Postings[1].SharedApply || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID {
		t.Fatal(r, err)
	}
}

func TestCardFactGroup(t *testing.T) {
	const list = `<a href="/r"><h3>Map Developer</h3><div>Full-time</div></a>`
	const detail = `<main><h1>Map Developer</h1><div><div><img><span>3 -5 yrs</span></div><div><img><span>Jaipur</span></div><div><img><span>Full-time</span></div></div><h2>Responsibilities</h2><p>Maintain the atlas tools.</p></main>`
	r := parse(t, "page", list, map[string]string{cardHost + "/r": detail})
	if len(r.Postings) != 1 || r.Postings[0].SharedApply || len(r.Postings[0].Locations) != 1 || r.Postings[0].Locations[0].Text != "Jaipur" {
		t.Fatal(r)
	}
	r = parse(t, "page", list, map[string]string{cardHost + "/r": strings.Replace(detail, "Jaipur", "Riverbend", 1)})
	if len(r.Postings) != 1 || len(r.Postings[0].Locations) != 0 {
		t.Fatal(r)
	}
}

func TestSelfLinkListReplay(t *testing.T) {
	list := actionCard("Map Developer", "/r", "Apply")
	list = strings.Replace(list, "<h3>", "<h1>", 1)
	list = strings.Replace(list, "</h3>", "</h1>", 1)
	list = strings.Replace(list, "Maintain", "Requirements: Maintain", 1)
	r := parse(t, "page", list, map[string]string{cardHost + "/r": list})
	if len(r.Postings) != 1 || !r.Postings[0].SharedApply || r.Postings[0].ApplyURL != base {
		t.Fatal(r)
	}
}

func TestCardTitleBoundaries(t *testing.T) {
	for _, tc := range []struct {
		list, detail string
		match        bool
	}{
		{"Graph Engineer – Data & Tools", "Graph Engineer-Data and Tools", true},
		{"DevOps Engineer", "Dev Ops Engineer", true},
		{"C++ Developer", "C# Developer", false},
		{"Graph Engineer", "Senior Graph Engineer", false},
		{"Cloud Business System Analyst", "Cloud Business Analyst", false},
		{"Graph Engineer II", "Graph Engineer III", false},
	} {
		list := actionCard(tc.list, "/r", "Apply")
		original := parse(t, "page", actionCard(tc.list, "#", "Apply"), nil).Postings[0]
		r := parse(t, "page", list, map[string]string{cardHost + "/r": fullRole(tc.detail)})
		if len(r.Postings) != 1 || r.Truncated {
			t.Fatal(tc, r)
		}
		p := r.Postings[0]
		if p.SharedApply == tc.match || p.SourceJobID != original.SourceJobID || p.Title != original.Title || (p.PostedAt != nil) != tc.match {
			t.Error(tc, p)
		}
	}
}
