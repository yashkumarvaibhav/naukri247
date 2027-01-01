package crawl

import (
	"context"
	"slices"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestWorkdayWaitingAcrossCrawls(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "2")
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	b := seed.Board{Platform: platform.Workday, Company: "Fable", Domain: "fable.test"}
	for i, want := range [][]string{{"0", "1"}, {"2", "3"}} {
		f := &enterpriseFixture{reverse: i > 0}
		finish(context.Background(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
		if !slices.Equal(f.calls, want) || a.last.Truncated || len(a.last.DetailWaiting) != 700-2*(i+1) || len(a.last.Postings) != 2*(i+1) || len(a.last.PresentSourceIDs) != 700 {
			t.Fatalf("crawl %d calls=%d waiting=%d postings=%d present=%d", i, len(f.calls), len(a.last.DetailWaiting), len(a.last.Postings), len(a.last.PresentSourceIDs))
		}
		h.waiting = a.last.DetailWaiting
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{Stored: true, ListSignature: p.ListSignature}
		}
	}
}
