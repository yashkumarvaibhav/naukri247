package crawl

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type enterpriseFixture struct {
	calls   []string
	partial bool
	reverse bool
}

func (f *enterpriseFixture) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	r := platform.Result{Truncated: f.partial}
	for i := range 700 {
		id := fmt.Sprint(i)
		r.Postings = append(r.Postings, platform.Posting{SourceJobID: id, Title: "Software Engineer", ApplyURL: "https://jobs.fable.test/job/" + id, Locations: []platform.Location{{Text: "Pune, India", Country: "IN"}}, ListSignature: "sig" + id, NeedsDetail: true})
	}
	if f.reverse {
		slices.Reverse(r.Postings)
	}
	return r, nil
}
func (f *enterpriseFixture) Detail(_ context.Context, _ *httpclient.Client, _ platform.Board, p *platform.Posting) error {
	f.calls = append(f.calls, p.SourceJobID)
	p.NeedsDetail = false
	p.DescriptionPlain = "Build backend APIs using Go and PostgreSQL."
	return nil
}
func TestEnterpriseBacklog(t *testing.T) {
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	f := &enterpriseFixture{}
	for i, want := range []int{300, 300, 100, 0} {
		f.calls = nil
		f.partial = i == 0
		f.reverse = i > 0
		r := finish(context.Background(), Options{Applier: a}, seed.Board{Platform: "oracle", Company: "Fable"}, f, platform.Board{}, 1, 2, h, nil)
		if len(f.calls) != want || a.last.Truncated != f.partial || !strings.Contains(r.line, fmt.Sprintf("waiting=%d", max(0, 700-300*(i+1)))) {
			t.Fatalf("run %d details %d %s", i, len(f.calls), r.line)
		}
		if want > 0 && f.calls[0] != fmt.Sprint(i*300) {
			t.Fatalf("oldest pending ID lost: %v", f.calls[0])
		}
		h.waiting = a.last.DetailWaiting
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{ListSignature: p.ListSignature}
		}
	}
}

func TestEnterpriseCohortAndLimit(t *testing.T) {
	boards := []seed.Board{{Platform: platform.Workday, Domain: "fable.test"}, {Platform: platform.Oracle, Domain: "fable.test"}, {Platform: platform.SuccessFactors, Domain: "fable.test"}}
	count := 0
	for _, hour := range []int{0, 8, 16} {
		selected := selectScheduledCohorts(boards, time.Date(2026, 12, 24, hour, 0, 0, 0, time.UTC))
		if len(selected) != 0 && len(selected) != 3 {
			t.Fatal(selected)
		}
		count += len(selected)
	}
	if count != 3 {
		t.Fatal(count)
	}
	var budget detailBudget
	for i := range 301 {
		if budget.take(boards[1+i%2]) != (i < 300) {
			t.Fatal(i)
		}
	}
}

func TestEnterpriseListCities(t *testing.T) {
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	for i := range 700 {
		id := fmt.Sprint(i)
		info := store.SourceInfo{Stored: true, ListSignature: "sig" + id, Locations: []string{"Chennai"}}
		if i == 0 {
			info.Locations = nil
		}
		h.sources[id] = info
	}
	f := &enterpriseFixture{}
	finish(context.Background(), Options{Applier: a}, seed.Board{Platform: "oracle", Company: "Fable"}, f, platform.Board{}, 1, 2, h, nil)
	if len(f.calls) != 0 || len(a.last.ListCities) != 1 || !slices.Equal(a.last.ListCities["0"], []string{"Pune"}) {
		t.Fatalf("details %d city updates %v", len(f.calls), a.last.ListCities)
	}
}

func TestFableBreezyWarmCountries(t *testing.T) {
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	for i := range 700 {
		id := fmt.Sprint(i)
		info := store.SourceInfo{Stored: true, ListSignature: "sig" + id, CountryCodes: []string{"IN"}, Domains: []string{"software_it"}}
		if i == 0 {
			info.CountryCodes = nil
		}
		h.sources[id] = info
	}
	f := &enterpriseFixture{}
	finish(context.Background(), Options{Applier: a}, seed.Board{Platform: platform.Breezy, Company: "Fable"}, f, platform.Board{}, 1, 2, h, nil)
	if len(f.calls) != 0 || len(a.last.Postings) != 1 || !slices.Equal(a.last.Postings[0].CountryCodes, []string{"IN"}) {
		t.Fatalf("details %d postings %d", len(f.calls), len(a.last.Postings))
	}
}
