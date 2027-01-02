package careerpage

import (
	"slices"
	"strings"
	"testing"
)

func TestCareerPageGaps(t *testing.T) {
	const live = "<section><h3>Kernel Engineer</h3><p>Requirements: Linux in Pune.</p><button>Apply now</button></section>"
	const hidden = "elementor-hidden-desktop elementor-hidden-tablet elementor-hidden-mobile"
	for _, tc := range []struct{ name, body, extra string }{
		{"modal", `<div><h3>Timing Closure</h3><p>Experience: 4 years</p><button data-target="#timing">Know more</button><button data-job-title="Timing Closure">Apply now</button></div>
 <div id="timing" role="dialog"><p><span>Timing Closure</span></p><p>Location: Pune</p><p>Job Description: Validate timing constraints.</p></div>`, "Timing Closure"},
		{"accordion", `<div id="db"><h4><a href="#db">Storage L1</a></h4><p>Job Role: Storage L1</p><p>Experience: 3 years. Requirements: Manage disk arrays.</p><a href="#">Apply Now</a></div>`, "Storage L1"},
		{"role bullets", `<div id="os"><h4><a href="#os">Unix L2</a></h4><p>Job Role: Unix L2</p><ul><li>Maintain server deployments</li><li>Monitor host availability</li><li>Manage secure updates</li></ul><a href="#">Apply Now</a></div>`, "Unix L2"},
		{"role education", `<div id="ops"><h4><a href="#ops">Unix L1</a></h4><p>Job Role: Server maintenance</p><p>Required Experience: Unix L1 Education: Graduation Location: Pune</p><a href="#">Apply Now</a></div>`, "Unix L1"},
		{"disabled layout", `<div><section class="` + hidden + `"><h3>Legacy Developer</h3>Requirements: Python. Apply now</section>` + live + `<ul><li hidden><h3>Network Engineer</h3>Requirements: Linux. Apply now</li></ul></div>`, "Network Engineer"},
		{"closed list", `<section><table><tr><th><a href="#apply">Web Developer</a></th><td>Requirements: Go. Apply now</td></tr></table><p>Nothing on this list is open at the moment.</p></section>`, ""},
		{"empty accordion", `<div><p>We currently don't have any active job openings.</p><div style="display:none"><h3>Cloud Developer</h3>Requirements: Go. Apply now</div></div>`, ""},
		{"targeted layout", `<div><button aria-controls="more">Load more</button><section id="more" class="` + hidden + `"><h3>Cloud Engineer</h3>Requirements: Linux. Apply now</section>` + live + `</div>`, "Cloud Engineer"},
		{"other modal", `<div><h3>Timing Closure</h3><button data-target="#other">Know more</button><button data-job-title="Timing Closure">Apply now</button></div>
 <div id="other" role="dialog"><p>Work Culture</p><p>Job Description: Validate timing constraints.</p></div>`, ""},
		{"unrelated controls", `<div id="topics"><h4><a href="#topics">Storage L1</a></h4><p>Experience: 3 years</p><button data-job-title="Another">Apply now</button></div>`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.body
			if !strings.Contains(body, live) {
				body += live
			}
			r := parse(t, "page", body, nil)
			var got []string
			for _, p := range r.Postings {
				if !p.Closed {
					got = append(got, p.Title)
				}
			}
			want := []string{"Kernel Engineer"}
			if tc.extra != "" {
				want = append(want, tc.extra)
			}
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("open %q, want %q", got, want)
			}
		})
	}
}

func TestExplicitPlacement(t *testing.T) {
	const card = `<section><h3>Backend Developer</h3><p>Requirements: Linux and Go.</p><button>Apply now</button></section>`
	for _, tc := range []struct{ before, body, want string }{
		{`<p>All positions are based in Chennai, Tamil Nadu.</p>`, "", "Chennai"},
		{`<p>All positions are in Ahmedabad, for freshers and interns.</p>`, "Location: Pune", "Pune"},
		{`<footer><p>All positions are in Pune.</p></footer>`, "", ""},
		{`<p>Our offices are in Pune.</p>`, "", ""},
		{`<p>All jobs are in Pune.</p><p>All roles are in Delhi.</p>`, "", ""},
		{"", "Experience : 2 - 7 Years Location Country : India Location City : Ahmedabad", "Ahmedabad"},
		{"", "Ahmedabad 8 Position Opening", "Ahmedabad"},
	} {
		r := parse(t, "page", tc.before+strings.Replace(card, "<p>", "<p>"+tc.body+"</p><p>", 1), nil)
		if len(r.Postings) != 1 {
			t.Fatal(tc, r)
		}
		l := r.Postings[0].Locations
		if tc.want == "" && len(l) != 0 || tc.want != "" && (len(l) != 1 || l[0].Text != tc.want) {
			t.Errorf("%+v got %+v", tc, l)
		}
	}
}

func TestPreviewYears(t *testing.T) {
	const body = `<div><div><h3>Emulation Engineer</h3><p>Experience: 3 - 12 Years</p></div><button data-target="#engine">Know more</button><button data-job-title="Emulation Engineer">Apply now</button></div>
 <div role="dialog" id="engine"><p><span>Emulation Engineer</span></p><p>Location: Bangalore, Hyderabad, Noida</p><p>Job Description: Create emulation models from RTL / Netlist.</p></div>`
	r := parse(t, "page", body, nil)
	if len(r.Postings) != 1 || r.Postings[0].Experience != "3 - 12 Years" || !strings.Contains(r.Postings[0].DescriptionPlain, "Netlist") {
		t.Fatal(r)
	}
}

func TestBoundedVacancies(t *testing.T) {
	for _, body := range []string{
		`<details><summary><h3>Backend Developer</h3></summary><ul><li>Build APIs</li><li>Write tests</li><li>Review code</li></ul><button>Apply now</button></details>`,
		`<div class="job-details"><p class="job-topic">Backend Developer</p><p class="job-location">Pune</p><p>Responsibilities: Build APIs.</p><p>Mail your CV to: [email]</p></div>`,
		`<div><h3 class="job-title">Backend Developer : 1-3 Years.</h3><p>Requirements: Linux.</p><button>Apply</button></div>`,
		`<div class="panel"><h4 class="panel-title">Backend Developer</h4><div class="panel-body">Job Description: Backend Developer. Skills Required: SQL. Send resume to [email]</div></div>`,
		`<div class="testimonial-block"><div class="career-title"><h3>Backend Developer</h3></div><div class="job-details">Requirements: Linux.</div><a href="mailto:">Apply Now</a></div>`,
	} {
		r := parse(t, "page", body, nil)
		if len(r.Postings) != 1 || r.Postings[0].Title != "Backend Developer" {
			t.Fatal(body, r)
		}
	}
}

func TestLocationBadges(t *testing.T) {
	for _, v := range []string{"Nellore / Remote", "📍 Fatehpur, UP (Remote Possible)", "📍 Rishikesh / Remote", "Infopark Koratty, Thrissur"} {
		r := parse(t, "page", `<div><h3>Backend Developer</h3><span>Full-time</span><span>`+v+`</span><p>Requirements: SQL.</p><button>Apply now</button></div>`, nil)
		if len(r.Postings) != 1 || len(r.Postings[0].Locations) == 0 || !strings.Contains(r.Postings[0].Locations[0].Text, "India") {
			t.Fatal(v, r)
		}
	}
}

func TestNoFormsOrTraining(t *testing.T) {
	const body = `<form><label><span>Current lead page</span></label><input type="url"><button>Apply now</button></form>
 <section><h3>Unpaid Internship</h3><p>Receive a certificate of completion, not a stipend or a job offer.</p><p>Requirements: SQL</p><button>Register</button></section>
 <article id="role-web"><h3>Web Development</h3><p>Build services and review code.</p><p>Paid 3-Month Internship</p><ul><li>SQL</li><li>Go</li></ul><button>Apply now</button></article>
 <p>All paid internships and full-time roles are on-site at our central office in Mumbai.</p>`
	r := parse(t, "page", body, nil)
	if len(r.Postings) != 1 || r.Postings[0].Title != "Web Development" || len(r.Postings[0].Locations) == 0 {
		t.Fatal(r)
	}
}
func TestProfileEntry(t *testing.T) {
	r := parse(t, "page", `<div><h2 data-target="#dev"><span class="profile">Profile: Software Developer</span><br>Experience: 2-6 Years<br>Location: Faridabad</h2></div>
 <div id="dev"><p>Responsibilities: Build applications.</p><button>Apply now</button></div>`, nil)
	if len(r.Postings) != 1 || r.Postings[0].Title != "Software Developer" || len(r.Postings[0].Locations) == 0 {
		t.Fatal(r)
	}
}

func TestPositionCountAndFormNavigation(t *testing.T) {
	const card = `<section><h3>Backend Developer</h3><p>Ahmedabad 3 Position Opening</p><p>Requirements: SQL and Linux.</p><button>Apply now</button></section>
 <form><button class="gform_next_button">Next</button></form><a href="https://wa.me/">1</a>`
	for _, tc := range []struct {
		head    string
		partial bool
	}{
		{"3 open positions", false}, {"4 open positions", true}, {"3 jobs", true}, {`<a href="/page2" rel="next">Next</a>`, true},
	} {
		r := parse(t, "page", "<p>"+tc.head+"</p>"+card, nil)
		if len(r.Postings) != 1 || r.Truncated != tc.partial {
			t.Fatal(tc, r)
		}
	}
}

func TestCountedCards(t *testing.T) {
	const card = `<div class="card-body"><div><span class="badge">Fulltime</span></div><h4>Backend Developer</h4><p>Ahmedabad <span class="badge">8 Position Opening</span></p><p>Build tools for production workloads and improve developer workflows through shared services, automation and monitoring.</p><a href="mailto:">Apply Now</a></div>`
	r := parse(t, "page", "<h2>8 open positions</h2>"+card, nil)
	if r.Truncated || len(r.Postings) != 1 || len(r.Postings[0].Locations) != 1 || r.Postings[0].Locations[0].Text != "Ahmedabad" {
		t.Fatal(r)
	}
}
