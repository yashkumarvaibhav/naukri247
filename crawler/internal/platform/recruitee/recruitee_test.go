package recruitee

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

const boardHost = "acme.recruitee.com"

func fixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/offers.xml")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func client() *httpclient.Client {
	return httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 10000, MaxRetries: 0})
}

func robots() string {
	return "User-agent: *\nAllow: /api/offers.xml\nDisallow: /\n"
}

func TestParseFixtureMapsHyphenatedFields(t *testing.T) {
	res, err := Parse(fixture(t), boardHost)
	if err != nil || res.Truncated || len(res.Postings) != 6 {
		t.Fatalf("n=%d truncated=%v err=%v", len(res.Postings), res.Truncated, err)
	}
	byID := map[string]platform.Posting{}
	for _, p := range res.Postings {
		byID[p.SourceJobID] = p
	}
	onsite := byID["5100670"]
	if onsite.Title != "Software Engineer" || onsite.Department != "Engineering" || onsite.Employment != "fulltime" {
		t.Fatalf("identity %+v", onsite)
	}
	if onsite.ApplyURL != "https://acme.recruitee.com/o/software-engineer" {
		t.Fatalf("careers link %s", onsite.ApplyURL)
	}
	if strings.Contains(onsite.ApplyURL, "/c/new") {
		t.Fatalf("apply form used as the careers link: %s", onsite.ApplyURL)
	}
	wantPosted := time.Date(2026, 10, 15, 11, 29, 55, 0, time.UTC)
	if onsite.PostedAt == nil || !onsite.PostedAt.Equal(wantPosted) {
		t.Fatalf("published-at %v", onsite.PostedAt)
	}
	if !strings.Contains(onsite.DescriptionPlain, "Build Go services") || !strings.Contains(onsite.DescriptionPlain, "PostgreSQL") {
		t.Fatalf("description %q", onsite.DescriptionPlain)
	}
	if onsite.Workplace != "onsite" || len(onsite.Locations) != 1 || onsite.Locations[0].City != "Mumbai" || onsite.Locations[0].Country != "IN" || onsite.Locations[0].Remote != nil {
		t.Fatalf("place %+v workplace %s", onsite.Locations, onsite.Workplace)
	}
	remote := byID["5849789"]
	if remote.Workplace != "remote" || remote.Locations[0].Remote == nil || !*remote.Locations[0].Remote || remote.Locations[0].Country != "IN" || remote.Locations[0].City != "Bangalore" {
		t.Fatalf("remote india %+v", remote)
	}
	if !strings.Contains(remote.Locations[0].Text, "Remote job") {
		t.Fatalf("workplace text %q", remote.Locations[0].Text)
	}
	world := byID["5000001"]
	if world.Workplace != "remote" || world.Locations[0].Country != "" || !strings.Contains(world.Locations[0].Text, "Worldwide") {
		t.Fatalf("worldwide %+v", world)
	}
	only := byID["5000002"]
	if only.Workplace != "remote" || len(only.Locations) != 0 {
		t.Fatalf("remote flag became a place: %+v", only.Locations)
	}
	for _, id := range []string{"5000005", "5000006"} {
		if _, ok := byID[id]; ok {
			t.Fatalf("unpublished offer %s was listed", id)
		}
	}
	assertEligibility(t, onsite, true, "india")
	assertEligibility(t, remote, true, "india")
	assertEligibility(t, world, true, "remote_worldwide")
	assertEligibility(t, only, false, "drop_location")
	assertEligibility(t, byID["5000003"], false, "drop_location")
	if d := filter.Classify(byID["5000004"].Title, byID["5000004"].Department, byID["5000004"].DescriptionPlain); d.Keep || d.NeedsJD {
		t.Fatalf("accountant kept: %+v", d)
	}
}

func assertEligibility(t *testing.T, p platform.Posting, keep bool, reason string) {
	t.Helper()
	locs := make([]filter.Loc, len(p.Locations))
	for i, loc := range p.Locations {
		locs[i] = filter.Loc{Text: loc.Text, City: loc.City, Region: loc.Region, Country: loc.Country, Remote: loc.Remote}
	}
	got := filter.Decide(locs, false)
	if got.Keep != keep || got.Reason != reason {
		t.Fatalf("%s keep=%v reason=%s want keep=%v reason=%s", p.SourceJobID, got.Keep, got.Reason, keep, reason)
	}
}

func TestUnderscoreDateAndSlugLink(t *testing.T) {
	body := []byte(`<offers><offer>
		<id>5000010</id><title>Software Engineer</title><status>published</status>
		<published_at>2026-10-15 11:29:55 UTC</published_at>
		<slug>platform-engineer</slug>
		<city>Pune</city><country-code>IN</country-code>
		<company-name>Acme Labs</company-name>
	</offer></offers>`)
	res, err := Parse(body, boardHost)
	if err != nil || len(res.Postings) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	p := res.Postings[0]
	want := time.Date(2026, 10, 15, 11, 29, 55, 0, time.UTC)
	if p.ApplyURL != "https://acme.recruitee.com/o/platform-engineer" || p.PostedAt == nil || !p.PostedAt.Equal(want) || p.Locations[0].City != "Pune" {
		t.Fatalf("%+v", p)
	}
}

func TestIdentityAndIncompleteDocumentsFail(t *testing.T) {
	for _, body := range []string{
		`<offers></offers>`,
		`<offers type="array"/>`,
		`<html><title>Just a moment</title></html>`,
		`<offers><offer><id>1</id>`,
		`<offers><offer><title>Software Engineer</title><status>published</status></offer></offers>`,
		`<offers><offer><id>12</id><title>Software Engineer</title><city>Pune</city><country-code>IN</country-code><slug>ok</slug></offer></offers>`,
		`<offers><offer><id>12</id><title>Software Engineer</title><status>published</status><slug>ok</slug><city>Pune</city><country-code>IN</country-code><careers-url>https://other.recruitee.com/o/ok</careers-url></offer></offers>`,
		`<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><company-name>Acme</company-name><company_name>Other</company_name></offer></offers>`,
		`<offers><offer><id>12</id><status>published</status><title>A</title><slug>a</slug></offer><offer><id>12</id><status>published</status><title>B</title><slug>b</slug></offer></offers>`,
		`<offers><offer><id>12</id><status>closed</status><careers-url>https://other.recruitee.com/o/x</careers-url></offer><offer><id>13</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers>`,
		`<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers> trailing`,
		`<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers><offers></offers>`,
		`<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers><extra/>`,
		`<offers><offer><id>12</id><status>archived</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer><offer><id>13</id><status>published</status><title>Software Engineer</title><slug>ok-2</slug><city>Pune</city><country-code>IN</country-code></offer></offers>`,
		`<hash></hash>`,
		`<hash><offers></offers></hash>`,
		`<hash><offers type="array"/><offers type="array"/></hash>`,
		`<hash><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers><offers><offer><id>13</id><status>published</status><title>Software Engineer</title><slug>ok-2</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash>`,
		`<hash><extra/><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash>`,
		`<hash>note<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash>`,
		`<hash><wrapper><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></wrapper></hash>`,
		`<hash><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></hash>`,
		`<jobs><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></jobs>`,
		`<hash><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash> trailing`,
		`<hash><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash><hash></hash>`,
		`<hash><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code><careers-url>https://other.recruitee.com/o/ok</careers-url></offer></offers></hash>`,
		`<hash><offers><offer><id>12</id><status>archived</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash>`,
	} {
		if _, err := Parse([]byte(body), boardHost); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Fatalf("accepted %s: %v", body, err)
		}
	}
}

func TestHashWrapperUsesOneOffersContainer(t *testing.T) {
	body := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<hash>
  <!-- one container -->
  <offers type="array">
    <offer>
      <id type="integer">12</id>
      <title>Software Engineer</title>
      <status>published</status>
      <slug>ok</slug>
      <city>Pune</city>
      <country-code>IN</country-code>
      <careers-url>https://acme.recruitee.com/o/ok</careers-url>
    </offer>
    <offer>
      <id>13</id>
      <status>closed</status>
      <title>Software Engineer</title>
      <slug>old</slug>
    </offer>
  </offers>
</hash>
`)
	res, err := Parse(body, boardHost)
	if err != nil || res.Truncated || len(res.Postings) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	p := res.Postings[0]
	if p.SourceJobID != "12" || p.Title != "Software Engineer" || p.ApplyURL != "https://acme.recruitee.com/o/ok" || p.Locations[0].City != "Pune" {
		t.Fatalf("%+v", p)
	}
}

func TestCommentAfterTheRootStillParses(t *testing.T) {
	for _, body := range []string{
		`<offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers>` + "\n<!-- kept -->\n",
		`<hash><offers><offer><id>12</id><status>published</status><title>Software Engineer</title><slug>ok</slug><city>Pune</city><country-code>IN</country-code></offer></offers></hash>` + "\n<!-- kept -->\n",
	} {
		res, err := Parse([]byte(body), boardHost)
		if err != nil || len(res.Postings) != 1 || res.Postings[0].SourceJobID != "12" {
			t.Fatalf("%s: %+v %v", body, res, err)
		}
	}
}

func TestKnownInactiveStatusesStayOutOfTheOpenSet(t *testing.T) {
	body := []byte(`<offers>
		<offer><id>12</id><status>Closed</status><title>Software Engineer</title><slug>closed-role</slug><city>Pune</city><country-code>IN</country-code></offer>
		<offer><id>13</id><status>draft</status><title>Software Engineer</title><slug>draft-role</slug></offer>
	</offers>`)
	res, err := Parse(body, boardHost)
	if err != nil || res.Truncated || len(res.Postings) != 0 {
		t.Fatalf("inactive document %+v %v", res, err)
	}
}

func TestUnknownStatusIsNotClosureEvidence(t *testing.T) {
	published := `<offer><id>13</id><status>published</status><title>Software Engineer</title><slug>kept</slug><city>Pune</city><country-code>IN</country-code></offer>`
	for _, status := range []string{"archived", "internal", "pending", "open"} {
		body := `<offers><offer><id>12</id><status>` + status + `</status><title>Software Engineer</title><slug>old</slug><city>Pune</city><country-code>IN</country-code></offer>` + published + `</offers>`
		if _, err := Parse([]byte(body), boardHost); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Fatalf("status %s: %v", status, err)
		}
	}
}

func TestFetchUsesCompanyXMLAndSharedClient(t *testing.T) {
	body := fixture(t)
	var sawFeed bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != version.UserAgent {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Careers-Sites-Token") != "" {
			t.Error("credential header on the public XML feed")
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte(robots()))
		case offerPath:
			sawFeed = true
			if r.Header.Get("If-None-Match") == `"v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"v1"`)
			_, _ = w.Write(body)
		default:
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(context.Background(), srv.URL)
	c := client()
	res, err := Source{}.Fetch(ctx, c, platform.Board{Token: boardHost})
	if err != nil || !sawFeed || len(res.Postings) != 6 || res.ETag != `"v1"` {
		t.Fatalf("res=%d err=%v", len(res.Postings), err)
	}
	if res.Postings[0].ApplyURL != "https://acme.recruitee.com/o/software-engineer" {
		t.Fatalf("link rewritten to the test server: %s", res.Postings[0].ApplyURL)
	}
	res, err = Source{}.Fetch(ctx, c, platform.Board{Token: boardHost, ETag: `"v1"`})
	if err != nil || !res.NotModified {
		t.Fatalf("304 %+v %v", res, err)
	}
}

func TestBadResponsesDoNotLookLikeAnEmptyBoard(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		challenge  bool
		forbidden  bool
		limited    bool
	}{
		{name: "unauthorized", status: 401, body: "unauthorized"},
		{name: "forbidden", status: 403, body: "forbidden", forbidden: true},
		{name: "limited", status: 429, body: "slow down", limited: true},
		{name: "challenge", status: 403, body: "<html><head><title>Just a moment...</title></head><body>cf-chl-bypass</body></html>", challenge: true},
		{name: "html 200", status: 200, body: "<html><title>Sign in</title></html>"},
		{name: "empty document", status: 200, body: `<offers type="array"></offers>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					_, _ = w.Write([]byte(robots()))
					return
				}
				if tc.status == 429 {
					w.Header().Set("Retry-After", "0")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: boardHost})
			switch {
			case err == nil:
				t.Fatal("accepted a bad feed")
			case tc.challenge:
				var challenge *httpclient.ChallengeError
				if !errors.As(err, &challenge) {
					t.Fatalf("err=%v", err)
				}
			case tc.forbidden:
				if !errors.Is(err, httpclient.ErrForbidden) {
					t.Fatalf("err=%v", err)
				}
			case tc.limited:
				if !errors.Is(err, httpclient.ErrRetriesExhausted) {
					t.Fatalf("err=%v", err)
				}
			default:
				if !errors.Is(err, platform.ErrInvalidPortal) && !errors.As(err, new(*httpclient.StatusError)) {
					t.Fatalf("err=%v", err)
				}
			}
		})
	}
}

func TestRobotsDisallowSkipsTheFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
			return
		}
		t.Errorf("fetched %s", r.URL.Path)
	}))
	defer srv.Close()
	_, err := Source{}.Fetch(platform.WithBaseURL(context.Background(), srv.URL), client(), platform.Board{Token: boardHost})
	if !errors.Is(err, httpclient.ErrRobotsDisallowed) {
		t.Fatalf("err=%v", err)
	}
}

func TestInvalidHostIsRejectedBeforeARequest(t *testing.T) {
	for _, token := range []string{"acme", "Acme.recruitee.com", "api.recruitee.com", "www.recruitee.com", "acme.recruitee.com.evil.com", "not recrutee.com"} {
		if (platform.Board{Token: token}).Valid(platform.Recruitee) {
			t.Fatalf("accepted %s", token)
		}
		_, err := Source{}.Fetch(context.Background(), client(), platform.Board{Token: token})
		if !errors.Is(err, platform.ErrInvalidPortal) {
			t.Fatalf("%s err=%v", token, err)
		}
	}
	if !(platform.Board{Token: boardHost}).Valid(platform.Recruitee) {
		t.Fatal("rejected the company host")
	}
}

func TestEmployerLinks(t *testing.T) {
	const start = "<offers><offer><id>42</id><status>published</status><title>Builder</title><slug>build</slug>"
	const end = "</offer></offers>"
	const own = "<careers-url>https://Jobs.Fern.in/o/build?lang=en#top</careers-url>"
	for fields, want := range map[string]string{
		own + "<careers_apply_url>https://jobs.fern.in/apply</careers_apply_url>":           "https://jobs.fern.in/o/build?lang=en",
		"<careers_url>/o/build</careers_url>" + "<guid>https://jobs.fern.in/o/build</guid>": "https://" + boardHost + "/o/build",
		"<guid>opaque</guid>": "https://" + boardHost + "/o/build",
	} {
		r, err := Parse([]byte(start+fields+end), boardHost)
		if err != nil || len(r.Postings) != 1 || r.Postings[0].SourceJobID != "42" || r.Postings[0].ApplyURL != want {
			t.Errorf("%s: got %+v, %v", fields, r, err)
		}
	}
	for _, raw := range []string{
		"http://jobs.fern.in", "//jobs.fern.in", "https://user@jobs.fern.in", "https://jobs.fern.in:443", "https://jobs.fern.in:",
		"https://localhost", "https://jobs.local", "https://jobs.internal", "https://127.0.0.1", "https://127.1", "https://[::1]",
		"https://-bad.in", "https://bad..in", "https://bad_name.in", "https://jobs.fern.in.", "https://other.recruitee.com",
		"https://jobs.lever.co", "https://fern.breezy.hr", "https://boards.greenhouse.io", "https://fern.wd2.myworkdayjobs.com",
		"javascript:void(0)", "https:///jobs.fern.in",
	} {
		_, err := Parse([]byte(start+"<careers-url>"+raw+"</careers-url>"+end), boardHost)
		if !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("accepted %s", raw)
		}
	}
	for _, fields := range []string{
		"<careers_url>https://other.in/o/x</careers_url>",
		"<careers-url>https://other.in/o/x</careers-url>",
		"</offer><offer><id>43</id><status>draft</status><guid>https://other.in/o/x</guid>",
	} {
		r, err := Parse([]byte(start+own+fields+end), boardHost)
		if !errors.Is(err, platform.ErrInvalidPortal) || len(r.Postings) != 0 {
			t.Errorf("accepted conflicting hosts %s", fields)
		}
	}
}
