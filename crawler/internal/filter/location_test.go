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
		{"bengaluru full", "Bengaluru, Karnataka, India", "", nil, false, true, "Bengaluru", "onsite", "", false},
		{"bangalore", "Bangalore", "", nil, false, true, "Bengaluru", "onsite", "", false},
		{"gurgaon", "Gurgaon", "", nil, false, true, "Gurugram", "onsite", "", false},
		{"gurugram", "Gurugram", "", nil, false, true, "Gurugram", "onsite", "", false},
		{"remote india", "Remote - India", "", nil, false, true, "", "remote", "india", false},
		{"remote apac", "Remote (APAC)", "", nil, false, true, "", "remote", "apac", false},
		{"remote global", "Remote (global)", "", nil, false, true, "", "remote", "worldwide", false},
		{"us remote", "US-Remote", "", nil, false, false, "", "", "", false},
		{"two cities", "Bangalore / Hyderabad", "", nil, false, true, "Bengaluru", "onsite", "", false},
		{"pune mh", "Pune, MH", "", nil, false, true, "Pune", "onsite", "", false},
		{"singapore", "Singapore", "", nil, false, false, "", "", "", false},
		{"bombay", "Bombay", "", nil, false, true, "Mumbai", "onsite", "", false},
		{"new delhi", "New Delhi", "", nil, false, true, "Delhi NCR", "onsite", "", false},
		{"delhi ncr", "Delhi NCR", "", nil, false, true, "Delhi NCR", "onsite", "", false},
		{"chennai", "Chennai, Tamil Nadu", "", nil, false, true, "Chennai", "onsite", "", false},
		{"kolkata", "Calcutta", "", nil, false, true, "Kolkata", "onsite", "", false},
		{"hybrid blr", "Hybrid - Bengaluru", "", nil, false, true, "Bengaluru", "hybrid", "india", false},
		{"wfh india", "Work from home, India", "", nil, false, true, "", "remote", "india", false},
		{"plain remote india co", "Remote", "", nil, true, true, "", "remote", "india", false},
		{"plain remote foreign co", "Remote", "", nil, false, false, "", "", "", false},
		{"worldwide", "Worldwide", "", nil, false, true, "", "remote", "worldwide", false},
		{"anywhere", "Anywhere", "", nil, false, true, "", "remote", "worldwide", false},
		{"remote us words", "Remote - United States", "", nil, false, false, "", "", "", false},
		{"london", "London, United Kingdom", "", nil, false, false, "", "", "", false},
		{"berlin", "Berlin, Germany", "", nil, false, false, "", "", "", false},
		{"india country only", "India", "", nil, false, true, "", "onsite", "", false},
		{"no loc india co", "", "", nil, true, true, "", "unknown", "", true},
		{"no loc foreign co", "", "", nil, false, false, "", "", "", false},
		{"structured in", "Austin", "IN", nil, false, true, "", "onsite", "", false},
		{"structured us beats text", "Bangalore", "US", nil, false, false, "", "", "", false},
		{"structured remote in", "Remote", "India", nil, false, true, "", "remote", "india", false},
		{"noida", "Noida", "", nil, false, true, "Noida", "onsite", "", false},
		{"ahmedabad", "Ahmedabad, Gujarat", "", nil, false, true, "Ahmedabad", "onsite", "", false},
		{"jaipur", "Jaipur", "", nil, false, true, "Jaipur", "onsite", "", false},
		{"kochi", "Kochi", "", nil, false, true, "Kochi", "onsite", "", false},
		{"indore", "Indore", "", nil, false, true, "Indore", "onsite", "", false},
		{"chandigarh", "Chandigarh", "", nil, false, true, "Chandigarh", "onsite", "", false},
		{"remote asia", "Remote, Asia", "", nil, false, true, "", "remote", "apac", false},
		{"asia pacific", "Asia Pacific - Remote", "", nil, false, true, "", "remote", "apac", false},
		{"bang slash remote", "Bangalore / Remote", "", nil, false, true, "Bengaluru", "hybrid", "india", false},
		{"mysore", "Mysore", "", nil, false, true, "Mysuru", "onsite", "", false},
		{"vizag", "Vizag", "", nil, false, true, "Visakhapatnam", "onsite", "", false},
		{"multiple unknown india co", "Multiple locations", "", nil, true, true, "", "unknown", "", true},
		{"multiple unknown foreign", "Multiple locations", "", nil, false, false, "", "", "", false},
		{"canada remote", "Remote - Canada", "", nil, false, false, "", "", "", false},
		{"europe remote", "Remote - Europe", "", nil, true, false, "", "", "", false},
		{"city and sg", "Bangalore / Singapore", "", nil, false, true, "Bengaluru", "onsite", "", false},
		{"remote bool structured", "Bengaluru", "IN", boolPtr(true), false, true, "Bengaluru", "hybrid", "india", false},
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

func boolPtr(v bool) *bool { return &v }
