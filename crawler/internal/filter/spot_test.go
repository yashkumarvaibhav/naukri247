package filter

import "testing"

func TestSpotRelevance(t *testing.T) {
	type sample struct{ Title, Department, Description, Label string }
	rows := readJSONL[sample](t, "testdata/spot.jsonl")
	if len(rows) != 336 {
		t.Fatalf("samples=%d", len(rows))
	}
	for _, r := range rows {
		d := ClassifyWithBoilerplate(r.Title, r.Department, r.Description, nil)
		place := DecidePosting(r.Title, nil, true)
		switch r.Label {
		case "foreign", "non_tech_foreign":
			if place.Keep || place.Reason != "foreign_worksite" {
				t.Errorf("%q location=%+v", r.Title, place)
			}
			if r.Label == "non_tech_foreign" && d.Keep {
				t.Errorf("%q also requires a role exclusion", r.Title)
			}
		case "borderline":
			t.Logf("%q keep=%t unsure=%t reason=%s", r.Title, d.Keep, d.Unsure, d.Reason)
		case "keep", "non_tech":
			if !place.Keep || d.Keep != (r.Label == "keep") {
				t.Errorf("%s %q keep=%t reason=%s", r.Label, r.Title, d.Keep, d.Reason)
			}
		default:
			t.Fatalf("unknown label %q", r.Label)
		}
	}
}

func TestTitleWorksite(t *testing.T) {
	for _, tc := range []struct {
		title, location string
		keep            bool
	}{
		{"Consultant - Dubai", "", false},
		{"Consultant (Saudi Arabia)", "India", true},
		{"Consultant (Abu Dhabi)", "Pune", true},
		{"Consultant - Bengaluru (Abu Dhabi)", "", true},
		{"Consultant - Dubai accounts", "", true},
	} {
		if got := DecidePosting(tc.title, []Loc{{Text: tc.location}}, true); got.Keep != tc.keep {
			t.Errorf("%+v got %+v", tc, got)
		}
	}
}

func TestOccupationDutyBoundary(t *testing.T) {
	for _, title := range []string{"Pre-sales Executive", "Tele-sales Agent", "Admissions Counsellor", "Talent Acquisition Specialist", "Marketing Executive", "Home Loan Sales", "NGO Programme Officer", "Operations Associate"} {
		if !ClassifyListing(title, "").NeedsJD {
			t.Errorf("%q didn't request duties", title)
		}
		if d := Classify(title, "IT", "Tech-savvy. Use AI, Excel, SQL, CRM and Python. Update records."); d.Keep {
			t.Errorf("%q tool mentions overruled occupation: %+v", title, d)
		}
	}
	for _, title := range []string{"Sales Engineer", "Pre-sales Solutions Engineer", "Operations Associate", "Sales Executive"} {
		if !ClassifyListing(title, "").NeedsJD {
			t.Errorf("%q didn't request duties", title)
		}
		if d := Classify(title, "", "Responsibilities\nDeploy production applications. Build APIs."); !d.Keep || d.Unsure {
			t.Errorf("%q lost technical work: %+v", title, d)
		}
	}
	for _, title := range []string{"Help Desk Trainee - French", "Voice Helpdesk L1", "Fee-based Placement Programme"} {
		if d := Classify(title, "", "Build software applications."); d.Keep {
			t.Errorf("%q unexpected keep", title)
		}
	}
	if d := Classify("SAP Consultant", "", "Candidates must pay a placement fee."); d.Keep {
		t.Error("kept fee-based placement")
	}
	if d := Classify("SAP Consultant", "", "Benefits\nPaid training and health insurance."); !d.Keep {
		t.Error("employer-funded benefit treated as a course")
	}
}
