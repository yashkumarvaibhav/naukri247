package store

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

// Count client write phases separated by a server read. This includes
// transaction control and cold statement preparation, not just SQL writes.
type countedConn struct {
	net.Conn
	reading atomic.Bool
	trips   *atomic.Int64
}

func (c *countedConn) Read(p []byte) (int, error) {
	c.reading.Store(true)
	return c.Conn.Read(p)
}

func (c *countedConn) Write(p []byte) (int, error) {
	if c.reading.Swap(false) {
		c.trips.Add(1)
	}
	return c.Conn.Write(p)
}

func TestReextractBatchTrips(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "speed.test", "greenhouse", "speed", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	const n = 20
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse"}
	for i := range n {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://example.com/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.ExtractionVersion = p.ApplyURL, extract.Version-1
		p.Plain = "Required skills: Python and SQL. Minimum 3 years of experience."
		in.Postings = append(in.Postings, p)
	}
	if r, err := s.ApplyBoard(ctx, in); err != nil || r.New != n {
		t.Fatalf("seed: %+v %v", r, err)
	}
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
	worker := &Store{pool: pool, skillID: s.skillID}
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	trips.Store(0)
	_, _, updated, err := worker.writeReextractBatch(ctx, 0, n, nil)
	if err != nil || updated != n {
		t.Fatalf("updated=%d err=%v", updated, err)
	}
	t.Logf("%d trips for %d jobs", trips.Load(), n)
	if trips.Load() > 10 {
		t.Errorf("expected bounded batch traffic, got %d trips", trips.Load())
	}
}
