package store

import (
	"context"
	"slices"
	"testing"
)

func TestEnterpriseConfirmation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	for _, kind := range []string{"oracle", "successfactors"} {
		token, site := "jobs.fable.test", ""
		if kind == "oracle" {
			token, site = "fable.fa.oraclecloud.com", "CX_7"
		}
		company, board, err := s.EnsureBoard(ctx, "Fable", "fable.test", kind, token, "", site, "", false)
		if err != nil {
			t.Fatal(err)
		}
		in := ApplyInput{CompanyID: company, BoardID: board, Company: "Fable", Platform: kind, Postings: []Posting{sample("a", "https://"+token+"/job/a", "")}, DetailWaiting: []string{"c", "b"}}
		in.Postings[0].ApplyNorm = in.Postings[0].ApplyURL
		for i := range 2 {
			r, err := s.ApplyBoard(ctx, in)
			if err != nil || r.New != 1-i {
				t.Fatal(i, r, err)
			}
		}
		ids, err := s.DetailWaiting(ctx, board)
		if err != nil || !slices.Equal(ids, in.DetailWaiting) {
			t.Fatal(ids, err)
		}
		in.Postings = nil
		for i, partial := range []bool{true, false, true, false} {
			in.Truncated = partial
			r, err := s.ApplyBoard(ctx, in)
			if err != nil || (r.Expired == 1) != (i == 3) {
				t.Fatal(i, r, err)
			}
		}
	}
}
