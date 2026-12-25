package crawl

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type rippleFixture struct {
	calls   []string
	partial bool
	reverse bool
}

func (f *rippleFixture) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	r := platform.Result{Truncated: f.partial}
	for i := range 1438 {
		id := fmt.Sprint(i)
		r.Postings = append(r.Postings, platform.Posting{SourceJobID: id, Title: "Software Engineer", ApplyURL: "https://fable.ripplehire.com/candidate/?token=Garden&source=CAREERSITE#detail/job/" + id, SharedApply: true, Locations: []platform.Location{{Text: "Pune, India", Country: "IN"}}, ListSignature: "sig" + id, NeedsDetail: true})
	}
	if f.reverse {
		slices.Reverse(r.Postings)
	}
	return r, nil
}
func (f *rippleFixture) Detail(_ context.Context, _ *httpclient.Client, _ platform.Board, p *platform.Posting) error {
	f.calls = append(f.calls, p.SourceJobID)
	p.NeedsDetail = false
	p.DescriptionPlain = "Build backend APIs using Go and PostgreSQL."
	return nil
}
func TestRippleBacklog(t *testing.T) {
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	f := &rippleFixture{}
	for i, want := range []int{300, 300, 300, 300, 238, 0} {
		f.calls = nil
		f.partial = i == 0
		f.reverse = i > 0
		r := finish(context.Background(), Options{Applier: a}, seed.Board{Platform: "ripplehire", Company: "Fable"}, f, platform.Board{}, 1, 2, h, nil)
		if len(f.calls) != want || a.last.Truncated != f.partial || !strings.Contains(r.line, fmt.Sprintf("waiting=%d", max(0, 1438-300*(i+1)))) {
			t.Fatalf("run %d details %d %s", i, len(f.calls), r.line)
		}
		if want > 0 && f.calls[0] != fmt.Sprint(i*300) {
			t.Fatalf("oldest pending ID lost: %v", f.calls[0])
		}
		h.waiting = a.last.DetailWaiting
		for _, p := range a.last.Postings {
			if p.ApplyNorm != "" || !strings.HasSuffix(p.ApplyURL, "#detail/job/"+p.SourceJobID) {
				t.Fatal("shared fragment used as a URL alias or lost")
			}
			h.sources[p.SourceJobID] = store.SourceInfo{ListSignature: p.ListSignature}
		}
	}
}

func TestSmallVerificationRouting(t *testing.T) {
	for _, b := range []seed.Board{
		{Platform: platform.RippleHire, Token: "fern.ripplehire.com", Site: "Garden"},
		{Platform: platform.Kula, Token: "careers.kula.ai", Site: "fern"},
		{Platform: platform.BambooHR, Token: "fern.bamboohr.com"},
		{Platform: platform.Breezy, Token: "fern.breezy.hr"},
	} {
		b.Domain, b.Company = "fern.test", "Fern"
		src, ok := connector(b.Platform)
		if !ok || b.Valid() != nil || !usesListSignatures(b) || !enterpriseBoard(b) {
			t.Fatal(b.Platform)
		}
		// A rejected title must return before touching the nil HTTP client.
		p := platform.Posting{Title: "Branch Sales Manager", NeedsDetail: true, Locations: []platform.Location{{Text: "Pune, India", Country: "IN"}}}
		pb := boardOf(b, Options{})
		pb.AllowDetail = func() bool { return false }
		if typ, err := verifyPosting(context.Background(), nil, src, pb, b, p); err != nil || typ != "" {
			t.Fatal(b.Platform, err)
		}
	}
}
