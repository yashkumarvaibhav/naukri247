package crawl

import (
	"context"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

func TestPublicationDateNeedsDetail(t *testing.T) {
	dated := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)
	if !publicationDateNeedsDetail(platform.Freshteam, platform.Posting{}) {
		t.Fatal("freshteam list has no publication date")
	}
	if !publicationDateNeedsDetail(platform.ZohoRecruit, platform.Posting{}) {
		t.Fatal("zoho list without Date_Opened needs the detail record")
	}
	if publicationDateNeedsDetail(platform.ZohoRecruit, platform.Posting{PostedAt: &dated}) {
		t.Fatal("zoho list date does not need a detail read")
	}
	if publicationDateNeedsDetail(platform.Keka, platform.Posting{}) {
		t.Fatal("keka date is on the list")
	}
}

type secondSourceList struct{}

func (secondSourceList) Fetch(context.Context, *httpclient.Client, platform.Board) (platform.Result, error) {
	return platform.Result{Postings: []platform.Posting{{
		SourceJobID: "1", Title: "Software Engineer", ApplyURL: "https://quill.test/jobs/1",
		Locations: []platform.Location{{Country: "IN", Text: "Pune, India"}}, NeedsDetail: true, ListSignature: "same",
	}}}, nil
}

func (secondSourceList) Detail(_ context.Context, _ *httpclient.Client, _ platform.Board, p *platform.Posting) error {
	p.NeedsDetail = false
	p.DescriptionPlain = "Build backend APIs using Go and PostgreSQL."
	p.OfferDate("jsonld.datePosted", "2024-10-21")
	return nil
}

func TestSecondSourceSignatureControlsProof(t *testing.T) {
	for _, name := range []string{platform.JSONLD, platform.Phenom} {
		for _, sig := range []string{"same", ""} {
			a := &fakeApply{}
			h := sourceHistory{sources: map[string]store.SourceInfo{"1": {
				Stored: true, Title: "Software Engineer", ListSignature: sig, CountryCodes: []string{"IN"},
			}}}
			b := seed.Board{Company: "Quill Orchard", Platform: name, Site: platform.RadancySite}
			r := finish(t.Context(), Options{Applier: a}, b, secondSourceList{}, platform.Board{}, 1, 2, h, nil)
			if len(a.last.Postings) != 1 || (a.last.Postings[0].DateFact != nil) != (sig == "") {
				t.Fatalf("%s signature %q: %s", name, sig, r.line)
			}
		}
	}
}
