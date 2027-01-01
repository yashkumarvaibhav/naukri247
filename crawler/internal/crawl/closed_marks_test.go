package crawl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type marksPage struct {
	enterpriseFixture
	body string
}

func (m *marksPage) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	return careerpage.Read(platform.Board{Token: "https://jobs.lilac.example/work?lang=en", Site: "page"}, func(string) ([]byte, error) { return []byte(m.body), nil })
}

func TestOwnMarks(t *testing.T) {
	const next = "<h3>Frontend Developer</h3><p>Location: Delhi</p><p>Closing date: 30 December 2026</p><p>Responsibilities: Build user interfaces.</p><button>Apply</button>"
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	read := func(t *testing.T, mark string) store.ApplyInput {
		t.Helper()
		f := &marksPage{body: "<h3>Backend Developer</h3><p>Location: Pune</p><p>" + mark + "</p><p>Responsibilities: Build backend APIs in Go.</p><button>Apply</button>" + next}
		a := &fakeApply{}
		r := finish(t.Context(), Options{Applier: a}, seed.Board{Company: "Lilac", Platform: platform.CareerPage}, f, platform.Board{}, 1, 2, h, nil)
		if !r.ok || r.truncated {
			t.Fatal(r.line)
		}
		return a.last
	}
	open := read(t, "Full time")
	if len(open.Postings) != 2 {
		t.Fatal(len(open.Postings))
	}
	id := open.Postings[0].SourceJobID
	h.sources[id] = store.SourceInfo{Stored: true}
	for _, example := range []string{
		"Support coverage / Delhi Closed / Mumbai Open",
		"Locations / Pune – Open / Delhi Closed",
		"Store hours / Bangalore / Closed",
		"Current openings / Full time Closed / Part time Open",
		"Full time Closed / Part time Open",
		"Responsibilities / Delhi Closed",
		"Joining formalities / Last date: 20 November 2026",
		"Walk-in registration / Closing date: 20 November 2026",
		"Training batch / Last date to apply: 20 November 2026",
		"Annual hackathon / Application deadline: 20 November 2026",
		"Scholarship programme / Apply by: 20 November 2026",
		"Employee referral programme / Closing date: 20 November 2026",
		"Project timeline / Closing date: 20 November 2026",
		"Tender submission / Last date: 20 November 2026",
		"Offer acceptance / Last date: 20 November 2026",
		"Closing date: 20 November 2026 (event registration)",
	} {
		t.Run(example, func(t *testing.T) {
			a := read(t, strings.ReplaceAll(example, " / ", "</p><p>"))
			if len(a.Postings) != 2 || a.Postings[0].SourceJobID != id || a.Postings[0].ApplyBy != nil || a.Postings[1].ApplyBy == nil || len(a.ScopeUpdates) != 0 {
				t.Errorf("unrelated mark affected jobs, kept %d, updates %d", len(a.Postings), len(a.ScopeUpdates))
			}
		})
	}
	for _, mark := range []string{"Ahmedabad · Full time Closed", "Applications closed", "Position closed", "This job is closed", "No longer accepting applications", "This position has been filled", "NO OTHER RESOURCE SHOULD BE ASSIGNED ON THIS PRF"} {
		a := read(t, mark)
		if len(a.Postings) != 1 || len(a.ScopeUpdates) != 1 || a.ScopeUpdates[0].SourceJobID != id || len(a.ScopeUpdates[0].Domains) != 0 {
			t.Errorf("%s: kept %d, updates %v", mark, len(a.Postings), a.ScopeUpdates)
		}
	}
	for mark, want := range map[string]string{
		"This position is reserved for Priya Sharma.":                                         "",
		"This job is reserved for Ex Servicemen.":                                             "",
		"This role is reserved for Differently Abled.":                                        "",
		"This job is reserved for Chris James.":                                               "",
		"The referral window closes on 20 Nov 2026":                                           "",
		"Hackathon closes on 20 Nov 2026":                                                     "",
		"Certification valid through 20 Nov 2026":                                             "",
		"Last date of application: 20 Nov 2026":                                               "2026-11-20",
		"Interview closing date: 20 Nov 2026":                                                 "",
		"Course application deadline: 20 Nov 2026":                                            "",
		"Closing date for this job: 20 Nov 2026":                                              "",
		"Applications open</p><p>Other jobs</p><p>Position Closed View job openings":          "",
		"Applications open</p><p>Other jobs</p><p>Position closed</p><p>Apply by 20 Nov 2026": "",
		"Applications are closed":                                                             "",
		"Vacancy closed":                                                                      "",

		"This position is reserved for Scheduled Castes.":                        "",
		"This role is reserved for Single Mothers.":                              "",
		"This role is reserved for Returning Women.":                             "",
		"Notice period closes on 18/11/2026":                                     "",
		"Passport valid through 18 Nov 2026":                                     "",
		"Expected joining date: 20 Nov 2026 • Application deadline: 18 Nov 2026": "2026-11-18",
		"Full time": "", "Closed-loop control": "", "Deals closed": "", "Closing tickets": "", "Closed on Sundays": "", "Applications closed on Sundays": "", "Internal and external applicants welcome": "", "Resources assigned to this project": "", "This position is reserved for graduates.": "",
		"Batch closing date: 16/11/2026": "", "Event closing date: 16/11/2026": "", "Joining date: 16/11/2026": "",
		"Application deadline: Nov 16, 2026": "2026-11-16", "Last date : Dec. 30, 2026": "2026-12-30", "closing date: 19 Nov 2026": "2026-11-19", "closing date: 16/11/2026": "2026-11-16", "closing date: 30 November 2026": "2026-11-30",
	} {
		a := read(t, mark)
		if len(a.Postings) != 2 || a.Postings[0].SourceJobID != id {
			t.Errorf("%s: identity lost", mark)
			continue
		}
		got := ""
		if d := a.Postings[0].ApplyBy; d != nil {
			got = d.Format(time.DateOnly)
		}
		if got != want || a.Postings[1].ApplyBy == nil {
			t.Errorf("%s: got %s want %s, next %v", mark, got, want, a.Postings[1].ApplyBy)
		}
	}
}

type teaserBoard struct{ enterpriseFixture }

func (*teaserBoard) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	return platform.Result{Postings: []platform.Posting{{SourceJobID: "42", Title: "Software Engineer", Locations: []platform.Location{{Country: "IN"}}, DescriptionPlain: "Build Go APIs...", NeedsDetail: true, ListSignature: "teaser42"}}}, nil
}
func (f *teaserBoard) Detail(context.Context, *httpclient.Client, platform.Board, *platform.Posting) error {
	f.calls = append(f.calls, "42")
	return platform.ErrInvalidPortal
}
func TestDeferredTeaser(t *testing.T) {
	for _, used := range []int{0, 300} {
		f := &teaserBoard{}
		a := &fakeApply{}
		b := seed.Board{Domain: "lilac.test", Platform: platform.ZohoRecruit}
		r := finish(t.Context(), Options{Applier: a, budget: &detailBudget{used: map[string]int{b.Domain: used}}}, b, f, platform.Board{}, 1, 2, sourceHistory{}, nil)
		if !r.truncated || (len(f.calls) == 0) != (used == 300) || len(a.last.ConfirmedPartialIDs) != 0 || len(a.last.Postings) != 1 || a.last.Postings[0].Plain != "Build Go APIs..." || a.last.Postings[0].ListSignature != "" {
			t.Errorf("%s calls=%v rows=%v", r.line, f.calls, a.last.Postings)
		}
	}
}
