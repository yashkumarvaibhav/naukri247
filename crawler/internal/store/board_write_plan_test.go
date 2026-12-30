package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Trace the two statements in the actual vector board transaction. Save the
// arguments so the 047 control differs only by its absent date_fact columns.
type insertTrace struct {
	observe func(int)
	start   time.Time
	table   int
	us      [2][]int64
	plan    [2]string
	sample  bool
	replay  []pgx.TraceQueryStartData
}

func (p *insertTrace) TraceQueryStart(ctx context.Context, c *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	p.table = -1
	for i, table := range []string{"jobs", "job_sources"} {
		if !strings.HasPrefix(strings.TrimSpace(q.SQL), "INSERT INTO jobs."+table+" (") {
			continue
		}
		p.table = i
		n := len(p.us[i]) + 1
		if i == 0 && p.observe != nil {
			p.observe(n)
		}
		sample := n%16 == 0
		if sample != p.sample {
			level := "25ms"
			if sample {
				level = "0"
			}
			if err := execSQL(ctx, c, "SET auto_explain.log_min_duration='"+level+"'"); err != nil {
				panic(err)
			}
			p.sample = sample
		}
		q.Args = slices.Clone(q.Args)
		p.replay = append(p.replay, q)
		p.start = time.Now()
	}
	return ctx
}

func (p *insertTrace) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if i := p.table; i >= 0 {
		p.us[i] = append(p.us[i], time.Since(p.start).Microseconds())
	}
	p.table = -1
}

func (p *insertTrace) notice(_ *pgconn.PgConn, n *pgconn.Notice) {
	if i := p.table; i >= 0 && strings.Contains(n.Message, "WITH wanted AS MATERIALIZED") {
		p.plan[i] = fmt.Sprintf("insert %d %s", len(p.us[i])+1, n.Message)
	}
}

// Non-verbose store tests discard even successful controls. Keep synthetic
// measurements with the disposable PostgreSQL service output in Actions.
func writeEvidence(t *testing.T, s *Store, msg string) {
	t.Helper()
	t.Log(msg)
	if _, err := s.pool.Exec(t.Context(), "SELECT set_config('probe.result',$1,false)", msg); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `DO $$ BEGIN RAISE LOG '%',current_setting('probe.result'); END $$`)
}

// Disposable proof of the proposed follow-up. Never run on a persistent
// schema. Keep both migration files and the normal tests on their original SQL.
func proposedMatchingLookup(t *testing.T, s *Store) {
	t.Helper()
	ddl := cutoverText(t, s, "SELECT pg_get_functiondef('jobs.refresh_matching()'::regprocedure)")
	const old = "SELECT * FROM jobs.matching_expected WHERE id=ANY(affected)"
	const proposed = `SELECT * FROM jobs.matching_expected WHERE cardinality(affected)=1 AND id=affected[1]
        UNION ALL
        SELECT * FROM jobs.matching_expected WHERE cardinality(affected)<>1 AND id=ANY(affected)`
	if strings.Count(ddl, old) != 1 {
		t.Fatal("unexpected matching definition")
	}
	cutoverExec(t, s, strings.Replace(ddl, old, proposed, 1))
}

func TestBoardWritePlans(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("disposable Actions PostgreSQL only")
	}
	var replay []pgx.TraceQueryStartData
	for _, version := range []string{"048", "047"} {
		for _, state := range []string{"never", "control", "candidate", "jobs-100", "jobs-128", "jobs-240"} {
			if version == "047" && state != "jobs-128" && state != "control" {
				continue
			}
			auto := false
			name := fmt.Sprintf("%s/%t/%s", version, auto, state)
			t.Run(name, func(t *testing.T) {
				ctx := t.Context()
				s, err := Open(ctx, os.Getenv("DATABASE_URL"))
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				cfg := s.pool.Config()
				if cfg.ConnConfig.Host != "localhost" || cfg.ConnConfig.Database != "naukri247" {
					t.Fatal("expected local service")
				}
				names, err := fs.Glob(migrations.FS, "*.sql")
				if err != nil {
					t.Fatal(err)
				}
				installMigrationFixture(t, ctx, s, slices.DeleteFunc(names, func(n string) bool { return n[:3] > version }))
				defer cutoverExec(t, s, "DROP SCHEMA jobs CASCADE")
				if err := s.SyncSkills(ctx); err != nil {
					t.Fatal(err)
				}
				if !auto {
					cutoverExec(t, s, `ALTER TABLE jobs.jobs SET (autovacuum_enabled=false);
							ALTER TABLE jobs.job_sources SET (autovacuum_enabled=false);
							ALTER TABLE jobs.ready_matching SET (autovacuum_enabled=false)`)
				}
				if err := s.reset(ctx); err != nil {
					t.Fatal(err)
				}
				cutoverExec(t, s, "SET statement_timeout='200ms'; SET transaction_timeout='35s'")
				if state == "control" {
					// Reach eight occupied pages before a single refresh exceeds the diagnostic deadline.
					cutoverExec(t, s, "ALTER TABLE jobs.jobs SET (fillfactor=20)")
				} else if state != "never" {
					proposedMatchingLookup(t, s)
				}
				const statsSQL = `SELECT string_agg(relname||'='||reltuples||'/'||relpages,',' ORDER BY relname)
                        FROM pg_class WHERE relnamespace='jobs'::regnamespace AND relname IN ('jobs','job_sources','ready_matching','companies','boards')`
				const all = "ANALYZE jobs.jobs,jobs.job_sources,jobs.ready_matching,jobs.boards,jobs.companies"
				stats := cutoverText(t, s, statsSQL)
				p := &insertTrace{table: -1}
				if state != "never" && state != "candidate" {
					target, one, _ := strings.Cut(state, "-")
					sql := "ANALYZE jobs.jobs"
					switch target {
					case "all":
						sql = all
					case "sources":
						sql = "ANALYZE jobs.job_sources"
					case "both":
						sql = "ANALYZE jobs.jobs,jobs.job_sources"
					}

					p.observe = func(n int) {
						if state == "control" {
							if n > 40 || !strings.Contains(stats, "jobs=-1/0") || cutoverText(t, s, "SELECT (pg_relation_size('jobs.jobs')/8192)::text") != "8" {
								return
							}
						}
						if state == "control" || one != "" && fmt.Sprint(n-1) == one || one == "" && n%16 == 10 {
							cutoverExec(t, s, sql)
							stats = cutoverText(t, s, statsSQL)
						}
					}
				}
				cfg.MaxConns = 1
				cfg.ConnConfig.Tracer = p
				cfg.ConnConfig.OnNotice = p.notice
				pool, err := pgxpool.NewWithConfig(ctx, cfg)
				if err != nil {
					t.Fatal(err)
				}
				defer pool.Close()
				w := &Store{pool: pool, dict: s.dict, skillID: s.skillID, hook: s.hook}
				cutoverExec(t, w, `LOAD 'auto_explain'; SET auto_explain.log_nested_statements=on;
						SET auto_explain.log_analyze=on; SET auto_explain.log_buffers=on;
						SET auto_explain.log_timing=off; SET auto_explain.log_level=notice;
						SET auto_explain.log_min_duration='25ms'; SET statement_timeout='200ms'; SET transaction_timeout='35s'`)
				defer func() {
					for i, table := range []string{"jobs", "job_sources"} {
						writeEvidence(t, s, fmt.Sprintf("BOARD %s %s %s n=%d us=%v", name, table, stats, len(p.us[i]), p.us[i]))
						writeEvidence(t, s, fmt.Sprintf("NESTED %s %s %s", name, table, p.plan[i]))
						if (state != "control" && len(p.us[i]) != 400) || p.plan[i] == "" {
							t.Errorf("incomplete %s sample", table)
						} else if strings.Contains(p.plan[i], "actual rows=400.00 loops=400") {
							t.Errorf("%s: 400 full rescans for one affected ID", table)
						}
					}
				}()
				if version == "048" && state != "control" {
					vectorBoard(t, w, 400)
					// Full matching reads can suffer their own poor estimates.
					// Compare every typed record by key under the hostile statistics.
					requireWriterState(t, s, `SELECT count(*)=400 AND (SELECT complete FROM jobs.published_matching_status)
                        FROM jobs.ready_matching`)
					for id := 1; id <= 400; id++ {
						var ok bool
						if err := s.pool.QueryRow(ctx, `SELECT p IS NOT DISTINCT FROM r FROM jobs.matching_expected p
                            JOIN jobs.ready_matching r USING(id) WHERE p.id=$1`, id).Scan(&ok); err != nil || !ok {
							t.Fatalf("matching %d: %v %v", id, ok, err)
						}
					}
					if state == "never" || state == "candidate" {
						if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
							t.Fatalf("matching %+v %v", d, err)
						}
						cutoverExec(t, s, "UPDATE jobs.jobs SET title='Edited' WHERE id BETWEEN 1 AND 20")
						if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
							t.Fatalf("multi-key matching %+v %v", d, err)
						}
					}
					if len(replay) == 0 {
						replay = p.replay
					}
					return
				}
				if len(replay) != 800 {
					t.Fatal("missing paired 048 inserts")
				}
				company, board, err := w.EnsureBoard(ctx, "Acme", "vectors.test", "greenhouse", "vectors", "", "", "", true)
				if err != nil {
					t.Fatal(err)
				}
				tx, err := pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = tx.Rollback(ctx) }()
				var companyJob int64
				for i, q := range replay {
					sql := strings.NewReplacer(",date_fact)", ")", ",$40)", ")", ",$20)", ")", ",date_fact=excluded.date_fact", "").Replace(q.SQL)
					args := slices.Clone(q.Args[:len(q.Args)-1])
					if version == "048" {
						sql = q.SQL
						args = slices.Clone(q.Args)
					}
					if i%2 == 0 {
						args[0] = company
						err = tx.QueryRow(ctx, sql, args...).Scan(&companyJob)
					} else {
						args[0], args[1] = companyJob, board
						_, err = tx.Exec(ctx, sql, args...)
					}
					if err != nil {
						var pg *pgconn.PgError
						if state == "control" && errors.As(err, &pg) && pg.Code == "57014" && strings.Contains(pg.Where, "refresh_matching") && strings.Contains(stats, "jobs=0/8") {
							writeEvidence(t, s, "CONTROL "+name+" "+pg.Where)
							return
						}
						t.Fatal(err)
					}
				}
				if err := tx.Commit(ctx); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
