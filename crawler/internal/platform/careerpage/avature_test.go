package careerpage

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

const avDeloitte = "https://usijobs.deloitte.com/en_US/careersUSI/SearchJobs/india/"
const avSiemens = "https://jobs.siemens.com/en_US/externaljobs/SearchJobs/India"

func avFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/avature/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAvatureSaved(t *testing.T) {
	for _, tc := range []struct {
		name, token, id, place, day, text string
		total                             int
	}{
		{"koch", "https://koch.avature.net/en_US/careers/SearchJobs/?953=%5B329289%5D&953_format=6152&listFilterMode=1&jobRecordsPerPage=6&", "199029", "Bangalore", "", "Molex", 84},
		{"metlife", "https://www.metlifecareers.com/en_US/ml/SearchJobs/?12310=%5B116642%5D&12310_format=9873&7518=81476&7518_format=5110&listFilterMode=1&jobRecordsPerPage=6&", "21607", "Pune", "", "Team", 23},
		{"bravura", "https://bravura.avature.net/en_US/careers/SearchJobs", "3266", "Gurgaon", "", "Bravura", 1},
		{"mt", "https://careers.mt.com/en_US/careers/SearchJobs/?6608=%5B287%5D&6608_format=2584&listFilterMode=1", "24150", "Bangalore", "2026-12-14", "Integration", 61},
		{"deloitte", avDeloitte, "379006", "Mumbai", "2026-12-18", "Role summary", 318},
		{"lenovo", "https://jobs.lenovo.com/en_US/careers/SearchJobs/India", "84967", "BANGALORE", "", "Required skills", 36},
		{"siemens", avSiemens, "529340", "Gurugram", "2026-12-07", "Ready to shape", 638},
		{"tesco", "https://careers.tesco.com/en_GB/careers/SearchJobs/India", "221636", "Bengaluru", "2026-12-22", "Demonstrate", 26},
		{"ea", "https://jobs.ea.com/en_US/careers/SearchJobs/India", "216922", "Hyderabad", "", "Electronic Arts creates", 2},
		{"bmc", "https://jobs.bmc.com/Careers/SearchJobs/India", "47030", "Bangalore", "2026-05-26", "BMC empowers", 23},
		{"bain", "https://careers.bain.com/jobs/SearchJobs/India", "111000", "New Delhi", "2026-10-08", "Great Place", 104},
		{"xerox", "https://xerox.avature.net/en_US/careers/SearchJobs/India", "53088", "Indianapolis", "", "About Xerox", 10},
		{"bloomberg", "https://bloomberg.avature.net/careers/SearchJobs/India", "21203", "Pune", "", "Bloomberg runs", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			portal, ok := platform.ReviewedAvature(tc.token)
			if !ok {
				t.Fatal(tc.token)
			}
			rows, total, _, _, err := avPage(avFile(t, tc.name+"-list"), portal, 0)
			if err != nil || total != tc.total {
				t.Fatal(total, err)
			}
			for _, p := range rows {
				if p.SourceJobID != tc.id {
					continue
				}
				body := string(avFile(t, tc.name)) + `<aside>Similar jobs</aside><article class="article--actions"><div class="article__content">Share this job</div></article><footer>Cookies</footer>`
				if !avDetail(&p, []byte(body)) || !strings.HasSuffix(p.ApplyURL, "/"+tc.id) || !strings.Contains(fmt.Sprint(p.Locations), tc.place) {
					t.Fatalf("detail %s %q %+v", p.SourceJobID, p.Title, p.Locations)
				}
				day := ""
				if p.PostedAt != nil {
					day = p.PostedAt.Format("2006-01-02")
				}
				if day != tc.day || !strings.Contains(p.DescriptionPlain, tc.text) || strings.Contains(p.DescriptionPlain, "Similar jobs") || strings.Contains(p.DescriptionPlain, "Share this job") || strings.Contains(p.DescriptionPlain, "Cookies") {
					t.Fatal(day, p.DescriptionPlain)
				}
				return
			}
			t.Fatal("missing job", tc.id)
		})
	}
}

func avList(token string, start, n, total int, place string) string {
	portal, _ := platform.ReviewedAvature(token)
	var s strings.Builder
	fmt.Fprintf(&s, `<div class="list-controls__legend">%d-%d of %d results</div>`, start, start+n-1, total)
	for i := start; i < start+n; i++ {
		fmt.Fprintf(&s, `<article class="article--result"><h3 class="article__header__text__title"><a href="%s/JobDetail/%d">Software Engineer</a></h3><div class="article__header__text__subtitle"><span class="list-item-location">%s</span></div></article>`, portal.Root, i, place)
	}
	return s.String()
}

func TestAvaturePaging(t *testing.T) {
	for _, tc := range []struct {
		token, query string
		width        int
	}{{avDeloitte, "jobRecordsPerPage=10&jobOffset=10", 10}, {avSiemens, "folderRecordsPerPage=6&folderOffset=6", 6}} {
		b := platform.Board{Token: tc.token, Site: platform.Avature}
		next := strings.TrimSuffix(tc.token, "/") + "/?" + tc.query
		w := tc.width
		first := avList(tc.token, 1, w, w+1, "Indianapolis, Indiana, United States")
		last := avList(tc.token, w+1, 1, w+1, "Indiana, USA")
		for name, second := range map[string]string{"complete": last, "repeat": first, "duplicate": strings.Replace(last, fmt.Sprintf("/JobDetail/%d", w+1), "/JobDetail/1", 1), "changed": avList(tc.token, w+1, 2, w+2, "Indiana, USA"), "short": "", "unsafe": strings.Replace(last, `">Software`, `?qtvc=1">Software`, 1)} {
			t.Run(name, func(t *testing.T) {
				calls := 0
				result, err := Read(b, func(raw string) ([]byte, error) {
					calls++
					switch raw {
					case b.Token:
						return []byte(first), nil
					case next:
						return []byte(second), nil
					}
					t.Fatalf("unexpected detail %s", raw)
					return nil, nil
				})
				want := w
				if name == "complete" {
					want++
				} else if name == "changed" {
					want += 2
				}
				if calls != 2 || err != nil || (result.Truncated != (name != "complete") || len(result.Postings) != want) {
					t.Fatal(calls, err, result.Truncated, len(result.Postings))
				}
			})
		}
		b.PageCap = 1
		result, err := Read(b, func(raw string) ([]byte, error) {
			if raw != b.Token {
				t.Fatal(raw)
			}
			return []byte(first), nil
		})
		if err != nil || !result.Truncated {
			t.Fatal(result.Truncated, err)
		}
	}
}

func TestAvaturePlaceAndTitle(t *testing.T) {
	b := platform.Board{Token: "https://careers.tesco.com/en_GB/careers/SearchJobs/India", Site: platform.Avature}
	list := strings.NewReplacer("Software Engineer", "Software Development Engineer II", "/JobDetail/1", "/JobDetail/Software-Development-Engineer-II/221636").Replace(avList(b.Token, 1, 1, 1, "India"))
	for _, missing := range []bool{false, true} {
		body := string(avFile(t, "tesco"))
		if missing {
			body = strings.Replace(body, "addressLocality", "unknown", 1)
		}
		result, err := Read(b, func(raw string) ([]byte, error) {
			if raw == b.Token {
				return []byte(list), nil
			}
			return []byte(body), nil
		})
		if err != nil || result.Truncated != missing || (len(result.Postings) == 1) == missing {
			t.Fatal(err, result)
		}
	}
	_, err := Read(b, func(raw string) ([]byte, error) {
		if raw != b.Token {
			t.Fatal("opened rejected title", raw)
		}
		return []byte(strings.Replace(list, "Software Development Engineer II", "Nurse Practitioner", 1)), nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAvatureStops(t *testing.T) {
	b := platform.Board{Token: avSiemens, Site: platform.Avature}
	for name, status := range map[string]int{"empty": 202, "forbidden": 403, "limited": 429, "challenge": 200, "robots": 200, "robots-202": 202} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
					switch name {
					case "robots-202":
						w.WriteHeader(status)
					case "robots":
						fmt.Fprintln(w, "User-agent: *\nDisallow: /en_US/externaljobs/JobDetail/")
					default:
						fmt.Fprintln(w, "User-agent: *\nAllow: /")
					}
				case "/en_US/externaljobs/SearchJobs/India":
					if name == "robots-202" {
						t.Error("requested list after empty robots response")
					}
					fmt.Fprint(w, avList(b.Token, 1, 2, 2, "Pune, India"))
				case "/en_US/externaljobs/JobDetail/1":
					if name == "robots" {
						t.Error("requested forbidden job")
					}
					w.Header().Set("Content-Type", "text/html")
					w.WriteHeader(status)
					if status == 200 {
						fmt.Fprint(w, "<html><title>Just a moment</title>Verify you are human</html>")
					}
				default:
					t.Error(r.URL)
				}
			}))
			defer server.Close()
			client := httpclient.New(httpclient.Options{HostRPS: 1000, UserAgent: "naukri247-bot"})
			if _, err := (Source{}).Fetch(platform.WithBaseURL(context.Background(), server.URL), client, b); err == nil {
				t.Fatal("accepted failed request")
			}
		})
	}
}

func TestAvatureBudget(t *testing.T) {
	b := platform.Board{Token: avSiemens, Site: platform.Avature}
	budget := new(DetailBudget)
	budget.used.Store(MaxDetails - 1)
	var deferred []string
	src := Source{Budget: budget, Waiting: []string{"3"}, Defer: func(id string) { deferred = append(deferred, id) }, Known: func(p *platform.Posting) bool { return p.SourceJobID == "1" && p.ListSignature != "" }}
	requests := 0
	result, err := src.read(b, func(raw string) ([]byte, error) {
		if raw == b.Token {
			return []byte(avList(b.Token, 1, 3, 3, "Multiple Locations")), nil
		}
		requests++
		if !strings.HasSuffix(raw, "/JobDetail/3") {
			t.Fatal(raw)
		}
		return []byte(strings.NewReplacer("529340", "3", "Global Business Partner-SMO (India &amp; ASP)", "Software Engineer").Replace(string(avFile(t, "siemens")))), nil
	})
	if err != nil || requests != 1 || !result.Truncated || len(result.Postings) != 2 || result.Postings[0].DescriptionPlain == "" || !result.Postings[1].NeedsDetail || len(deferred) != 1 || deferred[0] != "2" {
		t.Fatal(result, requests, deferred, err)
	}
}

func TestAvatureRemovedDetail(t *testing.T) {
	for _, code := range []int{404, 410} {
		b := platform.Board{Token: avSiemens, Site: platform.Avature}
		r, err := Read(b, func(raw string) ([]byte, error) {
			if raw == b.Token {
				return []byte(avList(b.Token, 1, 2, 2, "Pune, India")), nil
			}
			if strings.HasSuffix(raw, "/1") {
				return nil, &httpclient.StatusError{Status: code}
			}
			return []byte(strings.NewReplacer("529340", "2", "Global Business Partner-SMO (India &amp; ASP)", "Software Engineer").Replace(string(avFile(t, "siemens")))), nil
		})
		if err != nil || r.Truncated || len(r.Postings) != 1 || r.Postings[0].SourceJobID != "2" {
			t.Fatal(code, err, r)
		}
	}
}
func TestAvatureZero(t *testing.T) {
	r, err := Read(platform.Board{Token: avSiemens, Site: platform.Avature}, func(string) ([]byte, error) { return []byte(`<div class="list-controls__legend">0 results</div>`), nil })
	if err != nil || r.Truncated || len(r.Postings) != 0 {
		t.Fatal(err, r)
	}
}

func TestReviewedWidget(t *testing.T) {
	portal, ok := platform.ReviewedAvature("https://avature.sandisk.com/Careers/SearchJobs")
	if !ok {
		t.Fatal("missing reviewed search")
	}
	if _, _, _, _, err := avPage([]byte(`<list data-widgetid="searchJobsList"></list>`), portal, 0); err == nil {
		t.Fatal("empty shell counted as complete")
	}
	p := platform.Posting{SourceJobID: "3134", Title: "Software Engineer"}
	if !avDetail(&p, avFile(t, "sandisk")) || !strings.Contains(fmt.Sprint(p.Locations), "Bangalore") {
		t.Fatal(p.Locations)
	}
}

func TestFilteredOffsetsAndStops(t *testing.T) {
	const token = "https://careers.mt.com/en_US/careers/SearchJobs/?6608=%5B287%5D&6608_format=2584&listFilterMode=1"
	for _, code := range []int{202, 403, 429} {
		calls := 0
		_, err := Read(platform.Board{Token: token, Site: platform.Avature}, func(raw string) ([]byte, error) {
			calls++
			switch calls {
			case 1:
				return []byte(avList(token, 1, 10, 11, "India")), nil
			case 2:
				if raw != token+"&jobOffset=10" {
					t.Fatal(raw)
				}
				return []byte(avList(token, 11, 1, 11, "India")), nil
			default:
				return nil, &httpclient.StatusError{Status: code}
			}
		})
		if err == nil || calls != 3 {
			t.Fatal(code, calls, err)
		}
	}
}

func TestAvatureMoving(t *testing.T) {
	const place = "Indiana, USA"
	for _, tc := range []struct {
		name        string
		total, last int
		moved       bool
	}{
		{"higher", 15, 3, false}, {"lower", 13, 1, false}, {"moved", 14, 2, true},
		{"short last", 14, 1, false}, {"long last", 14, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			middle := avList(avSiemens, 7, 6, tc.total, place)
			if tc.moved {
				middle = strings.Replace(middle, "/JobDetail/7", "/JobDetail/6", 1)
			}
			pages := []string{avList(avSiemens, 1, 6, 14, place), middle, avList(avSiemens, 13, tc.last, tc.total, place)}
			calls := 0
			result, err := Read(platform.Board{Token: avSiemens, Site: platform.Avature}, func(raw string) ([]byte, error) {
				want := avSiemens
				if calls > 0 {
					want += fmt.Sprintf("/?folderRecordsPerPage=6&folderOffset=%d", 6*calls)
				}
				if calls >= len(pages) || raw != want {
					t.Fatalf("unexpected request %s", raw)
				}
				calls++
				return []byte(pages[calls-1]), nil
			})
			if err != nil || !result.Truncated || calls != 3 {
				t.Fatalf("got calls=%d truncated=%t error=%v", calls, result.Truncated, err)
			}
			ids := map[string]bool{}
			for _, p := range result.Postings {
				if ids[p.SourceJobID] {
					t.Fatal("duplicate", p.SourceJobID)
				}
				ids[p.SourceJobID] = true
			}
			for i := 1; i <= 12+tc.last; i++ {
				if ids[fmt.Sprint(i)] == (tc.moved && i == 7) {
					t.Fatal("unexpected membership", i)
				}
			}
		})
	}
}

func TestAvatureUnreadableCard(t *testing.T) {
	const place = "Indiana, USA"
	first := avList(avSiemens, 1, 6, 13, place)
	second := avList(avSiemens, 7, 6, 13, place)
	portal, _ := platform.ReviewedAvature(avSiemens)
	for _, tc := range []struct {
		name, one, two    string
		page, calls, jobs int
	}{
		{"middle", first, strings.Replace(second, portal.Root+"/JobDetail/9", "https://foreign.invalid/JobDetail/9", 1), 2, 3, 12},
		{"all", first, strings.ReplaceAll(second, "href=", "data-missing="), 2, 2, 6},
		{"first", strings.Replace(first, "</a>", `</a><a href="`+portal.Root+`/JobDetail/99">Other</a>`, 1), second, 1, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.page == 2 {
				rows, _, _, skipped, err := avPage([]byte(tc.two), portal, 6)
				if err != nil || len(rows)+skipped != 6 {
					t.Fatalf("expected six slots, got rows=%d skipped=%d error=%v", len(rows), skipped, err)
				}
			}
			var logs strings.Builder
			defer log.SetOutput(log.Writer())
			log.SetOutput(&logs)
			pages := []string{tc.one, tc.two, avList(avSiemens, 13, 1, 13, place)}
			calls := 0
			result, err := Read(platform.Board{Token: avSiemens, Site: platform.Avature}, func(raw string) ([]byte, error) {
				want := avSiemens
				if calls > 0 {
					want += fmt.Sprintf("/?folderRecordsPerPage=6&folderOffset=%d", 6*calls)
				}
				if calls >= tc.calls || raw != want {
					t.Fatalf("unexpected request %s", raw)
				}
				calls++
				return []byte(pages[calls-1]), nil
			})
			if calls != tc.calls || len(result.Postings) != tc.jobs || tc.page == 1 && err != platform.ErrInvalidPortal || tc.page == 2 && (err != nil || !result.Truncated) {
				t.Errorf("got calls=%d jobs=%d truncated=%t error=%v", calls, len(result.Postings), result.Truncated, err)
			}
			for _, p := range result.Postings {
				if p.SourceJobID == "9" {
					t.Error("kept unreadable card")
				}
			}
			want := fmt.Sprintf("avature board=%s page=%d reason=unreadable_card\n", portal.Root, tc.page)
			if strings.Count(logs.String(), "\n") != 1 || !strings.HasSuffix(logs.String(), want) {
				t.Errorf("got log %q, want one entry ending in %q", logs.String(), want)
			}
		})
	}
}
