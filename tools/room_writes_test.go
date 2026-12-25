// Copied into crawler/internal/store only for the manual writes benchmark.
package store

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type writeFixture struct {
	*Store
	t                              *testing.T
	size                           int
	on                             bool
	confirm, changed, fresh, empty ApplyInput
}

func (f *writeFixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(f.t.Context(), sql, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *writeFixture) board(name string, n int) ApplyInput {
	company, board, err := f.EnsureBoard(f.t.Context(), name, name+".test", "greenhouse", name, "", "", "", true)
	if err != nil {
		f.t.Fatal(err)
	}
	in := ApplyInput{CompanyID: company, BoardID: board, Company: name, Platform: "greenhouse"}
	for i := range n {
		key := fmt.Sprintf("%s-%d", name, i)
		p := sample(key, "https://example.test/"+key, key)
		p.ApplyNorm = p.ApplyURL
		p.Plain += " Opening " + key
		in.Postings = append(in.Postings, p)
	}
	return in
}

func newWriteFixture(t *testing.T, dsn string, size int, on bool) *writeFixture {
	t.Setenv("DATABASE_URL", dsn)
	s := testStore(t)
	// Force the transaction counters to flush from the same backend that committed.
	cfg := s.pool.Config()
	cfg.MaxConns = 1
	s.pool.Close()
	var err error
	s.pool, err = pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	f := &writeFixture{Store: s, t: t, size: size, on: on}
	f.exec("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES")
	f.confirm = f.board("confirm", 800)
	f.changed = f.board("edited", 300)
	f.fresh = f.board("new", 200)
	f.empty = f.board("empty", 0)
	f.empty.NotModified = true
	filler := f.board("filler", 0)
	for _, in := range []ApplyInput{f.confirm, f.changed} {
		if r, err := f.ApplyBoard(t.Context(), in); err != nil || r.New != len(in.Postings) {
			t.Fatalf("seed %+v: %v", r, err)
		}
	}
	f.confirm.NotModified, f.confirm.Postings = true, nil
	f.exec(`INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,
		subdomains,description_hash,content_hash,details)
		SELECT $1,'Senior Backend Software Engineer '||n,'onsite','full-time','{IN}',
			'{software_it}','{backend}','','','{"skills_required":{"value":["Java","Python","SQL"]}}'
		FROM generate_series(1101,$2::int) n`, filler.CompanyID, size)
	f.exec(`INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at,requisition_id,apply_url_norm)
		SELECT id,$1,id::text,content_hash,now(),'ref-'||id,'https://example.test/filler/'||id FROM jobs.jobs WHERE company_id=$2`, filler.BoardID, filler.CompanyID)
	f.exec(`INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector)
		SELECT id,'test-model','test-recipe',jobs.job_text_hash(title,description_hash),
		decode(repeat(md5(id::text),24),'hex') FROM jobs.jobs WHERE id BETWEEN 1101 AND 3100`)
	f.exec("ANALYZE jobs.jobs,jobs.job_sources,jobs.job_roles,jobs.job_vectors,jobs.boards,jobs.companies,jobs.ready_matching")
	var rows int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM jobs.published_ready_matching_jobs").Scan(&rows); err != nil || rows != size {
		t.Fatalf("seed expected %d, got %d: %v", size, rows, err)
	}
	if !on {
		f.triggers(false)
	}
	return f
}

// Swap the two databases halfway through. Leave 039/040 and FK triggers alone.
func (f *writeFixture) triggers(on bool) {
	action := "DISABLE"
	if on {
		action = "ENABLE"
	}
	f.exec(`DO $$ DECLARE r record; BEGIN
		FOR r IN SELECT tgrelid::regclass AS tbl,tgname FROM pg_trigger
			WHERE tgfoid='jobs.refresh_matching()'::regprocedure LOOP
			EXECUTE format('ALTER TABLE %s ` + action + ` TRIGGER %I',r.tbl,r.tgname);
		END LOOP;
	END $$`)
	f.on = on
	if on {
		// Reconcile the deliberate changes made in the off arm outside the timing.
		if _, err := f.CheckMatching(f.t.Context(), true); err != nil {
			f.t.Fatal(err)
		}
	}
}

// Updates and deletes create obsolete heap versions. This is independent of
// pruning, unlike the live n_dead_tup estimate sampled in the vacuum probe.
func (f *writeFixture) counts() [4]int64 {
	f.exec("SELECT pg_stat_force_next_flush()")
	var n [4]int64
	err := f.pool.QueryRow(f.t.Context(), `SELECT n_tup_ins,n_tup_upd,n_tup_del,
		(SELECT n_tup_upd FROM pg_stat_user_tables WHERE relid='jobs.job_sources'::regclass)
		FROM pg_stat_user_tables WHERE relid='jobs.ready_matching'::regclass`).Scan(&n[0], &n[1], &n[2], &n[3])
	if err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f *writeFixture) run(name string, round int) float64 {
	ctx := f.t.Context()
	var in ApplyInput
	switch name {
	case "empty":
		in = f.empty
	case "confirm":
		in = f.confirm
	case "tomorrow":
		f.exec("UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day' WHERE board_id=$1", f.confirm.BoardID)
		in = f.confirm
	case "edit", "editday":
		if name == "editday" {
			f.exec("UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day' WHERE board_id=$1", f.changed.BoardID)
		}
		in = f.changed
		in.Postings = slices.Clone(in.Postings)
		for i := range 100 {
			in.Postings[i].Plain += fmt.Sprintf(" revision %d", round)
		}
	case "new":
		in = f.fresh
	case "role":
		f.exec("DELETE FROM jobs.job_roles")
	}
	before := f.counts()
	start := time.Now()
	if name == "role" {
		if n, err := f.RefreshRoles(ctx, testModel, testRecipe); err != nil || n != 2000 {
			f.t.Fatalf("role writes %d: %v", n, err)
		}
	} else {
		r, err := f.ApplyBoard(ctx, in)
		if err != nil || (name == "new" && r.New != 200) || ((name == "edit" || name == "editday") && (r.Updated != 100 || r.Unchanged != 200)) {
			f.t.Fatalf("%s %+v: %v", name, r, err)
		}
	}
	ms := float64(time.Since(start)) / 1e6
	after := f.counts()
	for i := range after {
		after[i] -= before[i]
	}
	if (name == "confirm" || name == "tomorrow") && after[3] != 800 {
		f.t.Fatalf("expected 800 confirmations, got %v", after)
	}
	want := [3]int64{}
	if f.on {
		switch name {
		case "tomorrow":
			want[1] = 800
		case "edit", "editday":
			want[0], want[2] = 100, 100
			if name == "editday" {
				want[1] = 300
			}
		case "new":
			want[0] = 200
		case "role":
			want[0], want[2] = 2000, 2000
		}
	}
	if [3]int64(after[:3]) != want {
		f.t.Fatalf("case=%s on=%t projection writes %v want %v", name, f.on, after[:3], want)
	}
	f.t.Logf("WRITE size=%d case=%s round=%d on=%t ms=%.3f ins=%d upd=%d del=%d sources=%d", f.size, name, round, f.on, ms, after[0], after[1], after[2], after[3])
	if name == "new" {
		f.exec("DELETE FROM jobs.jobs WHERE company_id=$1", in.CompanyID)
	}
	return ms
}

func writeMedian(values []float64) float64 {
	slices.Sort(values)
	return (values[len(values)/2-1] + values[len(values)/2]) / 2
}

func (f *writeFixture) vacuum() {
	// Start at a known clean point, then let stock autovacuum handle a burst
	// over its threshold. No manual vacuum or setting changes after the burst.
	f.exec("ANALYZE jobs.ready_matching")
	var threshold int
	var settings string
	err := f.pool.QueryRow(f.t.Context(), `SELECT (current_setting('autovacuum_vacuum_threshold')::int+
		reltuples*current_setting('autovacuum_vacuum_scale_factor')::float)::int,
		concat_ws('/',current_setting('autovacuum'),current_setting('autovacuum_naptime'),
		current_setting('autovacuum_vacuum_threshold'),current_setting('autovacuum_vacuum_scale_factor'))
		FROM pg_class WHERE oid='jobs.ready_matching'::regclass`).Scan(&threshold, &settings)
	if err != nil {
		f.t.Fatal(err)
	}
	stats := func() (int64, int64) {
		f.exec("SELECT pg_stat_force_next_flush()")
		var runs, dead int64
		if err := f.pool.QueryRow(f.t.Context(), `SELECT autovacuum_count,n_dead_tup FROM pg_stat_user_tables
			WHERE relid='jobs.ready_matching'::regclass`).Scan(&runs, &dead); err != nil {
			f.t.Fatal(err)
		}
		return runs, dead
	}
	f.exec("UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day' WHERE job_id<=$1", threshold+1000)
	f.exec("VACUUM ANALYZE jobs.ready_matching")
	base, _ := stats()
	f.exec("UPDATE jobs.job_sources SET last_seen_at=now() WHERE job_id<=$1", threshold+1000)
	start := time.Now()
	runs, peak := stats()
	dead := peak
	// A vacuum started during setup can finish just as the burst commits.
	// Do not count that as cleanup while the burst is still visible.
	for (runs <= base || dead > int64(threshold)) && time.Since(start) < 130*time.Second {
		time.Sleep(2 * time.Second)
		runs, dead = stats()
	}
	f.t.Logf("VACUUM size=%d settings=%s threshold=%d burst=%d before=%d after=%d runs=%d seconds=%.2f", f.size, settings, threshold, threshold+1000, peak, dead, runs-base, time.Since(start).Seconds())
}

func TestMeasureMatchingWrites(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if !strings.HasSuffix(dsn, "@127.0.0.1:5432/naukri247_test?sslmode=disable") || os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Fatal("CI fixture only")
	}
	for _, size := range []int{10000, 100000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			fixture := func(mode string) string {
				return strings.Replace(dsn, "/naukri247_test?", fmt.Sprintf("/room_%s_%d?", mode, size), 1)
			}
			control := newWriteFixture(t, fixture("off"), size, false)
			live := newWriteFixture(t, fixture("on"), size, true)
			cases := []string{"empty", "confirm", "tomorrow", "edit", "editday", "new", "role"}
			off, on := map[string][]float64{}, map[string][]float64{}
			for phase := range 2 {
				if phase == 1 {
					live.triggers(false)
					control.triggers(true)
					control, live = live, control
				}
				for _, name := range cases {
					for round := 0; round <= 3; round++ {
						pair := []*writeFixture{control, live}
						if (phase+round)%2 == 1 {
							slices.Reverse(pair)
						}
						for _, f := range pair {
							ms := f.run(name, phase*4+round)
							if round == 0 {
								continue
							}
							if f.on {
								on[name] = append(on[name], ms)
							} else {
								off[name] = append(off[name], ms)
							}
						}
					}
				}
				if d, err := live.CheckMatching(t.Context(), false); err != nil || d.Total() != 0 || !d.Complete {
					t.Fatalf("phase %d divergence %+v %v", phase, d, err)
				}
			}
			for _, name := range cases {
				t.Logf("MEDIAN size=%d case=%s off=%.3f on=%.3f", size, name, writeMedian(off[name]), writeMedian(on[name]))
			}
			for range 3 {
				start := time.Now()
				d, err := live.CheckMatching(t.Context(), true)
				if err != nil || d.Total() != 0 || !d.Complete {
					t.Fatalf("divergence %+v %v", d, err)
				}
				t.Logf("CHECK size=%d ms=%.3f diff=%d", size, float64(time.Since(start))/1e6, d.Total())
			}
			live.vacuum()
		})
	}
}
