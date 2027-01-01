package careerpage

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/postingtest"
)

// Exact sizes after folding layout whitespace catch both clipped descriptions
// and accidentally appended neighbours. Markers distinguish equal-sized rows.
type expectedEntry struct {
	title string
	size  int
}

// Keep the structured failure summary limited to invented fixture metadata.
func reportRoster(t *testing.T, result *platform.Result) {
	t.Helper()
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		var rows []string
		for _, p := range result.Postings {
			rows = append(rows, fmt.Sprintf("%s (%d, %s, %s, shared=%v)", p.Title, len(strings.Join(strings.Fields(p.DescriptionPlain), " ")), strings.Join(locationTexts(p), "|"), p.Experience, p.SharedApply))
		}
		fmt.Printf("::error title=%s::%s\n", t.Name(), strings.Join(rows, " / "))
	})
}

func TestCompleteCardLists(t *testing.T) {
	for _, tc := range []struct {
		name, marker string
		rows         []expectedEntry
	}{
		{"entries", "finish%02d", []expectedEntry{
			{"Harbor & Wind Systems Engineer (L3)", 3631}, {"Field Research Intern", 1267}, {"Forest Intern", 1696},
			{"Marine Science Writer", 2226}, {"Glacier Engineer", 1575}, {"L1 Hill Station Engineer", 1266},
			{"Field Engineer", 1333}, {"Fog Engineer", 1264}, {"Weather Data Representative", 1266},
			{"Senior Ocean & Wind Engineer", 1549}, {"Senior Tide Engineer", 2963}, {"Tide Intern", 1924},
		}},
		{"tabs", "Posted On: %02d/02/2025", []expectedEntry{
			{"Senior Cedar Consultant", 73}, {"Brook Developer", 73}, {"Delta Developer", 72}, {"Meadow Testing", 73},
			{"Brook Developer", 72}, {"Jasper", 73}, {"Senior Brook Developer", 74}, {"Coastal Sales Manager", 72},
			{"Hazel Developer", 73}, {"Forest Partner", 73}, {"Senior/Lead Jasper Developer", 72}, {"Lake Architect", 73},
			{"Birch Developer", 73}, {"Snow Support Specialist", 72}, {"River Support Specialist", 72},
			{"Lake Architect", 74}, {"Senior Jasper Developer", 75}, {"Coastal Sales Manager", 90}, {"Glade Developer", 73},
			{"Climate Systems Engineer", 74}, {"Senior Hazel Developer / Cloud Architect", 75},
			{"Full Stack Developer – Snow Sensors", 74}, {"Senior Jasper Developer", 73},
		}},
		{"slides", "study%02d", []expectedEntry{
			{"Bay Manager", 504}, {"Internship Opportunity - Coastal Teams", 267}, {"Water Analyst", 341},
			{"Rock Officer", 280}, {"Soil Executive", 372}, {"Grove Manager", 400}, {"Field Executive", 403},
			{"Wind Specialist", 386}, {"Reef Technicians", 353}, {"Forest Analyst", 223}, {"Cloud Support Analyst", 215},
			{"Pearl Developer", 238}, {"Island Manager", 287}, {"Dune Manager", 194}, {"Bay Executive", 213},
			{"Coastal Trainee", 345}, {"Sales Executive", 301}, {"Field Lead", 454}, {"Map Analyst", 318},
		}},
		// The supplied index has no HTML for this case. Reproduce the written examples.
		{"repeats", "", []expectedEntry{
			{"Full Stack", len("Pune Requirements: maintain garden sensors. Test weekly and report changes. Apply")},
			{"Meadow Trainee", len("Chennai Responsibilities: record wildflowers after the rains. Apply")},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Read(board("page"), func(u string) ([]byte, error) {
				if u == base {
					return []byte(layout(t, tc.name+"-list")), nil
				}
				if tc.name != "slides" || !strings.HasPrefix(u, cardHost+"/career-list/job-details/") {
					fmt.Printf("::error title=%s::unexpected read %s\n", t.Name(), u)
					t.Fatalf("unexpected page %s", u)
				}
				return []byte("<main>Unavailable</main>"), nil
			})
			reportRoster(t, &r)
			if err != nil || len(r.Postings) != len(tc.rows) {
				t.Fatalf("got %d rows, want %d, err %v", len(r.Postings), len(tc.rows), err)
			}
			if tc.name == "tabs" {
				// 02/02 is invariant. Only 13 through 23 force day-first order.
				days := make([]string, 23)
				days[1] = "2025-02-02"
				for day := 13; day <= 23; day++ {
					days[day-1] = fmt.Sprintf("2025-02-%02d", day)
				}
				postingtest.Days(t, r.Postings, "label", days...)
			}
			for i, w := range tc.rows {
				p := r.Postings[i]
				text := strings.Join(strings.Fields(p.DescriptionPlain), " ")
				index := i
				if tc.name == "tabs" {
					index++
				}
				if p.Title != w.title || len(text) != w.size || !p.SharedApply || p.ApplyURL != base || tc.marker != "" && !strings.Contains(text, fmt.Sprintf(tc.marker, index)) {
					t.Errorf("row %d got %q (%d) at %q, want %+v", i, p.Title, len(text), p.ApplyURL, w)
				}
				if tc.name == "entries" {
					place := "Pune"
					if i == 6 {
						place = "Chennai"
					}
					if strings.Join(locationTexts(p), "|") != place || !strings.Contains(text, fmt.Sprintf("field%02d", i)) {
						t.Errorf("row %d lost its own header or content", i)
					}
				}
			}
		})
	}
}

func TestFeaturedAndTable(t *testing.T) {
	titles := []string{
		"Forest Consultant – Seed Desk, Soil Study (SS), Water Quality", "Senior Systems Consultant – Marine Mapping", "Harbor Wind and Tide Lead",
		"Senior Glacier Engineer", "Planning Analyst", "Sr. Lake Engineer", "Stream Engineer", "Pine Lead", "Wetland Manager", "Oak Developer",
		"Coral Developer – Reef + Sea", "Cedar Specialist", "Marine Consultant", "Ice Analyst", "Field Consultant", "Delta Analyst",
		"Senior Rain Consultant", "Fire Consultant", "Wave Developer / Admin", "Stone Analyst", "Snow Analyst", "River Sales Manager",
		"Fog Architect", "River Sales Manager", "Senior Pond Consultant", "Tide Architect",
	}
	pages := map[string]string{}
	var want []layoutRow
	for i, title := range titles {
		url := fmt.Sprintf("%s/careers/Map-AZ-2030-01-%d", cardHost, 8100+i)
		if i < 3 {
			url += "/"
		}
		pages[url] = strings.ReplaceAll(layout(t, "overlay-job"), "Garnet Lead", title)
		// The template has no visible place or years outside its sidebar.
		// Keep this card's own metadata when the description is proved.
		places := "Pune"
		switch i {
		case 0:
			places = "Pune|Mumbai|Chennai"
		case 1:
			places = "Chennai|Mumbai|Noida|Kochi|Pune"
		case 2:
			places = "Mumbai|Noida|Kochi|Pune"
		case 23:
			places = "Chennai"
		}
		want = append(want, layoutRow{title, url, places, fmt.Sprintf("%d+ Years", 3+i%6), 1750})
	}
	r, err := Read(board("page"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(layout(t, "featured-list")), nil
		}
		page, ok := pages[u]
		if !ok {
			fmt.Printf("::error title=%s::unexpected or repeated read %s\n", t.Name(), u)
			t.Fatalf("unexpected or repeated read %q", u)
		}
		delete(pages, u)
		return []byte(page), nil
	})
	reportRoster(t, &r)
	if err != nil || len(pages) != 0 {
		t.Fatalf("err=%v, missing %d detail reads", err, len(pages))
	}
	checkLayout(t, r, want)
}

func TestDistinctPanelTitles(t *testing.T) {
	const list = `<article><h3>Ice Analyst</h3><p>Pune</p><button aria-controls="more">Description</button><button>Apply</button></article>
 <div id="more" role="dialog"><h3>Rain Analyst</h3><p>Requirements: measure rainfall daily.</p><button>Apply</button></div>`
	r := parse(t, "page", list, nil)
	reportRoster(t, &r)
	if len(r.Postings) != 2 || r.Postings[0].Title != "Ice Analyst" || strings.Contains(r.Postings[0].DescriptionPlain, "rainfall") || r.Postings[1].Title != "Rain Analyst" {
		t.Fatal("unrelated headings joined")
	}
}

func TestEquivalentCardLinks(t *testing.T) {
	const list = `<article><h3>Crane Developer</h3><p>Pune</p><a href="http://www.jobs.lilac.example/job/12/">Apply</a></article>
 <li><a href="/job/12"></a><h3>Crane Developer</h3><p>Pune</p></li>`
	r := parse(t, "page", list, map[string]string{cardHost + "/job/12": fullRole("Crane Developer")})
	reportRoster(t, &r)
	checkLayout(t, r, []layoutRow{{"Crane Developer", cardHost + "/job/12", "Mumbai", "4-6 years", 95}})
}

func TestLocalCardEvidence(t *testing.T) {
	const list = `<article><h3>Cloud Engineer</h3><p>Location: Pune</p><button>Apply</button></article>
 <article><h3>Opaline</h3><p>3 years</p><p>Kochi</p><button>Apply</button></article>
 <div class="accordion-item"><div class="accordion-header"><h4>Delhi</h4><h3>Rail Engineer</h3>
 <a>View More</a></div><div class="accordion-content"><p>Requirements: Inspect the bridges.</p></div></div>
 <div class="accordion-item"><div class="accordion-header"><h4>Goa</h4><h3>Boat Engineer</h3>
 <a href="mailto:">Apply</a></div><div class="accordion-content"><p>Responsibilities: Inspect the boats.</p></div></div>`
	r := parse(t, "page", list, nil)
	reportRoster(t, &r)
	checkLayout(t, r, []layoutRow{
		{"Cloud Engineer", base, "Pune", "", 18},
		{"Opaline", base, "Kochi", "3 years", 18},
		{"Rail Engineer", base, "Delhi", "", 46},
		{"Boat Engineer", base, "Goa", "", 42},
	})
	for i, text := range []string{"Opaline", "bridges", "boats"} {
		if strings.Contains(r.Postings[i].DescriptionPlain, text) {
			t.Errorf("row %d includes %q", i, text)
		}
	}
}
