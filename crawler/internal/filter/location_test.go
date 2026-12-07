package filter

import "testing"

func TestLocationTable(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		country string
		remote  *bool
		indiaCo bool
		keep    bool
		city    string
		mode    string
		scope   string
		unknown bool
	}{
		{"bengaluru full", "Bengaluru, Karnataka, India", "", nil, false, true, "Bengaluru", "unknown", "", false},
		{"bangalore", "Bangalore", "", nil, false, true, "Bengaluru", "unknown", "", false},
		{"gurgaon", "Gurgaon", "", nil, false, true, "Gurugram", "unknown", "", false},
		{"gurugram", "Gurugram", "", nil, false, true, "Gurugram", "unknown", "", false},
		{"remote india", "Remote - India", "", nil, false, true, "", "remote", "india", false},
		{"remote apac", "Remote (APAC)", "", nil, false, true, "", "remote", "apac", false},
		{"remote global", "Remote (global)", "", nil, false, true, "", "remote", "worldwide", false},
		{"us remote", "US-Remote", "", nil, false, false, "", "", "", false},
		{"two cities", "Bangalore / Hyderabad", "", nil, false, true, "Bengaluru", "unknown", "", false},
		{"pune mh", "Pune, MH", "", nil, false, true, "Pune", "unknown", "", false},
		{"singapore", "Singapore", "", nil, false, false, "", "", "", false},
		{"bombay", "Bombay", "", nil, false, true, "Mumbai", "unknown", "", false},
		{"new delhi", "New Delhi", "", nil, false, true, "Delhi NCR", "unknown", "", false},
		{"delhi ncr", "Delhi NCR", "", nil, false, true, "Delhi NCR", "unknown", "", false},
		{"chennai", "Chennai, Tamil Nadu", "", nil, false, true, "Chennai", "unknown", "", false},
		{"kolkata", "Calcutta", "", nil, false, true, "Kolkata", "unknown", "", false},
		{"hybrid blr", "Hybrid - Bengaluru", "", nil, false, true, "Bengaluru", "hybrid", "india", false},
		{"wfh india", "Work from home, India", "", nil, false, true, "", "remote", "india", false},
		{"plain remote india co", "Remote", "", nil, true, true, "", "remote", "india", false},
		{"plain remote foreign co", "Remote", "", nil, false, false, "", "", "", false},
		{"worldwide", "Worldwide", "", nil, false, true, "", "remote", "worldwide", false},
		{"anywhere", "Anywhere", "", nil, false, true, "", "remote", "worldwide", false},
		{"remote us words", "Remote - United States", "", nil, false, false, "", "", "", false},
		{"london", "London, United Kingdom", "", nil, false, false, "", "", "", false},
		{"berlin", "Berlin, Germany", "", nil, false, false, "", "", "", false},
		{"india country only", "India", "", nil, false, true, "", "unknown", "", false},
		{"no loc india co", "", "", nil, true, true, "", "unknown", "", true},
		{"no loc foreign co", "", "", nil, false, false, "", "", "", false},
		{"structured in", "Austin", "IN", nil, false, true, "", "unknown", "", false},
		{"structured us beats text", "Bangalore", "US", nil, false, false, "", "", "", false},
		{"structured remote in", "Remote", "India", nil, false, true, "", "remote", "india", false},
		{"noida", "Noida", "", nil, false, true, "Noida", "unknown", "", false},
		{"ahmedabad", "Ahmedabad, Gujarat", "", nil, false, true, "Ahmedabad", "unknown", "", false},
		{"jaipur", "Jaipur", "", nil, false, true, "Jaipur", "unknown", "", false},
		{"kochi", "Kochi", "", nil, false, true, "Kochi", "unknown", "", false},
		{"indore", "Indore", "", nil, false, true, "Indore", "unknown", "", false},
		{"chandigarh", "Chandigarh", "", nil, false, true, "Chandigarh", "unknown", "", false},
		{"remote asia", "Remote, Asia", "", nil, false, true, "", "remote", "apac", false},
		{"asia pacific", "Asia Pacific - Remote", "", nil, false, true, "", "remote", "apac", false},
		{"bang slash remote", "Bangalore / Remote", "", nil, false, true, "Bengaluru", "hybrid", "india", false},
		{"mysore", "Mysore", "", nil, false, true, "Mysuru", "unknown", "", false},
		{"vizag", "Vizag", "", nil, false, true, "Visakhapatnam", "unknown", "", false},
		{"multiple unknown india co", "Multiple locations", "", nil, true, true, "", "unknown", "", true},
		{"multiple unknown foreign", "Multiple locations", "", nil, false, false, "", "", "", false},
		{"canada remote", "Remote - Canada", "", nil, false, false, "", "", "", false},
		{"europe remote", "Remote - Europe", "", nil, true, false, "", "", "", false},
		{"city and sg", "Bangalore / Singapore", "", nil, false, true, "Bengaluru", "unknown", "", false},
		{"remote bool structured", "Bengaluru", "IN", boolPtr(true), false, true, "Bengaluru", "hybrid", "india", false},
		{"onsite word", "Onsite - Bengaluru", "", nil, false, true, "Bengaluru", "onsite", "", false},
		{"hybrid cloud", "hybrid cloud", "", nil, true, true, "", "unknown", "", true},
		{"remote support", "remote support", "", nil, true, true, "", "unknown", "", true},
		{"not remote", "not remote", "", nil, true, true, "", "unknown", "", true},
		// Audited witness: Chattanooga, TN was counted as Tamil Nadu.
		{"chattanooga tn", "Chattanooga, TN", "", nil, false, false, "", "", "", false},
		{"chattanooga tn india co", "Chattanooga, TN", "", nil, true, false, "", "", "", false},
		{"remote chattanooga tn", "Remote - Chattanooga, TN", "", nil, false, false, "", "", "", false},
		{"remote chattanooga tn india co", "Remote - Chattanooga, TN", "", nil, true, false, "", "", "", false},
		{"hartford ct", "Hartford, CT", "", nil, false, false, "", "", "", false},
		{"salt lake ut", "Salt Lake City, UT", "", nil, false, false, "", "", "", false},
		{"chennai tn code", "Chennai, TN", "", nil, false, true, "Chennai", "unknown", "", false},
		{"tamil nadu spelled", "Tamil Nadu", "", nil, false, true, "", "unknown", "", false},
		{"dehradun ut", "Dehradun, UT", "", nil, false, true, "Dehradun", "unknown", "", false},
		{"uttarakhand spelled", "Uttarakhand", "", nil, false, true, "", "unknown", "", false},
		{"raipur ct", "Raipur, CT", "", nil, false, true, "Raipur", "unknown", "", false},
		{"chhattisgarh spelled", "Chhattisgarh", "", nil, false, true, "", "unknown", "", false},
		{"remote chennai tn", "Remote - Chennai, TN", "", nil, false, true, "Chennai", "hybrid", "india", false},
		{"remote india and chattanooga", "Remote - India - Chattanooga, TN", "", nil, false, true, "", "remote", "india", false},
		{"mixed bengaluru chattanooga", "Bengaluru / Chattanooga, TN", "", nil, false, true, "Bengaluru", "unknown", "", false},
		{"structured in chattanooga", "Chattanooga, TN", "IN", nil, false, true, "", "unknown", "", false},
		{"structured us chattanooga", "Chattanooga, TN", "US", nil, false, false, "", "", "", false},
	}
	if len(cases) < 40 {
		t.Fatalf("need >=40 cases, have %d", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Decide([]Loc{{Text: tc.text, Country: tc.country, Remote: tc.remote}}, tc.indiaCo)
			if p.Keep != tc.keep {
				t.Fatalf("keep %v reason %s place %+v", p.Keep, p.Reason, p)
			}
			if !tc.keep {
				return
			}
			if tc.unknown != p.LocationUnknown {
				t.Fatalf("unknown %v %+v", p.LocationUnknown, p)
			}
			if tc.mode != "" && p.WorkMode != tc.mode {
				t.Fatalf("mode %s want %s %+v", p.WorkMode, tc.mode, p)
			}
			if tc.scope != "" && p.RemoteScope != tc.scope {
				t.Fatalf("scope %s want %s %+v", p.RemoteScope, tc.scope, p)
			}
			if tc.city != "" {
				found := false
				for _, c := range p.Cities {
					if c == tc.city {
						found = true
					}
				}
				if !found {
					t.Fatalf("cities %v want %s", p.Cities, tc.city)
				}
			}
		})
	}
	two := Decide([]Loc{{Text: "Bangalore / Hyderabad"}}, false)
	if len(two.Cities) != 2 {
		t.Fatalf("cities %v", two.Cities)
	}
}

func TestAmbiguousRegionFieldsAndSeparateLocations(t *testing.T) {
	postal := Decide([]Loc{{City: "Chattanooga", Region: "TN"}}, false)
	if postal.Keep {
		t.Fatalf("city/region kept %+v", postal)
	}
	indiaCity := Decide([]Loc{{City: "Chennai", Region: "TN"}}, false)
	if !indiaCity.Keep || !containsStr(indiaCity.Cities, "Chennai") || !containsStr(indiaCity.CountryCodes, "IN") {
		t.Fatalf("chennai region %+v", indiaCity)
	}
	structured := Decide([]Loc{{Text: "Chattanooga, TN", Country: "United States"}}, false)
	if structured.Keep {
		t.Fatalf("structured country %+v", structured)
	}
	mixed := Decide([]Loc{{Text: "Chattanooga, TN"}, {Text: "Bengaluru"}}, false)
	if !mixed.Keep || mixed.Reason != "india" || !containsStr(mixed.Cities, "Bengaluru") || !containsStr(mixed.CountryCodes, "IN") {
		t.Fatalf("separate locations %+v", mixed)
	}
}

func boolPtr(v bool) *bool { return &v }
