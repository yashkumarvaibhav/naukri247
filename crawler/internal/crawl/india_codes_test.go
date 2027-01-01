package crawl

import (
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestJuniperLoomStoredCountries(t *testing.T) {
	for _, tc := range []struct {
		places []filter.Loc
		want   string
	}{
		{[]filter.Loc{{City: "Kalve", Region: "Maharashtra", Country: "IN"}}, "IN"},
		{[]filter.Loc{{City: "New Delhi", Region: "Delhi", Country: "IN"}, {City: "Mumbai", Region: "Maharashtra", Country: "IN"}, {City: "Chennai", Region: "Tamil Nadu", Country: "IN"}}, "IN"},
		{[]filter.Loc{{City: "Bengaluru", Region: "Karnataka", Country: "IN"}, {City: "Al Khobar", Region: "Eastern Province", Country: "SA"}, {City: "Riyadh", Country: "SA"}}, "IN,SA"},
		{[]filter.Loc{{Country: "SA"}, {Country: "IN"}, {Country: "PK"}, {Country: "EG"}, {Country: "JO"}, {Country: "AE"}}, "AE,EG,IN,JO,PK,SA"},
		{[]filter.Loc{{City: "Sydney", Region: "New South Wales", Country: "AU"}, {Country: "IN"}, {Country: "PK"}, {Country: "PH"}}, "AU,IN,PH,PK"},
		{[]filter.Loc{{Country: "IN"}}, "IN"},
		{[]filter.Loc{{Text: "India", Country: "IN"}}, "IN"},
		{[]filter.Loc{{Text: "IN KA - Ecity Corporate"}}, "IN"},
		{[]filter.Loc{{Text: "Alappuzha, Kerala"}}, "IN"},
		{[]filter.Loc{{City: "Hyderabad"}}, "IN"},
		{[]filter.Loc{{Text: "Bengaluru"}}, "IN"},
		{[]filter.Loc{{Country: "TG"}, {Country: "IN"}}, "IN,TG"},
	} {
		p := filter.DecidePosting("Software Engineer", tc.places, false)
		row := reuseStoredBody(store.Posting{CountryCodes: p.CountryCodes}, store.SourceInfo{Stored: true})
		if !p.Keep || strings.Join(row.CountryCodes, ",") != tc.want {
			t.Errorf("%+v: fresh %v reused %v want %s", tc.places, p.CountryCodes, row.CountryCodes, tc.want)
		}
	}
}

func TestJuniperLoomOtherOffices(t *testing.T) {
	for _, places := range [][]filter.Loc{
		{{Text: "Fort Wayne, IN"}}, {{Text: "Indianapolis IN US"}}, {{Text: "Work IN London"}}, {{Text: "IN SALES"}},
		{{City: "Hyderabad", Country: "PK"}}, {{City: "Kochi", Country: "JP"}}, {{City: "Bengaluru", Country: "US"}},
		{{City: "Hyderabad", Text: "Hyderabad, Pakistan"}}, {{Text: "Kochi, Japan"}},
		{{Country: "SA"}, {Country: "PK"}, {Country: "EG"}}, {{Country: "AU"}, {Country: "PH"}}, {{Country: "TG"}, {Country: "MH"}}, {{Text: "Remote US only"}},
	} {
		if p := filter.Decide(places, false); p.Keep {
			t.Errorf("%+v: %+v", places, p)
		}
	}
}

func TestJuniperLoomDetailCountries(t *testing.T) {
	row := reuseStoredBody(store.Posting{CountryCodes: []string{"IN", "SA"}}, store.SourceInfo{Stored: true, CountryCodes: []string{"IN", "TG"}, RemoteScope: "apac", WorkMode: "remote"})
	if strings.Join(row.CountryCodes, ",") != "IN,SA,TG" || row.RemoteScope != "apac" || row.WorkMode != "remote" {
		t.Fatalf("lost detail: %+v", row)
	}
}
