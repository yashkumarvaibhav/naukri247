package store

import (
	"sync"
	"testing"
)

func TestReadyMatchingPublication(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	in := vectorBoard(t, s, 3)
	exec := func(sql string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want int) {
		t.Helper()
		var count, differences int
		err := s.pool.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM jobs.published_ready_matching_jobs), count(*)
			FROM jobs.published_matching_jobs p FULL JOIN jobs.published_ready_matching_jobs r USING(id)
			WHERE to_jsonb(p) IS DISTINCT FROM to_jsonb(r)`).Scan(&count, &differences)
		if err != nil || count != want || differences != 0 {
			t.Fatalf("published %d want %d differences %d: %v", count, want, differences, err)
		}
	}
	exec("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES")
	check(3)
	var both sync.WaitGroup
	for range 2 {
		both.Go(func() {
			if _, err := s.ApplyBoard(ctx, in); err != nil {
				t.Error(err)
			}
		})
	}
	both.Wait()
	check(3)
	exec(`UPDATE jobs.jobs SET title='Edited',details='{"skills_required":{"value":["Java","SQL"]}}' WHERE id=1;
		UPDATE jobs.companies SET name='Renamed'`)
	check(3)
	exec("INSERT INTO jobs.publication_holds(job_id, reason, batch_id) VALUES (1,'test','ready')")
	check(2)
	exec("UPDATE jobs.publication_holds SET active=false,released_at=now()")
	check(3)
	fillVectors(t, s, 7)
	exec(`INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,job_level)
		SELECT job_id,'{backend}','backend',0.5,'test',1 FROM jobs.job_vectors`)
	check(3)
	exec("UPDATE jobs.job_roles SET labels='{frontend}',best='frontend',job_level=2")
	check(3)
	exec("UPDATE jobs.jobs SET apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date-1 WHERE id=1")
	check(2)
	exec(`UPDATE jobs.job_sources SET last_seen_at=((now() AT TIME ZONE 'Asia/Kolkata')::date-7)::timestamp AT TIME ZONE 'Asia/Kolkata'`)
	check(2)
	exec("UPDATE jobs.job_sources SET last_seen_at=last_seen_at-interval '1 second'")
	check(0)
	exec("UPDATE jobs.boards SET platform='workday'")
	check(2)
	exec("UPDATE jobs.job_sources SET last_seen_at=last_seen_at-interval '7 days'+interval '1 second'")
	check(2)
	exec("UPDATE jobs.job_sources SET last_seen_at=last_seen_at-interval '1 second'")
	check(0)
	exec("UPDATE jobs.job_sources SET last_seen_at=now(); DELETE FROM jobs.jobs WHERE id=2")
	check(1)
}

func TestMatchingCheckAndRepair(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 4)
	for _, damage := range []string{
		"DELETE FROM jobs.ready_matching WHERE id<=2",
		"UPDATE jobs.ready_matching SET title='wrong' WHERE id<=2",
		"UPDATE jobs.ready_matching SET apply_by=current_date+5 WHERE id<=2",
		"TRUNCATE jobs.ready_matching",
	} {
		if _, err := s.pool.Exec(ctx, damage); err != nil {
			t.Fatal(err)
		}
		n := 2
		if damage == "TRUNCATE jobs.ready_matching" {
			n = 4
		}
		for _, repair := range []bool{false, true} {
			d, err := s.CheckMatching(ctx, repair)
			if err != nil || d.Total() != n || d.Complete {
				t.Fatalf("%s repair=%t: %+v %v", damage, repair, d, err)
			}
		}
		if d, err := s.CheckMatching(ctx, false); err != nil || d.Total() != 0 || !d.Complete {
			t.Fatalf("after repair: %+v %v", d, err)
		}
	}
}
