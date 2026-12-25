package crawl

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type enterpriseFixture struct {
	calls   []string
	partial bool
}

func (f *enterpriseFixture) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	r := platform.Result{Truncated: f.partial}
	for i := range 700 {
		id := fmt.Sprint(i)
		r.Postings = append(r.Postings, platform.Posting{SourceJobID: id, Title: "Software Engineer", ApplyURL: "https://jobs.fable.test/job/" + id, Locations: []platform.Location{{Text: "Pune, India", Country: "IN"}}, ListSignature: "sig" + id, NeedsDetail: true})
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
		r := finish(context.Background(), Options{Applier: a}, seed.Board{Platform: "oracle", Company: "Fable"}, f, platform.Board{}, 1, 2, h, nil)
		if len(f.calls) != want || a.last.Truncated != f.partial || !strings.Contains(r.line, fmt.Sprintf("waiting=%d", max(0, 700-300*(i+1)))) {
			t.Fatalf("run %d details %d %s", i, len(f.calls), r.line)
		}
		for _, p := range a.last.Postings {
			h.sources[p.SourceJobID] = store.SourceInfo{ListSignature: p.ListSignature}
		}
	}
}
