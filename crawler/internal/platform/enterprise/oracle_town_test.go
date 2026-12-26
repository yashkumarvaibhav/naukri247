package enterprise

import (
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestOracleOfficeTowns(t *testing.T) {
	const office = `"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]`
	for _, tc := range []struct {
		place, country, fields string
		want                   []string
	}{
		{"India", "IN", office, []string{"Thiruvananthapuram"}},
		{"India", "IN", `"workLocation":[{"Country":"US","TownOrCity":"Boston"}]`, nil},
		{"United States", "US", office, nil},
		{"Bangalore, India", "IN", office, []string{"Bengaluru"}},
		{"India", "IN", office + `,"otherWorkLocations":[{"Country":"IN","TownOrCity":"Cochin"}]`, []string{"Kochi", "Thiruvananthapuram"}},
		{"India", "IN", `"otherWorkLocations":[{"Country":"IN","TownOrCity":"Bangalore"}]`, []string{"Bengaluru"}},
		{"India", "IN", `"Title":"Software Engineer"`, nil},
	} {
		b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}
		p := requisition{ID: "7", PrimaryLocation: tc.place, PrimaryLocationCountry: tc.country}.posting(b)
		err := oracleDetail(b, &p, func(string, []byte) ([]byte, error) {
			return []byte(`{"items":[{"Id":7,"PrimaryLocation":"` + tc.place + `","PrimaryLocationCountry":"` + tc.country + `",` + tc.fields + `}]} `), nil
		})
		var locs []filter.Loc
		for _, l := range p.Locations {
			locs = append(locs, filter.Loc{Text: l.Text, City: l.City, Country: l.Country})
		}
		place := filter.Decide(locs, false)
		slices.Sort(place.Cities)
		if err != nil || place.Keep != (tc.country == "IN") || !slices.Equal(place.Cities, tc.want) {
			t.Errorf("%s %s: %+v %v", tc.place, tc.fields, place, err)
		}
	}
}
