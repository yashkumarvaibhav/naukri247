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
	for _, local := range []bool{false, true} {
		for _, tc := range scopeCases(local) {
			p := Decide([]Loc{tc.loc}, local)
			if scopeOutcome(p) != tc.want {
				t.Errorf("%+v local=%t main=%s want=%s got %+v", tc.loc, local, tc.main, tc.want, p)
			}
		}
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
