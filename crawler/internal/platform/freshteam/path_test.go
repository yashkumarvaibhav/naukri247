package freshteam

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const tenant = "https://acme.freshteam.com"
const shortRoute = "/jobs/Ab12_Cd34-56/"

func fixtureClient(t *testing.T, pages map[string]string) (context.Context, *httpclient.Client) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI == "/robots.txt" {
			_, _ = io.WriteString(w, robots)
			return
		}
		body, ok := pages[r.RequestURI]
		if !ok {
			t.Errorf("unexpected request %q", r.RequestURI)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return platform.WithBaseURL(context.Background(), server.URL), httpclient.New(httpclient.Options{
		UserAgent: "naukri247-bot/test (+https://naukri247.tech/bot)",
	})
}

func cards(paths ...string) string {
	var b strings.Builder
	b.WriteString(`<div class="job-role-list">`)
	for i, path := range paths {
		fmt.Fprintf(&b, `<a data-portal-title="Role" href="%s"><div class="job-title">Role %d</div></a>`, path, i+1)
	}
	return b.String() + "</div>"
}

func postingScript(link string) string {
	return fmt.Sprintf(`<script type="application/ld+json">{"@context":"https://schema.org","@type":"JobPosting","title":"Role 28","description":"Build systems","url":%q}</script>`, link)
}

func TestFreshteamCard28(t *testing.T) {
	var paths []string
	for i := 1; i <= 33; i++ {
		paths = append(paths, fmt.Sprintf("/jobs/%012d/role-%d", i, i))
	}
	paths[27] = shortRoute
	ctx, c := fixtureClient(t, map[string]string{
		"/jobs":    cards(paths...),
		shortRoute: postingScript(tenant + shortRoute),
	})
	out, err := (Source{}).Fetch(ctx, c, board)
	if err != nil || out.Truncated || len(out.Postings) != 33 {
		t.Fatalf("got %d truncated=%v err=%v", len(out.Postings), out.Truncated, err)
	}
	for i, p := range out.Postings {
		if p.ApplyURL != tenant+paths[i] || p.Title != fmt.Sprintf("Role %d", i+1) {
			t.Fatalf("unexpected card %d", i+1)
		}
	}
	p := out.Postings[27]
	if p.SourceJobID != "Ab12_Cd34-56" || !p.NeedsDetail {
		t.Fatal("lost card identity")
	}
	if err := (Source{}).Detail(ctx, c, board, &p); err != nil || p.NeedsDetail || p.DescriptionPlain != "Build systems" || p.ApplyURL != tenant+shortRoute {
		t.Fatalf("wrong detail or route: %v", err)
	}
}

func TestFreshteamPartialPages(t *testing.T) {
	for _, bad := range []string{"https://other.freshteam.com/jobs/X/", "https://user@acme.freshteam.com/jobs/X/", "/jobs/X", "/jobs/X%20Y/", "/jobs/" + strings.Repeat("x", 65) + "/", "/jobs/X//"} {
		ctx, c := fixtureClient(t, map[string]string{
			"/jobs":        cards("/jobs/A/one", bad, "/jobs/B/two") + `<link rel="next" href="/jobs?page=2">`,
			"/jobs?page=2": cards("/jobs/C/three"),
		})
		out, err := (Source{}).Fetch(ctx, c, board)
		if err != nil || !out.Truncated || len(out.Postings) != 3 || out.Postings[0].SourceJobID != "A" ||
			out.Postings[1].SourceJobID != "B" || out.Postings[2].SourceJobID != "C" {
			t.Errorf("%q: got %d truncated=%v err=%v", bad, len(out.Postings), out.Truncated, err)
		}
		p := platform.Posting{ApplyURL: bad, SourceJobID: "X"}
		if err := (Source{}).Detail(ctx, c, board, &p); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("accepted rejected route %q: %v", bad, err)
		}
	}
}

func TestFreshteamNoUsableCards(t *testing.T) {
	for _, body := range []string{cards(), cards() + `<div class="no-jobs-found"></div>`, cards("/jobs/X", "/jobs/Y//"), "<title>Careers</title>"} {
		ctx, c := fixtureClient(t, map[string]string{"/jobs": body})
		if _, err := (Source{}).Fetch(ctx, c, board); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("expected invalid portal for %q, got %v", body, err)
		}
	}
}

func TestFreshteamDetailIdentity(t *testing.T) {
	match := postingScript(tenant + shortRoute)
	for _, body := range []string{
		postingScript("https://other.freshteam.com" + shortRoute),
		postingScript(tenant + "/jobs/different/"),
		match + postingScript(tenant+shortRoute+"Role%2028"),
	} {
		ctx, c := fixtureClient(t, map[string]string{shortRoute: body})
		p := platform.Posting{ApplyURL: tenant + shortRoute, SourceJobID: "Ab12_Cd34-56", NeedsDetail: true}
		if err := (Source{}).Detail(ctx, c, board, &p); !errors.Is(err, platform.ErrInvalidPortal) || !p.NeedsDetail {
			t.Errorf("unexpected detail result: %v", err)
		}
	}
}

func TestFreshteamRequiresPublisherIdentity(t *testing.T) {
	for _, raw := range []string{"", "#here", "?source=other", "https://other.freshteam.com/jobs/A/one"} {
		ctx, c := fixtureClient(t, map[string]string{"/jobs/A/one": postingScript(raw)})
		p := platform.Posting{SourceJobID: "A", ApplyURL: tenant + "/jobs/A/one", NeedsDetail: true}
		if err := (Source{}).Detail(ctx, c, board, &p); !errors.Is(err, platform.ErrInvalidPortal) || !p.NeedsDetail {
			t.Errorf("accepted unproved identity %q: %v", raw, err)
		}
	}
}

func TestSmartXPublicRoutes(t *testing.T) {
	b := platform.Board{Token: "jobs.smartxtech.co"}
	const path = "/jobs/Ab12/engineer"
	const link = "https://jobs.smartxtech.co" + path
	ctx, c := fixtureClient(t, map[string]string{
		"/jobs": cards(path, "https://smartxtech.freshteam.com"+path, "/other/Ab12/engineer"),
		path:    postingScript(link),
	})
	out, err := (Source{}).Fetch(ctx, c, b)
	if err != nil || !out.Truncated || len(out.Postings) != 1 {
		t.Fatalf("custom list: %v", err)
	}
	p := out.Postings[0]
	if err := (Source{}).Detail(ctx, c, b, &p); err != nil || p.ApplyURL != link || p.DescriptionPlain != "Build systems" {
		t.Fatalf("custom detail: %v", err)
	}
}

func TestSmartXBoundaries(t *testing.T) {
	b := platform.Board{Token: "jobs.smartxtech.co"}
	for _, token := range []string{b.Token + ".example", "other.smartxtech.co", b.Token + "/jobs"} {
		if (platform.Board{Token: token}).Valid(platform.Freshteam) {
			t.Errorf("accepted %q", token)
		}
	}
	for _, deny := range []string{"/jobs", "/jobs/A/one", ""} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.RequestURI {
			case "/robots.txt":
				_, _ = io.WriteString(w, "User-agent: *\nDisallow: "+deny+"\n")
			case "/jobs/A/one":
				if deny == "" {
					http.Redirect(w, r, "/outside", http.StatusFound)
					return
				}
				fallthrough
			default:
				t.Errorf("unexpected request %s", r.RequestURI)
			}
		}))
		t.Cleanup(srv.Close)
		ctx := platform.WithBaseURL(context.Background(), srv.URL)
		c := httpclient.New(httpclient.Options{UserAgent: "naukri247-bot/test (+https://naukri247.tech/bot)"})
		want := httpclient.ErrRobotsDisallowed
		var err error
		if deny == "/jobs" {
			_, err = (Source{}).Fetch(ctx, c, b)
		} else {
			p := platform.Posting{SourceJobID: "A", ApplyURL: "https://" + b.Token + "/jobs/A/one"}
			err = (Source{}).Detail(ctx, c, b, &p)
			if deny == "" {
				want = httpclient.ErrCareerRequest
			}
		}
		if !errors.Is(err, want) {
			t.Errorf("deny %q: %v", deny, err)
		}
	}
}

func TestSmartXOnlyReviewedList(t *testing.T) {
	b := platform.Board{Token: "jobs.smartxtech.co"}
	const path = "/jobs/A/one"
	ctx, c := fixtureClient(t, map[string]string{
		"/jobs": cards(path) + `<link rel="next" href="/jobs?page=2">`,
		path:    postingScript("https://smartxtech.freshteam.com" + path),
	})
	out, err := (Source{}).Fetch(ctx, c, b)
	if err != nil || len(out.Postings) != 1 || !out.Truncated {
		t.Fatalf("unexpected pagination: %+v %v", out, err)
	}
	p := out.Postings[0]
	if err := (Source{}).Detail(ctx, c, b, &p); !errors.Is(err, platform.ErrInvalidPortal) || !p.NeedsDetail {
		t.Fatalf("accepted tenant identity: %v", err)
	}
	for _, raw := range []string{"/jobs/A/", "/unrelated/../jobs/A/one", path + "?other", "https://jobs.smartxtech.co.example" + path} {
		p.ApplyURL = raw
		if err := (Source{}).Detail(ctx, c, b, &p); !errors.Is(err, platform.ErrInvalidPortal) {
			t.Errorf("unexpected route %q: %v", raw, err)
		}
	}
}
