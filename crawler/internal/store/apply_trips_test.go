package store

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func syntheticBoard(t *testing.T, s *Store) ApplyInput {
	t.Helper()
	company, board, err := s.EnsureBoard(t.Context(), "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	in := ApplyInput{CompanyID: company, BoardID: board, Company: "Acme", Platform: "greenhouse"}
	for i := range 300 {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://example.com/jobs/"+id, "REQ-"+id)
		p.ApplyNorm = p.ApplyURL
		p.Title += " " + id
		in.Postings = append(in.Postings, p)
	}
	return in
}

func TestBoardTrips(t *testing.T) {
	ctx := t.Context()
	s := testStore(t)
	cfg := s.pool.Config()
	cfg.MaxConns = 1
	var trips atomic.Int64
	dial := cfg.ConnConfig.DialFunc
	cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &countedConn{Conn: c, trips: &trips}, nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	worker := &Store{pool: pool, dict: s.dict, skillID: s.skillID, hook: s.hook}
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	in := syntheticBoard(t, s)
	measure := func(label string, want ApplyResult) {
		t.Helper()
		trips.Store(0)
		start := time.Now()
		got, err := worker.ApplyBoard(ctx, in)
		t.Logf("board trips %s %d result %+v elapsed=%v", label, trips.Load(), got, time.Since(start))
		limit := int64(15)
		if label == "new" || label == "expired" {
			limit = 40
		}
		if trips.Load() > limit {
			t.Errorf("%s took %d trips", label, trips.Load())
		}
		if err != nil || got != want {
			t.Fatalf("%s: %v want %+v", label, err, want)
		}
	}
	measure("new", ApplyResult{New: 300})
	measure("known", ApplyResult{Unchanged: 300})
	day := time.Date(2025, 6, 10, 0, 0, 0, 0, time.UTC)
	for i := range in.Postings {
		in.Postings[i].PostedAt = &day
	}
	measure("dated", ApplyResult{Updated: 300})
	for i := range in.Postings {
		in.Postings[i].Title += " II"
	}
	measure("changed", ApplyResult{Updated: 300})
	in.Postings = nil
	measure("missing", ApplyResult{})
	in.NotModified = true
	measure("expired", ApplyResult{Expired: 300})
}
