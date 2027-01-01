package filter

import "testing"

func TestWidePlaces(t *testing.T) {
	for _, c := range []struct{ raw, body, line, city string }{
		{"Ernakulam India Ernakulam India", "", "", "Ernakulam"},
		{"Ernakulam KL IN", "", "", "Ernakulam"},
		{"Mundra GJ IN", "", "", "Mundra"},
		{"Sanand - 411B - Operations, India", "", "", "Sanand"},
		{"Sanand - 411B - Operations, USA", "", "", ""},
		{"Glasgow, UK IN", "", "", ""},
		{"Remote, India", "Visit the office every Thursday", "India", ""},
		{"India", "Job Location: Gujarat\nWork mode: Hybrid", "Gujarat, India", ""},
		{"India India IN", "", "India", ""},
		{"India | Pune, India", "", "", "Pune"},
		{"Ernakulam, Kerala, India IN", "", "", "Ernakulam"},
		{"Ratnagiri, Maharashtra, India", "", "", "Ratnagiri"},
		{"Ratnagiri, Kerala, India", "", "Kerala, India", ""},
		{"Ernakulam, Gujarat, India", "", "Gujarat, India", ""},
		{"Sanand, Gujarat, India", "", "", "Sanand"},
		{"Sanand, Kerala, India", "", "Kerala, India", ""},
		{"Mundra, Gujarat, India", "", "", "Mundra"},
		{"Gujarat Labs Pvt Ltd", "", "", ""},
		{"Kerala, Gujarat", "", "Gujarat, Kerala, India", ""},
		{"Remote - India", "One office day each week", "India", ""},
		{"Remote (India)", "", "Remote, India", ""},
		{"Remote", "", "Remote", ""},
		{"Worldwide - remote", "", "Remote, worldwide", ""},
		{"Remote - APAC", "", "Remote, APAC", ""},
		{"PAN India", "", "Across India", ""},
		{"US | IN | SG", "", "India", ""},
		{"Australia / India", "", "India", ""},
		{"United States | France", "", "", ""},
		{"Head Office Pune, India", "", "", ""},
		{"", "Interview location: Pune\nHead office: Bengaluru", "", ""},
		{"", "Job Location: Gujarat", "Gujarat, India", ""},
		{"", "Other jobs\nJob Location: Pune", "", ""},
		{"", "Interview details\nLocation: Pune", "", ""},
		{"", "Work mode: Work from home", "Remote", ""},
		{"", "Location: Ready to work in India or abroad", "", ""},
		{"", "Location: Pune\nLocation: Kerala", "", ""},
		{"London, United Kingdom", "Location: India", "", ""},
		{"Remote - APAC Singapore", "", "", ""},
		{"US | Remote India India", "", "Remote, India", ""},
		{"Gujarat Engineering, India", "", "India", ""},
		{"India", "Location: Remote\nWork from office on Mondays", "India", ""},
		{"", "", "", ""},
	} {
		line, city := WidePlace([]string{c.raw}, c.body, "")
		if line != c.line || city != c.city {
			t.Errorf("%q: got %q %q, want %q %q", c.raw, line, city, c.line, c.city)
		}
	}
}
