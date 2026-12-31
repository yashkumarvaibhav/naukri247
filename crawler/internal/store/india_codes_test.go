package store

import (
	"context"
	"testing"
)

func TestFableMillCountryRefresh(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Fable Mill", "fable.test", "successfactors", "jobs.fable.test", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://jobs.fable.test/jobs/one", "ONE")
	p.CountryCodes = []string{"IN", "TG", "SA"}
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Fable Mill", Platform: "successfactors"}
	apply := func() {
		in.Postings = []Posting{p}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	apply()
	counts, err := s.PreviewCountries(ctx)
	if err != nil || counts["possible_state"] != 1 {
		t.Fatalf("preview %v %v", counts, err)
	}
	p.CountryCodes = []string{"IN", "SA"}
	p.IndiaRegions = []string{"TG"}
	apply()
	apply()
	var ok bool
	if err := s.pool.QueryRow(ctx, `SELECT cardinality(country_codes)=2 AND country_codes @> ARRAY['IN','SA']::text[] FROM jobs.jobs`).Scan(&ok); err != nil || !ok {
		t.Fatalf("state survived refresh: %v", err)
	}
}
