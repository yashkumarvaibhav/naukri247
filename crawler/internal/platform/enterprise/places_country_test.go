package enterprise

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestModernINCountries(t *testing.T) {
	for _, city := range []string{"Indianapolis", "Fort Wayne", "Evansville", "South Bend", "Carmel", "Columbus", "Lafayette", "Bloomington", "Warsaw", "Elkhart"} {
		var p platform.Posting
		modernPlaces(&p, city+", IN<br>Chakan, IN<br>"+city+", IN, 562122")
		if len(p.Locations) != 3 || p.Locations[0].Country != "US" || p.Locations[1].Country != "IN" || p.Locations[2].Country != "IN" {
			t.Errorf("%s: %+v", city, p.Locations)
		}
	}
	for _, label := range []string{"Warsaw, IN, US, 46580", "Oakville, IN, 46201", "Oakville, IN, United States"} {
		var p platform.Posting
		rippleJob{JobLocation: label}.fields(&p)
		if len(p.Locations) != 1 || p.Locations[0].Country != "US" {
			t.Errorf("%s: %+v", label, p.Locations)
		}
	}
}

func TestRippleINList(t *testing.T) {
	var p platform.Posting
	rippleJob{Locations: "Chakan, IN, Warsaw, IN, US, 46580, Sanand, GJ, IN, London, GB"}.fields(&p)
	var countries []string
	for _, l := range p.Locations {
		if l.Country != "" {
			countries = append(countries, l.Country)
		}
	}
	if !slices.Equal(countries, []string{"IN", "US", "IN", "GB"}) {
		t.Errorf("mixed RippleHire places: %+v", p.Locations)
	}
}

// Country fields in the 4dccba1a list fixtures. Oracle office detail
// fixtures also assert individual locations and codes in oracle_town_test.go.
func TestEnterpriseFixtureCountries(t *testing.T) {
	page, err := ripplePage(rippleBoard, []byte(`{"totalJobCount":1,"jobVoList":[{"jobSeq":1,"jobTitle":"Developer","jobLocation":"IND"}]}`))
	if err != nil || len(page.rows) != 1 || len(page.rows[0].Locations) != 1 || page.rows[0].Locations[0].Country != "IN" {
		t.Fatalf("RippleHire: %+v %v", page, err)
	}
	for _, tc := range []struct {
		raw  string
		want []string
	}{
		{`{"Id":11,"PrimaryLocation":"Berlin","PrimaryLocationCountry":"DE","secondaryLocations":[{"Name":"Pune","CountryCode":"IN"}]}`, []string{"DE", "IN"}},
		{`{"Id":12,"PrimaryLocation":"Chennai","PrimaryLocationCountry":"IN"}`, []string{"IN"}},
		{`{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","secondaryLocations":[{"Name":"United States","CountryCode":"US"},{"Name":"Singapore","CountryCode":"SG"}]}`, []string{"IN", "US", "SG"}},
		{`{"Id":7,"PrimaryLocation":"London","PrimaryLocationCountry":"GB"}`, []string{"GB"}},
	} {
		var r requisition
		if err := json.Unmarshal([]byte(tc.raw), &r); err != nil {
			t.Fatal(err)
		}
		locs := r.posting(platform.Board{}).Locations
		if len(locs) != len(tc.want) {
			t.Fatalf("%s: %+v", tc.raw, locs)
		}
		for i, c := range tc.want {
			if locs[i].Country != c {
				t.Errorf("%s: %+v", tc.raw, locs)
			}
		}
	}
}
