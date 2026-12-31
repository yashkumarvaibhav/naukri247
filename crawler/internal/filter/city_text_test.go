package filter

import (
	"strings"
	"testing"
	"time"
)

func TestCityText(t *testing.T) {
	for _, tc := range []struct{ title, body, reason, cities string }{
		{"Engineer", "Location: India", "none", ""},
		{"Engineer - HYD", "Location: India", "title", "Hyderabad"},
		{"[BLR] Developer", "", "title", "Bengaluru"},
		{"Developer [HYD]", "", "title", "Hyderabad"},
		{"Pune | Developer", "", "title", "Pune"},
		{"Developer - Chennai, Tamil Nadu", "", "title", "Chennai"},
		{"Developer - Chennai", "Job title: Developer\nLocation: Chennai\nJob title: Designer\nLocation: Mumbai", "conflict", ""},
		{"Developer", "Location: Bangalore\nFounded: 2001\nIndustry: Retail", "unclear", ""},
		{"Developer", "About the employer\n• Based in Delhi", "none", ""},
		{"Developer", "Customer profile\nLocation: Pune", "none", ""},
		{"Developer", "Location: Pune\nJob details\nWork Location: Dubai", "foreign", ""},
		{"Developer - Client: BLR", "", "none", ""},
		{"Developer, Pune", "", "title", "Pune"},
		{"Engineer - BLR", "", "title", "Bengaluru"},
		{"Engineer (CHN/PNQ/NCR)", "", "title", "Chennai,Delhi NCR,Pune"},
		{"Engineer", "• Job Location:\n Bangalore / Bengaluru, Bombay & Gurgaon", "text", "Bengaluru,Gurugram,Mumbai"},
		{"Engineer", "Work location - Hyderabad, Telangana, India", "text", "Hyderabad"},
		{"Engineer", "Base location: Madras or Chennai", "text", "Chennai"},
		{"Engineer", "Place of posting: New Delhi", "text", "Delhi NCR"},
		{"Engineer", "City:\nKolkata", "text", "Kolkata"},
		{"Engineer", "This role is based out of Pune.", "text", "Pune"},
		{"Engineer", "Based in Bengaluru", "text", "Bengaluru"},
		{"Engineer - Mumbai", "Location: Bombay\nCity: Mumbai", "text", "Mumbai"},
		{"Engineer - BLR", "Location: Remote (Bangalore preferred)", "unclear", ""},
		{"Engineer - BLR", "Location: Bangalore / Dubai", "foreign", ""},
		{"Engineer", "Location: Tokyo", "foreign", ""},
		{"Engineer", "Location: Pune\nLocation: BLR", "conflict", ""},
		{"Engineer - BLR", "Location: Chennai", "conflict", ""},
		{"Engineer", "Location: Pune\nWork location: Atlantis", "unclear", ""},
		{"Engineer", "Headquartered in Mumbai with offices in Pune\nVisit our Hyderabad client", "none", ""},
		{"Engineer", "Company facts\nFounded: 2000\nLocation: Pune\nEmployees: 12", "none", ""},
		{"Engineer", "About us\nLocation: Chennai\nJob details\nLocation: Pune", "text", "Pune"},
		{"Engineer", "Other openings:\nDeveloper\nLocation: Hyderabad", "unclear", ""},
		{"Engineer", "Location: Pune University", "unclear", ""},
		{"Engineer", "Location: Mumbai time zone", "unclear", ""},
		{"Engineer", "Client location: Bengaluru\nTravel to Pune\nOur team is based in Delhi", "none", ""},
		{"Engineer - BLR", "Location: Pune /", "unclear", ""},
		{"Engineer", "Location: Bangalore\n/ Dubai", "unclear", ""},
		{"Engineer", "Location: Pune\nOther locations: Dubai", "unclear", ""},
		{"Engineer", "Company Information\n• Industry: Retail\n• Location: Hyderabad", "none", ""},
		{"Engineer", "Client details\nBased in Mumbai", "none", ""},
		{"Engineer", "Our offices\nLocation: Pune", "none", ""},
		{"Engineer", "Our client is based in Chennai", "none", ""},
		{"Engineer", "The position will be based in Hyderabad, India.", "text", "Hyderabad"},
		{"Engineer", "Work Location: Pune (Hybrid)", "text", "Pune"},
		{"Engineer", "Job Location: Bengaluru (Karnataka)", "text", "Bengaluru"},
		{"Engineer", "Location: New Delhi / Delhi NCR / Gurgaon", "text", "Delhi NCR,Gurugram"},
		{"Engineer", "Location: Chennai or Bangalore\nCity: BLR / CHN", "text", "Bengaluru,Chennai"},
		{"Engineer - HYD", "Location: Dubai", "foreign", ""},
		{"Engineer - Pune", "Other jobs at this company\nLocation: Mumbai", "unclear", ""},
		{"Engineer - product - Pune", "", "none", ""},
		{"Engineer - Chennai / London", "", "none", ""},
		{"Engineer - English language - Delhi", "", "none", ""},
		{"Engineer - Anand", "", "none", ""},
		{"Engineer - Thane", "", "none", ""},
		{"Engineer - Pune Team", "", "none", ""},
		{"Engineer - Project - Bangalore", "", "none", ""},
		{"Engineer - Product: Pune", "", "none", ""},
		{"Engineer - Dubai / Pune", "", "none", ""},
		{"Engineer - HYD", strings.Repeat("x", 199900) + "\nLocation: Pune", "conflict", ""},
		{"Engineer - HYD", strings.Repeat("x", 200001), "unclear", ""},
	} {
		c, r := CityText(tc.title, tc.body)
		if r != tc.reason || strings.Join(c, ",") != tc.cities {
			t.Errorf("%s %.60s = %v %s want %s %s", tc.title, tc.body, c, r, tc.cities, tc.reason)
		}
	}
}

func measureCityText(t *testing.T) {
	bodies := []string{"Location: Pune / Bangalore\n", "Location: Remote (Chennai preferred)\n", "", "Job location:\nHyderabad\n"}
	for i := range bodies {
		bodies[i] += strings.Repeat("Build and maintain data products for distributed teams.\n", 150)
	}
	const n = 2000
	start := time.Now()
	for i := range n {
		CityText("Software Engineer", bodies[i%len(bodies)])
	}
	avg := time.Since(start) / n
	t.Logf("city extraction added %s/job over %d synthetic postings", avg, n)
	if avg > time.Millisecond {
		t.Errorf("city extraction over 1ms per job")
	}
}
