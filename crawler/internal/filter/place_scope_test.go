package filter

import "testing"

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
