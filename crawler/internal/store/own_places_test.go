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
