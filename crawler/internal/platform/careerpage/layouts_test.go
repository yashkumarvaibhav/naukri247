package careerpage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func layout(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile("testdata/layouts/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

type layoutRow struct {
	title, url, places, years string
	minBytes                  int
}

func checkLayout(t *testing.T, r platform.Result, want []layoutRow) {
	t.Helper()
	if len(r.Postings) != len(want) {
		var titles []string
		for _, p := range r.Postings {
			titles = append(titles, p.Title)
		}
		t.Fatalf("got %d rows %q, want %d", len(titles), titles, len(want))
	}
	for i, w := range want {
		p := r.Postings[i]
		got := layoutRow{p.Title, p.ApplyURL, strings.Join(locationTexts(p), "|"), p.Experience, len(p.DescriptionPlain)}
		if got.title != w.title || got.url != w.url || got.places != w.places || got.years != w.years || got.minBytes < w.minBytes || p.SharedApply != (w.url == base) {
			t.Errorf("row %d: got %+v shared=%v, want %+v", i, got, p.SharedApply, w)
		}
	}
}

func TestSavedLayouts(t *testing.T) {
	t.Run("posting", func(t *testing.T) {
		detail := layout(t, "posting-job")
		pages := map[string]string{}
		var want []layoutRow
		for i, title := range []string{"Quartz Developer", "Jade Developer", "Frost Associate", "Palm Manager", "Aster Associate", "Ocean Manager", "Star Associate"} {
			url := fmt.Sprintf("%s/job-detail/%d", cardHost, 61+i)
			pages[url] = strings.ReplaceAll(detail, "Quartz Developer", title)
			want = append(want, layoutRow{title, url, "Pune", "2 Years to 6 Years", 1100})
		}
		checkLayout(t, parse(t, "page", layout(t, "posting-list"), pages), want)
	})
	t.Run("categories", func(t *testing.T) {
		pages := map[string]string{cardHost + "/jobs/senior-ash-engineer/": layout(t, "categories-job"), cardHost + "/?post_type=awsm_job_openings&p=8105": layout(t, "categories-expired")}
		var want []layoutRow
		for i, title := range []string{"Leaf Executive", "Cloud Developer", "Lake Developer", "Senior Ash Engineer", "Moss Manager", "Pine Architect", "Sky Engineer", "Lake Test Engineer", "Fog Designer", "Ruby Developer"} {
			w := layoutRow{title, base, "Noida", "", 25}
			if i == 1 {
				w.years = "2-3 Yrs"
			}
			if i == 3 {
				w = layoutRow{title, cardHost + "/jobs/senior-ash-engineer/", "Pune", "4-7", 800}
			}
			want = append(want, w)
		}
		checkLayout(t, parse(t, "page", layout(t, "categories-list"), pages), want)
	})
	t.Run("query", func(t *testing.T) {
		detail := layout(t, "query-job")
		pages := map[string]string{}
		var want []layoutRow
		for i := range 24 {
			title := fmt.Sprintf("Opal Developer %d", i+1)
			if i == 14 {
				title = "Jade JS"
			}
			url := fmt.Sprintf("%s/career-details?id=%d", cardHost, 3001+i)
			pages[url] = strings.ReplaceAll(detail, "Jade JS", title)
			want = append(want, layoutRow{title, url, "100% Remote", "3 to 5 Years", 1600})
		}
		checkLayout(t, parse(t, "page", layout(t, "query-list"), pages), want)
	})
	// These descriptions live inside the original list. Put the extracted
	// job subtree back at its actual position, including non-adjacent dialogs.
	for _, tc := range []struct {
		name    string
		titles  []string
		minimum []int
	}{
		{"panels", []string{"Sage Developer", "Sr. Sage Developer", "Pear Developer", "Plum Manager", "Lime Architect", "Fig Developer", "Elm Developer", "Tea Intern", "Pine Tester", "Yew Executives", "Fir Lead"}, []int{850, 850, 1400, 970, 1730, 1110, 1370, 720, 320, 1050, 540}},
		{"tiles", []string{"River Manager", "Leaf Executive", "Emerald Analyst", "Sky Associate", "Canal Executive", "Stone Manager", "Rain Executive", "Azure Officer", "Green Engineer", "Map Analyst", "Rail Engineer", "Mist Developer", "Wave Manager"}, []int{370, 200, 280, 210, 320, 310, 350, 320, 280, 160, 190, 210, 220}},
		{"accordion", []string{"Water Engineer", "Dune Trainee Engineer", "Salt Engineer", "Reef Engineer", "Senior Q&D Engineer", "Cave Designer", "Ice Stack Developer"}, []int{1640, 1150, 2150, 2400, 1600, 1350, 1180}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list := strings.Replace(layout(t, tc.name+"-list"), "<!-- embedded job -->", layout(t, tc.name+"-job"), 1)
			var want []layoutRow
			for i, title := range tc.titles {
				w := layoutRow{title, base, "", "", tc.minimum[i]}
				switch tc.name {
				case "panels":
					if i < 7 {
						w.places = "Pune, India"
						w.years = fmt.Sprintf("%d to %d Years", i+1, i+3)
					}
				case "tiles":
					w.places, w.years = "Chennai", "2 Years"
				case "accordion":
					if i < 2 {
						w.places = "India"
					}
				}
				want = append(want, w)
			}
			checkLayout(t, parse(t, "page", list, nil), want)
		})
	}
}

func TestOverlayCanonicalRedirect(t *testing.T) {
	const path = "/careers/Jade-AX-2030-01-5234"
	list, detail := layout(t, "overlay-list"), layout(t, "overlay-job")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /\n")
		case "/work?lang=en":
			fmt.Fprint(w, list)
		case path:
			http.Redirect(w, r, path+"/", http.StatusMovedPermanently)
		case path + "/":
			fmt.Fprint(w, detail)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer srv.Close()
	budget := new(DetailBudget)
	r, err := (Source{Budget: budget}).Fetch(platform.WithBaseURL(context.Background(), srv.URL), httpclient.New(httpclient.Options{HostRPS: 1000}), board("page"))
	if err != nil {
		t.Fatal(err)
	}
	checkLayout(t, r, []layoutRow{{"Garnet Lead", cardHost + path + "/", "Mumbai|Pune|Kochi", "8+ Years", 1750}})
	if budget.used.Load() != 2 {
		t.Error("expected two budgeted requests")
	}
}

func TestUnusableDetailLocation(t *testing.T) {
	for _, tc := range []struct{ label, want string }{
		{"Location of work:<br>Chennai", "Chennai"}, {"Job location: not disclosed", "Pune"}, {"Location of posting", "Pune"}, {"Location: Indigo Arc", "Pune"}, {"Location: of work", "Pune"},
	} {
		r := parse(t, "page", actionCard("Lake Developer", "/job/1", "Apply"), map[string]string{cardHost + "/job/1": "<h1>Lake Developer</h1><p>" + tc.label + "</p><p>Requirements: Design sturdy boats for sailing in winter.</p>"})
		checkLayout(t, r, []layoutRow{{"Lake Developer", cardHost + "/job/1", tc.want, "", 65}})
	}
}

func TestIndependentInlineVacancies(t *testing.T) {
	const a = "<h3>Lake Developer</h3><p>Location: Pune</p><p>Experience: 2 years</p><p>Posted on: 2025-02-01</p><p>Requirements: sailing</p><button>Apply</button>"
	for _, pair := range [][2]string{{"Pune", "Mumbai"}, {"2 years", "3 years"}, {"2025-02-01", "2025-02-02"}, {"sailing", "rowing"}} {
		r := parse(t, "page", a+strings.Replace(a, pair[0], pair[1], 1), nil)
		if len(r.Postings) != 2 || r.Truncated || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID {
			t.Errorf("lost distinct %q", pair)
		}
	}
}

func TestIntermittentServerStop(t *testing.T) {
	list := layout(t, "query-list")
	calls := 0
	r, err := (Source{}).read(board("page"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(list), nil
		}
		calls++
		return nil, &httpclient.StatusError{Status: 522}
	})
	if err != nil || calls != 3 || r.DetailStop == nil || r.Truncated {
		t.Errorf("err=%v calls=%d stop=%v partial=%v", err, calls, r.DetailStop, r.Truncated)
	}
	var want []layoutRow
	for i := range 24 {
		title := fmt.Sprintf("Opal Developer %d", i+1)
		if i == 14 {
			title = "Jade JS"
		}
		want = append(want, layoutRow{title, base, "100% Remote", "", 29})
	}
	checkLayout(t, r, want)
}

func TestCardFailuresAndRecovery(t *testing.T) {
	list := layout(t, "query-list")
	synctest.Test(t, func(t *testing.T) {
		b := new(DetailBudget)
		var waiting []string
		src := Source{Budget: b, Defer: func(id string) { waiting = append(waiting, id) }}
		start := time.Now()
		var calls int
		read := func(u string) ([]byte, error) {
			if u == base {
				return []byte(list), nil
			}
			calls++
			switch calls {
			case 1:
				return nil, &httpclient.CurlError{Code: 7}
			case 4:
				return nil, &net.OpError{Op: "read", Err: io.EOF}
			case 2, 6:
				return nil, fmt.Errorf("%w: %w", httpclient.ErrRetriesExhausted, &httpclient.StatusError{Status: 503})
			case 3:
				return []byte("<main>Unavailable</main>"), nil
			default:
				return nil, &httpclient.StatusError{Status: 522}
			}
		}
		r, err := src.read(board("page"), read)
		if err != nil || !errors.Is(r.DetailStop, ErrUnreliable) || calls != 6 || time.Since(start) != 20*time.Second || len(waiting) != 18 {
			t.Fatalf("read=%v stop=%v calls=%d elapsed=%s deferred=%d", err, r.DetailStop, calls, time.Since(start), len(waiting))
		}
		if _, err = (Source{Budget: b}).read(board("page"), read); err != nil || calls != 6 {
			t.Fatal("late pass", calls, err)
		}
		var requested []string
		r, err = (Source{Waiting: waiting}).read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(list), nil
			}
			requested = append(requested, u)
			return []byte("<main>Unavailable</main>"), nil
		})
		if err != nil || len(requested) != 24 || requested[0] != cardHost+"/career-details?id=3007" || requested[18] != cardHost+"/career-details?id=3001" || r.Postings[0].Title != "Opal Developer 1" {
			t.Fatal(err, requested)
		}
	})
}

func TestCanonicalDetailScope(t *testing.T) {
	const job = cardHost + "/roles/one?ref=3"
	for _, dest := range []string{"/roles/one/?ref=3", "https://www.jobs.lilac.example/roles/one?ref=3"} {
		if canonicalDetail(base, job, dest) == "" {
			t.Error(dest)
		}
	}
	for _, dest := range []string{"/", "/work?lang=en", "/roles/two?ref=3", "/roles/one?ref=4", "/roles/one", "//other.example/roles/one?ref=3", "http://jobs.lilac.example/roles/one/?ref=3", "//u@jobs.lilac.example/roles/one/?ref=3", job, "#apply"} {
		if got := canonicalDetail(base, job, dest); got != "" {
			t.Error(dest, got)
		}
	}
	if canonicalDetail(base, cardHost+"/work/?lang=en", base) != "" {
		t.Error("list redirect")
	}
}

func TestNegativeCardRedirects(t *testing.T) {
	for _, target := range []string{base, "/", "/jobs/b", "https://other.example/jobs/a/", "/jobs/a/"} {
		calls := 0
		r, err := (Source{}).read(board("page"), func(u string) ([]byte, error) {
			if u == base {
				return []byte(actionCard("Mist Engineer", "/jobs/a", "Apply")), nil
			}
			calls++
			return nil, &cardRedirect{location: target}
		})
		want := 1
		if target == "/jobs/a/" {
			want = 2
		}
		if err != nil || calls != want || len(r.Postings) != 1 || r.Postings[0].ApplyURL != base || r.DetailStop != nil {
			t.Fatal(target, err, calls, r)
		}
	}
}

func TestCardAndBodyBoundaries(t *testing.T) {
	const first = `<article><div><div><div>Ice Analyst</div><a href="/jobs/one">Apply now</a></div><div>Experience: 2 years</div><div>Location: Pune</div></div><div><div>Job Description</div><div><p><strong>Job Title: Ice Analyst</strong></p><p>Requirements: Maintain instruments and take readings daily.</p></div></div></article>`
	const second = `<div><h3>Cloud Engineer</h3><p>Location: Goa</p><button aria-controls="more">Description</button><button>Apply</button></div><div>Our benefits and what you will find here</div><div id="more"><h4>Cloud Engineer</h4><p>Requirements: Maintain distributed caches for weather maps.</p></div>`
	r := parse(t, "page", first+second, nil)
	checkLayout(t, r, []layoutRow{{"Ice Analyst", base, "Pune", "2 years", 100}, {"Cloud Engineer", base, "Goa", "", 65}})
	if strings.Contains(r.Postings[1].DescriptionPlain, "benefits") {
		t.Error("unrelated page content in panel")
	}
}

func TestCardSharedDestinationConflicts(t *testing.T) {
	const a = `<article><h3>Lake Developer</h3><p>Location: Pune</p><p>Experience: 2 years</p><p>Posted on: 2025-02-01</p><p>Maintain small boats.</p><a href="/same">Apply</a></article>`
	for _, pair := range [][2]string{{"Pune", "Mumbai"}, {"2 years", "3 years"}, {"2025-02-01", "2025-02-02"}, {"boats", "buoys"}} {
		r := parse(t, "page", a+strings.Replace(a, pair[0], pair[1], 1), nil)
		if len(r.Postings) != 2 || r.Truncated || !r.Postings[0].SharedApply || !r.Postings[1].SharedApply || r.Postings[0].SourceJobID == r.Postings[1].SourceJobID {
			t.Errorf("lost distinct %q", pair)
		}
	}
}

func TestRedirectBudgetBoundary(t *testing.T) {
	budget := new(DetailBudget)
	budget.used.Store(MaxDetails - 1)
	calls := 0
	r, err := (Source{Budget: budget}).read(board("page"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(actionCard("Snow Engineer", "/jobs/a", "Apply")), nil
		}
		calls++
		return nil, &cardRedirect{location: "/jobs/a/"}
	})
	if err != nil || calls != 1 || r.DetailStop != nil || len(r.Postings) != 1 || !r.Postings[0].SharedApply || r.Postings[0].ListSignature != "" {
		t.Fatal(calls, r, err)
	}
}

func TestMixedOverlayDestinations(t *testing.T) {
	const prefix = "/careers/Jade-AX-2030-01-"
	template := layout(t, "overlay-list")
	detail := layout(t, "overlay-job")
	var list strings.Builder
	pages := map[string]string{}
	var want []layoutRow
	for i := range 18 {
		title := fmt.Sprintf("Garnet Lead %d", i+1)
		path := fmt.Sprintf("%s%d", prefix, 6200+i)
		if i < 2 {
			path += "/"
		}
		list.WriteString(strings.NewReplacer("Garnet Lead", title, prefix+"5234", path).Replace(template))
		final := cardHost + strings.TrimSuffix(path, "/") + "/"
		pages[final] = strings.ReplaceAll(detail, "Garnet Lead", title)
		want = append(want, layoutRow{title, final, "Mumbai|Pune|Kochi", "8+ Years", 1750})
	}
	budget := new(DetailBudget)
	r, err := (Source{Budget: budget}).read(board("page"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(list.String()), nil
		}
		if body, ok := pages[u]; ok {
			return []byte(body), nil
		}
		if _, ok := pages[u+"/"]; !ok {
			t.Fatalf("unexpected URL %q", u)
		}
		return nil, &cardRedirect{location: u + "/"}
	})
	if err != nil || budget.used.Load() != 34 {
		t.Fatal(err, budget.used.Load())
	}
	checkLayout(t, r, want)
}

func TestUnmarkedCategoryColumn(t *testing.T) {
	list := `<article><div><h3><a href="/jobs/map">Map Developer</a></h3></div><div><span>Graph</span><div>Full Time</div><div>Pune</div><a href="/jobs/map">More Details</a></div></article>`
	r := parse(t, "page", list, map[string]string{cardHost + "/jobs/map": fullRole("Map Developer")})
	checkLayout(t, r, []layoutRow{{"Map Developer", cardHost + "/jobs/map", "Mumbai", "4-6 years", 95}})
}
