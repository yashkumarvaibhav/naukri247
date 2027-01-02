package careerpage

import (
	"slices"
	"testing"
)

func TestVacancyPlaces(t *testing.T) {
	for _, tc := range []struct {
		line string
		want []string
	}{
		{"Rajkot Location Only", []string{"Rajkot"}},
		{"Work Location: Onsite at our Pune office", []string{"Pune"}},
		{"Ahmedabad / Gandhinagar 0–3 Years Openings – 1", []string{"Ahmedabad", "Gandhinagar"}},
		{"We are hiring for Senior QA Engineer (5+ Years) in Bangalore.Expertise in testing", []string{"Bangalore"}},
		{"We are hiring for Sales Engineer in Bangalore.", nil},
		{"Pune / London 2 Years Openings – 1", nil},
		{"Our Pune office", nil},
	} {
		if got := vacancyPlaces(tc.line, "Senior QA Engineer"); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q want %q", tc.line, got, tc.want)
		}
	}
}

func TestJobMetadataPlaces(t *testing.T) {
	const row = `<div class="job_meta"><span><i class="fa-map-marker-alt"></i>Ludhiana, Punjab</span><span>BS/MS degree in Computer Science</span></div>`
	const job = `<h3>Software Developer</h3><p>Requirements: Build and maintain software systems.</p><button>Apply now</button>`
	r := parse(t, "page", job+row+`<h3>Network Engineer</h3><p>Requirements: Install network equipment.</p><button>Apply now</button><footer>`+row+`</footer>`, nil)
	if len(r.Postings) != 2 || len(r.Postings[0].Locations) != 1 || r.Postings[0].Locations[0].Text != "Ludhiana, Punjab" || len(r.Postings[1].Locations) != 0 {
		t.Fatalf("metadata crossed a job boundary: %+v", r.Postings)
	}
}

func TestLocationContext(t *testing.T) {
	if modePlace("UK site\nSiliguri · Full-time · In office") != "Siliguri" || modePlace("Office in Pune · Full-time · In office") != "" {
		t.Fatal("work mode without city proof")
	}
	const role = `<h3>Software Developer</h3><p>Requirements: Build and maintain software systems.</p><button>Apply now</button>`
	r := parse(t, "page", `<section><h2>Open Roles at Our Patna Office</h2>`+role+`</section><section><h3>Network Engineer</h3><p>Requirements: Linux.</p><b>Location</b>: Nashik At our company we are hiring.<button>Apply now</button></section>`, nil)
	if len(r.Postings) != 2 || len(r.Postings[0].Locations) != 1 || r.Postings[0].Locations[0].Text != "Patna" || len(r.Postings[1].Locations) != 1 || r.Postings[1].Locations[0].Text != "Nashik" {
		t.Fatalf("wrong context: %+v", r.Postings)
	}
}

func TestVacancyCaptions(t *testing.T) {
	for _, s := range []string{"Why Developers Choose Us", "Internship (Convertible)", "Engineering · Internship", "View role : Test Engineer Apply now : Test Engineer", "Paid internship"} {
		if !vacancyCaption.MatchString(s) {
			t.Errorf("accepted caption %q", s)
		}
	}
	for _, s := range []string{"Frontend Developer Intern", "Software Engineering Internship"} {
		if vacancyCaption.MatchString(s) {
			t.Errorf("lost role %q", s)
		}
	}
}
