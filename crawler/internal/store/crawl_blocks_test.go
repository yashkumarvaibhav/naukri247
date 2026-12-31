package store

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

type blockQueryCounter struct{ calls atomic.Int64 }

func (c *blockQueryCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.calls.Add(1)
	return ctx
}

func (*blockQueryCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestBoardCrawlBlocks(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	for _, token := range []string{"free", "held", "both"} {
		_, id, err := s.EnsureBoard(ctx, "Acme", "controls.example", "ashby", token, "", "", "", true)
		if err != nil {
			t.Fatal(err)
		}
		if token != "free" {
			if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.board_quarantine (board_id, active, reason)
				VALUES ($1, true, 'quarantine this board')`, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.staged_sources (company, domain, platform, token, evidence_url, reason)
		SELECT 'Acme', 'controls.example', 'ashby', token, 'https://controls.example/jobs', 'proposed career site'
		FROM unnest(ARRAY['shared','both']) AS t(token)`); err != nil {
		t.Fatal(err)
	}
	boards := []seed.Board{
		{Platform: "ashby", Token: "free"},
		{Platform: "ashby", Token: "shared"},
		{Platform: "lever", Token: "shared"},
		{Platform: "ashby", Token: "held"},
		{Platform: "ashby", Token: "both"},
		{Platform: "ashby", Token: "held", Tenant: "other"},
		{Platform: "ashby", Token: "shared", Site: "other"},
	}
	want := []string{"", "staged", "", "quarantine", "staged", "", ""}
	for i, b := range boards {
		if got, err := s.BoardCrawlBlock(ctx, b.Platform, b.Token, b.Tenant, b.Site); err != nil || got != want[i] {
			t.Fatalf("single %d = %q, %v", i, got, err)
		}
	}
	for len(boards) < 2999 {
		boards = append(boards, seed.Board{Platform: "ashby", Token: fmt.Sprintf("unknown%d", len(boards))})
		want = append(want, "")
	}
	boards = append(boards, boards[3])
	want = append(want, "quarantine")

	counter := new(blockQueryCounter)
	cfg := s.pool.Config()
	cfg.ConnConfig.Tracer = counter
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// Open installs an AfterConnect SET search_path. Count only the lookup.
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	counter.calls.Store(0)
	traced := &Store{pool: pool}
	if got, err := traced.BoardCrawlBlocks(ctx, nil); err != nil || len(got) != 0 || counter.calls.Load() != 0 {
		t.Fatalf("empty lookup = %v, %v, queries=%d", got, err, counter.calls.Load())
	}
	got, err := traced.BoardCrawlBlocks(ctx, boards)
	if err != nil || len(got) != len(want) || counter.calls.Load() != 1 {
		t.Fatalf("results=%d err=%v queries=%d", len(got), err, counter.calls.Load())
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("board %d = %q, want %q", i, got[i], want[i])
		}
	}
	pool.Close()
	if _, err := traced.BoardCrawlBlocks(ctx, boards); err == nil {
		t.Fatal("closed pool succeeded")
	}
}
