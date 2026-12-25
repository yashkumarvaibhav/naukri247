package store

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/roles"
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
	table.Version = "replacement"
	refresh(3)
	refresh(0)
	for _, stmt := range []string{
		`UPDATE jobs.jobs SET subdomains='{backend}' WHERE id=1`,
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
	if n, err := s.CountRoles(ctx, table.Version); err != nil || n != 2 {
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
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.job_roles), count(role_labels)
 FROM jobs.published_matching_jobs`).Scan(&rows, &labeled); err != nil || rows != 1 || labeled != 1 {
		t.Fatalf("rows %d labeled %d: %v", rows, labeled, err)
	}
}

// Exercise the full database pass in the existing verbose cost suite.
func measureRoleRefresh(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(2))
	s := testStore(t)
	ctx := context.Background()
	_, err := s.pool.Exec(ctx, `
 INSERT INTO jobs.companies(name,domain) VALUES('Fixture','roles.test');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,description_hash,content_hash,details)
 SELECT 1,'Senior Backend Software Engineer '||n,'onsite','full-time','{IN}','{software_it}','{backend}',
 ''::bytea,''::bytea,'{"skills_required":{"value":["Java","Python","SQL"]},"skills_preferred":{"value":["Kafka"]},"skills_duties":{"value":["Go","Docker"]}}'
 FROM generate_series(1,20000) n;
 SELECT pg_advisory_xact_lock(247,13);
 INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector)
 SELECT id,'test-model','test-recipe',jobs.job_text_hash(title,description_hash),decode(repeat(md5(id::text),24),'hex') FROM jobs.jobs;
 ANALYZE jobs.jobs; ANALYZE jobs.job_vectors;`)
	if err != nil {
		t.Fatal(err)
	}
	confirmFixtureJobs(t, s, 1)
	if _, err := s.pool.Exec(ctx, "ANALYZE jobs.job_sources"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{20000, 0} {
		start := time.Now()
		n, err := s.RefreshRoles(ctx, testModel, testRecipe)
		elapsed := time.Since(start)
		t.Logf("role refresh jobs=20000 GOMAXPROCS=2 writes=%d elapsed=%s", n, elapsed)
		if err != nil || n != want || elapsed > 10*time.Second {
			t.Fatalf("expected %d writes within 10s: %v", want, err)
		}
	}
}
