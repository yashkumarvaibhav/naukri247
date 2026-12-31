package store

import (
	"os"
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
	// Separate pools ensure the in-process ApplyBoard mutex cannot serialize the test.
	second, err := Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var both sync.WaitGroup
	for _, worker := range []*Store{s, second} {
		both.Go(func() {
			observation := in
			if worker == second {
				observation.NotModified = true
				observation.Postings = nil
			}
			if _, err := worker.ApplyBoard(ctx, observation); err != nil {
				t.Error(err)
			}
		})
	}
	both.Wait()
	check(3)
	if _, err := s.Reextract(ctx, false, false, 2); err != nil {
		t.Fatal(err)
	}
	check(3)
	exec("INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'test moderation')")
	check(2)
	exec("DELETE FROM jobs.job_moderation")
	check(3)
	exec("INSERT INTO jobs.board_quarantine(board_id,reason) VALUES(1,'test quarantine')")
	check(0)
	exec("DELETE FROM jobs.board_quarantine")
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
	exec(`UPDATE jobs.job_vectors SET model='BAAI/bge-small-en-v1.5',recipe='r1',text_chars=250 WHERE job_id=2;
		INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead,job_level)
		VALUES(2,'{backend}','backend',0.5,'test',0.3,2);
		UPDATE jobs.jobs SET tech_unsure=true WHERE id=2`)
	check(2)
	defer func() { exec("UPDATE jobs.hidden_tech SET enabled=false") }()
	exec("UPDATE jobs.hidden_tech SET enabled=true")
	check(3)
	exec("UPDATE jobs.hidden_tech SET enabled=false")
	check(2)
	exec("UPDATE jobs.jobs SET tech_unsure=false WHERE id=2")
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

func TestMatchingDeadlinesWithoutAnotherCrawl(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 2)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		INSERT INTO jobs.boards(company_id,platform,tenant,site)
		VALUES(1,'workday','multi','site');
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		SELECT 1,id,'workday-copy','',now()-interval '3 days' FROM jobs.boards WHERE platform='workday';
		UPDATE jobs.job_sources SET last_seen_at=now() WHERE board_id=1`); err != nil {
		t.Fatal(err)
	}
	var multi bool
	if err := tx.QueryRow(ctx, `
		SELECT seen_until=(now() AT TIME ZONE 'Asia/Kolkata')::date+11
		FROM jobs.ready_matching WHERE id=1`).Scan(&multi); err != nil || !multi {
		t.Fatalf("older Workday confirmation should last longer: %v", err)
	}
	// Move just the stored dates across midnight. No source trigger runs.
	// Read the private date gate because deliberate damage disables API reads.
	for _, delta := range []int{0, -1} {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.ready_matching SET
				apply_by=CASE WHEN id=1 THEN (now() AT TIME ZONE 'Asia/Kolkata')::date+$1::int END,
				seen_until=CASE WHEN id=2 THEN (now() AT TIME ZONE 'Asia/Kolkata')::date+$1::int END`, delta); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM jobs.matching_current").Scan(&count); err != nil || count != 2*(delta+1) {
			t.Fatalf("day offset %d: count %d: %v", delta, count, err)
		}
	}
}

func TestBrowseLateCommit(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 4)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "UPDATE jobs.jobs SET title='Later commit' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if built, err := s.PrepareBrowse(ctx); err != nil || !built {
		t.Fatalf("build=%v err=%v", built, err)
	}
	requireWriterState(t, s, "SELECT count(*)=4 FROM jobs.published_browse_order")
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, "SELECT complete FROM jobs.published_browse_status")
	requireWriterState(t, s, "SELECT title='Later commit' FROM jobs.published_browse_order WHERE id=1")
	if built, err := s.PrepareBrowse(ctx); err != nil || !built {
		t.Fatalf("rebuild=%v err=%v", built, err)
	}
	requireWriterState(t, s, "SELECT title='Later commit' FROM jobs.published_browse_order WHERE id=1")
}
