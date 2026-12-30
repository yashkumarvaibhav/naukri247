package store

import (
	"context"
	"encoding/json"
	"io/fs"
	"math"
	"net"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/roles"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

func TestRoleRefresh(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	in := vectorBoard(t, s, 3)
	table, err := roles.Load()
	if err != nil {
		t.Fatal(err)
	}
	if VectorSize != roles.Dimensions {
		t.Fatal("wrong vector dimensions")
	}
	refresh := func(want int) {
		t.Helper()
		if n, err := s.refreshRoles(ctx, testModel, testRecipe, table); err != nil || n != want {
			t.Fatalf("wrote %d want %d: %v", n, want, err)
		}
	}
	refresh(0)
	fillVectors(t, s, 7)
	refresh(3)
	refresh(0)
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.job_roles SET job_level=NULL WHERE job_id=1"); err != nil {
		t.Fatal(err)
	}
	refresh(1)
	refresh(0)
	var levels int
	if err := s.pool.QueryRow(ctx, "SELECT count(job_level) FROM jobs.published_matching_jobs").Scan(&levels); err != nil || levels != 3 {
		t.Fatalf("levels %d: %v", levels, err)
	}
	original := table.Version
	table.Version = "replacement"
	refresh(3)
	refresh(0)
	if counts, n, err := s.CheckVectorsAndRoles(ctx, testModel, testRecipe); err != nil || counts.WithVector != 3 || n != 0 {
		t.Fatalf("outdated labels counted %+v %d: %v", counts, n, err)
	}
	table.Version = original
	refresh(3)
	for _, stmt := range []string{
		`UPDATE jobs.jobs SET subdomains='{backend}' WHERE id=1`,
		`UPDATE jobs.jobs SET experience_min=12,experience_max=NULL,seniority='lead/staff' WHERE id=1`,
		`UPDATE jobs.jobs SET details=details||'{"skills_duties":{"value":["Kubernetes","Kubernetes"]}}' WHERE id=2`,
	} {
		if _, err := s.pool.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
		refresh(1)
	}
	var stale roleChange
	if err := s.pool.QueryRow(ctx, `SELECT j.id,j.xmin::text,v.revision FROM jobs.jobs j JOIN jobs.job_vectors v ON j.id=v.job_id WHERE j.id=1`).Scan(&stale.id, &stale.xmin, &stale.revision); err != nil {
		t.Fatal(err)
	}
	stale.Best = "none"
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.job_roles SET best='none',labels=NULL WHERE job_id=1;
 UPDATE jobs.job_roles SET best='backend',labels='{backend}' WHERE job_id>1`); err != nil {
		t.Fatal(err)
	}
	if counts, n, err := s.CheckVectorsAndRoles(ctx, testModel, testRecipe); err != nil || n != 2 || counts.Published != 3 || counts.WithVector != 3 {
		t.Fatalf("with labels %d: %v", n, err)
	}
	in.Postings[0].Title = "Backend Engineer"
	in.Postings[1].Plain += " Kafka."
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if n, err := s.saveRoles(ctx, table.Version, []roleChange{stale}); err != nil || n != 0 {
		t.Fatalf("stale write %d: %v", n, err)
	}
	var rows, labeled int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.job_roles), count(role_labels), count(job_level)
 FROM jobs.published_matching_jobs`).Scan(&rows, &labeled, &levels); err != nil || rows != 1 || labeled != 1 || levels != 1 {
		t.Fatalf("rows %d labeled %d levels %d: %v", rows, labeled, levels, err)
	}
}

// Exercise the full database pass in the existing verbose cost suite.
func measureRoleRefresh(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2))
	s := testStore(t)
	ctx := context.Background()
	_, err := s.pool.Exec(ctx, `
 SELECT pg_advisory_xact_lock(247,13);
 INSERT INTO jobs.companies(name,domain) VALUES('Fixture','roles.test');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,description_hash,content_hash,details)
 SELECT 1,'Senior Backend Software Engineer '||n,'onsite','full-time','{IN}','{software_it}','{backend}',
 ''::bytea,''::bytea,'{"skills_required":{"value":["Java","Python","SQL"]},"skills_preferred":{"value":["Kafka"]},"skills_duties":{"value":["Go","Docker"]}}'
 FROM generate_series(1,20000) n;
 INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector)
 SELECT id,'test-model','test-recipe',jobs.job_text_hash(title,description_hash),decode(repeat(md5(id::text),24),'hex') FROM jobs.jobs;
 ANALYZE jobs.jobs; ANALYZE jobs.job_vectors;`)
	if err != nil {
		t.Fatal(err)
	}
	confirmFixtureJobs(t, s, 1)
	if _, err := s.pool.Exec(ctx, `ANALYZE jobs.jobs, jobs.companies, jobs.apply_link_overrides, jobs.job_moderation,
 jobs.job_sources, jobs.board_quarantine, jobs.boards, jobs.last_checked_backfill,
 jobs.publication_holds, jobs.job_vectors, jobs.job_roles`); err != nil {
		t.Fatal(err)
	}

	// Count only refresh traffic. Keep fixture setup and HiddenTech on the original pool.
	cfg := s.pool.Config()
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
	worker := &Store{pool: pool}
	// Allow cold prepares, transaction control and dozens of batches, but
	// reject a round trip per job regardless of runner speed.
	const maxTrips = 100
	const hangLimit = 60 * time.Second
	for _, want := range []int{20000, 0} {
		trips.Store(0)
		start := time.Now()
		limited, cancel := context.WithTimeout(ctx, hangLimit)
		n, err := worker.RefreshRoles(limited, testModel, testRecipe)
		cancel()
		elapsed := time.Since(start)
		got := trips.Load()
		t.Logf("role and level refresh jobs=20000 GOMAXPROCS=2 writes=%d elapsed=%s trips=%d", n, elapsed, got)
		if err != nil || n != want || elapsed > hangLimit {
			t.Fatalf("expected %d writes within %s, got %d: %v", want, hangLimit, n, err)
		}
		if got == 0 || got > maxTrips {
			t.Fatalf("refresh used %d database round trips, expected 1..%d", got, maxTrips)
		}
	}
	t.Run("HiddenTech", func(t *testing.T) { measureHiddenTech(t, s) })
	t.Run("RoleTable40K", func(t *testing.T) { measureRoleTable40K(t, s) })
}

func TestRoleMigrationLeavesOldReadersWorking(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, ctx, s, slices.DeleteFunc(names, func(name string) bool { return name >= "040" }))
	t.Cleanup(func() {
		if err := s.Migrate(ctx); err != nil {
			t.Error(err)
		}
	})
	const oldRead = "SELECT id, subdomains, text_version FROM jobs.published_matching_jobs LIMIT 1"
	holder, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	if _, err := holder.Exec(ctx, oldRead); err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	err = s.Migrate(limited)
	if err == nil || !strings.Contains(err.Error(), "migration 040 changed nothing") {
		t.Fatalf("expected 040 timeout: %v", err)
	}
	var clean bool
	if err := s.pool.QueryRow(ctx, "SELECT to_regclass('jobs.job_roles') IS NULL").Scan(&clean); err != nil || !clean {
		t.Fatalf("partial migration: %v", err)
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, oldRead); err != nil {
		t.Fatal(err)
	}
}

// An old crawler updates only the job. The 039 and 040 triggers have to agree
// inside the transaction, including when that transaction rolls back.
func TestRoleInvalidationRollsBackWithText(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 2)
	fillVectors(t, s, 5)
	if n, err := s.RefreshRoles(ctx, testModel, testRecipe); err != nil || n != 2 {
		t.Fatalf("fill %d: %v", n, err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockJobWrites(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
 UPDATE jobs.jobs SET title='New title' WHERE id=1;
 UPDATE jobs.jobs SET description_hash=sha256('new'::bytea) WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	const counts = `SELECT count(v.vector),count(r.job_level) FROM jobs.job_vectors v
 LEFT JOIN jobs.job_roles r ON r.job_id=v.job_id`
	var vectors, labels int
	if err := tx.QueryRow(ctx, counts).Scan(&vectors, &labels); err != nil || vectors != 0 || labels != 0 {
		t.Fatalf("inside edit %d %d: %v", vectors, labels, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, counts).Scan(&vectors, &labels); err != nil || vectors != 2 || labels != 2 {
		t.Fatalf("after rollback %d %d: %v", vectors, labels, err)
	}
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET tech_unsure=true WHERE id=1; DELETE FROM jobs.job_roles"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RefreshRoles(ctx, testModel, testRecipe); err != nil || n != 2 {
		t.Fatalf("expected both predictions, got %d: %v", n, err)
	}
	if _, err := s.FinishVectorRun(ctx, testModel, testRecipe); err != nil {
		t.Fatal(err)
	}
	var shownOnly bool
	if err := s.pool.QueryRow(ctx, `SELECT published_jobs=1 AND jobs_with_vector=1
		AND level_published_jobs=1 AND jobs_with_level=1 FROM jobs.job_vector_state`).Scan(&shownOnly); err != nil || !shownOnly {
		t.Fatalf("both safety stops must count just the shown job: %v", err)
	}
}

func TestLevelCompletionSurvivesFailure(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 3)
	fillVectors(t, s, 7)
	refresh := func(want int) {
		t.Helper()
		if n, err := s.RefreshRoles(ctx, testModel, testRecipe); err != nil || n != want {
			t.Fatalf("level writes %d want %d: %v", n, want, err)
		}
	}
	record := func(want int) time.Time {
		t.Helper()
		var finished time.Time
		var published, levels int
		if err := s.pool.QueryRow(ctx, `SELECT levels_finished_at, level_published_jobs, jobs_with_level
			FROM jobs.published_job_vector_state`).Scan(&finished, &published, &levels); err != nil || published != 3 || levels != want {
			t.Fatalf("level record %v %d/%d: %v", finished, levels, published, err)
		}
		return finished
	}
	refresh(3)
	before := record(3)
	var pending bool
	if err := s.pool.QueryRow(ctx, "SELECT finished_at IS NULL FROM jobs.job_vector_state").Scan(&pending); err != nil || !pending {
		t.Fatalf("levels claimed a finished vector run: %v", err)
	}
	// A full vector pass can commit before a bad input fails level scoring.
	if _, err := s.pool.Exec(ctx, `SELECT pg_advisory_xact_lock(247,13);
		UPDATE jobs.job_vectors SET vector=decode(repeat('00',384),'hex') WHERE job_id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FinishVectorRun(ctx, testModel, testRecipe); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RefreshRoles(ctx, testModel, testRecipe); err == nil {
		t.Fatal("accepted zero vector")
	}
	if !record(3).Equal(before) {
		t.Fatal("failed pass moved level completion")
	}
	if c, _, err := s.CheckVectorsAndRoles(ctx, testModel, testRecipe); err != nil || c.WithLevel != 2 {
		t.Fatalf("live levels %+v: %v", c, err)
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM jobs.job_vectors WHERE job_id=1"); err != nil {
		t.Fatal(err)
	}
	refresh(0)
	if !record(2).After(before) {
		t.Fatal("unchanged pass did not update level completion")
	}
	fillVectors(t, s, 8)
	refresh(1)
	record(3)
}

// Extend the verbose fixture after HiddenTech has rolled back. Include reads,
// role and level scoring, guarded writes and coverage in the measurement.
func measureRoleTable40K(t *testing.T, s *Store) {
	ctx := t.Context()
	_, err := s.pool.Exec(ctx, `
 SELECT pg_advisory_xact_lock(247,13);
 DELETE FROM jobs.job_roles;
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,tech_unsure,description_hash,content_hash,details)
 SELECT 1,'Platform Specialist '||n,'onsite','full-time','{IN}','{software_it}','{software_general}',true,
 ''::bytea,''::bytea,'{"skills_required":{"value":["Linux","Python","SQL"]}}'
 FROM generate_series(1,20000) n;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
 SELECT id,1,id::text,content_hash,statement_timestamp() FROM jobs.jobs WHERE tech_unsure;
 INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
 SELECT id,'test-model','test-recipe',jobs.job_text_hash(title,description_hash),decode(repeat(md5(id::text),24),'hex'),300
 FROM jobs.jobs WHERE tech_unsure;
 ANALYZE jobs.jobs,jobs.job_sources,jobs.job_vectors,jobs.job_roles;`)
	if err != nil {
		t.Fatal(err)
	}
	// Exercise decoding and feature extraction on the unsure half.
	body := strings.Repeat("Maintain Linux systems and automate network monitoring. ", 70)
	packed, _ := gzipText(body)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET description=$1 WHERE tech_unsure`, packed); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{40000, 0} {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		stop, peak := make(chan struct{}), make(chan uint64)
		go func() {
			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()
			high := before.HeapAlloc
			var sample runtime.MemStats
			for {
				select {
				case <-stop:
					peak <- high
					return
				case <-ticker.C:
					runtime.ReadMemStats(&sample)
					high = max(high, sample.HeapAlloc)
				}
			}
		}()
		start := time.Now()
		n, err := s.RefreshRoles(ctx, testModel, testRecipe)
		elapsed := time.Since(start)
		close(stop)
		high := <-peak
		runtime.ReadMemStats(&after)
		t.Logf("roles jobs=40000 GOMAXPROCS=2 writes=%d elapsed=%s allocated_bytes=%d heap_before=%d heap_after=%d sampled_peak=%d",
			n, elapsed, after.TotalAlloc-before.TotalAlloc, before.HeapAlloc, after.HeapAlloc, max(high, after.HeapAlloc))
		if err != nil || n != want {
			t.Fatalf("expected %d writes, got %d: %v", want, n, err)
		}
	}
}

func TestUnsureDescriptionScoring(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	in := vectorBoard(t, s, 2)
	fillVectors(t, s, 7)
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET tech_unsure=true WHERE id=2"); err != nil {
		t.Fatal(err)
	}
	table, err := roles.Load()
	if err != nil {
		t.Fatal(err)
	}
	check := func(want int) [2]float64 {
		t.Helper()
		if n, err := s.RefreshRoles(ctx, testModel, testRecipe); err != nil || n != want {
			t.Fatalf("wrote %d want %d: %v", n, want, err)
		}
		var leads [2]float64
		for i := range leads {
			if err := s.pool.QueryRow(ctx, "SELECT lead FROM jobs.job_roles WHERE job_id=$1", i+1).Scan(&leads[i]); err != nil {
				t.Fatal(err)
			}
		}
		return leads
	}
	first := check(2)
	text := in.Postings[1].Plain
	job, err := roles.Prepare(vectorOf(7), in.Postings[1].Title, nil)
	if err != nil {
		t.Fatal(err)
	}
	job.UnsureText = &text
	if want := table.Predict(job, in.Postings[1].Subdomains).Lead; math.Abs(first[1]-want) > 1e-10 {
		t.Fatalf("unsure lead %g want %g", first[1], want)
	}
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET description='invalid'::bytea"); err != nil {
		t.Fatal(err)
	}
	if next := check(1); next[0] != first[0] || next[1] >= 0 {
		t.Fatalf("invalid description changed ordinary lead or permitted a return: %v", next)
	}
	check(0)
}

func TestStoredRoleLead(t *testing.T) {
	body, empty := "Maintain lab networks", ""
	below := math.Nextafter(0.15, 0)
	for _, tc := range []struct {
		name           string
		text           *string
		old, raw, want float64
	}{
		{"inclusive floor", &body, 0.2, 0.15, 0.2},
		{"below floor", &body, 0.3, below, below},
		{"new", &body, math.Inf(-1), 0.19, 0.19},
		{"previously hidden", &body, math.Nextafter(0.2, 0), 0.19, 0.19},
		{"returned", &body, 0.4, math.Nextafter(0.2, 0), 0.2},
		{"stronger", &body, 0.4, 0.31, 0.31},
		{"ordinary", nil, 0.3, 0.19, 0.19},
		{"lost text", &empty, 0.3, -1, -1},
		{"none wins", &body, 0.2, -0.01, -0.01},
	} {
		if got := storedRoleLead(tc.text, tc.old, tc.raw); got != tc.want {
			t.Errorf("%s: stored %g, want %g", tc.name, got, tc.want)
		}
	}
}

func TestRoleRetentionRefresh(t *testing.T) {
	// Reuse invented parity inputs for both a near miss and a winning none.
	data, err := os.ReadFile("../roles/testdata/lead-parity.json")
	if err != nil {
		t.Fatal(err)
	}
	type fixture struct {
		Title, Text string
		Skills      []string
		Rules       []string `json:"rule_labels"`
		Vector      []byte
		Lead        float64
	}
	var cases []fixture
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 2)
	table, err := roles.Load()
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	for id, match := range []func(float64) bool{
		func(v float64) bool { return v >= 0.15 && v < 0.2 },
		func(v float64) bool { return v < 0 },
	} {
		i := slices.IndexFunc(cases, func(j fixture) bool { return match(j.Lead) })
		if i < 0 {
			t.Fatalf("missing parity case %d", id)
		}
		j := cases[i]
		packed, hash := gzipText(j.Text)
		exec(`UPDATE jobs.jobs SET tech_unsure=true,title=$2,description=$3,description_hash=$4,
			subdomains=$5,details=jsonb_build_object('skills_required',jsonb_build_object('value',$6::text[]))
			WHERE id=$1`, id+1, j.Title, packed, hash, j.Rules, j.Skills)
		exec(`INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
			SELECT id,$2,'r1',jobs.job_text_hash(title,description_hash),$3,$4 FROM jobs.jobs WHERE id=$1`,
			id+1, hiddenModel, j.Vector, len([]rune(j.Text)))
	}
	refresh := func(want int) {
		t.Helper()
		if n, err := s.refreshRoles(ctx, hiddenModel, "r1", table); err != nil || n != want {
			t.Fatalf("wrote %d want %d: %v", n, want, err)
		}
	}
	check := func(q string) {
		t.Helper()
		var ok bool
		if err := s.pool.QueryRow(ctx, q).Scan(&ok); err != nil || !ok {
			t.Fatalf("%s: %v", q, err)
		}
	}
	refresh(2)
	check(`SELECT lead >= 0.15 AND lead < 0.2 AND NOT eligible_text FROM jobs.job_roles WHERE job_id=1`)
	picks := func() string {
		t.Helper()
		var result string
		if err := s.pool.QueryRow(ctx, `SELECT json_agg(ROW(labels,best,gap,job_level) ORDER BY job_id)::text
			FROM jobs.job_roles`).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	raw := picks()
	exec(`UPDATE jobs.job_roles SET lead=0.3,best='backend',labels='{backend}',table_version='previous'`)
	refresh(2)
	refresh(0)
	table.Version = "next"
	refresh(2)
	refresh(0)
	if got := picks(); got != raw {
		t.Fatalf("changed picks, gap or level: %s want %s", got, raw)
	}
	check(`SELECT bool_and(table_version='next') FROM jobs.job_roles`)
	check(`SELECT lead=0.2 AND eligible_text FROM jobs.job_roles WHERE job_id=1`)
	check(`SELECT lead<0 AND best='none' AND labels IS NULL AND NOT eligible_text FROM jobs.job_roles WHERE job_id=2`)
	exec(`UPDATE jobs.jobs SET description='invalid'::bytea WHERE id=1`)
	refresh(1)
	check(`SELECT lead=-1 AND best='none' AND labels IS NULL AND NOT eligible_text FROM jobs.job_roles WHERE job_id=1`)
	refresh(0)
}
