package store

import (
	"context"
	"testing"
)

func TestOracleEmptyTextAllowsExpiry(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	const host = "fable.fa.oraclecloud.com"
	company, board, err := s.EnsureBoard(ctx, "Fable", "fable.test", "oracle", host, "", "CX_7", "", false)
	if err != nil {
		t.Fatal(err)
	}
	gone := sample("1", "https://"+host+"/job/1", "1")
	gone.ApplyNorm = gone.ApplyURL
	gone.Title = "Database Administrator"
	in := ApplyInput{CompanyID: company, BoardID: board, Company: "Fable", Platform: "oracle", Postings: []Posting{gone}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	current := sample("2", "https://"+host+"/job/2", "2")
	current.ApplyNorm = current.ApplyURL
	current.Plain = ""
	current.ListSignature = "sig2"
	in.PresentSourceIDs = []string{"2"}
	in.Postings = []Posting{current}
	for pass := range 2 {
		r, err := s.ApplyBoard(ctx, in)
		if err != nil || r.Expired != pass {
			t.Fatal(pass, r, err)
		}
		known, err := s.KnownSources(ctx, board)
		if err != nil || known["2"].ListSignature != current.ListSignature {
			t.Fatal(pass, known, err)
		}
		in.Postings = nil
	}
}
