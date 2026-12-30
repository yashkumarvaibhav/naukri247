package crawl

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestCardFallbackWithOldPlaceMark(t *testing.T) {
	checkCardPlaceRetry(t, false)
}

func TestCardBudgetEndsBeforePlaceRecheck(t *testing.T) {
	t.Parallel()
	checkCardPlaceRetry(t, true)
}

// The first card is already waiting. The new card still gets the first
// request. Its application form leaves a cacheable inline job on the list.
func checkCardPlaceRetry(t *testing.T, exhaust bool) {
	t.Helper()
	const list = `<article><h3>Software Engineer</h3><p>Location: London, UK</p><p>Full time</p><a href="/jobs/old">Apply</a></article>
	<article><h3>Data Engineer</h3><p>Location: Pune</p><p>Requirements: Build data pipelines with SQL and Python.</p><a href="/jobs/new">Apply</a></article>`
	const form = `<form><input type="file">Apply now</form>`
	const detail = `<main><h1>Software Engineer</h1><p>Location: Mumbai</p><p>Responsibilities: Build reliable payment systems and maintain Go services.</p><a href="/apply">Apply now</a></main>`
	const origin = "https://jobs.fern.test"
	b := seed.Board{Platform: platform.CareerPage, Domain: "fern.test", Site: "page", Token: origin + "/work"}
	a := &fakeApply{}
	opt := Options{Client: sfTestClient(), Applier: a, careerDetails: new(sync.Map)}
	pb := boardOf(b, opt)
	// Exercise both possible old keys, from a negative probe and a direct job.
	prev, err := careerpage.Read(pb, func(url string) ([]byte, error) {
		if url == b.Token {
			return []byte(list), nil
		}
		if exhaust && url == origin+"/jobs/old" {
			return []byte(detail), nil
		}
		return []byte(form), nil
	})
	if err != nil || len(prev.Postings) != 2 {
		t.Fatalf("initial cards %+v err=%v", prev, err)
	}
	old, fresh := prev.Postings[0], prev.Postings[1]
	if old.ListSignature == "" || old.SharedApply == exhaust || fresh.ListSignature == "" || !fresh.SharedApply {
		t.Fatalf("unexpected proof %+v", prev.Postings)
	}
	keys := []string{"location-rules:7:" + old.ListSignature, "location:" + old.ListSignature}
	h := sourceHistory{waiting: []string{old.SourceJobID}, excluded: map[string]bool{keys[0]: true, keys[1]: true}}
	var retry atomic.Bool
	var freshReads, oldReads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			return
		case "/work":
			fmt.Fprint(w, list)
		case "/jobs/new":
			freshReads.Add(1)
			fmt.Fprint(w, form)
		case "/jobs/old":
			oldReads.Add(1)
			if freshReads.Load() != 1 {
				t.Error("old mark preceded the new job")
			}
			if !retry.Load() {
				http.NotFound(w, r)
				return
			}
			fmt.Fprint(w, detail)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	ctx := platform.WithBaseURL(t.Context(), srv.URL)
	wantOld := int32(1)
	var waiting []string
	if exhaust {
		spendLinkDetails(t, opt.ownPage(b, h).Budget, careerpage.MaxDetails-1)
		wantOld = 0
		waiting = []string{old.SourceJobID}
	}
	r := finish(ctx, opt, b, nil, pb, 1, 2, h, nil)
	if !r.ok || r.truncated || freshReads.Load() != 1 || oldReads.Load() != wantOld ||
		!slices.Equal(a.last.ListExcluded, keys) || !slices.Equal(a.last.DetailWaiting, waiting) || len(a.last.Postings) != 1 {
		t.Fatalf("first pass %s reads=%d/%d marks=%v waiting=%v rows=%d", r.line, freshReads.Load(), oldReads.Load(), a.last.ListExcluded, a.last.DetailWaiting, len(a.last.Postings))
	}
	row := a.last.Postings[0]
	if row.SourceJobID != fresh.SourceJobID || row.ListSignature != fresh.ListSignature || row.ApplyURL != b.Token ||
		row.ApplyNorm != "" || !strings.Contains(row.Plain, "SQL and Python") {
		t.Fatalf("lost inline fallback %+v", row)
	}

	// A fresh allowance retries the old card under the original listing ID.
	// The completed fallback needs no second read.
	retry.Store(true)
	opt.careerDetails = new(sync.Map)
	h.waiting = a.last.DetailWaiting
	h.sources = map[string]store.SourceInfo{row.SourceJobID: {
		Stored: true, ListSignature: row.ListSignature, ApplyURL: row.ApplyURL, Locations: row.Locations, CountryCodes: row.CountryCodes,
	}}
	r = finish(ctx, opt, b, nil, pb, 1, 2, h, nil)
	if !r.ok || r.truncated || freshReads.Load() != 1 || oldReads.Load() != wantOld+1 ||
		len(a.last.ListExcluded) != 0 || len(a.last.DetailWaiting) != 0 || len(a.last.Postings) != 2 {
		t.Fatalf("retry %s reads=%d/%d marks=%v waiting=%v rows=%d", r.line, freshReads.Load(), oldReads.Load(), a.last.ListExcluded, a.last.DetailWaiting, len(a.last.Postings))
	}
	got := a.last.Postings[0]
	if got.SourceJobID != old.SourceJobID || got.ApplyURL != origin+"/jobs/old" || got.ListSignature == "" ||
		!slices.Contains(got.Locations, "Mumbai") || a.last.Postings[1].SourceJobID != fresh.SourceJobID {
		t.Fatalf("recovered cards %+v", a.last.Postings)
	}
}
