package teamtailor

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

const robotsAllow = "User-agent: *\nAllow: /\n"

var (
	rootBoard   = platform.Board{Token: "https://careers.northwind.example/jobs.rss"}
	localeBoard = platform.Board{Token: "https://acme.teamtailor.com/en/jobs.rss"}
)

func TestVerifyOnlyUsesTenantPathForBrandedCareersLink(t *testing.T) {
	raw := "https://jobs.acme.test/jobs/123-software-engineer"
	if _, _, err := careerLink("acme.teamtailor.com", raw, false); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("production accepted an unverified branded host: %v", err)
	}
	link, req, err := careerLink("acme.teamtailor.com", raw, true)
	if err != nil || req != "123" || link != "https://acme.teamtailor.com/jobs/123-software-engineer" {
		t.Fatalf("verification link=%q req=%q err=%v", link, req, err)
	}
	if _, _, err := careerLink("acme.teamtailor.com", "https://jobs.acme.test/jobs/123-role/other", true); !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatalf("verification accepted a noncanonical branded path: %v", err)
	}
}

func TestRootFeedMapsFields(t *testing.T) {
	t.Parallel()
	body := readFixture(t, "root-jobs.rss")
	var feeds atomic.Int32
	c := testClient()
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if !honest(t, r) {
			return
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		feeds.Add(1)
		if r.URL.Path != "/jobs.rss" || r.URL.RawQuery != "offset=0&per_page=100" {
			t.Errorf("left the root feed: %s", r.URL.RequestURI())
		}
		_, _ = w.Write(body)
	})
	res, err := Source{}.Fetch(ctxOf(srv), c, rootBoard)
	if err != nil || res.Truncated || res.BoardName != "Northwind" || len(res.Postings) != 2 || feeds.Load() != 1 || len(c.Metrics()) != 1 {
		t.Fatalf("res=%+v feeds=%d hosts=%d err=%v", res, feeds.Load(), len(c.Metrics()), err)
	}
	posted := mustParse(t, "Wed, 02 Dec 2026 13:12:56 +1100")
	p := res.Postings[0]
	if p.SourceJobID != "11111111-1111-4111-8111-111111111111" || p.RequisitionID != "1001" || p.Title != "Backend Engineer" ||
		p.Department != "Product & Technology" || p.Team != "Engineer" || p.Workplace != "hybrid" || p.NeedsDetail ||
		p.ApplyURL != "https://careers.northwind.example/jobs/1001-backend-engineer" ||
		p.PostedAt == nil || !p.PostedAt.Equal(posted) ||
		!strings.Contains(p.DescriptionHTML, "<p>Build internal APIs for the ledger service.</p>") ||
		!strings.Contains(p.DescriptionPlain, "Build internal APIs for the ledger service.") ||
		strings.Contains(p.DescriptionPlain, "<p>") || len(p.Locations) != 2 {
		t.Fatalf("%+v", p)
	}
	if p.Locations[0].City != "Sydney" || p.Locations[0].Country != "Australia" || p.Locations[0].Remote == nil || !*p.Locations[0].Remote ||
		!strings.Contains(p.Locations[0].Text, "1 Martin Place") || !strings.Contains(p.Locations[0].Text, "2000") ||
		p.Locations[1].City != "Bengaluru" || p.Locations[1].Country != "India" || p.Locations[1].Remote == nil || !*p.Locations[1].Remote ||
		!strings.Contains(p.Locations[1].Text, "Helios Business Park") || !strings.Contains(p.Locations[1].Text, "560103") {
		t.Fatalf("locations %+v", p.Locations)
	}
	if !keepsIndia(p) {
		t.Fatal("India location was dropped")
	}
	second := res.Postings[1]
	later := mustParse(t, "Wed, 21 Oct 2026 13:44:28 +1100")
	if second.SourceJobID != "11111111-1111-4111-8111-111111111112" || second.RequisitionID != "1002" ||
		second.Department != "Design Studio" || second.Team != "Senior Consultant" || second.Workplace != "" ||
		second.PostedAt == nil || !second.PostedAt.Equal(later) || len(second.Locations) != 1 ||
		second.Locations[0].City != "Melbourne" || second.Locations[0].Country != "Australia" || second.Locations[0].Remote != nil ||
		keepsIndia(second) {
		t.Fatalf("%+v", second)
	}
}

func TestLocaleFeedMapsFieldsAndRemoteFlag(t *testing.T) {
	t.Parallel()
	body := readFixture(t, "locale-jobs.rss")
	var feeds atomic.Int32
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if !honest(t, r) {
			return
		}
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		feeds.Add(1)
		if r.URL.Path != "/en/jobs.rss" || r.URL.RawQuery != "offset=0&per_page=100" {
			t.Errorf("left the locale feed: %s", r.URL.RequestURI())
		}
		_, _ = w.Write(body)
	})
	res, err := Source{}.Fetch(ctxOf(srv), testClient(), localeBoard)
	if err != nil || res.Truncated || res.BoardName != "Acme Labs" || len(res.Postings) != 5 || feeds.Load() != 1 {
		t.Fatalf("n=%d name=%q trunc=%v feeds=%d err=%v", len(res.Postings), res.BoardName, res.Truncated, feeds.Load(), err)
	}
	byTitle := map[string]platform.Posting{}
	for _, p := range res.Postings {
		byTitle[p.Title] = p
	}
	india := byTitle["Backend Engineer"]
	if india.SourceJobID != "22222222-2222-4222-8222-222222222221" || india.RequisitionID != "2001" ||
		india.ApplyURL != "https://acme.teamtailor.com/en/jobs/2001-backend-engineer" ||
		india.Department != "Product & Technology" || india.Team != "Engineer" || india.Workplace != "" ||
		india.PostedAt == nil || !india.PostedAt.Equal(mustParse(t, "Fri, 12 Dec 2025 16:19:34 +0100")) ||
		len(india.Locations) != 1 || india.Locations[0].City != "Bengaluru" || india.Locations[0].Country != "India" ||
		india.Locations[0].Remote != nil || !strings.Contains(india.Locations[0].Text, "Bangalore") ||
		!strings.Contains(india.DescriptionPlain, "India payments service") || !keepsIndia(india) {
		t.Fatalf("india %+v", india)
	}
	sweden := byTitle["Support Engineer"]
	if sweden.Workplace != "remote" || sweden.Locations[0].Country != "Sweden" || sweden.Locations[0].City != "Stockholm" ||
		sweden.Locations[0].Remote == nil || !*sweden.Locations[0].Remote || keepsIndia(sweden) {
		t.Fatalf("sweden %+v", sweden)
	}
	// A remote flag with no place is not an India location.
	writer := byTitle["Writer"]
	if writer.Workplace != "remote" || len(writer.Locations) != 1 || writer.Locations[0].City != "" ||
		writer.Locations[0].Country != "" || writer.Locations[0].Text != "" || writer.Locations[0].Remote == nil ||
		!*writer.Locations[0].Remote || keepsIndia(writer) {
		t.Fatalf("remote only %+v", writer)
	}
	editor := byTitle["Editor"]
	place := decide(editor)
	if editor.Workplace != "remote" || editor.Locations[0].Text != "Worldwide" || !place.Keep || place.RemoteScope != "worldwide" {
		t.Fatalf("worldwide %+v place %+v", editor, place)
	}
	contractor := byTitle["Contractor"]
	if contractor.Workplace != "temporary" || contractor.Locations[0].Remote == nil || !*contractor.Locations[0].Remote ||
		contractor.Locations[0].Country != "" || keepsIndia(contractor) {
		t.Fatalf("temporary %+v", contractor)
	}
}

func TestPaginationStaysOnTheSameFeed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		path string
	}{
		{"root", "/jobs.rss"},
		{"locale", "/en/jobs.rss"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			host := "paged.northwind.example"
			var feeds atomic.Int32
			srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
				if !honest(t, r) {
					return
				}
				if r.URL.Path == "/robots.txt" {
					_, _ = w.Write([]byte(robotsAllow))
					return
				}
				feeds.Add(1)
				if r.URL.Path != tc.path || r.URL.Query().Get("per_page") != strconv.Itoa(pageSize) || len(r.URL.Query()) != 2 {
					t.Errorf("query %s", r.URL.RequestURI())
				}
				switch r.URL.Query().Get("offset") {
				case "0":
					_, _ = w.Write([]byte(rssPage(host, tc.path, 1, pageSize)))
				case "100":
					_, _ = w.Write([]byte(rssPage(host, tc.path, pageSize+1, 1)))
				default:
					t.Errorf("offset %s", r.URL.RawQuery)
				}
			})
			token := "https://" + host + tc.path
			res, err := Source{}.Fetch(ctxOf(srv), testClient(), platform.Board{Token: token})
			if err != nil || res.Truncated || len(res.Postings) != pageSize+1 || feeds.Load() != 2 {
				t.Fatalf("n=%d trunc=%v feeds=%d err=%v", len(res.Postings), res.Truncated, feeds.Load(), err)
			}
			if res.Postings[0].ApplyURL != "https://"+host+jobPath(tc.path, 1) || res.Postings[pageSize].SourceJobID != guid(pageSize+1) {
				t.Fatalf("first %s last %s", res.Postings[0].ApplyURL, res.Postings[pageSize].SourceJobID)
			}
		})
	}
}

func TestRepeatedFullPageIsNotComplete(t *testing.T) {
	t.Parallel()
	host := "repeat.northwind.example"
	page := rssPage(host, "/jobs.rss", 1, pageSize)
	var feeds atomic.Int32
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		feeds.Add(1)
		_, _ = w.Write([]byte(page))
	})
	res, err := Source{}.Fetch(ctxOf(srv), testClient(), platform.Board{Token: "https://" + host + "/jobs.rss"})
	assertStopped(t, res, err)
	if !errors.Is(err, platform.ErrInvalidPortal) || feeds.Load() != 2 {
		t.Fatalf("feeds=%d err=%v", feeds.Load(), err)
	}
}

func TestPageCapAndEarlyStopMarkTruncated(t *testing.T) {
	t.Parallel()
	host := "cap.northwind.example"
	page := rssPage(host, "/jobs.rss", 1, pageSize)
	for _, tc := range []struct {
		name string
		cap  int
		stop bool
	}{
		{"cap", 1, false},
		{"stop", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var feeds atomic.Int32
			srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					_, _ = w.Write([]byte(robotsAllow))
					return
				}
				feeds.Add(1)
				if r.URL.Query().Get("offset") != "0" {
					t.Errorf("fetched another page %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(page))
			})
			board := platform.Board{Token: "https://" + host + "/jobs.rss", PageCap: tc.cap}
			if tc.stop {
				board.ShouldStop = func(posts []platform.Posting) bool { return len(posts) >= pageSize }
			}
			res, err := Source{}.Fetch(ctxOf(srv), testClient(), board)
			if err != nil || !res.Truncated || len(res.Postings) != pageSize || feeds.Load() != 1 {
				t.Fatalf("n=%d trunc=%v feeds=%d err=%v", len(res.Postings), res.Truncated, feeds.Load(), err)
			}
		})
	}
}

func TestMalformedAndIncompleteResponsesFail(t *testing.T) {
	t.Parallel()
	host := "https://careers.northwind.example"
	link := host + "/jobs/1001-backend-engineer"
	good := item("Backend Engineer", "11111111-1111-4111-8111-111111111111", link, "Mon, 02 Jan 2006 15:04:05 +0000", "<p>Build APIs.</p>", "none",
		"<locations><location><city>Bengaluru</city><country>India</country></location></locations>")
	cases := []struct {
		name string
		body string
	}{
		{"empty", ""},
		{"json", `{"items":[]}`},
		{"html", "<html><title>Jobs</title></html>"},
		{"truncated", `<?xml version="1.0"?><rss version="2.0"><channel><item><title>Backend Engineer</title>`},
		{"missing guid", wrap(strings.Replace(good, "<guid>11111111-1111-4111-8111-111111111111</guid>", "", 1))},
		{"permalink guid", wrap(strings.Replace(good, "11111111-1111-4111-8111-111111111111", host+"/jobs/1001-backend-engineer", 1))},
		{"missing description", wrap(strings.Replace(good, "<description><![CDATA[<p>Build APIs.</p>]]></description>", "", 1))},
		{"script only", wrap(item("Backend Engineer", "11111111-1111-4111-8111-111111111111", link, "Mon, 02 Jan 2006 15:04:05 +0000", "<script>alert(1)</script>", "none", ""))},
		{"bad date", wrap(item("Backend Engineer", "11111111-1111-4111-8111-111111111111", link, "yesterday", "<p>Build APIs.</p>", "none", ""))},
		{"off host", wrap(item("Backend Engineer", "11111111-1111-4111-8111-111111111111", "https://off-source.invalid/jobs/1001-role", "Mon, 02 Jan 2006 15:04:05 +0000", "<p>Build APIs.</p>", "none", ""))},
		{"unknown remote", wrap(item("Backend Engineer", "11111111-1111-4111-8111-111111111111", link, "Mon, 02 Jan 2006 15:04:05 +0000", "<p>Build APIs.</p>", "teleport", ""))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(tc.body))), testClient(), rootBoard)
			assertStopped(t, res, err)
			if !errors.Is(err, platform.ErrInvalidPortal) {
				t.Fatal(err)
			}
		})
	}
}

func TestLongPageIsIncomplete(t *testing.T) {
	t.Parallel()
	host := "long.northwind.example"
	res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(rssPage(host, "/jobs.rss", 1, pageSize+1)))), testClient(), platform.Board{Token: "https://" + host + "/jobs.rss"})
	assertStopped(t, res, err)
	if !errors.Is(err, platform.ErrInvalidPortal) {
		t.Fatal(err)
	}
}

func TestMalformedDocumentIsNotACompleteFeed(t *testing.T) {
	t.Parallel()
	host := "https://careers.northwind.example"
	link := host + "/jobs/1001-backend-engineer"
	one := wrap(item("Backend Engineer", "11111111-1111-4111-8111-111111111111", link, "Mon, 02 Jan 2006 15:04:05 +0000", "<p>Build APIs.</p>", "none",
		"<locations><location><city>Bengaluru</city><country>India</country></location></locations>"))
	cases := []struct {
		name, body string
	}{
		{"trailing text", one + " trailing"},
		{"second root", one + `<rss version="2.0"><channel><title>Other</title></channel></rss>`},
		{"two empty channels", `<?xml version="1.0"?><rss version="2.0"><channel><title>One</title></channel><channel><title>Two</title></channel></rss>`},
		{"second channel after items", strings.Replace(one, "</channel></rss>", `</channel><channel><title>Other</title></channel></rss>`, 1)},
		{"untitled empty channel", `<?xml version="1.0"?><rss version="2.0"><channel></channel></rss>`},
		{"blank title", `<?xml version="1.0"?><rss version="2.0"><channel><title>   </title></channel></rss>`},
		{"description without title", `<?xml version="1.0"?><rss version="2.0"><channel><description>Jobs</description></channel></rss>`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(tc.body))), testClient(), rootBoard)
			assertStopped(t, res, err)
			if !errors.Is(err, platform.ErrInvalidPortal) {
				t.Fatal(err)
			}
		})
	}
	res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(one+"\n<!-- kept -->\n"))), testClient(), rootBoard)
	if err != nil || res.Truncated || len(res.Postings) != 1 || res.BoardName != "Northwind" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestEmptyChannelIsComplete(t *testing.T) {
	t.Parallel()
	const body = `<?xml version="1.0"?><rss version="2.0"><channel><title>Northwind</title></channel></rss>`
	res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(body))), testClient(), rootBoard)
	if err != nil || res.Truncated || len(res.Postings) != 0 || res.BoardName != "Northwind" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestCountryCodeAndOnsite(t *testing.T) {
	t.Parallel()
	body := wrap(item("QA Engineer", "33333333-3333-4333-8333-333333333333", "https://careers.northwind.example/jobs/1003-qa-engineer",
		"Mon, 02 Jan 2006 15:04:05 +0000", "<p>Test the ledger.</p>", "onsite",
		"<locations><location><city>Pune</city><countrycode>IN</countrycode></location></locations>"))
	res, err := Source{}.Fetch(ctxOf(feedServer(t, []byte(body))), testClient(), rootBoard)
	if err != nil || len(res.Postings) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	p := res.Postings[0]
	if p.Workplace != "onsite" || len(p.Locations) != 1 || p.Locations[0].City != "Pune" || p.Locations[0].Country != "IN" ||
		p.Locations[0].Remote == nil || *p.Locations[0].Remote || !keepsIndia(p) {
		t.Fatalf("%+v", p)
	}
}

func TestAccessRateAndRobotsStops(t *testing.T) {
	t.Parallel()
	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()
		var feeds atomic.Int32
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(robotsAllow))
				return
			}
			feeds.Add(1)
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("blocked"))
		})
		c := testClient()
		ctx := ctxOf(srv)
		res, err := Source{}.Fetch(ctx, c, rootBoard)
		assertStopped(t, res, err)
		if !errors.Is(err, httpclient.ErrForbidden) {
			t.Fatal(err)
		}
		res, err = Source{}.Fetch(ctx, c, rootBoard)
		assertStopped(t, res, err)
		if feeds.Load() != 1 {
			t.Fatalf("feeds=%d err=%v", feeds.Load(), err)
		}
	})
	t.Run("rate limit", func(t *testing.T) {
		t.Parallel()
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(robotsAllow))
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("slow down"))
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), rootBoard)
		assertStopped(t, res, err)
		if !errors.Is(err, httpclient.ErrRetriesExhausted) {
			t.Fatal(err)
		}
	})
	t.Run("challenge", func(t *testing.T) {
		t.Parallel()
		body := readFixture(t, "root-jobs.rss")
		var feeds atomic.Int32
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(robotsAllow))
				return
			}
			feeds.Add(1)
			w.Header().Set("cf-mitigated", "challenge")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)
		})
		c := testClient()
		ctx := ctxOf(srv)
		res, err := Source{}.Fetch(ctx, c, rootBoard)
		assertStopped(t, res, err)
		var challenge *httpclient.ChallengeError
		if !errors.As(err, &challenge) {
			t.Fatal(err)
		}
		res, err = Source{}.Fetch(ctx, c, rootBoard)
		assertStopped(t, res, err)
		if feeds.Load() != 1 {
			t.Fatalf("feeds=%d", feeds.Load())
		}
	})
	t.Run("robots disallow", func(t *testing.T) {
		t.Parallel()
		var feeds atomic.Int32
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
				return
			}
			feeds.Add(1)
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), localeBoard)
		assertStopped(t, res, err)
		if !errors.Is(err, httpclient.ErrRobotsDisallowed) || feeds.Load() != 0 {
			t.Fatalf("feeds=%d err=%v", feeds.Load(), err)
		}
	})
	t.Run("robots forbidden", func(t *testing.T) {
		t.Parallel()
		var feeds atomic.Int32
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			feeds.Add(1)
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), rootBoard)
		assertStopped(t, res, err)
		var challenge *httpclient.ChallengeError
		if !errors.As(err, &challenge) || feeds.Load() != 0 {
			t.Fatalf("feeds=%d err=%v", feeds.Load(), err)
		}
	})
	t.Run("robots html", func(t *testing.T) {
		t.Parallel()
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><title>Home</title></html>"))
				return
			}
			t.Errorf("fetched %s", r.URL.Path)
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), rootBoard)
		assertStopped(t, res, err)
		if !errors.Is(err, httpclient.ErrRobotsUnavailable) {
			t.Fatal(err)
		}
	})
	t.Run("status", func(t *testing.T) {
		t.Parallel()
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(robotsAllow))
				return
			}
			w.WriteHeader(http.StatusNotFound)
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), rootBoard)
		assertStopped(t, res, err)
		var status *httpclient.StatusError
		if !errors.As(err, &status) || status.Status != http.StatusNotFound {
			t.Fatal(err)
		}
	})
	t.Run("redirect", func(t *testing.T) {
		t.Parallel()
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/robots.txt" {
				_, _ = w.Write([]byte(robotsAllow))
				return
			}
			if r.URL.Path != "/jobs.rss" {
				t.Errorf("left the feed: %s", r.URL.Path)
			}
			http.Redirect(w, r, "https://off-source.invalid/jobs.rss", http.StatusFound)
		})
		res, err := Source{}.Fetch(ctxOf(srv), testClient(), rootBoard)
		assertStopped(t, res, err)
		if !errors.Is(err, httpclient.ErrCareerRequest) {
			t.Fatal(err)
		}
	})
}

func TestFeedIdentity(t *testing.T) {
	t.Parallel()
	var feeds atomic.Int32
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		feeds.Add(1)
		if !feedPath.MatchString(r.URL.Path) {
			t.Errorf("path %s", r.URL.Path)
		}
		_, _ = w.Write(readFixture(t, "root-jobs.rss"))
	})
	c := testClient()
	ctx := ctxOf(srv)
	rejected := []platform.Board{
		{Token: "http://careers.northwind.example/jobs.rss"},
		{Token: "https://api.teamtailor.com/jobs.rss"},
		{Token: "https://api.na.teamtailor.com/jobs.rss"},
		{Token: "https://api.au.teamtailor.com/jobs.rss"},
		{Token: "https://user:pass@careers.northwind.example/jobs.rss"},
		{Token: "https://careers.northwind.example/jobs.rss?offset=0"},
		{Token: "https://careers.northwind.example/jobs.rss#jobs"},
		{Token: "https://careers.northwind.example/jobs"},
		{Token: "https://careers.northwind.example/EN/jobs.rss"},
		{Token: "https://careers.northwind.example/english/jobs.rss"},
		{Token: "https://careers.northwind.example/en/jobs/1001-role.rss"},
		{Token: "https://linkedin.com/jobs.rss"},
		{Token: "https://jobs.indeed.com/jobs.rss"},
		{Token: "https://www.naukri.com/jobs.rss"},
		{Token: rootBoard.Token, Site: "en"},
		{Token: rootBoard.Token, Tenant: "northwind"},
		{Token: rootBoard.Token, WD: "wd1"},
	}
	for _, board := range rejected {
		res, err := Source{}.Fetch(ctx, c, board)
		assertStopped(t, res, err)
		if !errors.Is(err, platform.ErrInvalidPortal) || feeds.Load() != 0 {
			t.Fatalf("%s feeds=%d err=%v", board.Token, feeds.Load(), err)
		}
	}
	for _, path := range []string{"/sv/jobs.rss", "/en-gb/jobs.rss"} {
		res, err := Source{}.Fetch(ctx, c, platform.Board{Token: "https://careers.northwind.example" + path})
		if err != nil || len(res.Postings) != 2 {
			t.Fatalf("%s %+v %v", path, res, err)
		}
	}
	if feeds.Load() != 2 {
		t.Fatalf("feeds=%d", feeds.Load())
	}
}

func TestDetailDoesNotFetch(t *testing.T) {
	t.Parallel()
	srv := serve(t, func(http.ResponseWriter, *http.Request) {
		t.Error("detail fetched")
	})
	p := platform.Posting{SourceJobID: "11111111-1111-4111-8111-111111111111", DescriptionPlain: "Saved."}
	if err := (Source{}).Detail(ctxOf(srv), testClient(), rootBoard, &p); err != nil || p.DescriptionPlain != "Saved." {
		t.Fatalf("plain=%q err=%v", p.DescriptionPlain, err)
	}
}

func TestBrokenSecondPageIsNotComplete(t *testing.T) {
	t.Parallel()
	host := "partial.northwind.example"
	var feeds atomic.Int32
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		feeds.Add(1)
		if r.URL.Query().Get("offset") == "0" {
			_, _ = w.Write([]byte(rssPage(host, "/jobs.rss", 1, pageSize)))
			return
		}
		_, _ = w.Write([]byte("<html>not a feed</html>"))
	})
	res, err := Source{}.Fetch(ctxOf(srv), testClient(), platform.Board{Token: "https://" + host + "/jobs.rss"})
	assertStopped(t, res, err)
	if !errors.Is(err, platform.ErrInvalidPortal) || feeds.Load() != 2 {
		t.Fatalf("feeds=%d err=%v", feeds.Load(), err)
	}
}

func keepsIndia(p platform.Posting) bool {
	return decide(p).Keep
}

func decide(p platform.Posting) filter.Place {
	locs := make([]filter.Loc, len(p.Locations))
	for i, loc := range p.Locations {
		locs[i] = filter.Loc{Text: loc.Text, City: loc.City, Region: loc.Region, Country: loc.Country, Remote: loc.Remote}
	}
	// Company-India is unmeasured. The remote flag must not stand in for it.
	return filter.Decide(locs, false)
}

func assertStopped(t *testing.T, res platform.Result, err error) {
	t.Helper()
	if err == nil || len(res.Postings) != 0 || res.Truncated {
		t.Fatalf("got a board result n=%d truncated=%v err=%v", len(res.Postings), res.Truncated, err)
	}
}

func feedServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte(robotsAllow))
			return
		}
		_, _ = w.Write(body)
	})
}

func serve(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func ctxOf(srv *httptest.Server) context.Context {
	return platform.WithBaseURL(context.Background(), srv.URL)
}

func testClient() *httpclient.Client {
	return httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, MaxRetries: 0, Timeout: 15 * time.Second})
}

func honest(t *testing.T, r *http.Request) bool {
	t.Helper()
	if r.Header.Get("User-Agent") != version.UserAgent {
		t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		return false
	}
	return true
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name) // #nosec G304 -- test fixture names are fixed literals.
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustParse(t *testing.T, s string) time.Time {
	t.Helper()
	got, err := time.Parse(time.RFC1123Z, s)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func rssPage(host, feedPath string, from, n int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>Paged</title>`)
	for i := from; i < from+n; i++ {
		b.WriteString(item(fmt.Sprintf("Role %d", i), guid(i), "https://"+host+jobPath(feedPath, i),
			"Mon, 02 Jan 2006 15:04:05 +0000", "<p>Role description.</p>", "none",
			"<locations><location><city>Bengaluru</city><country>India</country></location></locations>"))
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func jobPath(feedPath string, n int) string {
	prefix := strings.TrimSuffix(feedPath, "/jobs.rss")
	return prefix + "/jobs/" + strconv.Itoa(n) + "-role"
}

func guid(n int) string {
	return fmt.Sprintf("00000000-0000-4000-8000-%012d", n)
}

func wrap(itemXML string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>Northwind</title>` + itemXML + `</channel></rss>`
}

func item(title, id, link, published, html, remote, locations string) string {
	return fmt.Sprintf(`<item><title>%s</title><description><![CDATA[%s]]></description><pubDate>%s</pubDate><link>%s</link><guid>%s</guid><remoteStatus>%s</remoteStatus>%s</item>`,
		title, html, published, link, id, remote, locations)
}
