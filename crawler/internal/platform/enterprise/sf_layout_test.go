package enterprise

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestSFLocalizedForward(t *testing.T) {
	b := platform.Board{Token: "jobs.quill.test"}
	for _, suffix := range []string{"-en_GB", "-de_DE", "-fr_FR", "-pt_BR", "-en_GB-extra"} {
		p := platform.Posting{SourceJobID: "123", ApplyURL: "https://jobs.quill.test/job/Bangalore-Software-Engineer/123/"}
		final := "https://jobs.quill.test/job/Bangalore-Software-Engineer/456" + suffix + "/"
		err := sfDetail(b, &p, func(string, []byte) ([]byte, error) {
			return []byte(`<h1>Software Engineer</h1><span itemprop="datePosted">11/12/2026</span><div itemprop="description">Build tools</div>`), nil
		}, &final)
		if suffix == "-en_GB-extra" {
			if err == nil {
				t.Error("accepted trailing junk")
			}
		} else if err != nil || p.SourceJobID != "123" || p.RequisitionID != "456" || p.ApplyURL != final || p.PostedAt == nil || p.PostedAt.Format("2006-01-02") != "2026-12-11" {
			t.Errorf("%s: %v %+v", suffix, err, p)
		}
	}
}

func TestSFLayoutPlaces(t *testing.T) {
	token := func(s string) string { return `<div class="joblayouttoken displayDTM"><span>` + s + `</span></div>` }
	title := token(`<h1>Software Engineer</h1>`)
	for _, tc := range []struct{ country, place, extra, code, city, region string }{
		{"India", "Hyderabad, Telangana", "", "IN", "Hyderabad", "Telangana"},
		{"India", "Others, Delhi", "", "IN", "", "Delhi"},
		{"India", "Others, Uttar Pradesh", "", "IN", "", "Uttar Pradesh"},
		{"India", "", "", "IN", "", ""},
		{"Malaysia", "Kuala Lumpur, Malaysia", "", "MY", "Kuala Lumpur", ""},
		{"United States", "Santa Clara, California", "", "US", "Santa Clara", "California"},
		{"India", "Hyderabad, Telangana", `<span class="joblayouttoken-label">Location:</span><span>London, GB</span>`, "GB", "", ""},
		{"India", "Hyderabad, Telangana", `<span itemprop="jobLocation">Paris, FR</span>`, "FR", "", ""},
		{"India Operations", "Recruiting, India", "", "", "", ""},
		{"", "Hyderabad, Telangana team", "", "", "", ""},
	} {
		data := token("India") + title + token(tc.country) + token("Apply now") + title + token("Band 5") + token("Permanent") + token("Engineering") + token(tc.place) + tc.extra + token(`<span itemprop="description">Build tools</span>`) + token("India")
		var p platform.Posting
		if err := htmlDetail([]byte(data), &p); err != nil {
			t.Fatal(err)
		}
		if tc.code == "" {
			if len(p.Locations) != 0 {
				t.Errorf("noise %q: %+v", tc.place, p.Locations)
			}
			continue
		}
		if len(p.Locations) != 1 {
			t.Errorf("%q: %+v", tc.place, p.Locations)
			continue
		}
		l := p.Locations[0]
		decision := filter.Decide([]filter.Loc{{Text: l.Text, Country: l.Country, City: l.City, Region: l.Region}}, false)
		if l.Country != tc.code || l.City != tc.city || l.Region != tc.region || decision.Keep != (tc.code == "IN") {
			t.Errorf("%q %+v %+v", tc.place, l, decision)
		}
	}
}

func TestSFLayoutDate(t *testing.T) {
	for _, tc := range []struct{ lang, suffix, value, want string }{
		{"en-GB", "-en_US", "11/12/2026", "2026-12-11"},
		{"en-US", "", "11/25/26", "2026-11-25"},
		{"en-US", "-en_GB", "11/12/2026", "2026-11-12"},
		{"", "", "12/2/26", ""},
		{"", "", "12/12/26", "2026-12-12"},
		{"", "-en_GB", "11/12/2026", "2026-12-11"},
		{"en", "-en_GB", "11/12/2026", "2026-12-11"},
		{"", "", "25/11/26", "2026-11-25"},
		{"", "", "11/12/2026", ""},
	} {
		p := platform.Posting{ApplyURL: "https://jobs.quill.test/job/Engineer/123" + tc.suffix + "/"}
		data := `<h1>Engineer</h1><span class="joblayouttoken-label">Posting Start Date:</span><span lang="` + tc.lang + `">` + tc.value + `</span><div itemprop="description">Build tools</div>`
		if err := htmlDetail([]byte(data), &p); err != nil {
			t.Fatal(err)
		}
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format("2006-01-02")
		}
		if got != tc.want {
			t.Errorf("%+v got %q", tc, got)
		}
	}
}

func TestSFBrandPlaceBeforePlainFields(t *testing.T) {
	p := platform.Posting{ApplyURL: "https://jobs.quill.test/blue/job/Engineer/123/"}
	data := `<script>var aTokenConfig={"blue":{"tokens":["country","team"]}}</script>
 <h1>Engineer</h1><div class="joblayouttoken">London, GB</div>
 <div class="joblayouttoken">India</div><div itemprop="description">Build tools</div>`
	if err := htmlDetail([]byte(data), &p); err != nil || len(p.Locations) != 1 || p.Locations[0].Country != "GB" {
		t.Fatalf("%v %+v", err, p.Locations)
	}
}

func TestSFPublicationTextDay(t *testing.T) {
	for _, tc := range []struct{ lang, suffix, value, want string }{
		{"en-GB", "-en_US", "03-04-2024", "2024-04-03"},
		{"en-US", "-en_IN", "03-04-2024", "2024-03-04"},
		{"", "-en_IN", "03-04-2024", "2024-04-03"},
		{"", "", "03-04-2024", ""},
		{"", "", "21-04-2024", "2024-04-21"},
		{"", "", "21/Apr/2024", "2024-04-21"},
		{"", "", "21st April, 2024", "2024-04-21"},
	} {
		p := platform.Posting{ApplyURL: "https://jobs.quill.test/job/Engineer/123" + tc.suffix + "/"}
		data := `<h1>Engineer</h1><span class="joblayouttoken-label">Job Posting Date:</span><span lang="` + tc.lang + `">` + tc.value + `</span><div itemprop="description">Build tools</div>`
		if err := htmlDetail([]byte(data), &p); err != nil {
			t.Fatal(err)
		}
		got := ""
		if p.PostedAt != nil {
			got = p.PostedAt.Format("2006-01-02")
		}
		if got != tc.want {
			t.Errorf("%+v got %q", tc, got)
		}
	}
}
