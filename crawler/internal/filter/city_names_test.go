package filter

import (
	"slices"
	"testing"
)

func TestCityNames(t *testing.T) {
	for _, tc := range []struct {
		loc  Loc
		keep bool
		want []string
	}{
		{Loc{Text: "Ahmadabad City Gujarat India"}, true, []string{"Ahmedabad"}},
		{Loc{Text: "Goregaon West, Andheri, Shaikpet, Telangana, India"}, true, []string{"Hyderabad", "Mumbai"}},
		{Loc{City: "Thrissur", Country: "IN"}, true, []string{"Thrissur"}},
		{Loc{Text: "Vapi, Bhuj, Vapi, Gujarat, India"}, true, []string{"Bhuj", "Vapi"}},
		{Loc{Text: "Pune, Gwalior, India"}, true, []string{"Gwalior", "Pune"}},
		{Loc{Text: "Anand, India"}, true, nil},
		{Loc{City: "Anand", Region: "Gujarat", Country: "IN"}, true, []string{"Anand"}},
		{Loc{Text: "Jammu and Kashmir, India"}, true, nil},
		{Loc{Text: "Haveli, Sadar Bazar, Rangareddy, India"}, true, nil},
		{Loc{Text: "Fablequartz India"}, true, nil},
		{Loc{Text: "Gwalior Road, India"}, true, nil},
		{Loc{Text: "Salem, Oregon, USA"}, false, nil},
		{Loc{Text: "Salem, Tamil Nadu, India"}, true, []string{"Salem"}},
		{Loc{Text: "Hyderabad, Pakistan"}, false, nil},
		{Loc{Text: "Hyderbad, Pakistan"}, false, nil},
		{Loc{Text: "Benguluru India", Country: "US"}, false, nil},
		{Loc{Text: "Gwalior"}, false, nil},
	} {
		got := Decide([]Loc{tc.loc}, false)
		if got.Keep != tc.keep || !slices.Equal(got.Cities, tc.want) {
			t.Errorf("%+v got %+v want keep=%t cities=%v", tc.loc, got, tc.keep, tc.want)
		}
	}
}

func TestDisplayCityDoesNotChangeScope(t *testing.T) {
	p := Decide([]Loc{{Text: "Remote India, Gwalior"}}, false)
	if !p.Keep || p.WorkMode != "remote" || p.RemoteScope != "india" || !slices.Equal(p.Cities, []string{"Gwalior"}) {
		t.Errorf("remote %+v", p)
	}
	if GateOverseas(p, "The engineer works onsite in Wilton, CT, United States.").Keep {
		t.Error("display city overrode worksite gate")
	}
}

func TestDisplayCityContext(t *testing.T) {
	for _, a := range displayCities {
		loc := Loc{City: a.name, Region: a.state, Country: "IN"}
		if p := Decide([]Loc{loc}, false); !slices.Contains(p.Cities, a.city) {
			t.Errorf("%+v: missing %s in %v", loc, a.city, p.Cities)
		}
		loc.Country = "US"
		if p := Decide([]Loc{loc, {Country: "IN"}}, false); len(p.Cities) != 0 {
			t.Errorf("%+v: borrowed India from another office: %v", loc, p.Cities)
		}
	}
}

func TestCityNamesWithPlaceAlternatives(t *testing.T) {
	foreign := Decide([]Loc{{Text: "Gwalior"}, {City: "London", Country: "GB"}}, false)
	if foreign.Keep || foreign.Reason != "drop_location" || len(foreign.Cities) != 0 {
		t.Errorf("display name alone beside a foreign office: %+v", foreign)
	}
	regional := Decide([]Loc{{Text: "Remote APAC"}, {City: "Thrissur", Country: "IN"}}, false)
	if !regional.Keep || regional.Reason != "india" || regional.RemoteScope != "apac" ||
		!slices.Equal(regional.Cities, []string{"Thrissur"}) {
		t.Errorf("regional remote offer beside an Indian town: %+v", regional)
	}
}
