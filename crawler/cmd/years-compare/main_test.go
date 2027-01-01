package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestOffline(t *testing.T) {
	const row = `{"id":42,"title":"Engineer","platform":"unknown","text":"PRIVATE_MARKER Experience: 6-9 years. Required skills: SQL.","right":{"bounds":"20:21"}`
	var out bytes.Buffer
	if err := compare(strings.NewReader(row+"}\n"+row+`,"structured_experience":"5-30"}`+"\n"+row+`,"structured_experience":"invalid"}`), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "PRIVATE_MARKER") {
		t.Fatal("description leaked")
	}
	dec := json.NewDecoder(&out)
	var digest string
	for i, status := range []string{"missing", "parsed", "invalid"} {
		var r result
		if err := dec.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			digest = r.Other
		}
		if !r.Stored || digest == "" || digest != r.Other || r.Field != status || r.Min == nil || r.Max == nil {
			t.Fatalf("row %d %+v", i, r)
		}
		if i == 1 {
			if *r.Min != 5 || *r.Max != 30 || r.Source != "api" {
				t.Fatal(r)
			}
		} else if *r.Min != 6 || *r.Max != 9 {
			t.Fatal(r)
		}
	}
}

// Replay the same posting with a supplied numeric field as a control.
// Only the years and their existing downstream consumers can differ.
func TestAuditDigests(t *testing.T) {
	for _, tc := range []struct {
		body, control string
		changed       bool
	}{
		{"Experience4-9 years total. 2+ years with Go", "4-9", false},
		{"Our 11 years of experience shape our work", "11", true},
		{"Experience Level 5+ years of data modelling experience preferred", "5+", true},
		{"Preferred location: Pune\nExperience: 2–5 years", "2-5", false},
		{"Qualification & Years of Experience\n3 to 6 years of relevant experience", "3-6", false},
	} {
		p := posting{Title: "Engineer", Text: tc.body}
		fresh, err := read(p)
		if err != nil {
			t.Fatal(err)
		}
		p.Experience = &tc.control
		control, err := read(p)
		if err != nil {
			t.Fatal(err)
		}
		if !fresh.Stored || !control.Stored || fresh.Other != control.Other || (fresh.Coupled != control.Coupled) != tc.changed {
			t.Errorf("unexpected parity or downstream difference for %q", tc.body)
		}
	}
}
