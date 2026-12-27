package careerpage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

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
