package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/version"
)

type marksCache struct {
	*fakeApply
	rules, etag string
}

func (m *marksCache) BoardETag(context.Context, int64) (string, string, error) {
	return m.etag, m.rules, nil
}

func TestMarksCache(t *testing.T) {
	for _, site := range []string{"links", "page", "json", "zoho", "enterprise"} {
		for _, initial := range []string{"reserved", "existing", "closed", "deadline"} {
			t.Run(site+"/"+initial, func(t *testing.T) {
				t.Parallel()
				b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: site, Token: "https://lilac.example/work"}
				listPath, detailPath := "/work", "/jobs/1"
				list := `<article><h3>Software Engineer</h3><p>Location: Pune</p><p>Full time</p><a href="/jobs/1">View details</a></article>`
				switch site {
				case "json":
					b.Token, b.Tenant = "https://lilac.example/api/jobs", "https://lilac.example/work"
					listPath, detailPath = "/api/jobs", "/api/jobs/12"
					list = `[{"id":"12","title":"Software Engineer","location":"Pune","department":"Engineering"}]`
				case "enterprise":
					b.Platform, b.Site, b.Token = platform.SuccessFactors, "", "jobs.fable.test"
					listPath, detailPath = "/search/", "/job/Software-Engineer/7/"
					list = `Results 1 - 1 of 1<table id="searchresults"><tr><td><a href="/job/Software-Engineer/7/">Software Engineer</a><span class="jobLocation">Pune, IN, 411001</span></td></tr></table>`
				case "zoho":
					b.Platform, b.Site, b.Token = platform.ZohoRecruit, "", "acme.zohorecruit.in"
					listPath, detailPath = "/jobs/Careers", "/jobs/Careers/42/Software-Engineer"
					list = `<input type="hidden" id="pageJson" value='{"detail":{"section":{"data":[{"blocktype":"jobs"}]}}}'><input type="hidden" id="jobs" value='[{"id":"42","Posting_Title":"Software Engineer","Country":"India","Job_Description":"Build APIs..."}]'>`
				}
				var reads atomic.Int32
				var detail atomic.Value
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					switch r.URL.Path {
					case "/robots.txt":
						return
					case listPath:
						if r.Header.Get("If-None-Match") != "" {
							w.WriteHeader(304)
							return
						}
						w.Header().Set("ETag", `"unchanged"`)
						if detail.Load() == "inline" {
							if site == "page" {
								fmt.Fprint(w, `<article><h3>Software Engineer</h3><p>Location: Pune</p><p>Responsibilities: Build backend APIs in Go.</p><button>Apply</button></article>`)
							} else {
								fmt.Fprint(w, `[{"id":"12","title":"Software Engineer","location":"Pune","department":"Engineering","description":"Build backend APIs in Go."}]`)
							}
							return
						}
						fmt.Fprint(w, list)
					case detailPath:
						reads.Add(1)
						mark := detail.Load().(string)
						if mark == "failure" {
							http.NotFound(w, r)
							return
						}
						body := `<p>Responsibilities: Build backend APIs in Go and maintain reliable services.</p><p>` + mark + `</p>`
						if site == "json" {
							fmt.Fprint(w, `{"id":"12","description":"`+body+`"}`)
							return
						}
						if site == "zoho" {
							fmt.Fprint(w, `<script>var jobs = JSON.parse('[{"id":"42","Job_Description":"`+body+`"}]');</script>`)
							return
						}
						fmt.Fprint(w, `<h1>Software Engineer</h1><p>Location: Pune</p><div itemprop="description">`+body+`</div><button>Apply now</button>`)
					default:
						t.Errorf("unexpected %s", r.URL.Path)
					}
				}))
				defer srv.Close()
				m := &marksCache{fakeApply: &fakeApply{known: map[string]store.SourceInfo{}}, rules: "12"}
				var id string
				run := func(mark string, read bool) store.ApplyInput {
					t.Helper()
					detail.Store(mark)
					before := reads.Load()
					sum, err := Run(t.Context(), Options{Client: sfTestClient(), Applier: m, Out: io.Discard, Seeds: []seed.Board{b}, BaseURL: srv.URL})
					if err != nil || (mark != "failure" && sum.BoardsOK != 1) || (reads.Load() > before) != read {
						t.Fatalf("mark %q reads %d want %v err=%v summary=%+v", mark, reads.Load()-before, read, err, sum)
					}
					for _, p := range m.last.Postings {
						if id != "" && p.SourceJobID != id {
							t.Fatal("changed ID")
						}
						id = p.SourceJobID
						if p.HasPlain {
							if p.ListSignature == "" && mark != "inline" {
								t.Fatal("missing signature")
							}
							m.known[id] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, Title: p.Title, Locations: p.Locations, CountryCodes: p.CountryCodes, Domains: p.Domains, ApplyURL: p.ApplyURL, ApplyNorm: p.ApplyNorm}
						}
					}
					return m.last
				}
				if initial != "reserved" {
					if len(run("", true).Postings) != 1 {
						t.Fatal("seed")
					}
					m.etag = m.last.ETag
				}
				mark := "No other resource should be assigned on this PRF."
				if initial == "closed" {
					mark = "Applications are now closed."
				}
				if initial == "deadline" {
					a := run("Application deadline: 18 Nov 2026", true)
					if len(a.Postings) != 1 || a.Postings[0].ApplyBy == nil || a.Postings[0].ApplyBy.Format(time.DateOnly) != "2026-11-18" {
						t.Fatal("deadline lost")
					}
				} else {
					a := run(mark, true)
					if len(a.Postings) != 0 || initial != "reserved" && len(a.ScopeUpdates) != 1 {
						t.Fatal("private posting remained visible")
					}
					m.rules = filter.RulesVersion
					m.etag = a.ETag
					if site == "page" || site == "json" || site == "zoho" {
						if a := run("failure", true); len(a.Postings) != 0 {
							t.Fatal("failed detail restored restricted job")
						}
						m.etag = m.last.ETag
					}
					if initial == "closed" && (site == "page" || site == "json") {
						if a := run("inline", false); len(a.Postings) != 1 || !a.Postings[0].HasPlain || len(a.ListExcluded) != 0 {
							t.Fatal("inline replacement failed", a.ListExcluded)
						}
						return
					}
					if a := run("", true); len(a.Postings) != 1 || !a.Postings[0].HasPlain {
						t.Fatal("did not reopen")
					}
				}
				m.rules = filter.RulesVersion
				m.etag = ""
				run("", false)
			})
		}
	}
}

func (h *sourceHistory) afterMarksRun(in store.ApplyInput) {
	h.waiting = in.DetailWaiting
	h.excluded = map[string]bool{}
	for _, key := range in.ListExcluded {
		h.excluded[key] = true
	}
	if !in.Truncated {
		h.rules = filter.RulesVersion
	}
}

func TestMarksUpgradePartialBudget(t *testing.T) {
	b := seed.Board{Company: "Lilac", Platform: platform.SuccessFactors, Domain: "lilac.example"}
	a := &fakeApply{}
	h := sourceHistory{rules: "12", sources: map[string]store.SourceInfo{}, excluded: map[string]bool{}}
	for i := range 3 {
		id := fmt.Sprint(i)
		h.sources[id] = store.SourceInfo{Stored: true, ListSignature: "sig" + id, Locations: []string{"Pune"}, CountryCodes: []string{"IN"}}
	}
	for pass := range 4 {
		f := &placeBudgetFixture{}
		f.partial = pass < 2
		r := finish(t.Context(), Options{Applier: a, budget: &detailBudget{used: map[string]int{b.Domain: 299}}}, b, f, platform.Board{}, 1, 2, h, nil)
		if !r.ok || pass < 3 && (len(f.calls) != 1 || f.calls[0] != fmt.Sprint(pass)) || pass == 3 && len(f.calls) != 0 {
			t.Fatalf("pass %d got %v %s", pass, f.calls, r.line)
		}
		h.afterMarksRun(a.last)
	}
}

func TestLinkedUpgradeAcrossPartialLists(t *testing.T) {
	for _, closed := range []bool{false, true} {
		t.Run(fmt.Sprint(closed), func(t *testing.T) {
			t.Parallel()
			var passNo atomic.Int32
			var visited sync.Map
			var reads atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/robots.txt":
					return
				case "/sibling":
					fmt.Fprint(w, `<article><h3>Backend Engineer</h3><p>Location: Pune</p><p>Closing date: 30 Nov 2026</p><a href="/jobs/new">View details</a></article>`)
				case "/work":
					for i := range 41 {
						fmt.Fprintf(w, `<a href="/jobs/%d">Backend Engineer</a>`, i)
					}
				default:
					reads.Add(1)
					if closed && r.URL.Path != "/jobs/new" && !(r.URL.Path == "/jobs/40" && passNo.Load() > 0) {
						if passNo.Load() > 0 {
							visited.Store(r.URL.Path, true)
						}
						fmt.Fprint(w, `<h1>Backend Engineer</h1><p>Position closed</p>`)
						return
					}
					fmt.Fprint(w, `<h1>Backend Engineer</h1><p>Location: Pune</p><p>Requirements: Go and SQL.</p><p>Application deadline: 18 Nov 2026</p>Apply now`)
				}
			}))
			defer srv.Close()
			ctx := platform.WithBaseURL(t.Context(), srv.URL)
			b := seed.Board{Company: "Lilac", Domain: "lilac.example", Platform: platform.CareerPage, Site: "links", Token: "https://lilac.example/work"}
			a := &fakeApply{}
			opt := Options{Client: httpclient.New(httpclient.Options{UserAgent: version.UserAgent, HostRPS: 1000, Sleep: func(context.Context, time.Duration) error { return nil }}), Applier: a}
			pb := boardOf(b, opt)
			list, err := (careerpage.Source{Known: func(*platform.Posting) bool { return true }}).Fetch(ctx, opt.Client, pb)
			if err != nil || len(list.Postings) != 41 {
				t.Fatal(err, len(list.Postings))
			}
			h := sourceHistory{rules: "12", sources: map[string]store.SourceInfo{}}
			for _, p := range list.Postings {
				h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature, ApplyURL: p.ApplyURL, Locations: []string{"Pune"}, CountryCodes: []string{"IN"}, Domains: []string{"software_it"}}
			}
			passes := int32(3)
			if closed {
				passes = 11
			}
			for pass := range passes {
				passNo.Store(pass)
				opt.careerDetails = new(sync.Map)
				reads.Store(0)
				r := finish(ctx, opt, b, nil, pb, 1, 2, h, nil)
				if !r.ok || pass == 0 && (reads.Load() != 40 || !r.truncated) || pass > 0 && (r.truncated || reads.Load() > 5 || !closed && reads.Load() != 2-pass) || closed && pass == 1 && len(a.last.Postings) != 1 {
					t.Fatalf("pass %d reads %d %s", pass, reads.Load(), r.line)
				}
				h.afterMarksRun(a.last)
				for _, row := range a.last.Postings {
					if row.HasPlain && row.ApplyBy == nil {
						t.Fatal("missing deadline")
					}
				}
			}
			if closed {
				for i := range 40 {
					if _, ok := visited.Load(fmt.Sprintf("/jobs/%d", i)); !ok {
						t.Errorf("starved %d", i)
					}
				}
				sibling := b
				sibling.Token = "https://lilac.example/sibling"
				if r := finish(ctx, opt, sibling, nil, boardOf(sibling, opt), 1, 3, sourceHistory{}, nil); !r.ok || len(a.last.Postings) != 1 || a.last.Postings[0].ApplyBy == nil || a.last.Postings[0].ApplyBy.Day() != 30 {
					t.Error("sibling lost or card deadline overwritten", r.line)
				}
			}
		})
	}
}

func TestResolvedRetryOnPartialBoard(t *testing.T) {
	b := seed.Board{Company: "Lilac", Platform: platform.SuccessFactors, Domain: "lilac.example"}
	a := &fakeApply{}
	h := sourceHistory{rules: filter.RulesVersion, sources: map[string]store.SourceInfo{"0": {Stored: true, ListSignature: "sig0"}}, excluded: map[string]bool{retryPrefix + "0": true, "sig1": true, "sig2": true}}
	for pass := range 2 {
		f := &placeBudgetFixture{}
		f.partial = true
		r := finish(t.Context(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
		if !r.ok || len(f.calls) != 1-pass || len(a.last.ListExcluded) != 2 {
			t.Fatalf("pass %d: %v %v", pass, f.calls, a.last.ListExcluded)
		}
		h.afterMarksRun(a.last)
	}
}
