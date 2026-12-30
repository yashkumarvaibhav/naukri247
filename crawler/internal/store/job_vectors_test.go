package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

const (
	testModel  = "test-model"
	testRecipe = "test-recipe"
)

func vectorOf(seed byte) []byte { return bytes.Repeat([]byte{seed}, VectorSize) }

// vectorBoard stores n published jobs on one board and returns the input for later crawls.
func vectorBoard(t *testing.T, s *Store, n int) ApplyInput {
	t.Helper()
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "vectors.test", "greenhouse", "vectors", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse"}
	for i := range n {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://example.com/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.ExtractionVersion = p.ApplyURL, extract.Version-1
		p.Plain = "Required skills: Python and SQL. Minimum 3 years of experience. Opening " + id
		in.Postings = append(in.Postings, p)
	}
	if r, err := s.ApplyBoard(ctx, in); err != nil || r.New != n {
		t.Fatalf("seed: %+v %v", r, err)
	}
	return in
}

func fillVectors(t *testing.T, s *Store, seed byte) int {
	t.Helper()
	ctx := context.Background()
	ids, err := s.PendingVectors(ctx, testModel, testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	texts, err := s.VectorTexts(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	var vectors []JobVector
	for _, text := range texts {
		vectors = append(vectors, JobVector{ID: text.ID, Hash: text.Hash, Vector: vectorOf(seed)})
	}
	saved, err := s.SaveVectors(ctx, testModel, testRecipe, vectors)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

type vectorRow struct {
	revision int64
	vector   []byte
}

func readVectors(t *testing.T, s *Store, after int64) map[int64]vectorRow {
	t.Helper()
	rows, err := s.pool.Query(context.Background(),
		`SELECT job_id, revision, vector FROM jobs.published_job_vectors WHERE revision > $1 ORDER BY revision`, after)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]vectorRow{}
	for rows.Next() {
		var id int64
		var row vectorRow
		if err := rows.Scan(&id, &row.revision, &row.vector); err != nil {
			t.Fatal(err)
		}
		out[id] = row
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestJobVectorsFollowTheJobText(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	in := vectorBoard(t, s, 3)

	ids, err := s.PendingVectors(ctx, testModel, testRecipe)
	if err != nil || len(ids) != 3 || ids[0] < ids[2] {
		t.Fatalf("pending, newest first: %v %v", ids, err)
	}
	texts, err := s.VectorTexts(ctx, ids[:1])
	if err != nil || len(texts) != 1 || texts[0].Title != "Software Engineer" || !strings.Contains(texts[0].Text, "Opening 3") {
		t.Fatalf("texts: %+v %v", texts, err)
	}
	if n := fillVectors(t, s, 7); n != 3 {
		t.Fatalf("saved %d", n)
	}
	before := readVectors(t, s, 0)
	if len(before) != 3 {
		t.Fatalf("rows: %d", len(before))
	}

	// A crawl that finds the same text leaves every vector alone.
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if again := readVectors(t, s, 0); fmt.Sprint(again) != fmt.Sprint(before) {
		t.Fatal("an unchanged crawl touched the vectors")
	}

	// A new title or a new description clears the vector in the crawl's own transaction.
	stale, err := s.VectorTexts(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	in.Postings[0].Title = "Backend Engineer"
	in.Postings[1].Plain += " Kafka."
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	after := readVectors(t, s, 0)
	for _, id := range []int64{1, 2} {
		if after[id].vector != nil || after[id].revision <= before[3].revision {
			t.Errorf("job %d kept its vector or its revision: %v", id, after[id].revision)
		}
	}
	if !bytes.Equal(after[3].vector, vectorOf(7)) || after[3].revision != before[3].revision {
		t.Error("the unchanged job lost its vector")
	}

	// An answer for the old text is refused, and the job stays pending.
	var late []JobVector
	for _, text := range stale {
		late = append(late, JobVector{ID: text.ID, Hash: text.Hash, Vector: vectorOf(9)})
	}
	if n, err := s.SaveVectors(ctx, testModel, testRecipe, late); err != nil || n != 1 {
		t.Fatalf("late answers saved: %d %v", n, err)
	}
	if ids, err := s.PendingVectors(ctx, testModel, testRecipe); err != nil || len(ids) != 2 {
		t.Fatalf("pending after the change: %v %v", ids, err)
	}
	// One damaged text does not stop the others.
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET description = 'not gzip' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	if texts, err := s.VectorTexts(ctx, []int64{1, 2, 3}); err != nil || len(texts) != 2 || texts[0].ID != 3 || texts[1].ID != 1 {
		t.Fatalf("texts beside a damaged one: %+v %v", texts, err)
	}
	// The text goes back to what it was. The cleared row must still be filled again.
	in.Postings[0].Title = "Software Engineer"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if ids, err := s.PendingVectors(ctx, testModel, testRecipe); err != nil || len(ids) != 2 {
		t.Fatalf("pending after the old title came back: %v %v", ids, err)
	}

	// Another model or recipe makes everything pending, a deleted job takes its row along.
	if ids, err := s.PendingVectors(ctx, testModel, "next-recipe"); err != nil || len(ids) != 3 {
		t.Fatalf("pending for the next recipe: %v %v", ids, err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = 3`); err != nil {
		t.Fatal(err)
	}
	if _, kept := readVectors(t, s, 0)[3]; kept {
		t.Error("a deleted job kept its vector")
	}
}

func TestVectorRunStateCountsPublishedJobs(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	vectorBoard(t, s, 4)
	fillVectors(t, s, 1)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET title = 'Platform Engineer' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET tech_unsure = true WHERE id = 4`); err != nil {
		t.Fatal(err)
	}
	counts, err := s.FinishVectorRun(ctx, testModel, testRecipe)
	if err != nil || counts.Published != 3 || counts.WithVector != 2 {
		t.Fatalf("counts: %+v %v", counts, err)
	}
	var published, with int
	var fresh bool
	if err := s.pool.QueryRow(ctx, `SELECT published_jobs, jobs_with_vector, finished_at > now() - interval '1 minute'
		FROM jobs.published_job_vector_state WHERE model = $1 AND recipe = $2`, testModel, testRecipe).Scan(&published, &with, &fresh); err != nil {
		t.Fatal(err)
	}
	if published != 3 || with != 2 || !fresh {
		t.Fatalf("state: %d %d %t", published, with, fresh)
	}
	// Repeated runs keep one row.
	if _, err := s.FinishVectorRun(ctx, testModel, testRecipe); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_vector_state`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("state rows: %d %v", rows, err)
	}
}

// Since version 8 the stored-job update decodes HTML references in old titles. Only those jobs have
// a new text, so only their vectors go.
func TestStoredJobUpdateClearsOnlyCorrectedTitles(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	vectorBoard(t, s, 3)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET extraction_version = 7,
		title = CASE WHEN id = 2 THEN 'R&amp;D Engineer' ELSE title END`); err != nil {
		t.Fatal(err)
	}
	fillVectors(t, s, 7)
	before := readVectors(t, s, 0)
	if result, err := s.Reextract(ctx, false, false, 100); err != nil || result.Updated != 3 {
		t.Fatalf("stored-job update: %+v %v", result.Updated, err)
	}
	after := readVectors(t, s, 0)
	var title string
	if err := s.pool.QueryRow(ctx, `SELECT title FROM jobs.jobs WHERE id = 2`).Scan(&title); err != nil || title != "R&D Engineer" {
		t.Fatalf("title %q: %v", title, err)
	}
	if after[2].vector != nil || after[2].revision <= before[3].revision {
		t.Error("a corrected title kept the vector of the old one")
	}
	for _, id := range []int64{1, 3} {
		if !bytes.Equal(after[id].vector, vectorOf(7)) || after[id].revision != before[id].revision {
			t.Errorf("job %d lost its vector without a new text", id)
		}
	}
	if ids, err := s.PendingVectors(ctx, testModel, testRecipe); err != nil || len(ids) != 1 || ids[0] != 2 {
		t.Errorf("pending: %v %v", ids, err)
	}
}

// The stored-job update rewrites every job, usually without a new title or text. Then it must not
// clear a vector, take a revision or get slower. TestCompanyLadderCost runs this beside the count of
// its database trips, because CI prints that test's numbers.
var probeVectors bool

func measureStoredJobUpdateWithVectors(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	const n = 400
	vectorBoard(t, s, n)
	if saved := fillVectors(t, s, 5); saved != n {
		t.Fatalf("saved %d", saved)
	}
	before := fmt.Sprint(readVectors(t, s, 0))
	sequence := func() (value int64) {
		t.Helper()
		if err := s.pool.QueryRow(ctx, `SELECT last_value FROM jobs.job_vector_revision`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	start := sequence()

	var send time.Duration
	var a, b runtime.MemStats
	if probeVectors {
		ctx = context.WithValue(ctx, vectorProbeKey{}, &send)
	}
	run := func(trigger string) time.Duration {
		t.Helper()
		if _, err := s.pool.Exec(ctx, `ALTER TABLE jobs.jobs `+trigger+` TRIGGER job_vector_text_changed`); err != nil {
			t.Fatal(err)
		}
		if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET extraction_version = $1`, extract.Version-1); err != nil {
			t.Fatal(err)
		}
		if probeVectors {
			send = 0
			runtime.ReadMemStats(&a)
		}
		began := time.Now()
		result, err := s.Reextract(ctx, false, false, 100)
		if err != nil || result.Updated != n {
			t.Fatalf("stored-job update: %+v %v", result.Updated, err)
		}
		elapsed := time.Since(began)
		if probeVectors {
			runtime.ReadMemStats(&b)
			t.Logf("VRAW %s %d %d %d %d", trigger, elapsed.Microseconds(), send.Microseconds(), b.NumGC-a.NumGC, (b.PauseTotalNs-a.PauseTotalNs)/1000)
		}
		return elapsed
	}
	var without, with time.Duration
	if !probeVectors {
		run("ENABLE") // warm up
		without, with = run("DISABLE"), run("ENABLE")
		for range 2 {
			without, with = min(without, run("DISABLE")), min(with, run("ENABLE"))
		}

	} else {
		exec := func(sql string) {
			if _, err := s.pool.Exec(ctx, sql); err != nil {
				t.Fatal(err)
			}
		}
		stats := func() {
			var v string
			if err := s.pool.QueryRow(ctx, `select concat_ws('/',(select sum(autovacuum_count) from pg_stat_user_tables),(select sum(autoanalyze_count) from pg_stat_user_tables),num_timed,num_requested,(select n_dead_tup from pg_stat_user_tables where relid='jobs.jobs'::regclass)) from pg_stat_checkpointer`).Scan(&v); err != nil {
				t.Fatal(err)
			}
			t.Log("VSTAT", v)
		}
		plans := func() {
			for _, q := range []string{"UPDATE jobs.job_vectors SET vector=NULL WHERE job_id=1 AND vector IS NOT NULL", "UPDATE jobs.jobs SET title=title WHERE id=1", "UPDATE jobs.job_search SET seniority=seniority WHERE job_id=1", "DELETE FROM jobs.job_skills WHERE job_id=1"} {
				rows, err := s.pool.Query(ctx, "EXPLAIN "+q)
				if err != nil {
					t.Fatal(err)
				}
				for rows.Next() {
					var line string
					if err := rows.Scan(&line); err != nil {
						t.Fatal(err)
					}
					t.Log("VPLAN", line)
				}
				if err := rows.Err(); err != nil {
					t.Fatal(err)
				}
			}
		}
		obs, err := s.pool.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer obs.Release()
		sample := func(mode string) time.Duration {
			stop := make(chan struct{})
			done := make(chan map[string]int, 1)
			go func() {
				m := map[string]int{}
				for {
					select {
					case <-stop:
						done <- m
						return
					case <-time.After(5 * time.Millisecond):
						var w string
						if err := obs.QueryRow(ctx, `select coalesce(string_agg(coalesce(wait_event_type||'/'||wait_event,'running'),','),'idle') from pg_stat_activity where datname=current_database() and pid<>pg_backend_pid() and state='active'`).Scan(&w); err != nil {
							w = "error"
						}
						m[w]++
					}
				}
			}()
			defer func() { close(stop); t.Log("VWAIT", <-done); stats() }()
			return run(mode)
		}
		plans()
		stats()
		sample("ENABLE")
		for phase := range 4 {
			switch phase {
			case 1:
				exec("ANALYZE jobs.jobs, jobs.job_search, jobs.job_skills, jobs.job_vectors")
			case 2:
				exec("VACUUM ANALYZE jobs.jobs, jobs.job_search, jobs.job_skills, jobs.job_vectors")
			case 3:
				exec(`ALTER TRIGGER job_vector_text_changed ON jobs.jobs RENAME TO original_vector_probe;
                ALTER TABLE jobs.jobs DISABLE TRIGGER original_vector_probe;
                CREATE FUNCTION jobs.slow_probe() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_sleep(0.003); RETURN NULL; END $$;
                CREATE TRIGGER job_vector_text_changed AFTER UPDATE OF title,description_hash ON jobs.jobs FOR EACH ROW EXECUTE FUNCTION jobs.slow_probe()`)
			}
			plans()
			var off, on []time.Duration
			pairs := 8
			if phase == 3 {
				pairs = 4
			}
			for i := range pairs {
				if i%2 == 0 {
					off = append(off, sample("DISABLE"))
					on = append(on, sample("ENABLE"))
				} else {
					on = append(on, sample("ENABLE"))
					off = append(off, sample("DISABLE"))
				}
			}
			slices.Sort(off)
			slices.Sort(on)
			mid := func(v []time.Duration) time.Duration { return (v[len(v)/2-1] + v[len(v)/2]) / 2 }
			t.Logf("VPHASE %d %v %v failed=%t", phase, mid(off), mid(on), mid(on) > mid(off)+mid(off)/2)
			if phase == 0 {
				without, with = mid(off), mid(on)
			}
			if phase == 3 {
				exec(`DROP TRIGGER job_vector_text_changed ON jobs.jobs; DROP FUNCTION jobs.slow_probe(); ALTER TRIGGER original_vector_probe ON jobs.jobs RENAME TO job_vector_text_changed; ALTER TABLE jobs.jobs ENABLE TRIGGER job_vector_text_changed`)
				if mid(on) <= mid(off)+mid(off)/2 {
					t.Error("missed slow trigger")
				}
			}
		}
	}
	if with > without+without/2 {
		t.Errorf("the stored-job update got slower")
	}
	t.Logf("stored-job update of %d jobs: %s without the trigger, %s with it", n, without.Round(time.Millisecond), with.Round(time.Millisecond))

	if after := fmt.Sprint(readVectors(t, s, 0)); after != before {
		t.Error("the stored-job update changed vectors or revisions")
	}
	if end := sequence(); end != start {
		t.Errorf("the stored-job update used %d revisions", end-start)
	}
	calls := func(set string) bool {
		t.Helper()
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		rows, err := tx.Query(ctx, `EXPLAIN (ANALYZE, TIMING OFF) UPDATE jobs.jobs SET `+set)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		fired := false
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			fired = fired || strings.Contains(line, "job_vector_text_changed")
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return fired
	}
	if calls(`details = details, extraction_version = extraction_version, updated_at = now()`) {
		t.Error("the trigger runs for columns it does not watch")
	}
	if calls(`title = title, description_hash = description_hash`) {
		t.Error("the trigger runs for equal values")
	}
	if !calls(`title = title || ' II'`) {
		t.Error("the trigger misses a new title")
	}
}

func TestVectorViewsAreTheOnlyAPIAccess(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN
		IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DROP SCHEMA IF EXISTS jobs CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sql     string
		allowed bool
	}{
		{`SELECT job_id, model, recipe, revision, vector FROM jobs.published_job_vectors`, true},
		{`SELECT finished_at, published_jobs, jobs_with_vector, levels_finished_at, level_published_jobs, jobs_with_level FROM jobs.published_job_vector_state`, true},
		{`SELECT 1 FROM jobs.job_vectors`, false},
		{`SELECT role_labels FROM jobs.published_matching_jobs`, true},
		{`SELECT 1 FROM jobs.job_roles`, false},
		{`SELECT 1 FROM jobs.publication_candidates`, false},
		{`SELECT 1 FROM jobs.hidden_tech_roles`, false},
		{`SELECT 1 FROM jobs.hidden_tech_picks`, false},
		{`UPDATE jobs.hidden_tech SET enabled=true`, false},
		{`SELECT 1 FROM jobs.job_vector_state`, false},
		{`SELECT nextval('jobs.job_vector_revision')`, false},
		{`SELECT jobs.job_text_hash('a', '\x00')`, false},
		{`DELETE FROM jobs.published_job_vectors`, false}, // a view with a join takes no writes at all
		{`DELETE FROM jobs.published_job_vector_state`, false},
	} {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, tc.sql)
		_ = tx.Rollback(ctx)
		var pg *pgconn.PgError
		if tc.allowed && err != nil || !tc.allowed && (!errors.As(err, &pg) || pg.Code != "42501" && pg.Code != "55000") {
			t.Errorf("%s: %v", tc.sql, err)
		}
	}
}

// The API may read the vectors of jobs the site shows, and nothing of the others but the news
// that a vector is gone.
func TestHiddenJobsShowOnlyThatTheirVectorIsGone(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	in := vectorBoard(t, s, 3)
	fillVectors(t, s, 7)
	manifest := HoldManifest{BatchID: "vector-hold", Jobs: []HoldJob{{JobID: 1, Action: "hold", Reason: "synthetic hold"}}}
	plan, err := s.PlanPublicationHolds(ctx, manifest)
	if err != nil || len(plan.Jobs) != 1 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	manifest.Jobs[0].Basis = &plan.Jobs[0].Basis
	if _, err := s.ApplyPublicationHolds(ctx, manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET tech_unsure = true WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	hidden := readVectors(t, s, 0)
	if len(hidden) != 3 || hidden[1].vector != nil || hidden[2].vector != nil || !bytes.Equal(hidden[3].vector, vectorOf(7)) {
		t.Fatalf("vectors while two jobs are hidden: 1=%d 2=%d 3=%d bytes", len(hidden[1].vector), len(hidden[2].vector), len(hidden[3].vector))
	}

	// The text changes while the job is hidden. A reader learns that right away, not only when the
	// job is back.
	highest := max(hidden[1].revision, hidden[2].revision, hidden[3].revision)
	in.Postings[0].Title = "Backend Engineer"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if news := readVectors(t, s, highest); len(news) != 1 || news[1].revision == 0 || news[1].vector != nil {
		t.Fatalf("news about the hidden job: %+v", news)
	}
	if _, err := s.RollbackPublicationHolds(ctx, "vector-hold"); err != nil {
		t.Fatal(err)
	}
	if back := readVectors(t, s, 0); back[1].vector != nil {
		t.Error("a job came back with the vector of its old text")
	}
	// Unchanged while it was hidden: the vector is right again.
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET tech_unsure = false WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	if back := readVectors(t, s, 0); !bytes.Equal(back[2].vector, vectorOf(7)) {
		t.Error("an unchanged job came back without its vector")
	}
}

// Neither a crawl nor an active search should leave other clients queued behind 039.
func TestVectorMigrationGivesUpQuickly(t *testing.T) {
	t.Run("crawl", func(t *testing.T) {
		checkVectorMigrationWait(t, "LOCK TABLE jobs.jobs IN ROW EXCLUSIVE MODE")
	})
	t.Run("matching reader", func(t *testing.T) {
		// Keep the ordinary search's AccessShareLock until the transaction ends.
		checkVectorMigrationWait(t, "SELECT id, title FROM jobs.published_matching_jobs LIMIT 1")
	})
}

func checkVectorMigrationWait(t *testing.T, statement string) {
	t.Helper()
	ctx := context.Background()
	s := testStore(t)
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	// Dropping just the new tables would leave the new column in the matching view.
	installMigrationFixture(t, ctx, s, slices.DeleteFunc(names, func(name string) bool {
		return name >= "039"
	}))
	t.Cleanup(func() {
		if err := s.Migrate(ctx); err != nil {
			t.Error(err)
		}
	})
	holder, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	if _, err := holder.Exec(ctx, statement); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	limited, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	err = s.Migrate(limited)
	if err == nil || !strings.Contains(err.Error(), "migration 039 changed nothing") || !strings.Contains(err.Error(), "Run migrate again") {
		t.Fatalf("after %s: %v", time.Since(began).Round(time.Millisecond), err)
	}
	// Allow for the runner's migration ledger reads and CI scheduling around the 2s lock wait.
	if took := time.Since(began); took < 1900*time.Millisecond || took > 4*time.Second {
		t.Fatalf("expected a two-second lock timeout, took %s", took)
	}
	const state = `SELECT to_regclass('jobs.job_vectors') IS NOT NULL,
		to_regclass('jobs.job_vector_state') IS NOT NULL,
		to_regclass('jobs.published_job_vectors') IS NOT NULL,
		to_regclass('jobs.published_job_vector_state') IS NOT NULL,
		to_regprocedure('jobs.job_text_hash(text,bytea)') IS NOT NULL,
		to_regprocedure('jobs.clear_job_vector()') IS NOT NULL,
		to_regclass('jobs.job_vector_revision') IS NOT NULL,
		EXISTS (SELECT 1 FROM jobs.schema_migrations WHERE version = '039'),
		EXISTS (SELECT 1 FROM pg_attribute WHERE attrelid = 'jobs.published_matching_jobs'::regclass
			AND attname = 'text_version' AND NOT attisdropped),
		EXISTS (SELECT 1 FROM pg_trigger WHERE tgrelid = 'jobs.jobs'::regclass
			AND tgname = 'job_vector_text_changed')`
	check := func(want bool) {
		t.Helper()
		var table, counts, vectorsView, stateView, hash, clear, sequence, recorded, column, trigger bool
		if err := s.pool.QueryRow(ctx, state).Scan(&table, &counts, &vectorsView, &stateView, &hash, &clear, &sequence, &recorded, &column, &trigger); err != nil {
			t.Fatal(err)
		}
		if counts != want || vectorsView != want || stateView != want || hash != want || clear != want {
			t.Fatalf("want all %t: state=%t vector view=%t state view=%t hash=%t clear=%t", want, counts, vectorsView, stateView, hash, clear)
		}
		if table != want || sequence != want || recorded != want || column != want || trigger != want {
			t.Fatalf("want all %t: table=%t sequence=%t recorded=%t column=%t trigger=%t", want, table, sequence, recorded, column, trigger)
		}
	}
	check(false)
	if _, err := s.pool.Exec(ctx, "SELECT id, title FROM jobs.published_matching_jobs LIMIT 1"); err != nil {
		t.Fatalf("old view is unusable after lock timeout: %v", err)
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("second try: %v", err)
	}
	check(true)
	if _, err := s.pool.Exec(ctx, "SELECT id, title, text_version FROM jobs.published_matching_jobs LIMIT 1"); err != nil {
		t.Fatalf("upgraded view is unusable after retry: %v", err)
	}
}
