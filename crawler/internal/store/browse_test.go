package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

func TestBrowseLostJournal(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 4)
	for _, damage := range []string{"DELETE FROM jobs.browse_dirty", "TRUNCATE jobs.browse_dirty"} {
		t.Run(damage, func(t *testing.T) {
			if _, err := s.pool.Exec(t.Context(), "SELECT jobs.prepare_browse(); UPDATE jobs.jobs SET title=title||' edited' WHERE id=1; "+damage); err != nil {
				t.Fatal(err)
			}
			requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
		})
	}
}

func TestBrowseCopyAndRollback(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 5)
	if _, err := s.pool.Exec(ctx, "SELECT jobs.prepare_browse()"); err != nil {
		t.Fatal(err)
	}
	for _, commit := range []bool{false, true} {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		n, err := tx.CopyFrom(ctx, pgx.Identifier{"jobs", "job_moderation"}, []string{"job_id", "hidden", "reason"},
			pgx.CopyFromRows([][]any{{int64(1), true, "hide during copy"}, {int64(2), true, "hide during copy"}}))
		if err != nil || n != 2 {
			t.Fatalf("copy %d: %v", n, err)
		}
		requireWriterState(t, s, "SELECT count(*)=5 FROM jobs.published_browse_order")
		want := "SELECT count(*)=5 FROM jobs.published_browse_order"
		if commit {
			err = tx.Commit(ctx)
			want = "SELECT array_agg(id ORDER BY id)=ARRAY[3,4,5]::bigint[] FROM jobs.published_browse_order"
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
		requireWriterState(t, s, want)
	}
}

const browseClock = `
		DO $clock$
		DECLARE v regclass;
		BEGIN
			FOREACH v IN ARRAY ARRAY['jobs.open_jobs'::regclass,'jobs.publication_candidates'::regclass,
				'jobs.hidden_tech_picks'::regclass,'jobs.published_job_dates'::regclass,
				'jobs.browse_changes'::regclass,'jobs.published_browse_status'::regclass,'jobs.published_browse_order'::regclass,
				'jobs.published_browse_openings'::regclass] LOOP
				EXECUTE format('CREATE OR REPLACE VIEW %s AS %s',v,
					replace(pg_get_viewdef(v),'statement_timestamp()', 'current_setting(''test.as_of'')::timestamptz'));
			END LOOP;
		END $clock$;
`

func checkBrowseTransition(t *testing.T, s *Store, public bool) {
	t.Helper()
	requireWriterState(t, s, "SELECT EXISTS (SELECT FROM jobs.browse_dirty WHERE id=1 AND NOT advance)")
	for _, step := range []string{"", "SELECT jobs.prepare_browse()"} {
		if step != "" {
			cutoverExec(t, s, step)
		}
		checkBrowseIDs(t, s)
		requireWriterState(t, s, fmt.Sprintf("SELECT EXISTS (SELECT FROM jobs.published_jobs WHERE id=1) = %t", public))
	}
}

func TestBrowseClosedMark(t *testing.T) {
	s := testStore(t)
	in := vectorBoard(t, s, 1)
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	requireWriterState(t, s, `SELECT scope_decision='keep' AND EXISTS (SELECT FROM jobs.published_browse_order WHERE id=1)
		FROM jobs.job_sources WHERE job_id=1`)
	in.Postings = nil
	in.PresentSourceIDs = []string{"1"}
	in.ScopeUpdates = []ScopeUpdate{{SourceJobID: "1", RoleEvidence: []byte(`{"decision":"drop","reason":"closed"}`)}}
	if _, err := s.ApplyBoard(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, "SELECT scope_decision='drop' AND cardinality(scope_domains)=0 FROM jobs.job_sources WHERE job_id=1")
	checkBrowseTransition(t, s, false)
}

func TestBrowseWithoutText(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	company, board, err := s.EnsureBoard(ctx, "Titles", "titles.test", "greenhouse", "titles", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://titles.test/1", "REQ-1")
	p.ApplyNorm, p.Title, p.TechUnsure, p.Plain = p.ApplyURL, "JDE Technical", true, ""
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Titles", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	checkBrowseIDs(t, s)
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.published_jobs WHERE id=1)")
	if n, err := s.ReclassifyTitleOnly(t.Context(), false); err != nil || n != 1 {
		t.Fatalf("promotions %d: %v", n, err)
	}
	checkBrowseTransition(t, s, true)
}

func TestBrowseLastDay(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 1)
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	day := extract.IndiaDay(time.Now()).AddDate(0, 0, 1)
	deadline := extract.Run(extract.Input{Text: "Last date to apply: " + day.Format(time.DateOnly)}).ApplyBy
	if deadline == nil || !deadline.Equal(day) {
		t.Fatalf("deadline %v, want %v", deadline, day)
	}
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET apply_by=$1 WHERE id=1", deadline); err != nil {
		t.Fatal(err)
	}
	checkBrowseTransition(t, s, true)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, browseClock); err != nil {
		t.Fatal(err)
	}
	midnight := day.Add(18*time.Hour + 30*time.Minute)
	for _, at := range []time.Time{midnight.Add(-time.Microsecond), midnight} {
		if _, err := tx.Exec(ctx, "SELECT set_config('test.as_of',$1,true)", at.Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := tx.QueryRow(ctx, `SELECT (SELECT complete FROM jobs.published_browse_status)
			AND NOT EXISTS (SELECT FROM jobs.browse_dirty)
			AND EXISTS (SELECT FROM jobs.published_jobs WHERE id=1)=$1
			AND EXISTS (SELECT FROM jobs.published_browse_order WHERE id=1)=$1`, at.Before(midnight)).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("deadline visibility at %v: %v", at, err)
		}
	}
}

func TestBrowseMidnight(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 6)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Change only the statement clock, transactionally, including 049 and 054.
	// Normal confirmation lapses for 2 and 4. An older Workday source saves 4.
	_, err = tx.Exec(ctx, `
		SET LOCAL TIME ZONE 'America/Los_Angeles';
		SET LOCAL test.as_of='2030-01-14 18:29:59.999999Z';
`+browseClock+`
		UPDATE jobs.jobs SET title='Identical',description='body',description_hash=sha256('body'::bytea),
			locations='{Pune}';
		UPDATE jobs.jobs SET apply_by='2030-01-14' WHERE id=1;
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		UPDATE jobs.job_sources SET last_seen_at=CASE WHEN job_id IN (2,4) THEN '2030-01-07 10:00Z'::timestamptz
			ELSE '2030-01-14 10:00Z'::timestamptz END;
		INSERT INTO jobs.boards(company_id,platform,tenant,site) VALUES(1,'workday','mixed','site');
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		SELECT 4,id,'mixed','','2030-01-02 10:00Z' FROM jobs.boards WHERE platform='workday';
		SELECT jobs.prepare_browse()`)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{"SELECT 1", "SET LOCAL test.as_of='2030-01-14 18:30Z'",
		"UPDATE jobs.jobs SET apply_by=NULL WHERE id=1",
		"UPDATE jobs.job_sources SET last_seen_at='2030-01-15' WHERE job_id=2"} {
		if _, err = tx.Exec(ctx, step); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err = tx.QueryRow(ctx, `SELECT (SELECT complete FROM jobs.published_browse_status)
			AND ARRAY(SELECT id FROM jobs.published_browse_order ORDER BY id)
				=ARRAY(SELECT id FROM jobs.published_jobs ORDER BY id)
			AND ARRAY(SELECT unnest(members) AS m FROM jobs.published_browse_openings ORDER BY m)
				=ARRAY(SELECT unnest(members) AS m FROM jobs.published_openings ORDER BY m)`).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("%s: midnight visibility mismatch %v", step, err)
		}
	}
}

func checkBrowseIDs(t *testing.T, s *Store) {
	t.Helper()
	requireWriterState(t, s, `SELECT (SELECT complete FROM jobs.published_browse_status)
		AND ARRAY(SELECT id FROM jobs.published_browse_order ORDER BY id)
			=ARRAY(SELECT id FROM jobs.published_jobs ORDER BY id)`)
}

func TestBrowseHiddenPeer(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 5)
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET posted_at='2024-01-01 19:00Z',first_seen_at='2024-01-03',
			date_fact='{"kind":"posted","creation":true,"source":"createdAt","precision":"instant"}' WHERE id<5;
		UPDATE jobs.jobs SET tech_unsure=true,posted_at='2024-01-01 20:00Z',first_seen_at='2024-01-03' WHERE id=5;
		SELECT jobs.prepare_browse()`)
	for _, step := range []string{
		`INSERT INTO jobs.legacy_job_dates SELECT id,company_id,posted_at,
			'{"kind":"posted","creation":true,"source":"lever.createdAt","precision":"instant"}' FROM jobs.jobs WHERE id=5
			ON CONFLICT (job_id,company_id,stamp) DO UPDATE SET fact=excluded.fact`,
		"UPDATE jobs.jobs SET posted_at=posted_at-interval '1 day' WHERE id=5",
		"INSERT INTO jobs.expired_creation_counts VALUES (1,'2024-01-02',1)",
		"DELETE FROM jobs.expired_creation_counts",
	} {
		cutoverExec(t, s, step)
		for range 2 {
			checkBrowseIDs(t, s)
			requireWriterState(t, s, `SELECT count(*)=4 AND bool_and((b.verified IS NULL)=p.creation_cluster)
				FROM jobs.published_browse_order b JOIN jobs.published_job_dates p USING(id)`)
			cutoverExec(t, s, "SELECT jobs.prepare_browse()")
		}
	}
}

func TestBrowseBulkAndRecovery(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 3)
	cutoverExec(t, s, `
		SELECT jobs.prepare_browse();
		UPDATE jobs.jobs SET title=title||' bulk';
		INSERT INTO jobs.schema_migrations(version) VALUES ('test-later')`)
	requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
	cutoverExec(t, s, "DELETE FROM jobs.schema_migrations WHERE version='test-later'")
	checkBrowseIDs(t, s)
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_browse_order WHERE title LIKE '% bulk'")
	cutoverExec(t, s, "TRUNCATE jobs.job_moderation")
	requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	checkBrowseIDs(t, s)
}

func TestBrowseChangeLimits(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 3)
	for _, tc := range []struct {
		name, fill, extra string
	}{
		{"distinct IDs", "SELECT generate_series(1,5000)", "VALUES (5001)"},
		{"journal rows", "SELECT 1 FROM generate_series(1,50000)", "VALUES (1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cutoverExec(t, s, "SELECT jobs.prepare_browse(); INSERT INTO jobs.browse_dirty(id) "+tc.fill)
			checkBrowseIDs(t, s)
			cutoverExec(t, s, "INSERT INTO jobs.browse_dirty(id) "+tc.extra)
			requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
			requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.published_browse_order)")
			cutoverExec(t, s, "SELECT jobs.prepare_browse()")
			checkBrowseIDs(t, s)
		})
	}
}

func TestBrowseRefreshDoesNotFenceWriter(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 4)
	cutoverExec(t, s, "SELECT jobs.prepare_browse(); UPDATE jobs.jobs SET title='Earlier' WHERE id=1")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var built bool
	if err := tx.QueryRow(ctx, "SELECT jobs.prepare_browse()").Scan(&built); err != nil || !built {
		t.Fatalf("refresh %v %v", built, err)
	}
	if ok, err := s.PrepareBrowse(ctx); ok || err != nil {
		t.Fatalf("concurrent refresh %v %v", ok, err)
	}
	cutoverExec(t, s, "SET LOCAL lock_timeout='500ms'; UPDATE jobs.jobs SET title='Later' WHERE id=1")
	requireWriterState(t, s, "SELECT title='Later' FROM jobs.published_browse_order WHERE id=1")
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, "SELECT title='Later' FROM jobs.published_browse_order WHERE id=1")
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	requireWriterState(t, s, "SELECT title='Later' FROM jobs.browse_order WHERE id=1")
}

// The first crawl of a new day can confirm a whole board at once. A later
// stamp cannot hide a still-open cached job, but it can restore an absent one.
func TestBrowseForwardConfirmations(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 3)
	cutoverExec(t, s, `
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
		UPDATE jobs.job_sources SET last_seen_at=now()-interval '3 days';
		UPDATE jobs.job_sources SET last_seen_at=now()-interval '10 days' WHERE job_id=3;
		SELECT jobs.prepare_browse();
		UPDATE jobs.job_sources SET last_seen_at=now()`)
	checkBrowseIDs(t, s)
	requireWriterState(t, s, "SELECT array_agg(id)=ARRAY[3]::bigint[] FROM jobs.browse_changes")
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	requireWriterState(t, s, `SELECT count(*)=3 AND bool_and(until_day=(now() AT TIME ZONE 'Asia/Kolkata')::date+7)
		FROM jobs.browse_order`)
	cutoverExec(t, s, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '9 days' WHERE job_id=1")
	checkBrowseIDs(t, s)
}

// TRUNCATE can empty a relation even for an older repeatable-read snapshot
// that had not yet opened it. The reset event is invisible to that snapshot.
func TestBrowseTruncateDuringSnapshot(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 3)
	cutoverExec(t, s, `
		INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'moderation');
		SELECT jobs.prepare_browse()`)
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT count(*) FROM jobs.browse_state"); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, "SET LOCAL lock_timeout='1s'; TRUNCATE jobs.job_moderation")
	var complete bool
	var ordinary, prepared int
	err = tx.QueryRow(ctx, `SELECT (SELECT complete FROM jobs.published_browse_status),
		(SELECT count(*) FROM jobs.published_jobs),
		(SELECT count(*) FROM jobs.published_browse_order)`).Scan(&complete, &ordinary, &prepared)
	if err != nil || ordinary != 3 || (complete && ordinary != prepared) {
		t.Fatalf("after truncate: complete=%v ordinary=%d prepared=%d err=%v", complete, ordinary, prepared, err)
	}
}

func TestBrowseCandidateDamage(t *testing.T) {
	s := testStore(t)
	vectorBoard(t, s, 2)
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET title='One opening',description='body',
			description_hash=sha256('body'::bytea),locations=ARRAY['Delhi'];
		SELECT jobs.prepare_browse()`)
	const pair = "SELECT count(*)=1 FROM jobs.published_browse_openings WHERE members @> ARRAY[1,2]::bigint[]"
	requireWriterState(t, s, pair)
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.browse_dirty)")
	cutoverExec(t, s, "UPDATE jobs.browse_state SET candidates='[]'")
	requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
	requireWriterState(t, s, pair)
	cutoverExec(t, s, "SELECT jobs.prepare_browse()")
	requireWriterState(t, s, "SELECT complete FROM jobs.published_browse_status")
	requireWriterState(t, s, pair)
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='Split' WHERE id=1")
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.published_browse_openings)")
	cutoverExec(t, s, "UPDATE jobs.jobs SET title='One opening' WHERE id=1")
	requireWriterState(t, s, pair)
}

func TestBrowseMaintenanceDuringFill(t *testing.T) {
	for _, damage := range []string{
		"DELETE FROM jobs.browse_dirty WHERE id=1",
		"UPDATE jobs.browse_order SET title='Damaged' WHERE id=2",
	} {
		for _, rollback := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/rollback=%t", damage, rollback), func(t *testing.T) {
				s := testStore(t)
				ctx := t.Context()
				vectorBoard(t, s, 3)
				cutoverExec(t, s, "SELECT jobs.prepare_browse()")
				a, err := s.pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = a.Rollback(ctx) }()
				if _, err := a.Exec(ctx, "SELECT jobs.prepare_browse()"); err != nil {
					t.Fatal(err)
				}
				cutoverExec(t, s, `SET LOCAL lock_timeout='1s';
					INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'moderation')`)
				b, err := s.pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				pid := b.Conn().PgConn().PID()
				done := make(chan error, 1)
				go func() {
					_, err := b.Exec(ctx, damage)
					if err == nil && !rollback {
						err = b.Commit(ctx)
					} else {
						_ = b.Rollback(ctx)
					}
					done <- err
				}()
				var waiting bool
				for range 200 {
					err = a.QueryRow(ctx, "SELECT pg_backend_pid()=ANY(pg_blocking_pids($1))", pid).Scan(&waiting)
					if err != nil || waiting {
						break
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err != nil || !waiting {
					t.Fatalf("maintenance did not wait: %v", err)
				}
				cutoverExec(t, s, "SET LOCAL lock_timeout='1s'; UPDATE jobs.jobs SET title='Late' WHERE id=3")
				if err := a.Commit(ctx); err != nil {
					t.Fatal(err)
				}
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				if rollback {
					checkBrowseIDs(t, s)
				} else {
					requireWriterState(t, s, "SELECT NOT complete FROM jobs.published_browse_status")
				}
				cutoverExec(t, s, "SELECT jobs.prepare_browse()")
				checkBrowseIDs(t, s)
				requireWriterState(t, s, `SELECT count(*)=2 AND bool_and(title<>'Damaged')
					AND bool_or(id=3 AND title='Late') FROM jobs.published_browse_order`)
			})
		}
	}
}
