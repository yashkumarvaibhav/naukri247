package filter

import (
	"strings"
	"testing"
)

// Each row runs for both employer countries. The main column is pinned to
// b040d921. The labels distinguish an unknown-location keep from India evidence.
type scopeCase struct {
	loc        Loc
	main, want string
}

func scopeCases(local bool) []scopeCase {
	fallback, remote := "drop", "drop"
	if local {
		fallback, remote = "unknown", "india"
	}
	var rows []scopeCase
	add := func(loc Loc, main, want string) { rows = append(rows, scopeCase{loc, main, want}) }
	for _, text := range []string{"Block 3/4", "Unit 2|5", "Floor 7;8", "N/A", "Remote/Hybrid", "Remote | Hybrid", "Remote; Hybrid", "Remote - TS/SCI clearance", "TS/SCI", "Fernapur"} {
		plain := fallback
		if strings.Contains(text, "Remote") {
			plain = remote
		}
		if strings.Contains(text, "TS/SCI") {
			plain = "drop"
		}
		add(Loc{Text: text}, plain, plain)
		for _, fields := range []struct {
			loc        Loc
			main, want string
		}{
			{Loc{Country: "US"}, "drop", "drop"},
			{Loc{Country: "India"}, "india", "india"},
			{Loc{City: "Bangalore"}, "india", "india"},
			{Loc{Region: "Karnataka"}, "india", "india"},
			{Loc{City: "London"}, plain, "drop"},
			{Loc{Region: "California"}, plain, "drop"},
			{Loc{City: "Pune", Country: "FR"}, "drop", "drop"},
			{Loc{City: "Paris", Country: "IN"}, "india", "india"},
		} {
			loc := fields.loc
			loc.Text = text
			add(loc, fields.main, fields.want)
		}
	}
	for _, text := range []string{"Remote worldwide / London", "Global anywhere", "Anywhere global", "Home-based worldwide", "Worldwide worldwide remote work", "Remote anywhere in the world", "Anywhere in UK / Remote worldwide"} {
		add(Loc{Text: text}, "worldwide", "worldwide")
	}
	for _, text := range []string{"Global", "Global global", "Home based global"} {
		add(Loc{Text: text}, fallback, "worldwide")
	}
	for _, text := range []string{"Worldwide | US only", "US only / Remote worldwide", "Remote - Europe", "Remote Singapore", "Remote in Japan", "Canada | Fern Town, KA", "Fern Town, MH; Germany"} {
		add(Loc{Text: text}, "drop", "drop")
	}
	for _, text := range []string{"Worldwide; Europe only", "Japan only / Anywhere", "Anywhere in UK", "Anywhere in Southeast Asia", "Remote - Global Business Park", "Remote anywhere, Zorvia", "Remote APAC - Singapore only"} {
		old := "worldwide"
		if strings.Contains(text, "Asia") || strings.Contains(text, "APAC") {
			old = "apac"
		}
		add(Loc{Text: text}, old, "drop")
	}
	for _, text := range []string{"Worldwide | excluding India", "Except India; Anywhere", "Remote - India", "Bengaluru, Singapore", "Germany, Pune", "Mumbai / France", "Berlin | Chennai", "Bangalore and Canada"} {
		want := "india"
		if strings.Contains(text, "excluding") || strings.Contains(text, "Except") {
			want = "drop"
		}
		add(Loc{Text: text}, "india", want)
	}
	for _, text := range []string{"Remote APAC, Singapore", "Singapore - Remote APAC", "Tokyo office, Japan (Remote APAC)", "Remote (APAC) / Sydney, Australia", "Remote Asia Pacific | Japan"} {
		add(Loc{Text: text}, "apac", "apac")
	}
	for _, text := range []string{"Guadalajara", "Cupertino", "Mexico City", "Menlo Park", "San-Francisco"} {
		old := fallback
		if text == "Mexico City" {
			old = "drop"
		}
		add(Loc{Text: text}, old, "drop")
	}
	for _, text := range []string{"Remote / London", "Guadalajara | Remote", "Remote; Cupertino"} {
		add(Loc{Text: text}, remote, "drop")
	}
	for _, text := range []string{"Hyderabad, Pakistan", "Kochi, Japan", "Punjab, Pakistan"} {
		add(Loc{Text: text}, "india", "drop")
	}
	for _, text := range []string{"Worldwide / London", "Remote worldwide | Berlin", "Anywhere; Paris", "Global anywhere"} {
		add(Loc{Text: text, Country: "FR"}, "worldwide", "drop")
		add(Loc{Text: text, Country: "IN"}, "india", "india")
		add(Loc{Text: text, City: "London"}, "worldwide", "drop")
		add(Loc{Text: text, Region: "Karnataka"}, "india", "india")
	}
	// Region and country are alternatives in a remote label, in either order.
	for _, text := range []string{
		"Remote - Japan or APAC", "Remote - Singapore and APAC", "Remote - Australia, APAC",
		"APAC or Singapore - Remote", "APAC and Japan (Remote)", "APAC, Australia - Remote",
		"Remote in Asia or Malaysia", "Remote: Asia Pacific and New Zealand", "Remote in Japan, Asia",
		"South Korea or Asia Pacific (Remote)", "Remote - Asia-Pacific, Philippines",
	} {
		add(Loc{Text: text}, "apac", "apac")
	}
	add(Loc{Text: "APAC or Japan", Remote: boolPtr(true)}, "apac", "apac")
	for _, text := range []string{
		"Remote - APAC time zones", "Remote within Asia-Pacific timezones",
		"Remote (EMEA or APAC time zones)", "APAC and Europe time zones - Remote",
		"Remote - Americas, Asia timezones", "Remote - EMEA / APAC time zones",
		"APAC / EMEA timezones (Remote)", "Remote across Europe & Asia Pacific time zones",
		"Remote - APAC timezone or LATAM timezone", "Remote in Asia and North America time-zones",
	} {
		add(Loc{Text: text}, "apac", "apac")
	}
	for _, text := range []string{
		"Worldwide or hybrid", "Hybrid and global", "Anywhere, hybrid", "Global / Hybrid",
		"Worldwide or remote", "Remote and global", "Hybrid or remote - worldwide", "Global (remote/hybrid)",
	} {
		add(Loc{Text: text}, "worldwide", "worldwide")
	}
	for _, text := range []string{"Remote Japan", "Remote - Europe time zones", "Remote - North America timezones", "Remote in EMEA and LATAM time zones"} {
		add(Loc{Text: text}, "drop", "drop")
	}
	for _, text := range []string{"Remote EMEA or APAC time zones, must reside in Germany", "Remote APAC or Singapore - Singapore only", "Remote - East Asia time zones"} {
		add(Loc{Text: text}, "apac", "drop")
	}
	add(Loc{Text: "APAC and Japan remote excluding India"}, "india", "drop")
	add(Loc{Text: "Worldwide or hybrid in France"}, "worldwide", "drop")
	add(Loc{Text: "Remote APAC or Australia", Country: "AU"}, "apac", "drop")
	for _, text := range []string{
		"Remote - time zones: Europe and APAC", "Remote - time zones: EMEA / Asia",
		"Remote - Europe and Asia timezones only", "Remote - timezones across APAC & Americas",
	} {
		add(Loc{Text: text}, "apac", "apac")
	}
	for _, text := range []string{"Remote - European time zones", "Remote - American timezones", "Remote - Pacific time zone", "Remote - Australian time zones"} {
		add(Loc{Text: text}, remote, "drop")
	}
	return rows
}

func scopeOutcome(p Place) string {
	switch {
	case !p.Keep:
		return "drop"
	case p.LocationUnknown:
		return "unknown"
	case p.RemoteScope != "":
		return p.RemoteScope
	case containsStr(p.CountryCodes, "IN"):
		return "india"
	default:
		return "unexpected keep"
	}
}

func TestPlaceScopeComparison(t *testing.T) {
	checked, changes := 0, 0
	for _, local := range []bool{false, true} {
		for _, tc := range scopeCases(local) {
			p := Decide([]Loc{tc.loc}, local)
			checked++
			got := scopeOutcome(p)
			if got != tc.main {
				changes++
			}
			if got != tc.want {
				t.Errorf("%+v local=%t main=%s want=%s got %+v", tc.loc, local, tc.main, tc.want, p)
			}
		}
	}
	// Keep the published comparison totals in sync when adding cases.
	if checked != 404 || changes != 85 {
		t.Errorf("comparison against b040d921: %d changes in %d cases, review docs/reports/place-scope.md", changes, checked)
	}
}

func TestPlaceFieldPrecedence(t *testing.T) {
	for _, sep := range []string{"/", "|", ";"} {
		for _, text := range []string{"Block 3" + sep + "4", "Remote " + sep + " Hybrid", "Bengaluru " + sep + " London", "Worldwide " + sep + " Paris"} {
			for _, local := range []bool{false, true} {
				if p := Decide([]Loc{{Text: text, Country: "DE", City: "Pune"}}, local); p.Keep {
					t.Errorf("%q ignored DE: %+v", text, p)
				}
				if p := Decide([]Loc{{Text: text, Country: "IN", City: "Gurgaon", Region: "Haryana"}}, local); !p.Keep || p.LocationUnknown || !containsStr(p.Cities, "Gurugram") || strings.Join(p.CountryCodes, ",") != "IN" {
					t.Errorf("%q lost structured place: %+v", text, p)
				}
			}
		}
	}
}

func TestPlaceLimitsAndOffices(t *testing.T) {
	for _, sep := range []string{" / ", " | ", "; "} {
		for _, qualifier := range []string{"US only", "Europe only", "Canada only", "excluding India", "outside of India", "not available in India", "limited to Japan", "only in France", "TS/SCI required"} {
			for _, text := range []string{qualifier + sep + "Remote worldwide", "Anywhere" + sep + qualifier} {
				for _, local := range []bool{false, true} {
					if p := Decide([]Loc{{Text: text}}, local); p.Keep {
						t.Errorf("%q local=%t kept %+v", text, local, p)
					}
				}
			}
		}
		for _, office := range []string{"London", "Paris, France", "US office", "Onsite in Berlin, Germany"} {
			for _, text := range []string{office + sep + "Remote worldwide", "Home-based anywhere" + sep + office} {
				if p := Decide([]Loc{{Text: text}}, false); !p.Keep || p.RemoteScope != "worldwide" {
					t.Errorf("%q lost worldwide %+v", text, p)
				}
			}
		}
	}
}

func TestStructuredPlaceDetails(t *testing.T) {
	for _, tc := range []struct {
		loc  Loc
		city string
	}{
		{Loc{Text: "Bangalore", Region: "Karnataka"}, "Bengaluru"},
		{Loc{Text: "Bangalore / Block 3", Region: "Karnataka"}, "Bengaluru"},
		{Loc{Text: "Pune | Bangalore", Region: "Karnataka"}, "Bengaluru"},
		{Loc{Text: "Wing 2/3", City: "Gurgaon", Remote: boolPtr(true)}, "Gurugram"},
	} {
		p := Decide([]Loc{tc.loc}, false)
		if !p.Keep || !containsStr(p.Cities, tc.city) || !containsStr(p.CountryCodes, "IN") || (tc.loc.Remote != nil && p.RemoteScope != "india") {
			t.Errorf("lost city or scope for %+v: %+v", tc.loc, p)
		}
	}
	for _, loc := range []Loc{
		{Text: "Fern Town, KA; West", City: "London"},
		{Text: "Pune / India", Region: "California"},
		{Text: "Block 3/4", City: "London", Remote: boolPtr(true)},
		{Text: "Remote APAC | Singapore", Country: "SG"},
	} {
		if p := Decide([]Loc{loc}, true); p.Keep {
			t.Errorf("foreign structured place %+v kept %+v", loc, p)
		}
	}
}

func TestRegionalOfficeWording(t *testing.T) {
	for _, text := range []string{
		"Remote APAC - office in Singapore", "Office in Tokyo, Japan - APAC remote",
		"Sydney office (Remote APAC)", "Remote, APAC - Tokyo office",
	} {
		if p := Decide([]Loc{{Text: text}}, false); !p.Keep || p.RemoteScope != "apac" {
			t.Errorf("lost %q: %+v", text, p)
		}
	}
	for _, text := range []string{
		"Remote APAC - only in Japan", "Remote in Singapore (APAC)", "Remote APAC within Australia",
		"Remote APAC - Europe only", "APAC remote from Tokyo only", "Remote APAC - London office",
	} {
		if p := Decide([]Loc{{Text: text}}, true); p.Keep {
			t.Errorf("kept %q: %+v", text, p)
		}
	}
}

func TestJoinedRemoteScope(t *testing.T) {
	for _, sep := range []string{" or ", " and ", ", "} {
		for _, pair := range [][2]string{{"APAC", "Singapore"}, {"Asia Pacific", "Japan"}, {"Asia", "Malaysia"}} {
			for _, label := range []string{pair[0] + sep + pair[1], pair[1] + sep + pair[0]} {
				for _, text := range []string{"Remote - " + label, label + " (Remote)"} {
					p := Decide([]Loc{{Text: text}}, false)
					if !p.Keep || p.RemoteScope != "apac" || p.WorkMode != "remote" || len(p.CountryCodes) != 1 || containsStr(p.CountryCodes, "IN") {
						t.Errorf("lost regional scope or country %q: %+v", text, p)
					}
				}
			}
		}
	}
	for _, mode := range []string{"Hybrid", "Remote"} {
		for _, sep := range []string{" or ", " and ", ", ", " / ", " | ", "; "} {
			for _, text := range []string{mode + sep + "Worldwide", "Global" + sep + mode} {
				if p := Decide([]Loc{{Text: text}}, false); !p.Keep || p.RemoteScope != "worldwide" || p.WorkMode != strings.ToLower(mode) {
					t.Errorf("lost worldwide or mode %q: %+v", text, p)
				}
			}
		}
	}
}

func TestJoinedRemoteLimits(t *testing.T) {
	for _, local := range []bool{true, false} {
		for _, text := range []string{
			"Remote - Europe or Americas time zones", "Remote - Americas timezone", "Remote - Southeast Asia time zones",
			"Remote - APAC and Europe time zones, Europe only", "Remote within Singapore (APAC)",
			"Remote APAC and Japan - must reside in Japan", "Remote - Singapore or APAC, excluding India",
			"Remote - EMEA and APAC time zones | must reside in France", "Remote - APAC time zones, limited to Australia",
			"Remote Japan (APAC time zones)", "Remote - APAC, Canada", "Remote - APAC or London",
			"Global or hybrid - Europe only", "Global or remote | excluding India", "Hybrid - Global Business Park",
		} {
			if p := Decide([]Loc{{Text: text}}, local); p.Keep {
				t.Errorf("kept %q local=%t: %+v", text, local, p)
			}
		}
		for _, text := range []string{"Remote - Japan or APAC", "Remote - Europe and APAC time zones", "Hybrid or worldwide"} {
			for _, loc := range []Loc{{Text: text, Country: "SG"}, {Text: text, City: "London"}, {Text: text, Region: "California"}} {
				if p := Decide([]Loc{loc}, local); p.Keep {
					t.Errorf("ignored structured limit %+v: %+v", loc, p)
				}
			}
			if p := Decide([]Loc{{Text: text, Country: "IN"}}, local); !p.Keep || p.RemoteScope != "india" {
				t.Errorf("lost structured India %q: %+v", text, p)
			}
		}
	}
}
