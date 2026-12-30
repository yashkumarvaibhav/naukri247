package enterprise

import (
	"errors"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func decideOraclePlaces(locations []platform.Location) filter.Place {
	locs := make([]filter.Loc, 0, len(locations))
	for _, l := range locations {
		locs = append(locs, filter.Loc{Text: l.Text, City: l.City, Region: l.Region, Country: l.Country})
	}
	place := filter.Decide(locs, false)
	slices.Sort(place.Cities)
	slices.Sort(place.CountryCodes)
	return place
}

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
		if full := decideOraclePlaces(p.Locations); full.Keep != place.Keep || !slices.Equal(full.Cities, place.Cities) {
			t.Errorf("office decision with region %+v differs from %+v", full, place)
		}
		if err != nil || place.Keep != (tc.country == "IN") || !slices.Equal(place.Cities, tc.want) {
			t.Errorf("%s %s: %+v %v", tc.place, tc.fields, place, err)
		}
	}
}

func TestOracleOfficeTownScenarios(t *testing.T) {
	b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}
	tests := []struct {
		name      string
		initial   []platform.Location
		body      string
		wantLocs  []platform.Location
		wantKeep  bool
		wantReas  string
		wantCity  []string
		wantCodes []string
		wantMode  string
		wantScope string
		checkLocs bool
	}{
		{
			name:    "primary and additional offices",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"},{"Country":"IN","TownOrCity":"Pune"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"Cochin"},{"Country":"IN","TownOrCity":"Hyderabad"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{City: "Trivandrum", Country: "IN"},
				{City: "Pune", Country: "IN"},
				{City: "Cochin", Country: "IN"},
				{City: "Hyderabad", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Hyderabad", "Kochi", "Pune", "Thiruvananthapuram"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "mixed countries across primary and additional offices",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"},{"Country":"US","TownOrCity":"Boston"}],"otherWorkLocations":[{"Country":"US","TownOrCity":"Hyderabad"},{"Country":"IN","TownOrCity":"Cochin"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{City: "Trivandrum", Country: "IN"},
				{City: "Cochin", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Kochi", "Thiruvananthapuram"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "mixed countries on list blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "IN"}, {Text: "United States", Country: "US"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","secondaryLocations":[{"Name":"United States","CountryCode":"US"}],"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"Cochin"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{Text: "United States", Country: "US"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN", "US"},
			wantMode:  "unknown",
		},
		{
			name:    "detail adds foreign secondary location and blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","secondaryLocations":[{"Name":"Singapore","CountryCode":"SG"}],"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{Text: "Singapore", Country: "SG"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN", "SG"},
			wantMode:  "unknown",
		},
		{
			name:    "conflicting primary text and country blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "US"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"US","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "US"},
			},
			checkLocs: true,
			wantKeep:  false,
			wantReas:  "drop_location",
			wantMode:  "unknown",
		},
		{
			name:    "foreign posting rejects India office",
			initial: []platform.Location{{Text: "United States", Country: "US"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"United States","PrimaryLocationCountry":"US","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"Bangalore"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "United States", Country: "US"},
			},
			checkLocs: true,
			wantKeep:  false,
			wantReas:  "drop_location",
			wantMode:  "unknown",
		},
		{
			name:    "foreign posting with matching foreign office keeps non-India eligibility",
			initial: []platform.Location{{Text: "United States", Country: "US"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"United States","PrimaryLocationCountry":"US","workLocation":[{"Country":"US","TownOrCity":"Bangalore"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "United States", Country: "US"},
				{City: "Bangalore", Country: "US"},
			},
			checkLocs: true,
			wantKeep:  false,
			wantReas:  "drop_location",
			wantMode:  "unknown",
		},
		{
			name:    "missing country code on office entries skipped",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"TownOrCity":"Trivandrum"},{"Country":"","TownOrCity":"Pune"},{"Country":"   ","TownOrCity":"Chennai"},{"Country":null,"TownOrCity":"Kochi"}],"otherWorkLocations":[{"Country":"","TownOrCity":"Hyderabad"},{"Country":"IN","TownOrCity":"Bangalore"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{City: "Bangalore", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Bengaluru"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "missing posting country code with India text accepts matching IN office",
			initial: []platform.Location{{Text: "India", Country: ""}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"},{"TownOrCity":"Pune"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: ""},
				{City: "Trivandrum", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Thiruvananthapuram"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:      "missing posting location does not gain eligibility from office",
			initial:   nil,
			body:      `{"items":[{"Id":7,"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs:  nil,
			checkLocs: true,
			wantKeep:  false,
			wantReas:  "drop_location",
			wantMode:  "unknown",
		},
		{
			name:    "empty posting text with IN code accepts matching office",
			initial: []platform.Location{{Text: "", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "", Country: "IN"},
				{City: "Trivandrum", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Thiruvananthapuram"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "blank secondary location blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","secondaryLocations":[{"Name":"","CountryCode":""}],"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{Text: "", Country: ""},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "equivalent explicit India country spellings match and blank towns skip",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"in","TownOrCity":"Pune"},{"Country":" IND ","TownOrCity":"  "},{"Country":"India","TownOrCity":"Chennai"},{"Country":"IND","TownOrCity":"Noida"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{City: "Pune", Country: "IN"},
				{City: "Chennai", Country: "IN"},
				{City: "Noida", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Chennai", "Noida", "Pune"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "repeated aliases and trimmed duplicates normalize cleanly",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"},{"Country":"IN","TownOrCity":" Trivandrum "},{"Country":"IN","TownOrCity":"Thiruvananthapuram"},{"Country":"IN","TownOrCity":"Bangalore"},{"Country":"IN","TownOrCity":"Bengaluru"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"bangalore"},{"Country":"IN","TownOrCity":"Cochin"},{"Country":"IN","TownOrCity":"Kochi"},{"Country":"IN","TownOrCity":"Secunderabad"},{"Country":"IN","TownOrCity":"Hyderabad"},{"Country":"IN","TownOrCity":"Greater Noida"},{"Country":"IN","TownOrCity":"Noida"}]}]}`,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Bengaluru", "Hyderabad", "Kochi", "Noida", "Thiruvananthapuram"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing town on list and detail preserved",
			initial: []platform.Location{{Text: "Bangalore, India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"Bangalore, India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"Cochin"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "Bangalore, India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Bengaluru"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing town added by detail blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"Bangalore, India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{Text: "Bangalore, India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Bengaluru"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing town on list with country-only detail blocks office towns",
			initial: []platform.Location{{Text: "Bangalore, India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "Bangalore, India", Country: "IN"},
				{Text: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Bengaluru"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing secondary town added by detail blocks office towns",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","secondaryLocations":[{"Name":"Pune","CountryCode":"IN"}],"workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{Text: "Pune", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Pune"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing bare town name blocks office towns",
			initial: []platform.Location{{Text: "Hyderabad", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"Hyderabad","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "Hyderabad", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Hyderabad"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing structured city blocks office towns",
			initial: []platform.Location{{City: "Pune", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{City: "Pune", Country: "IN"},
				{Text: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCity:  []string{"Pune"},
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "existing structured region blocks office towns",
			initial: []platform.Location{{Region: "Karnataka", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`,
			wantLocs: []platform.Location{
				{Region: "Karnataka", Country: "IN"},
				{Text: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "India-only location with absent offices",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","Title":"Software Engineer"}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "India-only location with empty and null offices",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[],"otherWorkLocations":null}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
		{
			name:    "India-only location with India as office town",
			initial: []platform.Location{{Text: "India", Country: "IN"}},
			body:    `{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"India"}]}]}`,
			wantLocs: []platform.Location{
				{Text: "India", Country: "IN"},
				{City: "India", Country: "IN"},
			},
			checkLocs: true,
			wantKeep:  true,
			wantReas:  "india",
			wantCodes: []string{"IN"},
			wantMode:  "unknown",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{
				SourceJobID: "7",
				Locations:   slices.Clone(tc.initial),
				NeedsDetail: true,
			}
			err := oracleDetail(b, &p, func(string, []byte) ([]byte, error) {
				return []byte(tc.body), nil
			})
			if err != nil {
				t.Fatalf("oracleDetail error: %v", err)
			}
			if p.NeedsDetail {
				t.Fatalf("NeedsDetail remained true")
			}
			if tc.checkLocs && !slices.Equal(p.Locations, tc.wantLocs) {
				t.Fatalf("locations=%+v want %+v", p.Locations, tc.wantLocs)
			}
			if tc.name == "repeated aliases and trimmed duplicates normalize cleanly" {
				count := 0
				for _, loc := range p.Locations {
					if loc.City == "Trivandrum" {
						count++
					}
				}
				if count != 1 {
					t.Fatalf("trimmed Trivandrum count=%d in %+v", count, p.Locations)
				}
			}
			place := decideOraclePlaces(p.Locations)
			if place.Keep != tc.wantKeep || place.Reason != tc.wantReas ||
				!slices.Equal(place.Cities, tc.wantCity) ||
				!slices.Equal(place.CountryCodes, tc.wantCodes) ||
				place.WorkMode != tc.wantMode ||
				place.RemoteScope != tc.wantScope {
				t.Fatalf("place=%+v want keep=%v reason=%q cities=%v codes=%v mode=%q scope=%q",
					place, tc.wantKeep, tc.wantReas, tc.wantCity, tc.wantCodes, tc.wantMode, tc.wantScope)
			}
		})
	}
}

func TestOracleListCountry(t *testing.T) {
	for _, tc := range []struct {
		name string
		locs []platform.Location
		want string
	}{
		{"nil", nil, ""},
		{"blank", []platform.Location{{Text: "  ", Country: "  "}}, ""},
		{"name and code", []platform.Location{{Text: "India", Country: "IN"}}, "IN"},
		{"code only", []platform.Location{{Country: "in"}}, "IN"},
		{"name only", []platform.Location{{Text: "India"}}, "IN"},
		{"three letter code", []platform.Location{{Text: "India", Country: "IND"}}, "IN"},
		{"repeated same country", []platform.Location{{Text: "India", Country: "IN"}, {Country: "IND"}}, "IN"},
		{"mixed countries", []platform.Location{{Text: "India", Country: "IN"}, {Text: "United States", Country: "US"}}, ""},
		{"conflicting text and code", []platform.Location{{Text: "India", Country: "US"}}, ""},
		{"named town", []platform.Location{{Text: "Bangalore, India", Country: "IN"}}, ""},
		{"secondary town", []platform.Location{{Text: "India", Country: "IN"}, {Text: "Pune", Country: "IN"}}, ""},
		{"remote label", []platform.Location{{Text: "Remote", Country: "IN"}}, ""},
		{"structured city", []platform.Location{{City: "Pune", Country: "IN"}}, ""},
		{"structured region", []platform.Location{{Region: "Karnataka", Country: "IN"}}, ""},
		{"blank secondary", []platform.Location{{Text: "India", Country: "IN"}, {}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := OracleListCountry(tc.locs); got != tc.want {
				t.Fatalf("OracleListCountry(%+v)=%q want %q", tc.locs, got, tc.want)
			}
		})
	}
}

func TestOracleOfficeDetailRetryable(t *testing.T) {
	b := platform.Board{Token: "fable.fa.oraclecloud.com", Site: "CX_1"}
	failed := errors.New("HTTP 503")
	initial := []platform.Location{{Text: "India", Country: "IN"}}

	for _, tc := range []struct {
		name    string
		body    string
		readErr error
		wantErr error
	}{
		{"http error", "", failed, failed},
		{"invalid json", `{"items":[{"Id":7`, nil, errInvalid},
		{"wrong id", `{"items":[{"Id":8,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}]}]}`, nil, errInvalid},
		{"empty items", `{"items":[]}`, nil, errInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := platform.Posting{
				SourceJobID: "7",
				Locations:   slices.Clone(initial),
				NeedsDetail: true,
			}
			err := oracleDetail(b, &p, func(string, []byte) ([]byte, error) {
				if tc.readErr != nil {
					return nil, tc.readErr
				}
				return []byte(tc.body), nil
			})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v want %v", err, tc.wantErr)
			}
			if !p.NeedsDetail || p.DescriptionHTML != "" || !slices.Equal(p.Locations, initial) {
				t.Fatalf("mutated on failure: pending=%v desc=%q locs=%+v", p.NeedsDetail, p.DescriptionHTML, p.Locations)
			}
			err = oracleDetail(b, &p, func(string, []byte) ([]byte, error) {
				return []byte(`{"items":[{"Id":7,"PrimaryLocation":"India","PrimaryLocationCountry":"IN","ExternalDescriptionStr":"Build backend APIs in Go.","workLocation":[{"Country":"IN","TownOrCity":"Trivandrum"}],"otherWorkLocations":[{"Country":"IN","TownOrCity":"Cochin"}]}]}`), nil
			})
			place := decideOraclePlaces(p.Locations)
			if err != nil || p.NeedsDetail || p.DescriptionHTML != "Build backend APIs in Go." ||
				!place.Keep || !slices.Equal(place.Cities, []string{"Kochi", "Thiruvananthapuram"}) {
				t.Fatalf("retry failed: err=%v pending=%v desc=%q place=%+v", err, p.NeedsDetail, p.DescriptionHTML, place)
			}
		})
	}
}
