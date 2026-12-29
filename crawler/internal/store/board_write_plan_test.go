package store

import (
	"context"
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
		sample := n == 8 || n == 16 || n == 64 || n == 256 || n == 400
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

func TestBoardWritePlans(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("disposable Actions PostgreSQL only")
	}
	var replay []pgx.TraceQueryStartData
	for _, version := range []string{"048", "047"} {
		for _, state := range []string{"never", "during-1", "during-8", "during-40", "during-100", "during-jobs", "during-sources", "during-both", "tiny", "tiny-truncated", "small-truncated", "during-tiny", "during-no-index"} {
			if version == "047" && (state == "never" || state == "during-no-index") {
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
				if strings.Contains(state, "tiny") || state == "small-truncated" {
					cutoverExec(t, s, "SET statement_timeout='45s'")
					count := 40
					if strings.Contains(state, "tiny") {
						count = 1
					}
					cutoverExec(t, s, `INSERT INTO jobs.companies(name,domain) VALUES ('Other','other.test');
							INSERT INTO jobs.boards(company_id,platform,token) VALUES(1,'greenhouse','other')`)
					if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
							content_hash,description_hash,apply_url)
							SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
							'x','x','https://other.test/jobs/'||i FROM generate_series(1,$1::int) i`, count); err != nil {
						t.Fatal(err)
					}
					cutoverExec(t, s, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,content_hash,last_seen_at)
							SELECT id,1,id::text,title,apply_url,content_hash,now() FROM jobs.jobs`)
				}
				if state == "during-no-index" {
					cutoverExec(t, s, "DROP INDEX jobs.jobs_creation_day")
				}
				const statsSQL = `SELECT string_agg(relname||'='||reltuples||'/'||relpages,',' ORDER BY relname)
                        FROM pg_class WHERE relnamespace='jobs'::regnamespace AND relname IN ('jobs','job_sources','ready_matching','companies','boards')`
				const all = "ANALYZE jobs.jobs,jobs.job_sources,jobs.ready_matching,jobs.boards,jobs.companies"
				if state == "tiny" || strings.HasSuffix(state, "truncated") {
					cutoverExec(t, s, all)
					if state != "tiny" {
						if err := s.reset(ctx); err != nil {
							t.Fatal(err)
						}
					}
				}
				stats := cutoverText(t, s, statsSQL)
				p := &insertTrace{table: -1}
				if strings.HasPrefix(state, "during-") {
					at, sql := 8, all
					switch state {
					case "during-1":
						at = 1
					case "during-40":
						at = 40
					case "during-100":
						at = 100
					case "during-jobs":
						sql = "ANALYZE jobs.jobs"
					case "during-sources":
						sql = "ANALYZE jobs.job_sources"
					case "during-both":
						sql = "ANALYZE jobs.jobs,jobs.job_sources"
					}
					p.observe = func(n int) {
						if n == at+1 {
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
						SET auto_explain.log_min_duration='25ms'; SET statement_timeout='300ms'; SET transaction_timeout='50s'`)
				defer func() {
					for i, table := range []string{"jobs", "job_sources"} {
						writeEvidence(t, s, fmt.Sprintf("BOARD %s %s %s n=%d us=%v", name, table, stats, len(p.us[i]), p.us[i]))
						writeEvidence(t, s, fmt.Sprintf("NESTED %s %s %s", name, table, p.plan[i]))
						if len(p.us[i]) != 400 || p.plan[i] == "" {
							t.Errorf("incomplete %s sample", table)
						}
					}
				}()
				if version == "048" {
					vectorBoard(t, w, 400)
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
					if i%2 == 0 {
						args[0] = company
						if err := tx.QueryRow(ctx, sql, args...).Scan(&companyJob); err != nil {
							t.Fatal(err)
						}
					} else {
						args[0], args[1] = companyJob, board
						if _, err := tx.Exec(ctx, sql, args...); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := tx.Commit(ctx); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
