package store

import (
	"strings"
	"testing"
)

func TestOwnPlaces(t *testing.T) {
	p := Posting{careerPage: true, Title: "Platform Engineer", HasPlain: true, LocationUnknown: true, ApplyURL: "https://example.test/platform-engineer-chennai"}
	for body, want := range map[string]string{
		"Mumbai, Maharashtra\nExperience: 4–6 Years":                            "Mumbai",
		"Engineering\nFull Time\nLakeview, Bangalore | India\nApply Now":        "Bengaluru",
		"Indore ITPL, Mumbai – West Park, Mumbai – East Park\n3-5 years\nApply": "Indore,Mumbai",
		"Requirements: build APIs.\n2 - 6 years , Full-Time , Hyderabad":        "Hyderabad",
		"Location & Engagement\nChennai, India (offshore). Full-time.":          "Chennai",
		"This position is located in Gurgaon. Build APIs.":                      "Gurugram",
		"This role is based in Bangalore.\nJob Location: Bengaluru":             "Bengaluru",
		"Job Location:\nPune and Chennai.":                                      "Chennai,Pune",
		"This position requires you to work from Bombay.":                       "Mumbai",
		"Location & Engagement: Hyderabad, India (offshore). Full-time.":        "Hyderabad",
		"Job Location:\nSalem, Tamil Nadu":                                      "Salem",
	} {
		for _, p.Plain = range []string{body, strings.ReplaceAll(body, "\n", " ")} {
			got, why := displayLocations(p, nil)
			if strings.Join(got, ",") != want || why != "text" {
				t.Errorf("%q: %v %s", p.Plain, got, why)
			}
		}
	}
	for _, prefix := range []string{"Other openings", "Similar jobs", "Related roles", "Application form", "Your details", "Upload resume", "Contact us", "Registered address", "Mailing address", "Headquarters", "Head office", "Our offices", "Office directory", "Our locations", "Branch offices", "Client", "Customer", "Client site", "Travel", "Travel required", "Business trips", "Interview", "Interview venue", "Interview details", "Preferred", "Preference", "Candidate preference"} {
		for _, suffix := range []string{"Location: Mumbai", "Mumbai, Maharashtra Experience: 2 years", "Full Time Lakeview, Mumbai | India Apply Now"} {
			for _, sep := range []string{"\n", " "} {
				p.Plain = prefix + sep + suffix
				if got, _ := displayLocations(p, nil); len(got) > 0 {
					t.Errorf("%q: %v", p.Plain, got)
				}
			}
		}
	}
	for _, body := range []string{
		"Location: Mumbai or India", "Location: Mumbai / Karnataka", "Location: Mumbai and Maharashtra",
		"Location: Mumbai\nChennai", "Location: Mumbai\nLondon", "Location: Mumbai\n/ Atlantis",
		"Location: Pune. Or remote.", "Location: Pune. Or Dubai.", "Location: Pune. Or Atlantis.",
		"Indore ITPL, Mumbai – Atlantis 3 years Apply", "Indore ITPL, Mumbai – Unknown 3 years Apply", "Indore ITPL, Mumbai – TBD 3 years Apply",
		"Location: Pune. Location: Mumbai Apply now", "Work location: Goa or Pune", "Current city: Pune",

		"India, in office", "Location: Karnataka", "Location: India", "Location: Goa", "Location: Salem", "Location: Salem, Kerala", "Location: Thane",
		"Location: Mumbai, Unknown", "Location: Pune | TBD", "Location: Pune / Somewhere",
		"Location: Pune | Dubai", "Location: Mumbai / London", "Location: Pune, Canada",
		"Location: Mumbai or remote", "Location: Mumbai | Work from home", "Location: Mumbai\nWFH",
		"Location: Mumbai\nJob location: Pune", "Location: Pune. This position is located in Mumbai.", "Mumbai, Maharashtra Experience: 3 years\nLocation: Chennai",
		"Indore ITPL, Unknown, Pune – East Park 3 years Apply", "Indore ITPL, Pune – Remote 3 years Apply", "Indore ITPL, Pune – London 3 years Apply",
		"Apply now\nData Analyst\nLocation: Pune", "Apply Now Designer Mumbai, Maharashtra Experience: 2 years", "Full Time Mumbai | India Apply Now Full Time Pune | India Apply Now",
	} {
		p.Plain = body
		if got, _ := displayLocations(p, nil); len(got) > 0 {
			t.Errorf("%q: %v", body, got)
		}
	}
	p.Plain = "Mumbai, Maharashtra Experience: 2 years"
	for _, mutate := range []func(*Posting){
		func(q *Posting) { q.careerPage = false }, func(q *Posting) { q.RemoteScope = "india" }, func(q *Posting) { q.WorkMode = "remote" }, func(q *Posting) { q.Title = "Developer - Chennai" }, func(q *Posting) { q.Plain += strings.Repeat(" ", 200000) },
	} {
		q := p
		mutate(&q)
		if got, _ := displayLocations(q, nil); len(got) > 0 {
			t.Errorf("unexpected %v", got)
		}
	}
}

func TestOwnCardRefresh(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	company, board, err := s.EnsureBoard(ctx, "Example", "example.test", "careerpage", "https://example.test/jobs", "", "links", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://example.test/jobs/one", "ONE")
	p.Locations = nil
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Example", Platform: "careerpage"}
	check := func(city, origin string) {
		t.Helper()
		in.Postings = []Posting{p}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := s.pool.QueryRow(ctx, `SELECT coalesce(array_to_string(j.locations,','),'')=$1
 AND coalesce(j.details->>'city_source','')=$2 AND cardinality(s.source_locations)=$3
 AND cardinality(q.city_ids)=cardinality(j.locations)
 AND NOT EXISTS (SELECT FROM jobs.cities WHERE id=ANY(q.city_ids) AND name<>$1)
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id`, city, origin, len(p.Locations)).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("%q %q: %v", city, origin, err)
		}
	}
	check("", "")
	p.CareerCard = "Software Engineer Mumbai, Maharashtra Experience: 3 years"
	check("Mumbai", "text")
	check("Mumbai", "text")
	p.CareerCard = "Location: Bangalore"
	check("Bengaluru", "text")
	p.Plain = "Location & Engagement\nMumbai, India (offshore). Full-time."
	check("", "")
	p.CareerCard = "Location: Mumbai"
	check("Mumbai", "text")
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET locations='{}',details=details-'city_source'; UPDATE jobs.job_search SET city_ids='{}'`); err != nil {
		t.Fatal(err)
	}
	p.CareerCard = ""
	for i, apply := range []bool{false, true, true} {
		counts, err := s.BackfillCities(ctx, apply)
		if err != nil || counts["text"] != []int{1, 1, 0}[i] {
			t.Fatalf("backfill %d: %v %v", i, counts, err)
		}
	}
	check("Mumbai", "text")
	p.Locations = []string{"Chennai"}
	check("Chennai", "source")
	check("Chennai", "source")
}
