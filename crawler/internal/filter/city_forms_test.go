package filter

import (
	"strings"
	"testing"
)

// Each pair differs in the evidence that makes a city safe to display.
func TestCityFieldForms(t *testing.T) {
	check := func(body, want string) {
		t.Helper()
		got, why := CityText("Systems Engineer", body)
		if strings.Join(got, ",") != want {
			t.Errorf("%q: %v (%s), want %q", body, got, why, want)
		}
	}
	for _, pair := range []struct{ yes, no, want string }{
		{"About us\nWe make radios.\nLocation: Pune", "About us\nIndustry: Audio\nLocation: Pune\nSize: 50", "Pune"},
		{"Company\nLocation: Chennai", "Company\nWebsite: example.test\nLocation: Chennai", "Chennai"},
		{"Who we are\nOur offices span India.\nJob Location Jaipur", "Headquarters:\nLocation: Jaipur\nFounded: 1997", "Jaipur"},
		{"Experience: 8 years | Location: Noida | Skills: C", "Interview Location: Noida | Skills: C", "Noida"},
		{"Role: Analyst · Location: Mysore · Division: Risk", "Role: Analyst · Preferred Location: Mysore · Division: Risk", "Mysuru"},
		{"Title: Builder Location: Indore Salary: competitive", "Title: Builder Client Location: Indore Salary: competitive", "Indore"},
		{"Location: Kochi (3 days work-from-office)", "Location: Kochi (3 days work from home)", "Kochi"},
		{"Location: Jaipur (W.F.O.)", "Location: Jaipur (W.F.H.)", "Jaipur"},
		{"Location: Patna (on site, 5 days)", "Location: Patna (on site or remote)", "Patna"},
		{"Location: Kolkata (hybrid - 2 days a week)", "Location: Kolkata (hybrid - Delhi office)", "Kolkata"},
		{"Location: Pune (shift 9:30 AM to 6 PM IST)", "Location: Pune (shift in London)", "Pune"},
		{"Location: Mumbai (apply only if you can relocate)", "Location: Mumbai (relocate to Jaipur)", "Mumbai"},
		{"Location: Navi Mumbai (work from client location)", "Client location: Navi Mumbai", "Navi Mumbai"},
		{"Location: Green Tech Park, Bengaluru - 560001", "Location: London Tech Park, Bengaluru - 560001", "Bengaluru"},
		{"Location: Rose Street (Kolkata) 700001", "Location: Rose College (Kolkata) 700001", "Kolkata"},
		{"Location: East Quarter, Hyderabad, India", "Location: Pune Road, Hyderabad, India", "Hyderabad"},
		{"Location: Baner, Pune", "Location: Dubai, Pune", "Pune"},
		{"Location: Sector 7 (Noida)", "Location: Sector 7 (Noida / Paris)", "Noida"},
		{"We build tools. This role is based in Mysuru. Join us.", "We build tools. The team you lead is based in Mysuru. Join us.", "Mysuru"},
		{"This is a hybrid role based in Pune, India.", "This is a hybrid role supporting a client based in Pune, India.", "Pune"},
		{"The position is based in Gurgaon.", "The company is based in Gurgaon.", "Gurugram"},
		{"Office-based in Chennai, Maple Tech Park, five days a week", "Our other office is based in Chennai.", "Chennai"},
		{"Job location\nEducation\nJob location\nSurat", "Job location\nEducation\nUniversity of Surat", "Surat"},
		{"Job Location: Pune | Shift: Morning", "Job Location: Pune | Work mode: Remote", "Pune"},
		{"Location: India (Chennai / Hybrid)", "Location: India (Chennai / Remote)", "Chennai"},
		{"Location: Chennai (4 days WFO)\nExperience in related roles.", "Location: Chennai (2 days WFH)", "Chennai"},
		{"Location: Jaipur. Travel may be required.", "Location: Jaipur / London. Travel may be required.", "Jaipur"},
		{"Location:\nOn-site from our office: Madras", "Location:\nOn-site from client office: Madras", "Chennai"},
		{"City: Hyderabad\nBased in Hyderabad, this role owns reporting.", "This team is based in Hyderabad, India.", "Hyderabad"},
		{"Location: Jaipur · Skills: Remote Access", "Location: Jaipur · Work mode: Work from home", "Jaipur"},
		{"Location: Kochi (SEZ)", "Location: Kochi (USA)", "Kochi"},
		{"Location: Pune\nJob Description: Build reports.", "Location: India\nJob description: Sales\nLocation: Pune\nJob Description: Build reports.", "Pune"},
	} {
		check(pair.yes, pair.want)
		check(pair.no, "")
	}
	for _, label := range []string{"Location(s)", "Job Location", "Primary Location", "Location of work", "Project Location", "Positions in", "Joining & Project Location"} {
		check(label+" Jaipur / Pune", "Jaipur,Pune")
		check("Interview "+label+" Jaipur / Pune", "")
	}
	for _, field := range []string{"Experience", "Qualification", "Education", "Employment Type", "Job Type", "Shift", "Work Mode", "Notice Period", "Openings", "Number of Positions", "No. of Position", "Department", "Role Level", "Salary", "Joining Date"} {
		check("Location: Vadodara, "+field+": details", "Vadodara")
		check("Location: Vadodara / Dubai, "+field+": details", "")
	}
}

func TestCityTitleForms(t *testing.T) {
	for _, pair := range []struct{ yes, no, want string }{
		{"Engineer - Pune, India", "Engineer - Pune University, India", "Pune"},
		{"Engineer - Kolkata, India (Hybrid)", "Engineer - Kolkata, India (Remote)", "Kolkata"},
		{"Engineer - Jaipur - Full time", "Engineer - Jaipur Team - Full time", "Jaipur"},
		{"Program Manager | Bengaluru | Permanent", "Manager | Bengaluru | Interview", "Bengaluru"},
		{"Developer/PNQ/L2", "Developer/PNQ/Dubai", "Pune"},
		{"Developer/CHN/BLR/L2", "Developer/CHN/Remote/L2", "Bengaluru,Chennai"},
		{"Data, APIs - HYD", "Data, APIs - HYD preferred", "Hyderabad"},
		{"Project Manager | Jaipur", "Project | Jaipur | Lead", "Jaipur"},
		{"Engineer - Kochi, Pune - Level II", "Engineer - Kochi, Pune College - Level II", "Kochi,Pune"},
	} {
		for _, title := range []string{pair.yes, pair.no} {
			names, why := CityText(title, "")
			want := ""
			if title == pair.yes {
				want = pair.want
			}
			if strings.Join(names, ",") != want {
				t.Errorf("%q: %v (%s), want %q", title, names, why, want)
			}
		}
	}
	for _, body := range []string{"Location: 2 - 5 years", "Location: Offshore"} {
		if names, _ := CityText("Developer - PNQ", body); strings.Join(names, ",") != "Pune" {
			t.Errorf("non-place placeholder %q blocked title", body)
		}
	}
}
