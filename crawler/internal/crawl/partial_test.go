package crawl

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type partialList struct {
	enterpriseFixture
	omit  string
	blank bool
}

func (f *partialList) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	total := 10
	r := platform.Result{Truncated: true, ListedTotal: &total}
	for i := 1; i <= 9; i++ {
		id := fmt.Sprint(i)
		if id == f.omit {
			continue
		}
		p := platform.Posting{SourceJobID: id, Title: "Software Engineer", Locations: []platform.Location{{Text: "India", Country: "IN"}}, ApplyURL: "https://fable.test/jobs/" + id, DescriptionPlain: "Build backend APIs in Go."}
		if f.blank {
			p.DescriptionPlain = ""
		}
		r.Postings = append(r.Postings, p)
	}
	return r, nil
}

func TestPartialListConfirmation(t *testing.T) {
	for _, name := range []string{platform.ZohoRecruit, platform.CareerPage, platform.Phenom, platform.Oracle, platform.JSONLD} {
		t.Run(name, func(t *testing.T) {
			f := &partialList{}
			a := &fakeApply{}
			h := sourceHistory{sources: map[string]store.SourceInfo{}}
			b := seed.Board{Company: "Fable", Platform: name}
			check := func(want []string) {
				t.Helper()
				r := finish(context.Background(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
				if name == platform.JSONLD {
					want = nil
				}
				if !r.truncated || !slices.Equal(a.last.ConfirmedPartialIDs, want) {
					t.Fatalf("%s confirmed=%v want=%v", r.line, a.last.ConfirmedPartialIDs, want)
				}
			}
			check([]string{"1", "2", "3", "4", "5", "6", "7", "8", "9"})
			f.omit = "3"
			check([]string{"1", "2", "4", "5", "6", "7", "8", "9"})
			f.blank = true
			check(nil)
		})
	}
}

func TestPartialEnterpriseStoredText(t *testing.T) {
	f := &enterpriseFixture{partial: true}
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	for i := range 700 {
		id := fmt.Sprint(i)
		h.sources[id] = store.SourceInfo{Stored: true, ListSignature: "sig" + id, DescriptionEmpty: i != 3}
	}
	finish(context.Background(), Options{Applier: a}, seed.Board{Company: "Fable", Platform: platform.Oracle}, f, platform.Board{}, 1, 2, h, nil)
	if len(f.calls) != 0 || !slices.Equal(a.last.ConfirmedPartialIDs, []string{"3"}) {
		t.Fatalf("calls=%d confirmed=%v", len(f.calls), a.last.ConfirmedPartialIDs)
	}
}

type countryList struct{ enterpriseFixture }

func (f *countryList) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	r, err := f.enterpriseFixture.Fetch(ctx, c, b)
	r.Postings = r.Postings[:42]
	for i := range r.Postings {
		r.Postings[i].Locations[0].Text = "India"
	}
	return r, err
}

func TestOracleTownCatchup(t *testing.T) {
	f := &countryList{enterpriseFixture{partial: true}}
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	for i := range 42 {
		id := fmt.Sprint(i)
		h.sources[id] = store.SourceInfo{Stored: true, ListSignature: "sig" + id}
	}
	for day, want := range []int{40, 2, 0} {
		f.calls = nil
		finish(context.Background(), Options{Applier: a}, seed.Board{Company: "Fable", Platform: platform.Oracle}, f, platform.Board{}, 1, 2, h, nil)
		if len(f.calls) != want || len(a.last.ConfirmedPartialIDs) != 42 {
			t.Fatalf("day %d calls=%d confirmed=%d", day, len(f.calls), len(a.last.ConfirmedPartialIDs))
		}
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature}
		}
	}
}
