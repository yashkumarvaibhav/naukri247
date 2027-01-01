package store

import (
	"slices"
	"strings"
	"testing"
)

func TestPhenomDisplay(t *testing.T) {
	const invite = "We seek an engineer to join our team in "
	const pune = "Pune, Maharashtra (IN-MH), India (IN)."
	p := Posting{textPlatform: "phenom", CountryCodes: []string{"IN"}, HasPlain: true, WorkMode: "hybrid", Title: "Engineer"}
	for suffix, want := range map[string]string{
		"Bengaluru, Karnataka (IN-KA), India (IN).":                   "Bengaluru",
		"Bangalore, Karnataka (IN-KA), India (IN).":                   "Bengaluru",
		"Pune, Maharashtra, India (IN).":                              "Pune",
		pune:                                                          "Pune",
		"Remote, Maharashtra (IN-MH), India (IN).":                    "",
		"Andaman and Nicobar Islands, India (IN).":                    "",
		"BLR/HYD/CHN/NOI/PUN/GUR, Karnataka (IN-KA), India (IN).":     "",
		"BLR/Noida/HYD, Uttar Pradesh (IN-UP), India (IN).":           "",
		"Bangalore/Hyderabad/Chennai, Karnataka (IN-KA), India (IN).": "",
		"Noida, Bangalore, Uttar Pradesh (IN-UP), India (IN).":        "",
		"Hyderbad, Andhra Pradesh (IN-AP), India (IN).":               "",
		"Hyderabad, Andhra Pradesh (IN-AP), India (IN).":              "",
		"Pune, Maharashtra (IN-KA), India (IN).":                      "",
		"Pune, Maharashtra (IN-MH), India (IN) or Mumbai.":            "",
		"Pune, Maharashtra (IN-MH), India":                            "",
		pune + "\nLocation: Mumbai":                                   "",
		pune + "\nLocation: London, UK":                               "",
		pune + "\n" + invite + pune:                                   "",
		pune + "\nWork mode: Remote":                                  "",
		pune + "\nOffice locations: Pune, Mumbai":                     "",
	} {
		p.Plain = strings.Repeat("Testing. ", 100) + "\n" + invite + suffix
		got, why := displayLocations(p, nil)
		if want == "" && len(got) > 0 || want != "" && (!slices.Equal(got, []string{want}) || why != "text") {
			t.Errorf("%q got %v/%s want %q", suffix, got, why, want)
		}
	}
	p.Plain = invite + pune
	for _, title := range []string{"Engineer - Mumbai", "Engineer (Remote)", "Engineer - London", "Engineer - Pune/Mumbai"} {
		p.Title = title
		if got, _ := displayLocations(p, nil); len(got) > 0 {
			t.Errorf("%s got %v", title, got)
		}
	}
	p.Title = "Engineer"
	p.Locations = []string{"Mumbai"}
	if got, why := displayLocations(p, nil); why != "source" || !slices.Equal(got, p.Locations) {
		t.Fatal(got, why)
	}
	p.Locations = sourceLocations([]string{"Pune"}, "text")
	p.Plain = "Updated duties"
	if got, _ := displayLocations(p, nil); len(got) > 0 {
		t.Fatal(got)
	}
	p.Plain = invite + pune
	p.textPlatform = "workday"
	if got, why := displayLocations(p, nil); len(got) > 0 || why != "none" {
		t.Fatal(got, why)
	}
}
