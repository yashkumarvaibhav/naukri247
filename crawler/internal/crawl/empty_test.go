package crawl

import (
	"context"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type emptyOracle struct {
	enterpriseFixture
	filtered bool
}

func (f *emptyOracle) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	r, err := f.enterpriseFixture.Fetch(ctx, c, b)
	r.Postings = r.Postings[:1]
	if f.filtered {
		r.Postings[0].Title = "Recruiter"
	}
	return r, err
}
func (f *emptyOracle) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	err := f.enterpriseFixture.Detail(ctx, c, b, p)
	if p.SourceJobID == "0" {
		p.DescriptionPlain = ""
	}
	return err
}

func TestEmptyOracleRefresh(t *testing.T) {
	f := &emptyOracle{}
	a := &fakeApply{}
	h := sourceHistory{sources: map[string]store.SourceInfo{}}
	b := seed.Board{Platform: platform.Oracle, Company: "Fable"}
	for i := range 2 {
		r := finish(context.Background(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
		if a.applied != i+1 || a.last.Truncated || len(a.last.DetailWaiting) != 0 || len(f.calls) != 1 || len(a.last.PresentSourceIDs) != 1 {
			t.Fatalf("pass %d: %s calls=%v", i, r.line, f.calls)
		}
		if i == 0 {
			if len(a.last.Postings) != 1 || a.last.Postings[0].ListSignature == "" {
				t.Fatal(a.last.Postings)
			}
			h.sources["0"] = store.SourceInfo{Stored: true, DescriptionEmpty: true, ListSignature: a.last.Postings[0].ListSignature}
		}
	}
}

func TestEmptyOracleExcluded(t *testing.T) {
	f := &emptyOracle{filtered: true}
	a := &fakeApply{}
	h := sourceHistory{excluded: map[string]bool{}}
	b := seed.Board{Platform: platform.Oracle, Company: "Fable"}
	for range 2 {
		r := finish(context.Background(), Options{Applier: a}, b, f, platform.Board{}, 1, 2, h, nil)
		if len(f.calls) != 1 || len(a.last.Postings) != 0 || len(a.last.ListExcluded) != 1 || a.last.Truncated || len(a.last.DetailWaiting) != 0 {
			t.Fatalf("%s calls=%v excluded=%v", r.line, f.calls, a.last.ListExcluded)
		}
		h.excluded[a.last.ListExcluded[0]] = true
	}
}

func TestEmptyOracleCount(t *testing.T) {
	f := &emptyOracle{}
	ctx := context.Background()
	pb := platform.Board{}
	r, err := f.enterpriseFixture.Fetch(ctx, nil, pb)
	if err != nil {
		t.Fatal(err)
	}
	r.Postings = r.Postings[:2]
	line := VerifyLine{Board: seed.Board{Platform: platform.Oracle, Company: "Fable"}, Sample: &AdmissionSample{}}
	if err := line.countSample(ctx, nil, f, pb, r); err != nil || !line.Sample.Complete || line.India != 2 || len(f.calls) != 2 || f.calls[1] != "1" {
		t.Fatal(err, line.Sample, f.calls)
	}
}
