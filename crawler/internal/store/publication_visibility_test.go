package store

import (
	"slices"
	"testing"
)

// Compare bags, not just sets. An extra source must never multiply a card.
// Expected IDs also protect against an accidentally empty reference view.
func TestPublicationVisibility(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 4)
	fillVectors(t, s, 7)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(sql string) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want ...int64) {
		t.Helper()
		var cards, dates []int64
		err := tx.QueryRow(ctx, `
			SELECT ARRAY(SELECT id FROM jobs.published_jobs ORDER BY id),
			       ARRAY(SELECT id FROM jobs.published_job_dates ORDER BY id)`).Scan(&cards, &dates)
		if err != nil || !slices.Equal(cards, want) || !slices.Equal(dates, cards) {
			t.Fatalf("cards=%v dates=%v want=%v: %v", cards, dates, want, err)
		}
	}
	check(1, 2, 3, 4)
	exec(`SAVEPOINT scope;
		UPDATE jobs.jobs SET domains='{}' WHERE id=1;
		UPDATE jobs.jobs SET country_codes='{US}',remote_scope='',location_unknown=false WHERE id>1`)
	check()
	exec(`UPDATE jobs.jobs SET remote_scope='apac' WHERE id=2;
		UPDATE jobs.jobs SET location_unknown=true WHERE id=3;
		UPDATE jobs.jobs SET domains='{hardware_electronics}' WHERE id=1`)
	check(1, 2, 3)
	exec("ROLLBACK TO scope")
	exec(`DELETE FROM jobs.job_sources WHERE job_id=3;
		UPDATE jobs.job_sources SET last_seen_at=NULL WHERE job_id=4;
		UPDATE jobs.jobs SET posted_at=first_seen_at+interval '2 days' WHERE id=1;
		UPDATE jobs.jobs SET apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date-1 WHERE id=2`)
	check(1, 3, 4)
	exec("UPDATE jobs.jobs SET apply_by=NULL WHERE id=2")
	check(1, 2, 3, 4)
	var late bool
	if err := tx.QueryRow(ctx, `SELECT after_first_seen AND effective_posted_at IS NULL
		AND NOT (posted_within_eligible OR freshness_eligible OR newness_eligible)
		FROM jobs.published_job_dates WHERE id=1`).Scan(&late); err != nil || !late {
		t.Fatalf("late date: %v %v", late, err)
	}
	exec("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES")
	check(1, 2)
	exec(`INSERT INTO jobs.boards(company_id,platform,tenant,site) VALUES(1,'workday','multi','site');
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		SELECT 1,id,'copy','',now() FROM jobs.boards WHERE platform='workday'`)
	check(1, 2)
	exec("INSERT INTO jobs.board_quarantine(board_id,reason) VALUES(1,'quarantine')")
	check(1)
	// Quarantine and confirmation have separate witnesses in 032 and 040.
	exec("UPDATE jobs.job_sources SET last_seen_at=NULL WHERE board_id<>1")
	check(1)
	exec("INSERT INTO jobs.board_quarantine(board_id,reason) VALUES(2,'second board')")
	check()
	exec("DELETE FROM jobs.board_quarantine")
	check(1, 2)
	exec("INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'moderation')")
	check(2)
	exec("INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES(2,'hold','dates')")
	check()
	exec(`UPDATE jobs.job_moderation SET hidden=false;
		UPDATE jobs.publication_holds SET active=false,released_at=now();
		UPDATE jobs.jobs SET tech_unsure=true WHERE id=1`)
	check(2)
	exec(`UPDATE jobs.job_vectors SET model='BAAI/bge-small-en-v1.5',recipe='r1',text_chars=250 WHERE job_id=1;
		INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead,job_level)
		VALUES(1,'{backend}','backend',0.5,'test',0.3,2)`)
	check(2)
	exec("UPDATE jobs.hidden_tech SET enabled=true")
	check(1, 2)
	exec(`SAVEPOINT resolver;
		UPDATE jobs.jobs SET apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date-1 WHERE id=1`)
	check(2)
	exec("ROLLBACK TO resolver; UPDATE jobs.jobs SET title='Invalidated' WHERE id=1")
	check(2)
	exec("ROLLBACK TO resolver")
	check(1, 2)
	exec("SAVEPOINT damage; TRUNCATE jobs.ready_matching")
	check(1, 2)
	exec("DROP VIEW jobs.published_ready_matching_jobs, jobs.published_matching_status")
	check(1, 2)
	exec("ROLLBACK TO damage")
	check(1, 2)

	// Advance only the statement clock in the installed view definitions,
	// inside this rolled-back transaction. Leave all stored deadlines alone.
	exec(`UPDATE jobs.job_sources SET last_seen_at=CASE
			WHEN board_id=2 THEN timestamptz '2030-01-01 00:00+05:30'
			WHEN job_id=1 THEN timestamptz '2030-01-06 23:59+05:30'
			WHEN job_id=2 THEN timestamptz '2030-01-07 00:00+05:30' END;
		UPDATE jobs.jobs SET apply_by='2030-01-17' WHERE id=1;
		DO $clock$
		DECLARE v regclass;
		BEGIN
			FOREACH v IN ARRAY ARRAY['jobs.publication_candidates'::regclass,
					'jobs.hidden_tech_picks'::regclass,'jobs.published_job_dates'::regclass] LOOP
				EXECUTE format('CREATE OR REPLACE VIEW %s AS %s',v,
					replace(pg_get_viewdef(v),'statement_timestamp()',
						'current_setting(''test.as_of'')::timestamptz'));
			END LOOP;
		END $clock$`)
	exec("SET LOCAL test.as_of='2030-01-14 23:59:59+05:30'")
	check(1, 2)
	exec("SET LOCAL test.as_of='2030-01-15 00:00+05:30'")
	check(1) // Only the older Workday source still qualifies.
	exec("SET LOCAL test.as_of='2030-01-16 00:00+05:30'")
	check()
	exec("ROLLBACK TO damage")
	check(1, 2)
}

func TestClosingMidnight(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	in := vectorBoard(t, s, 4)
	in.Truncated, in.Postings = true, nil
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET apply_by='2030-01-14' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, "SELECT count(*)=1 FROM jobs.jobs WHERE id=1 AND apply_by='2030-01-14'")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(q string) {
		t.Helper()
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// Replace only the clock, in this transaction. No writes between reads.
	exec(`SET LOCAL TIME ZONE 'America/Los_Angeles';
		UPDATE jobs.jobs SET title='Engineer', description='same', description_hash=sha256('same'::bytea),
			locations='{Pune}' WHERE id<=2;
		DO $clock$
		DECLARE v regclass;
		BEGIN
			FOREACH v IN ARRAY ARRAY['jobs.open_jobs'::regclass,'jobs.published_matching_jobs'::regclass,
				'jobs.matching_current'::regclass] LOOP
				EXECUTE format('CREATE OR REPLACE VIEW %s AS %s',v,
					replace(pg_get_viewdef(v),'statement_timestamp()',
						'current_setting(''test.as_of'')::timestamptz'));
			END LOOP;
		END $clock$`)
	check := func(want int, grouped bool) {
		t.Helper()
		var count, dates, ready, diff int
		var complete, group bool
		err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.published_jobs),
			(SELECT count(*) FROM jobs.published_job_dates),
			(SELECT count(*) FROM jobs.published_ready_matching_jobs),
			(SELECT complete FROM jobs.published_matching_status),
			EXISTS(SELECT FROM jobs.published_openings WHERE members @> ARRAY[1,2]::bigint[]),
			(SELECT count(*) FROM jobs.matching_expected p FULL JOIN jobs.matching_current r USING(id)
			 WHERE p IS DISTINCT FROM r)`).Scan(&count, &dates, &ready, &complete, &group, &diff)
		if err != nil || count != want || dates != want || ready != want || !complete || group != grouped || diff != 0 {
			t.Fatalf("want %d got %d dates %d ready %d complete %v group %v diff %d: %v", want, count, dates, ready, complete, group, diff, err)
		}
	}
	exec("SET LOCAL test.as_of='2030-01-13 18:29:59Z'")
	check(4, true)
	exec("SET LOCAL test.as_of='2030-01-13 18:30Z'")
	check(4, true)
	exec("SET LOCAL test.as_of='2030-01-14 18:29:59.999999Z'")
	check(4, true)
	exec("SET LOCAL test.as_of='2030-01-14 18:30Z'")
	check(3, false)
	exec("UPDATE jobs.jobs SET apply_by='2030-01-16' WHERE id=1")
	check(4, true)
	exec("UPDATE jobs.jobs SET apply_by='2030-01-14' WHERE id=1")
	check(3, false)
	exec("INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES(1,'other','test'); UPDATE jobs.jobs SET apply_by=NULL WHERE id=1")
	check(3, false)
	exec("DELETE FROM jobs.publication_holds WHERE job_id=1")
	check(4, true)
}
