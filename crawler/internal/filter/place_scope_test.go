package filter

import "testing"

func TestPlaceScopeMainComparison(t *testing.T) {
	tests := []struct {
		name         string
		loc          Loc
		other        Loc
		hasOther     bool
		companyIndia bool
		mainKeep     bool
		wantKeep     bool
		wantScope    string
		wantCity     string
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
		{name: "structured foreign country survives actual split", loc: Loc{Text: "Bengaluru / Berlin", Country: "US"}, companyIndia: true, mainKeep: false, wantKeep: false},
		{name: "structured city and region survive actual split", loc: Loc{Text: "London / Berlin", City: "Bengaluru", Region: "Karnataka"}, mainKeep: true, wantKeep: true, wantCity: "Bengaluru"},
		{name: "worldwide alternative beside London", loc: Loc{Text: "Remote worldwide / London"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "worldwide alternative after London", loc: Loc{Text: "London / Anywhere in the world"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "business park is not worldwide beside London", loc: Loc{Text: "Remote - Global Business Park / London"}, mainKeep: true, wantKeep: false},
		{name: "APAC remote beside other APAC office", loc: Loc{Text: "Remote APAC / Singapore"}, mainKeep: true, wantKeep: true, wantScope: "apac"},
		{name: "APAC office before remote label", loc: Loc{Text: "Singapore; Remote APAC"}, mainKeep: true, wantKeep: true, wantScope: "apac"},
		{name: "global followed by anywhere", loc: Loc{Text: "Global / Anywhere"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "anywhere followed by global", loc: Loc{Text: "Anywhere; Global"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "worldwide beside foreign office is eligible", loc: Loc{Text: "Remote worldwide / Paris, France"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "separate foreign office is not a restriction", loc: Loc{Text: "Worldwide; London"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "UK alternative beside worldwide is eligible", loc: Loc{Text: "Anywhere in UK / Remote worldwide"}, mainKeep: true, wantKeep: true, wantScope: "worldwide"},
		{name: "US-only restriction after worldwide", loc: Loc{Text: "Remote worldwide / US only"}, mainKeep: false, wantKeep: false},
		{name: "US-only restriction before worldwide", loc: Loc{Text: "US only; Remote worldwide"}, mainKeep: false, wantKeep: false},
		{name: "India exclusion constrains global", loc: Loc{Text: "Excluding India; Global"}, mainKeep: true, wantKeep: false},
		{name: "India exclusion constrains worldwide", loc: Loc{Text: "Remote worldwide; excluding India"}, mainKeep: true, wantKeep: false},
		{name: "foreign remote office cannot use employer fallback", loc: Loc{Text: "Remote"}, other: Loc{Text: "London"}, hasOther: true, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "bare remote slash foreign office cannot use fallback", loc: Loc{Text: "Remote / London"}, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "bare remote slash Mexico town cannot use fallback", loc: Loc{Text: "Remote / Guadalajara"}, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "bare remote slash US town cannot use fallback", loc: Loc{Text: "Remote / Cupertino"}, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "foreign remote city cannot use employer fallback", loc: Loc{Text: "Remote"}, other: Loc{Text: "Guadalajara"}, hasOther: true, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "foreign US town cannot use employer fallback", loc: Loc{Text: "Remote"}, other: Loc{City: "Cupertino"}, hasOther: true, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "foreign office-name global is not worldwide", loc: Loc{Text: "Remote - Global Business Park"}, mainKeep: true, wantKeep: false},
		{name: "foreign street-name global is not worldwide", loc: Loc{Text: "Remote - 42 Global Street"}, mainKeep: true, wantKeep: false},
		{name: "world plaza is not worldwide", loc: Loc{Text: "Remote - World Plaza"}, mainKeep: true, wantKeep: false},
		{name: "worldview tower is not worldwide", loc: Loc{Text: "Remote - Worldview Tower"}, mainKeep: true, wantKeep: false},
		{name: "world trade park is not worldwide", loc: Loc{Text: "Remote - World Trade Park, Paris"}, mainKeep: true, wantKeep: false},
		{name: "Latin America is not worldwide", loc: Loc{Text: "Anywhere in Latin America"}, mainKeep: true, wantKeep: false},
		{name: "named foreign countries are not worldwide", loc: Loc{Text: "Anywhere in France, Belgium, Spain"}, mainKeep: true, wantKeep: false},
		{name: "UK country limit is not worldwide", loc: Loc{Text: "Anywhere in UK"}, mainKeep: true, wantKeep: false},
		{name: "unknown qualifier limits anywhere", loc: Loc{Text: "Remote anywhere, Zorvia"}, mainKeep: true, wantKeep: false},
		{name: "Southeast Asia is narrower than APAC", loc: Loc{Text: "Anywhere within Southeast Asia"}, mainKeep: true, wantKeep: false},
		{name: "Europe only limits worldwide", loc: Loc{Text: "Worldwide - Europe only"}, mainKeep: true, wantKeep: false},
		{name: "worldwide excluding India is limited", loc: Loc{Text: "Remote worldwide except India"}, mainKeep: true, wantKeep: false},
		{name: "East Asia is narrower than APAC", loc: Loc{Text: "Anywhere in East Asia"}, mainKeep: true, wantKeep: false},
		{name: "Mexico town blocks company fallback", loc: Loc{Text: "Guadalajara"}, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "US town blocks company fallback", loc: Loc{Text: "Cupertino"}, companyIndia: true, mainKeep: true, wantKeep: false},
		{name: "Europe remote remains ineligible", loc: Loc{Text: "Remote Europe"}, mainKeep: false, wantKeep: false},
		{name: "single foreign-country remote remains ineligible", loc: Loc{Text: "Remote in Germany"}, mainKeep: false, wantKeep: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			locs := []Loc{tt.loc}
			if tt.hasOther {
				locs = append(locs, tt.other)
			}
			got := Decide(locs, tt.companyIndia)
			if got.Keep != tt.wantKeep || got.RemoteScope != tt.wantScope {
				t.Errorf("Decide(%+v, companyIndia=%t) = %+v; main b040d921 keep=%t, want keep=%t scope=%q",
					locs, tt.companyIndia, got, tt.mainKeep, tt.wantKeep, tt.wantScope)
			}
			if tt.wantCity != "" && !containsStr(got.Cities, tt.wantCity) {
				t.Errorf("Decide(%+v, companyIndia=%t) cities=%v, want %q; main b040d921 keep=%t",
					locs, tt.companyIndia, got.Cities, tt.wantCity, tt.mainKeep)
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
