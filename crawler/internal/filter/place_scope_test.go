package filter

import "testing"

func TestPlaceScopeMainComparison(t *testing.T) {
	tests := []struct {
		name         string
		loc          Loc
		companyIndia bool
		mainKeep     bool
		wantKeep     bool
		wantScope    string
	}{
		{name: "slash building keeps foreign country", loc: Loc{Text: "Block 3/4", Country: "US"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "slash building keeps Indian city and country", loc: Loc{Text: "Block 3/4", City: "Bengaluru", Country: "IN"}, mainKeep: true, wantKeep: true},
		{name: "remote slash N/A keeps foreign country", loc: Loc{Text: "Remote / N/A", Country: "US"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "remote hybrid wording keeps foreign country", loc: Loc{Text: "Remote/Hybrid", Country: "US"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "TS SCI is not an alternative place", loc: Loc{Text: "Remote - TS/SCI clearance required"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "Chantilly TS SCI is not an alternative place", loc: Loc{Text: "Chantilly, VA - TS/SCI clearance"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "safe town state retains foreign context", loc: Loc{Text: "Canada | Example Town, KA"}, mainKeep: true, wantKeep: false},
		{name: "Indian city alternative beside foreign country", loc: Loc{Text: "Bengaluru, India / United States"}, mainKeep: true, wantKeep: true},
		{name: "Indian city alternative beside foreign city", loc: Loc{Text: "Bengaluru / Berlin"}, mainKeep: true, wantKeep: true},
		{name: "Indian city alternative after foreign city", loc: Loc{Text: "Berlin / Pune"}, mainKeep: true, wantKeep: true},
		{name: "India remote alternative beside foreign city", loc: Loc{Text: "Berlin / Remote - India"}, mainKeep: true, wantKeep: true, wantScope: "india"},
		{name: "worldwide alternative beside London", loc: Loc{Text: "Remote worldwide / London"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "worldwide alternative after London", loc: Loc{Text: "London / Anywhere in the world"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "business park does not become worldwide beside London", loc: Loc{Text: "Remote - Global Business Park / London"}, mainKeep: false, wantKeep: false},
		{name: "APAC remote beside other APAC office", loc: Loc{Text: "Remote APAC / Singapore"}, mainKeep: false, wantKeep: true, wantScope: "apac"},
		{name: "APAC office before remote label", loc: Loc{Text: "Singapore; Remote APAC"}, mainKeep: false, wantKeep: true, wantScope: "apac"},
		{name: "global followed by anywhere", loc: Loc{Text: "Global / Anywhere"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "anywhere followed by global", loc: Loc{Text: "Anywhere; Global"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "worldwide beside foreign office is eligible", loc: Loc{Text: "Remote worldwide / Paris, France"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "separate foreign office is not a restriction", loc: Loc{Text: "Worldwide; London"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "UK alternative beside worldwide is eligible", loc: Loc{Text: "Anywhere in UK / Remote worldwide"}, mainKeep: false, wantKeep: true, wantScope: "worldwide"},
		{name: "US-only restriction after worldwide", loc: Loc{Text: "Remote worldwide / US only"}, mainKeep: false, wantKeep: false},
		{name: "US-only restriction before worldwide", loc: Loc{Text: "US only; Remote worldwide"}, mainKeep: false, wantKeep: false},
		{name: "India exclusion constrains global", loc: Loc{Text: "Excluding India; Global"}, mainKeep: false, wantKeep: false},
		{name: "India exclusion constrains worldwide", loc: Loc{Text: "Remote worldwide; excluding India"}, mainKeep: false, wantKeep: false},
		{name: "Europe remote remains ineligible", loc: Loc{Text: "Remote Europe"}, mainKeep: false, wantKeep: false},
		{name: "single foreign-country remote remains ineligible", loc: Loc{Text: "Remote in Germany"}, mainKeep: false, wantKeep: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide([]Loc{tt.loc}, tt.companyIndia)
			if got.Keep != tt.wantKeep || got.RemoteScope != tt.wantScope {
				t.Errorf("Decide(%+v, companyIndia=%t) = %+v; main b040d921 keep=%t, want keep=%t scope=%q",
					tt.loc, tt.companyIndia, got, tt.mainKeep, tt.wantKeep, tt.wantScope)
			}
		})
	}
}

func TestPlaceScope(t *testing.T) {
	for _, loc := range []Loc{
		{Text: "Anywhere in Latin America"}, {Text: "Anywhere in France, Belgium, Spain"},
		{Text: "Anywhere in UK"}, {Text: "Remote anywhere, Zorvia"},
		{Text: "Anywhere within Southeast Asia"}, {Text: "Worldwide - Europe only"},
		{Text: "Remote worldwide except India"}, {Text: "Anywhere in East Asia"},
		{Text: "Remote - Global Business Park"}, {Text: "Remote - World Plaza"}, {Text: "Anywhere", Country: "FR"}, {Text: "Remote India", Country: "GB"},
		{Text: "Kitefern Global - London"}, {Text: "Remote - World Trade Park, Paris"},
		{Text: "Remote - 42 Global Street"}, {Text: "Remote - Worldview Tower"}, {Text: "Remote - Fern Lane Campus"},
		{Country: "Russia"}, {City: "Toronto"}, {Region: "California"}, {Text: "Berlin"}, {Text: "Dubai"},
		{Text: "Hyderabad, Pakistan"}, {Text: "Kochi, Japan"}, {Text: "Punjab, Pakistan"},
	} {
		for _, local := range []bool{false, true} {
			if p := Decide([]Loc{loc}, local); p.Keep {
				t.Errorf("%+v local=%t kept %+v", loc, local, p)
			}
		}
	}
	for text, scope := range map[string]string{
		"Anywhere in India": "india", "Remote anywhere, APAC": "apac",
		"Anywhere in Asia": "apac", "Anywhere in the world": "worldwide",
		"Work from anywhere": "worldwide", "Global Remote": "worldwide",
		"Remote - anywhere in the world": "worldwide", "Anywhere in IN-UK": "india",
		"Remote (world)": "worldwide", "Hyderabad": "", "Kochi": "",
	} {
		open := Loc{Text: text}
		other := Loc{Text: "Onsite in Paris, France"}
		for _, locs := range [][]Loc{{open}, {open, other}, {other, open}} {
			if p := Decide(locs, false); !p.Keep || p.RemoteScope != scope {
				t.Errorf("%+v want %q got %+v", locs, scope, p)
			}
		}
	}
	if p := Decide([]Loc{{Text: "Bengalruu"}}, true); !p.Keep || !p.LocationUnknown {
		t.Errorf("misspelling %+v", p)
	}
}

func TestRepeatedWorldwidePlace(t *testing.T) {
	loc := Loc{Text: "Worldwide", City: "Worldwide", Remote: boolPtr(true)}
	if p := Decide([]Loc{loc}, false); !p.Keep || p.RemoteScope != "worldwide" || p.WorkMode != "remote" {
		t.Fatalf("repeated worldwide label: %+v", p)
	}
}

func TestHomeBasedAndRepeatedWorldWording(t *testing.T) {
	for _, text := range []string{
		"Home-based worldwide",
		"Home based - anywhere in the world",
		"Global global",
		"Anywhere anywhere",
		"Worldwide worldwide remote work",
		"Global remote work",
		"Anywhere - remote work",
		"Home-based global remote work",
	} {
		if p := Decide([]Loc{{Text: text}}, false); !p.Keep || p.RemoteScope != "worldwide" {
			t.Errorf("%q want worldwide got %+v", text, p)
		}
	}
}

func TestWorldwideOrIndiaBesideForeignOffice(t *testing.T) {
	for _, locs := range [][]Loc{
		{{Text: "Remote worldwide"}, {Text: "London"}},
		{{Text: "London"}, {Text: "Anywhere in the world"}},
		{{Text: "Remote worldwide / London"}},
		{{Text: "London / Anywhere in the world"}},
		{{Text: "Anywhere in UK / Remote worldwide"}},
		{{Text: "Berlin / Remote - India"}},
		{{Text: "Bengaluru / Berlin"}},
		{{Text: "Berlin / Pune"}},
		{{Text: "Remote - Global Business Park"}, {Text: "Anywhere in the world"}},
	} {
		p := Decide(locs, false)
		if !p.Keep {
			t.Errorf("%+v dropped %+v", locs, p)
		}
	}
	for _, text := range []string{
		"Anywhere in UK",
		"Worldwide - Europe only",
		"Remote - Global Business Park / London",
		"Remote - World Plaza, Paris",
		"Kitefern Global - London",
	} {
		if p := Decide([]Loc{{Text: text}}, false); p.Keep {
			t.Errorf("%q kept %+v", text, p)
		}
	}
}

func TestBareRemoteBesideForeignOffice(t *testing.T) {
	for _, locs := range [][]Loc{
		{{Text: "Remote"}, {Text: "London"}},
		{{Text: "London"}, {Text: "Remote"}},
		{{Text: "Remote / London"}},
		{{Text: "Remote - London"}},
		{{Text: "Remote"}, {Text: "Guadalajara"}},
		{{Text: "Remote"}, {City: "Cupertino"}},
	} {
		for _, local := range []bool{false, true} {
			if p := Decide(locs, local); p.Keep {
				t.Errorf("%+v local=%t kept %+v", locs, local, p)
			}
		}
	}
	if p := Decide([]Loc{{Text: "Remote"}}, true); !p.Keep || p.RemoteScope != "india" {
		t.Fatalf("plain remote at Indian employer %+v", p)
	}
}

func TestMexicoAndUSOfficeTowns(t *testing.T) {
	for _, text := range []string{
		"Guadalajara", "Monterrey", "Mexico City", "Querétaro", "Queretaro",
		"Cupertino", "Plano", "Redwood City", "Menlo Park",
		"San-Francisco", "SAN  JOSE", "mexico-city", "New-York",
		"  Mountain   View ", "palo-alto",
	} {
		for _, local := range []bool{false, true} {
			if p := Decide([]Loc{{Text: text}}, local); p.Keep {
				t.Errorf("%q local=%t kept %+v", text, local, p)
			}
		}
	}
	if p := Decide([]Loc{{Text: "Koraput"}}, true); !p.Keep || !p.LocationUnknown {
		t.Errorf("unknown Indian town %+v", p)
	}
	if p := Decide([]Loc{{Text: "12 MG Road, Bengaluru"}}, false); !p.Keep {
		t.Errorf("Indian address %+v", p)
	}
	if p := Decide([]Loc{{Text: "Sriperumbudur"}}, false); !p.Keep {
		t.Errorf("Indian place name %+v", p)
	}
}
