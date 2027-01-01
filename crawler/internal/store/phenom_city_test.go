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
		"Bengaluru, Karnataka (IN-KA), India (IN).":            "Bengaluru",
		"Bangalore, Karnataka (IN-KA), India (IN).":            "Bengaluru",
		"Pune, Maharashtra, India (IN).":                       "Pune",
		"Bangalore, Karnātaka (IN-KA), India (IN).":            "Bengaluru",
		"Bangalore, Karn?taka (IN-KA), India (IN).":            "Bengaluru",
		"bengaluru, karn?taka (in-ka), India (IN).":            "Bengaluru",
		"Bengaluru, Karnātaka (IN-KA), India (IN).":            "Bengaluru",
		"bangalore, karnātaka, India (IN).":                    "Bengaluru",
		"BeNgAlUrU, Karna\u0304taka, India (IN).":              "Bengaluru",
		"Bangalore, Other (IN-KA), India (IN).":                "Bengaluru",
		"Mumbai, Mahārāshtra (IN-MH), India (IN).":             "Mumbai",
		"mumbai, Mah?r?shtra (IN-MH), India (IN).":             "Mumbai",
		"Mumbai, Mahārāshtra, India (IN).":                     "Mumbai",
		"Chennai, Tamil Nādu (IN-TN), India (IN).":             "Chennai",
		"chennai, Tamil N?du (IN-TN), India (IN).":             "Chennai",
		"CHENNAI, Tamil Na\u0304du, India (IN).":               "Chennai",
		"Pune, Mahārāshtra (IN-MH), India (IN).":               "Pune",
		"pune, Maha\u0304ra\u0304shtra, India (IN).":           "Pune",
		"Coimbatore, Tamil Nādu (IN-TN), India (IN).":          "Coimbatore",
		"coimbatore, Tamil Nādu, India (IN).":                  "Coimbatore",
		"Hyderabad, Telang?na (IN-TS), India (IN).":            "Hyderabad",
		"Hyderabad, Telang?na (IN-TG), India (IN).":            "Hyderabad",
		"Bangalore, Karn?taka, India (IN).":                    "",
		"Mumbai, Mah?r?shtra, India (IN).":                     "",
		"Chennai, Tamil N?du, India (IN).":                     "",
		"Pune, Karnātaka, India (IN).":                         "",
		"Mumbai, Mahārāshtra (IN-KA), India (IN).":             "",
		"Bengaluru, Karn?taka (IN-TN), India (IN).":            "",
		"Chennai, Tamil Nādu (IN-MH), India (IN).":             "",
		"Pune, Maharashtra/Karnataka (IN-MH), India (IN).":     "",
		"Pune, Maharashtra or Karnataka (IN-MH), India (IN).":  "",
		"Pune, Maharashtra and Karnataka (IN-MH), India (IN).": "",
		"Chennai, Tamil Nādu (IN-TN/IN-KA), India (IN).":       "",
		"Pune, Maharashtra (IN-MH)/(IN-KA), India (IN).":       "",
		"Bangalore/Pune, Karnātaka (IN-KA), India (IN).":       "",
		"Remote, Karnātaka (IN-KA), India (IN).":               "",
		"Pune, London (IN-MH), India (IN).":                    "",
		"Pune, Canada (IN-MH), India (IN).":                    "",
		"Pune, Remote (IN-MH), India (IN).":                    "",
		"Bangalore, Karn?taka (IN-KA), India.":                 "",
		"Chennai, Tamil Nādu (IN-TN), India (US).":             "",
		"Mumbai, Mahārāshtra (IN-MH), UK (IN).":                "",
		pune: "Pune",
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
		preview, origin := PreviewLocations("phenom", p)
		if !slices.Equal(preview, got) || origin != why {
			t.Fatalf("preview %v/%s canonical %v/%s", preview, origin, got, why)
		}
		if want == "" && len(got) > 0 || want != "" && (!slices.Equal(got, []string{want}) || why != "text") {
			t.Errorf("%q got %v/%s want %q", suffix, got, why, want)
		}
	}
	for _, prefix := range []string{"Client address: ", "Other team wants analysts to ", "Our offices: ", "Visitors are invited to ", "This is a remote role. "} {
		p.Plain = prefix + "join our team in " + pune
		if got, _ := displayLocations(p, nil); len(got) > 0 {
			t.Errorf("%s got %v", prefix, got)
		}
	}
	p.Plain = invite + pune + "\nBenefits include remote/hybrid options."
	if got, why := displayLocations(p, nil); why != "text" || !slices.Equal(got, []string{"Pune"}) {
		t.Fatal(got, why)
	}
	p.WorkMode = "remote"
	if got, _ := displayLocations(p, nil); len(got) > 0 {
		t.Fatal(got)
	}
	p.WorkMode = "hybrid"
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

func TestFileDisplayParity(t *testing.T) {
	for _, kind := range []string{"phenom", "greenhouse", "workday"} {
		for _, body := range []string{
			"Service centres include Chennai and Delhi.\nLocation:\nMumbai, India",
			"Join our team in Bangalore, Karnataka (IN-KA), India (IN).",
			"Job location: Pune\nLocation: Mumbai",
		} {
			p := Posting{HasPlain: true, Plain: body, CountryCodes: []string{"IN"}, WorkMode: "hybrid", Title: "Engineer"}
			before := hashPosting(p, nil, nil)
			got, why := PreviewLocations(kind, p)
			p.textPlatform = kind
			want, origin := displayLocations(p, nil)
			if !slices.Equal(got, want) || why != origin || len(p.Locations) != 0 || !slices.Equal(before, hashPosting(p, nil, nil)) {
				t.Errorf("%s got %v/%s want %v/%s", kind, got, why, want, origin)
			}
			if strings.HasPrefix(body, "Service") && (!slices.Equal(got, []string{"Mumbai"}) || why != "text") {
				t.Fatal(got, why)
			}
		}
	}
	for _, p := range []Posting{{Plain: "Location: Pune"}, {HasPlain: true, Plain: "  "}} {
		if got, why := PreviewLocations("phenom", p); len(got) != 0 || why != "unavailable" {
			t.Fatal(got, why)
		}
	}
}

func TestPhenomPreservesExistingCity(t *testing.T) {
	const generic = "Join our team in building reliable services."
	for _, tc := range []struct{ title, body, origin string }{
		{"Engineer - Pune", generic, "title"},
		{"Engineer", "Location: Pune, India\n" + generic, "text"},
		{"Engineer - Pune", "Join our team in Pune, Maharashtra, India.", "title"},
	} {
		p := Posting{Title: tc.title, Plain: tc.body, HasPlain: true, CountryCodes: []string{"IN"}}
		want, origin := displayLocations(p, nil)
		if !slices.Equal(want, []string{"Pune"}) || origin != tc.origin {
			t.Fatalf("invalid baseline %q %q got %v/%s", tc.title, tc.body, want, origin)
		}
		p.textPlatform = "phenom"
		got, why := displayLocations(p, nil)
		preview, source := PreviewLocations("phenom", p)
		if !slices.Equal(got, want) || why != origin || !slices.Equal(preview, want) || source != origin {
			t.Errorf("%q %q canonical %v/%s preview %v/%s want %v/%s", tc.title, tc.body, got, why, preview, source, want, origin)
		}
	}
}
