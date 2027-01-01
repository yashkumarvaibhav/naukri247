package crawl

import (
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func checkSFPlaces(t *testing.T, labels, countries []string) {
	t.Helper()
	body := `Results 1 – 1 of 1<table id="searchresults"><tr><td><a href="/job/Engineer/123/">Software Engineer</a><span class="jobLocation">` + strings.Join(labels, `</span><span class="jobLocation">`) + `</span></td></tr></table>`
	p := officePosting(t, platform.SuccessFactors, platform.Board{Token: "careers.fern.test"}, body)
	var codes []string
	for _, l := range p.Locations {
		codes = append(codes, l.Country)
	}
	if !slices.Equal(codes, countries) {
		t.Errorf("%q reader countries %q want %q", labels, codes, countries)
	}
	want := slices.Clone(countries)
	slices.Sort(want)
	want = slices.Compact(want)
	india := slices.Contains(want, "IN")
	for _, local := range []bool{false, true} {
		got := postingPlace(seed.Board{Platform: platform.SuccessFactors, IndiaBased: local}, p)
		slices.Sort(got.CountryCodes)
		if got.Keep != india || (india && !slices.Equal(got.CountryCodes, want)) || (!india && slices.Contains(got.CountryCodes, "IN")) {
			t.Errorf("%q local=%t crawl %+v", labels, local, got)
		}
	}
}

func TestSuccessFactorsIN(t *testing.T) {
	towns := []string{"Hosakote, IN, 562122", "Hosakote, KA, IN, 562122", "Chakan, IN", "Sanand, GJ, IN", "Pithampur, IN, 454775", "Santacruz, MH, IN"}
	for _, town := range towns {
		checkSFPlaces(t, []string{town}, []string{"IN"})
	}
	checkSFPlaces(t, []string{towns[0], towns[2], towns[4]}, []string{"IN", "IN", "IN"})
	for _, label := range []string{"Fort Wayne, IN, 46802", "Indianapolis, IN, US", "Warsaw, IN, US, 46580", "Columbus, IN, 47201", "Oakville, IN, 46201", "Oakville, IN, USA", "Oakville, IN, United States"} {
		checkSFPlaces(t, []string{label}, []string{"US"})
	}
	checkSFPlaces(t, []string{towns[2], "Warsaw, IN", "London, GB"}, []string{"IN", "US", "GB"})
}

// Freeze the country-bearing classic labels from 4dccba1a individually.
// A surviving Indian office must not mask a lost country on another office.
func TestSuccessFactorsFixtureCountries(t *testing.T) {
	for label, code := range map[string]string{"Pune, IN, 411001": "IN", "Delhi, IN": "IN", "India Street, London, GB": "GB", "London, GB": "GB", "Paris, FR": "FR", "India": "IN", "IN": "IN", "Mumbai, India": "IN", "Bangalore, IN": "IN", "Chennai, IN": "IN"} {
		checkSFPlaces(t, []string{label}, []string{code})
	}
}
