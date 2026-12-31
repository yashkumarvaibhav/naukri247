package store

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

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

func measureReextractBatchTrips(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "speed.test", "greenhouse", "speed", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	const n = 20
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse"}
	for i := range 2 * n {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://example.com/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.ExtractionVersion = p.ApplyURL, extract.Version-1
		p.Plain = "Required skills: Python and SQL. Minimum 3 years of experience."
		in.Postings = append(in.Postings, p)
	}
	if r, err := s.ApplyBoard(ctx, in); err != nil || r.New != 2*n {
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
	ladder := extract.NewCompanyLadder(time.Now())
	var lastID int64
	for _, phase := range []string{"cold", "warm"} {
		trips.Store(0)
		next, _, updated, err := worker.writeReextractBatch(ctx, lastID, n, ladder)
		if err != nil || updated != n {
			t.Fatalf("updated=%d err=%v", updated, err)
		}
		lastID = next
		count := trips.Load()
		t.Logf("%s: %d trips for %d jobs (%.2f/job)", phase, count, n, float64(count)/n)
		if count > 10 || phase == "warm" && count > 6 {
			t.Errorf("expected bounded batch traffic, got %d trips", count)
		}
	}
	// Exercise the conservative rewrite path on the same connection.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		t.Fatal(err)
	}
	sources, err := loadSources(ctx, tx, board)
	if err != nil {
		t.Fatal(err)
	}

	for i, p := range in.Postings[:2] {
		p.Title, p.ExtractionVersion = "Backend Engineer", extract.Version
		trips.Store(0)
		var writes boardWrites
		changed, err := worker.touchSource(ctx, tx, &writes, sources[p.SourceJobID], cleanPosting(p), cityWrites{map[string]int16{}, &ApplyResult{}}, nil)
		if err == nil {
			err = writes.flush(ctx, tx)
		}
		if err != nil || !changed {
			t.Fatalf("rewrite: %v %v", changed, err)
		}
		if i > 0 {
			t.Logf("warm rewrite: %d trips including canonical read", trips.Load())
			if trips.Load() > 2 {
				t.Fatalf("rewrite took %d trips", trips.Load())
			}
		}
	}
}

func TestReextractUnprovenHashAndRollback(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "proof.test", "greenhouse", "proof", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	a := sample("1", "https://example.com/jobs/1", "REQ-1")
	b := sample("2", "https://example.com/jobs/2", "REQ-2")
	b.ApplyNorm = b.ApplyURL
	a.ExtractionVersion, b.ExtractionVersion = extract.Version-1, extract.Version-1
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Postings: []Posting{a, b}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	// A canonical location union no longer represents this source.
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET locations = array_append(locations,'Pune') WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	hash := func() string {
		t.Helper()
		var h string
		if err := s.pool.QueryRow(ctx, `SELECT encode(content_hash,'hex') FROM jobs.job_sources WHERE job_id=1`).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return h
	}
	before := hash()
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.job_search WHERE job_id=2`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reextract(ctx, false, false, 2); err == nil {
		t.Fatal("missing search row did not abort batch")
	}
	var version int
	if err := s.pool.QueryRow(ctx, `SELECT extraction_version FROM jobs.jobs WHERE id=1`).Scan(&version); err != nil || version != a.ExtractionVersion {
		t.Fatalf("partial commit: version=%d err=%v", version, err)
	}
	if _, _, n, err := s.writeReextractBatch(ctx, 0, 1, extract.NewCompanyLadder(time.Now())); err != nil || n != 1 || hash() != before {
		t.Fatalf("unproven hash changed or refresh failed: n=%d err=%v", n, err)
	}
}
