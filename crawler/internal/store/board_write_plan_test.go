package store

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Collect statistics from a second session while every inserted row is
// still invisible there. This deliberately induces the bad estimate.
type boardStatsProbe struct {
	jobs     int
	sources  int
	snapshot func()
}

func (p *boardStatsProbe) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	sql := strings.TrimSpace(q.SQL)
	switch {
	case strings.HasPrefix(sql, "INSERT INTO jobs.jobs ("):
		p.jobs++
		if p.jobs == 129 {
			p.snapshot()
		}
	case strings.HasPrefix(sql, "INSERT INTO jobs.job_sources ("):
		p.sources++
	}
	return ctx
}

func (*boardStatsProbe) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestMatchingLookupInserts(t *testing.T) {
	s, admin := cutover047(t)
	ctx := t.Context()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.reset(ctx); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `ALTER TABLE jobs.jobs SET (autovacuum_enabled=false);
        SET statement_timeout='200ms'; SET transaction_timeout='35s'`)
	p := &boardStatsProbe{snapshot: func() {
		cutoverExec(t, s, "ANALYZE jobs.jobs")
		requireWriterState(t, s, `SELECT reltuples=0 AND relpages>=8
            FROM pg_class WHERE oid='jobs.jobs'::regclass`)
	}}
	cfg := s.pool.Config()
	cfg.MaxConns = 1
	cfg.ConnConfig.Tracer = p
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "200ms"
	cfg.ConnConfig.RuntimeParams["transaction_timeout"] = "35s"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	writer := &Store{pool: pool, dict: s.dict, skillID: s.skillID, hook: admin.hook}
	vectorBoard(t, writer, 400)
	if p.jobs != 400 || p.sources != 400 {
		t.Fatalf("jobs=%d sources=%d", p.jobs, p.sources)
	}
	// Compare independently of the full-table checker, including both deadlines.
	requireWriterState(t, s, `SELECT count(*)=400 AND (SELECT complete FROM jobs.published_matching_status)
        FROM jobs.ready_matching`)
	for id := 1; id <= 400; id++ {
		var same bool
		err := s.pool.QueryRow(ctx, `SELECT p IS NOT DISTINCT FROM r
            FROM jobs.matching_expected p JOIN jobs.ready_matching r USING(id)
            WHERE p.id=$1`, id).Scan(&same)
		if err != nil || !same {
			t.Fatalf("matching id %d: same=%t err=%v", id, same, err)
		}
	}
}

func (*boardStatsProbe) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return ctx
}
func (p *boardStatsProbe) TraceBatchQuery(ctx context.Context, c *pgx.Conn, q pgx.TraceBatchQueryData) {
	p.TraceQueryStart(ctx, c, pgx.TraceQueryStartData{SQL: q.SQL})
}
func (*boardStatsProbe) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}
