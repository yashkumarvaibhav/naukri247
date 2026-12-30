package crawl

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

const officeList = "France - Puteaux, Germany - Frankfurt, India - Pune, Romania - Bucharest"

// Exercise the wire format, reader mapping and both employer paths through CR-5.
// No location is constructed by the test.
func officePosting(t *testing.T, kind string, board platform.Board, body string) platform.Posting {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			return
		case r.URL.Path == "/sitemap.xml":
			http.NotFound(w, r)
		default:
			_, _ = io.WriteString(w, body)
		}
	}))
	defer srv.Close()
	src, ok := connector(kind)
	if !ok {
		t.Fatal(kind)
	}
	ctx := platform.WithBaseURL(t.Context(), srv.URL)
	if kind == platform.Workday {
		p := platform.Posting{SourceJobID: "/job/Engineer/1", Title: "Engineer"}
		if err := src.Detail(ctx, testClient(), board, &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	result, err := src.Fetch(ctx, testClient(), board)
	if err != nil || len(result.Postings) != 1 || len(result.Postings[0].Locations) == 0 {
		t.Fatalf("%s reader returned %+v, %v", kind, result, err)
	}
	return result.Postings[0]
}

func checkOfficePlace(t *testing.T, kind string, p platform.Posting, want string) {
	t.Helper()
	for _, local := range []bool{false, true} {
		got := postingPlace(seed.Board{Platform: kind, IndiaBased: local}, p)
		ok := !got.Keep
		switch want {
		case "apac":
			ok = got.Keep && got.RemoteScope == "apac" && got.WorkMode == "remote" && !slices.Contains(got.CountryCodes, "IN")
		case "drop":
		default:
			ok = got.Keep && slices.Contains(got.Cities, want) && slices.Contains(got.CountryCodes, "IN")
		}
		if !ok {
			t.Errorf("local=%t %+v got %+v, want %s", local, p.Locations, got, want)
		}
	}
}

func TestReaderOfficeScope(t *testing.T) {
	board := platform.Board{Token: "fern"}
	for _, tc := range []struct {
		kind       string
		board      platform.Board
		body, want string
	}{
		{platform.Ashby, board, `{"jobs":[{"id":"1","title":"Engineer","location":"India (Noida)","address":{"postalAddress":{"addressLocality":"Austin","addressRegion":"Texas","addressCountry":"USA"}}}]}`, "Noida"},
		{platform.Ashby, board, `{"jobs":[{"id":"1","title":"Engineer","isRemote":true,"secondaryLocations":[{"location":"APAC, Australia, Japan","address":{"postalAddress":{"addressCountry":"AU"}}}]}]}`, "apac"},
		{platform.Teamtailor, platform.Board{Token: "https://fern.teamtailor.com/jobs.rss"},
			`<rss version="2.0"><channel><title>Fern</title><item><title>Engineer</title><description>Build tools</description>
			<guid>10000000-0000-0000-0000-000000000001</guid><link>https://fern.teamtailor.com/jobs/1-engineer</link>
			<pubDate>Mon, 01 Jun 2026 12:00:00 +0000</pubDate><locations><location><name>Remote - APAC</name>
			<address>9 Lake Road</address><city>Sydney</city><country>Australia</country></location></locations></item></channel></rss>`, "apac"},
		{platform.Recruitee, platform.Board{Token: "fern.recruitee.com"},
			`<offers><offer><id>1</id><title>Engineer</title><status>published</status><slug>engineer</slug>
			<location>Remote (APAC)</location><locations><location><name>Harbour Office</name><city>Manila</city>
			<country-code>PH</country-code></location></locations></offer></offers>`, "apac"},
		{platform.SmartRecruiters, board, `{"totalFound":1,"content":[{"id":"1","name":"Engineer","location":{"fullLocation":"APAC - Singapore, Japan","city":"Singapore","country":"SG","remote":true}}]}`, "apac"},
		{platform.Workable, board, `{"jobs":[{"shortcode":"1","title":"Engineer","locations":[{"city":"Remote (APAC)","countryCode":"SG"}]}]}`, "apac"},
		{platform.Workable, board, `{"jobs":[{"shortcode":"1","title":"Engineer","city":"India (Noida)","country":"USA"}]}`, "Noida"},
		{platform.Lever, board, `[{"id":"1","text":"Engineer","categories":{"location":"APAC, Australia, Singapore"},"country":"AU","workplaceType":"remote"}]`, "apac"},
		{platform.Lever, board, `[{"id":"1","text":"Engineer","categories":{"allLocations":["` + officeList + `"]},"country":"RO"}]`, "Pune"},
		{platform.Greenhouse, board, `{"jobs":[{"id":1,"title":"Engineer","offices":[{"name":"Sydney","location":"Remote - APAC"}]}]}`, "apac"},
		{platform.SuccessFactors, platform.Board{Token: "careers.fern.test"},
			`Results 1 – 1 of 1<table id="searchresults"><tr><td><a href="/job/Engineer/123/">Engineer</a><span class="jobLocation">` + officeList + `</span></td></tr></table>`, "Pune"},
		{platform.Keka, board, `[{"id":1,"title":"Engineer","jobLocations":[{"name":"India (Noida)","city":"Austin","countryCode":"US"}]}]`, "Noida"},
		{platform.JSONLD, platform.Board{Token: "https://fern.test/careers"},
			`<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer","description":"Build tools","jobLocation":{"name":"Remote (APAC)","address":{"addressLocality":"Singapore","addressCountry":"SG"}}}</script>`, "apac"},
		{platform.Workday, platform.Board{Tenant: "fern", Site: "Careers", WD: "wd5"},
			`{"jobPostingInfo":{"location":"APAC (Australia, Japan)","remoteType":"Remote","country":{"descriptor":"Australia"}}}`, "apac"},
		{platform.Phenom, platform.Board{Token: "https://fern.test/us/en/search-results"},
			`<script>phApp.ddo={"eagerLoadRefineSearch":{"status":200,"hits":1,"totalHits":1,"data":{"jobs":[{"jobId":"R1","reqId":"R1","title":"Engineer","location":"Remote - APAC","city":"Manila","country":"Philippines"}]}}}</script>`, "apac"},
		{platform.Breezy, platform.Board{Token: "fern.breezy.hr"},
			`[{"id":"abc","name":"Engineer","url":"https://fern.breezy.hr/p/abc-dev","location":{"name":"Remote - APAC","city":"Sydney","country":{"id":"AU"}}}]`, "apac"},
		{platform.BambooHR, platform.Board{Token: "fern.bamboohr.com"},
			`{"result":[{"id":1,"jobOpeningName":"Engineer","location":{"city":"Kochi","country":"Japan"}}]}`, "drop"},
		{platform.ZohoRecruit, platform.Board{Token: "fern.zohorecruit.com"},
			`<input type="hidden" id="pageJson" value='{"detail":{"advsettings":{"meta":{"title":"Jobs"}},"section":{"data":[{"blocktype":"jobs"}]}}}'>
			<input type="hidden" id="jobs" value='[{"id":"123","Posting_Title":"Engineer","City":"Hyderabad","Country":"Pakistan"}]'>`, "drop"},
		{platform.CareerPage, platform.Board{Token: "https://fern.test/openings.json", Tenant: "https://fern.test/jobs", Site: "json"},
			`[{"id":"1","title":"Software Engineer","location":"India (Noida)","country":"USA","description":"Build software tools","url":"/jobs/1"}]`, "Noida"},
		{platform.CareerPage, platform.Board{Token: "https://fern.test/openings.json", Tenant: "https://fern.test/jobs", Site: "json"},
			`[{"id":"1","title":"Software Engineer","country":"USA","description":"Location: Pune","url":"/jobs/1"}]`, "drop"},
		{platform.Oracle, platform.Board{Token: "fern.fa.oraclecloud.com", Site: "CX_1"},
			`{"items":[{"locationsFacet":[{"Name":"India","Id":42}],"SelectedLocationsFacet":"42","TotalJobsCount":1,"requisitionList":[{"Id":123,"Title":"Engineer","PrimaryLocation":"India (Noida)","PrimaryLocationCountry":"US"}]}]}`, "Noida"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			p := officePosting(t, tc.kind, tc.board, tc.body)
			checkOfficePlace(t, tc.kind, p, tc.want)
			if tc.kind == platform.SuccessFactors && p.Locations[0].Country != "" {
				t.Errorf("office list got a single country %q", p.Locations[0].Country)
			}
		})
	}
}

func TestOfficeLabelBoundaries(t *testing.T) {
	for _, tc := range []struct {
		label, city, country string
		remote               bool
		want                 string
	}{
		{"Remote - APAC", "Sydney", "AU", false, "apac"},
		{"Remote (APAC)", "Manila", "", false, "apac"},
		{"APAC", "Singapore", "SG", true, "apac"},
		{"APAC: Australia, Singapore, Japan", "Sydney", "AU", true, "apac"},
		{"India - Pune", "Austin", "US", false, "Pune"},
		{"India Street", "London", "GB", false, "drop"},
		{"India sales", "Austin", "US", false, "drop"},
		{"Austin", "Austin", "US", false, "drop"},
		{"Remote", "Sydney", "AU", true, "drop"},
		{"APAC", "Remote: Australia", "AU", true, "drop"},
		{"APAC", "Sydney", "AU", false, "drop"},
		{"APAC, Singapore, Japan", "Singapore", "SG", false, "drop"},
		{"Remote - APAC", "London", "GB", true, "drop"},
		{"Remote - APAC", "Sydney, Australia only", "AU", true, "drop"},
		{"Remote - APAC, must reside in Australia", "Sydney", "AU", true, "drop"},
		{"APAC - Australia only", "Sydney", "AU", true, "drop"},
		{"Remote - APAC excluding India", "Manila", "PH", true, "drop"},
		{"Anywhere in France, Belgium, Spain", "Paris", "FR", true, "drop"},
		{"Remote - Europe", "Paris", "FR", true, "drop"},
		{"Remote - Americas", "Austin", "US", true, "drop"},
		{"Remote - Japan - APAC", "Tokyo", "JP", true, "drop"},
		{"Remote, Europe Remote, Global", "Paris", "FR", true, "drop"},
		{"Kochi", "Kochi", "JP", false, "drop"},
		{"Hyderabad", "Hyderabad", "PK", false, "drop"},
		{"Remote APAC or Australia", "Sydney", "AU", true, "drop"},
		{"APAC, Australia, France", "Sydney", "AU", true, "drop"},
		{"India - Pune, Germany - Frankfurt, excluding India", "Frankfurt", "DE", false, "drop"},
		{"APAC, Australia, India, Japan", "Sydney", "AU", true, "apac"},
		{"APAC, Remote: Australia, Japan", "Sydney", "AU", true, "drop"},
		{"Remote - APAC", "Residents of Australia", "AU", true, "drop"},
		{"India (Kochi)", "Kochi", "JP", false, "drop"},
		{"APAC", "", "", false, "drop"},
		{"Remote - Japan - APAC", "", "", false, "drop"},
		{"Remote, Europe Remote, Global", "", "", false, "drop"},
		{"Anywhere in France, Belgium, Spain", "", "", false, "drop"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			body := fmt.Sprintf(`{"jobs":[{"id":"1","title":"Engineer","location":%q,"isRemote":%t,"address":{"postalAddress":{"addressLocality":%q,"addressCountry":%q}}}]}`, tc.label, tc.remote, tc.city, tc.country)
			p := officePosting(t, platform.Ashby, platform.Board{Token: "fern"}, body)
			checkOfficePlace(t, platform.Ashby, p, tc.want)
		})
	}
}

func TestRemoteLabelAtHeadOffice(t *testing.T) {
	for _, tc := range []struct{ label, want string }{
		{"Remote (India)", "india"}, {"Remote - India", "india"}, {"Noida, India", "Noida"},
		{"Remote (Global)", "worldwide"}, {"Remote - Worldwide", "worldwide"},
		{"India Gate", "drop"}, {"Little India", "drop"}, {"India sales", "drop"}, {"excluding India", "drop"},
		{"Anywhere", "drop"}, {"Global - Remote North America", "drop"}, {"Remote - Worldwide Plaza", "drop"},
		{"Remote (Global) excluding India", "drop"}, {"Global Software Company", "drop"}, {"Worldwide Services", "drop"},
		{"Remote (India) - US only", "drop"}, {"Remote - Worldwide, must reside in USA", "drop"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			body := fmt.Sprintf(`{"jobs":[{"id":"1","title":"Engineer","location":%q,"address":{"postalAddress":{"addressLocality":"Austin","addressRegion":"Texas","addressCountry":"USA"}}}]}`, tc.label)
			p := officePosting(t, platform.Ashby, platform.Board{Token: "fern"}, body)
			if tc.want == "drop" || tc.want == "Noida" {
				checkOfficePlace(t, platform.Ashby, p, tc.want)
				return
			}
			for _, local := range []bool{false, true} {
				got := postingPlace(seed.Board{Platform: platform.Ashby, IndiaBased: local}, p)
				if !got.Keep || got.RemoteScope != tc.want || got.WorkMode != "remote" || slices.Contains(got.CountryCodes, "IN") != (tc.want == "india") {
					t.Errorf("local=%t got %+v want remote %s", local, got, tc.want)
				}
			}
		})
	}
}
