package filter

import "testing"

func TestMixedWorksite(t *testing.T) {
	for _, tc := range []struct{ example, city, requirement string }{
		{"18586", "Bengaluru", "If selected, the work location would be onsite at Al-Khobar, Saudi Arabia."},
		{"18587", "Bengaluru", "If selected, the work location would be onsite at Saudi Arabia."},
		{"18590", "Bengaluru", "The work location would be at Al Khobar, Saudi Arabia."},
		{"22103", "Chennai", "Requirements • Willingness to work in Saudi Arabia and adapt to local work conditions."},
	} {
		t.Run(tc.example, func(t *testing.T) {
			title := "Systems Engineer (MDM) (Saudi Arabia)"
			locs := []Loc{{City: "Al Khobar", Country: "SA"}, {City: tc.city, Country: "IN"}}
			if tc.example == "18586" {
				locs = append(locs, Loc{City: "Chennai", Country: "IN"})
			}
			if tc.city == "Chennai" {
				locs = append(locs, Loc{City: "Karachi", Country: "PK"}, Loc{City: "Manila", Country: "PH"})
			}
			p := DecidePosting(title, locs, false)
			if !p.Keep || !containsStr(p.Cities, tc.city) || !containsStr(p.CountryCodes, "SA") {
				t.Fatalf("missing mixed listing: %+v", p)
			}
			if ConfirmedWorksite(p, title, "") || !ConfirmedWorksite(p, title, "Build systems. "+tc.requirement) {
				t.Fatal("expected exclusion only with matching employee requirement")
			}
		})
	}
}

func TestWorksiteAlternatives(t *testing.T) {
	const title = "Engineer (Saudi Arabia)"
	const required = "Candidates must work in Saudi Arabia."
	p := DecidePosting(title, []Loc{{City: "Chennai", Country: "IN"}}, false)
	for _, text := range []string{
		"", "We are based in Saudi Arabia.", "Our client is based in Saudi Arabia.",
		"About Us\nWork location: Saudi Arabia.", "Preferred qualifications\nWillingness to work in Saudi Arabia.",
		"Support customers who work in Saudi Arabia.", "Experience in the Saudi Arabia market.",
		"Candidates must travel to Saudi Arabia.", "Candidates must work in Saudi Arabia during visits.",
		"Candidates must work in Saudi Arabia time zones.", "No willingness to work in Saudi Arabia required.",
		"Candidates must work in Dubai.", "Willingness to work in Saudi Arabia or Chennai.",
		required + " India is also an option.", required + " You can also work from Pune.",
		required + " Remote worldwide.", required + " Work from anywhere.", required + " Work location: Singapore.",
	} {
		if ConfirmedWorksite(p, title, text) {
			t.Errorf("unexpected exclusion for %q", text)
		}
	}
	for _, alt := range []string{"Engineer", "Engineer (Saudi Arabia) - Chennai", "Engineer (Saudi Arabia) - Dubai", "Engineer - Saudi Arabia clients"} {
		if ConfirmedWorksite(p, alt, required) {
			t.Errorf("unexpected exclusion for %q", alt)
		}
	}
	for _, scope := range []string{"worldwide", "apac", "india"} {
		if ConfirmedWorksite(Place{RemoteScope: scope}, title, required) {
			t.Errorf("lost remote option %s", scope)
		}
	}
	if !ConfirmedWorksite(p, "Analyst - Dubai", "Work location: Dubai, UAE.") ||
		ConfirmedWorksite(p, "Analyst - Dubai", "Work location: Abu Dhabi, UAE.") {
		t.Fatal("a city title requires city-level agreement")
	}
}

func TestWorksiteHybridTitle(t *testing.T) {
	const required = "Candidates must work in Saudi Arabia."
	locs := []Loc{{City: "Chennai", Country: "IN"}, {City: "Al Khobar", Country: "SA"}}
	for _, tc := range []struct {
		title   string
		exclude bool
	}{
		{"Engineer (Hybrid) (Saudi Arabia)", false},
		{"Hybrid Cloud Engineer (Saudi Arabia)", true},
	} {
		place := DecidePosting(tc.title, locs, false)
		if place.Reason != "india" || place.WorkMode != "unknown" || place.RemoteScope != "" {
			t.Fatalf("unexpected feed decision: %+v", place)
		}
		if got := ConfirmedWorksite(place, tc.title, required); got != tc.exclude {
			t.Errorf("%q: confirmed=%t, want %t", tc.title, got, tc.exclude)
		}
	}
}

func TestWorksiteJobLocation(t *testing.T) {
	const title = "Piping Engineer (Saudi Arabia)"
	const required = "If selected, the job location would be onsite at Saudi Arabia."
	locs := []Loc{{City: "Chennai", Country: "IN"}, {City: "Delhi NCR", Country: "IN"}, {City: "Mumbai", Country: "IN"}}
	p := DecidePosting(title, locs, false)
	if !p.Keep || p.Reason != "india" || len(p.Cities) != 3 {
		t.Fatalf("expected all three Indian feed cities: %+v", p)
	}
	if !ConfirmedWorksite(p, title, required) {
		t.Fatal("matching job location should confirm the foreign worksite")
	}
	for _, text := range []string{
		"", required + " Chennai is also an option.", required + " Hybrid work available.",
		required + " Remote work available.", "The client's job location is in Saudi Arabia.",
		"Travel to the job location in Saudi Arabia is required.",
	} {
		if ConfirmedWorksite(p, title, text) {
			t.Errorf("unexpected foreign worksite for %q", text)
		}
	}
}
