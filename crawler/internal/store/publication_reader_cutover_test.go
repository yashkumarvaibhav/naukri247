package store

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Include every 047 view, in particular the column-only ready/status grants.
// Compare the ordinal, physical type, modifiers, barrier and ACLs as well as
// actual full-row reads under the existing API role.
const oldViewContract = `
	SELECT jsonb_agg(jsonb_build_array(c.oid,c.relname,c.relowner,c.reloptions,c.relacl,
		a.attnum,a.attname,a.atttypid,a.atttypmod,a.attcollation,a.attacl)
		ORDER BY c.relname,a.attnum)::text
	FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped
	WHERE c.relnamespace='jobs'::regnamespace AND c.relkind='v'
	AND c.relname NOT IN ('published_job_dates','job_date_basis','creation_day_counts','creation_clusters','published_openings','posting_age','open_jobs','judge_candidates','published_browse_order','published_browse_status','browse_changes','browse_expected','published_browse_openings')
	AND NOT (((c.relname IN ('publication_candidates','published_jobs') AND a.attname='place_line')
        OR (c.relname='publication_candidates' AND a.attname='wide_city'))
        AND a.atttypid='text'::regtype AND a.attacl IS NULL)
 AND NOT (c.relname='published_hold_revision' AND a.attnum=2 AND a.attname='closing_days'
		AND a.atttypid='jsonb'::regtype AND a.attacl IS NULL)`

func cutoverReader(t *testing.T, admin *Store) pgx.Tx {
	t.Helper()
	ctx := t.Context()
	tx, err := admin.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE naukri247_api"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	return tx
}

func legacyRead(t *testing.T, admin *Store, want ...int64) string {
	t.Helper()
	tx := cutoverReader(t, admin)
	ctx := t.Context()
	defer func() { _ = tx.Rollback(ctx) }()
	var cards, matching, ready []int64
	var data string
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT current_user='naukri247_api' AND NOT (SELECT rolsuper FROM pg_roles WHERE rolname=current_user)
			AND (SELECT complete FROM jobs.published_matching_status)
			AND NOT has_table_privilege(current_user,'jobs.published_ready_matching_jobs','SELECT')
			AND NOT has_table_privilege(current_user,'jobs.published_matching_status','SELECT'),
			ARRAY(SELECT id FROM jobs.published_jobs ORDER BY id),
			ARRAY(SELECT id FROM jobs.published_matching_jobs ORDER BY id),
			ARRAY(SELECT id FROM jobs.published_ready_matching_jobs ORDER BY id),
			jsonb_build_array(
				(SELECT jsonb_agg(CASE WHEN to_jsonb(p)->>'place_line' IS NULL THEN to_jsonb(p)-'place_line' ELSE to_jsonb(p) END ORDER BY id) FROM jobs.published_jobs p),
				(SELECT jsonb_agg(m ORDER BY id) FROM jobs.published_matching_jobs m),
				(SELECT jsonb_agg(r ORDER BY id) FROM jobs.published_ready_matching_jobs r))::text`).
		Scan(&allowed, &cards, &matching, &ready, &data)
	if err != nil || !allowed || !slices.Equal(cards, want) || !slices.Equal(matching, want) || !slices.Equal(ready, want) {
		t.Fatalf("API access=%t cards=%v matching=%v ready=%v want=%v: %v", allowed, cards, matching, ready, want, err)
	}
	return data
}

// b040d92 Jobs.java and MatchingJobsRead.java read raw keys. Pin this
// compatibility result separately from the evidence-aware filter below.
func checkOldDateFilters(t *testing.T, admin *Store) {
	t.Helper()
	ctx := t.Context()
	tx := cutoverReader(t, admin)
	defer func() { _ = tx.Rollback(ctx) }()
	var cards, ordinary, ready []int64
	err := tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT id FROM jobs.published_jobs ORDER BY listed_at DESC,id DESC LIMIT 4),
			ARRAY(SELECT id FROM jobs.published_matching_jobs WHERE posted_at >= '2024-02-01 00:00Z'
				ORDER BY listed_at DESC,id DESC LIMIT 4),
			ARRAY(SELECT id FROM jobs.published_ready_matching_jobs WHERE posted_at >= '2024-02-01 00:00Z'
				ORDER BY listed_at DESC,id DESC LIMIT 4)`).Scan(&cards, &ordinary, &ready)
	want := []int64{4, 3, 2, 1}
	if err != nil || !slices.Equal(cards, want) || !slices.Equal(ordinary, want) || !slices.Equal(ready, want) {
		t.Fatalf("old raw reads cards=%v ordinary=%v ready=%v: %v", cards, ordinary, ready, err)
	}
}

func checkPrivateCutover(t *testing.T, admin *Store) {
	t.Helper()
	ctx := t.Context()
	tx := cutoverReader(t, admin)
	defer func() { _ = tx.Rollback(ctx) }()
	var closed bool
	err := tx.QueryRow(ctx, `
		SELECT NOT EXISTS (SELECT FROM unnest(ARRAY['jobs','job_sources','job_search','legacy_source_dates',
			'legacy_job_dates','job_date_basis','creation_clusters','creation_day_counts',
			'expired_creation_counts','publication_undo','published_job_dates']) AS names(n)
			WHERE has_any_column_privilege(current_user,('jobs.'||n)::regclass,'SELECT,INSERT,UPDATE,REFERENCES')
			   OR has_table_privilege(current_user,('jobs.'||n)::regclass,'DELETE,TRUNCATE,TRIGGER,MAINTAIN'))
		AND NOT has_sequence_privilege(current_user,'jobs.publication_batch','SELECT,UPDATE,USAGE')
		AND NOT has_function_privilege(current_user,'jobs.creation_day_threshold()','EXECUTE')
		AND NOT has_function_privilege(current_user,'jobs.retain_creation_count()','EXECUTE')
		AND NOT has_function_privilege(current_user,'jobs.undo_publication(bigint,bigint)','EXECUTE')`).Scan(&closed)
	if err != nil || !closed {
		t.Fatalf("unexpected API access before grants: %v", err)
	}
	for _, query := range []string{
		"SELECT id FROM jobs.open_jobs", "SELECT id FROM jobs.published_job_dates", "SELECT jobs.creation_day_threshold()",
		"SELECT fact FROM jobs.legacy_job_dates", "SELECT date_fact FROM jobs.job_sources",
		"SELECT jobs.prepare_browse()", "SELECT id FROM jobs.browse_order", "DELETE FROM jobs.browse_dirty",
		"SELECT id FROM jobs.browse_changes", "SELECT id FROM jobs.browse_expected", "SELECT * FROM jobs.browse_state",
		"SELECT date_fact FROM jobs.jobs", "SELECT batch_id FROM jobs.publication_undo",
	} {
		if _, err := tx.Exec(ctx, "SAVEPOINT denied"); err != nil {
			t.Fatal(err)
		}
		_, err := tx.Exec(ctx, query)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Fatalf("expected permission denied for %s: %v", query, err)
		}
		if _, err := tx.Exec(ctx, "ROLLBACK TO denied"); err != nil {
			t.Fatal(err)
		}
	}
}

// Rehearse the later SPEC grants inside a transaction that cannot commit.
// Run the repository's positive and negative role proof without a login.
func stagedCutoverRead(t *testing.T, admin *Store) {
	t.Helper()
	ctx := t.Context()
	tx := cutoverReader(t, admin)
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SET LOCAL ROLE naukri247_crawler;
		SELECT jobs.prepare_browse();
		GRANT EXECUTE ON FUNCTION jobs.creation_day_threshold() TO naukri247_api;
		GRANT SELECT (id,date_kind,date_source,date_value,date_precision,approximate,
			first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
			posted_within_eligible,freshness_eligible,newness_eligible,date_period)
			ON jobs.published_job_dates TO naukri247_api;
		SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	proof, err := os.ReadFile("../../../api/verify-publication-role.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, string(proof)); err != nil {
		t.Fatal(err)
	}
	var exact bool
	if err := tx.QueryRow(ctx, `
		SELECT (SELECT complete FROM jobs.published_browse_status)
		  AND ARRAY(SELECT id FROM jobs.published_browse_order ORDER BY id)
		      =ARRAY(SELECT id FROM jobs.published_jobs ORDER BY id)`).Scan(&exact); err != nil || !exact {
		t.Fatalf("prepared API access=%v: %v", exact, err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_crawler;
		REVOKE SELECT (date_value) ON jobs.published_job_dates FROM naukri247_api;
		SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, "SELECT NOT EXISTS (SELECT id FROM jobs.published_browse_order)").Scan(&exact); err != nil || !exact {
		t.Fatalf("prepared grant bypass: %v", err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_crawler;
		GRANT SELECT (date_value) ON jobs.published_job_dates TO naukri247_api;
		SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	err = tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT p.id FROM jobs.published_jobs p JOIN jobs.published_job_dates d USING(id)
			WHERE d.date_kind='posted' AND d.effective_posted_at >= '2024-02-01 00:00Z'
			AND NOT (d.approximate OR d.after_first_seen OR d.creation_cluster)
			AND d.posted_within_eligible AND d.freshness_eligible AND d.newness_eligible ORDER BY p.id)`).Scan(&ids)
	if err != nil || !slices.Equal(ids, []int64{1}) {
		t.Fatalf("eligible IDs under staged grants %v: %v", ids, err)
	}
}

func TestCutoverReaders(t *testing.T) {
	s, admin := cutover047(t)
	contract := cutoverText(t, s, oldViewContract)
	rows := legacyRead(t, admin, 1, 2, 3, 4)
	checkOldDateFilters(t, admin)
	for range 2 {
		if err := s.Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
		if cutoverText(t, s, oldViewContract) != contract || legacyRead(t, admin, 1, 2, 3, 4) != rows {
			t.Fatal("047 view signature, grants or reader output changed")
		}
		requireWriterState(t, s, `SELECT revision IS NOT NULL AND closing_days='{}'::jsonb
			FROM jobs.published_hold_revision`)
		checkPrivateCutover(t, admin)
		checkOldDateFilters(t, admin)
	}
	stagedCutoverRead(t, admin)
	checkPrivateCutover(t, admin)
	if _, err := s.SyncOldJobs(t.Context(), "enable"); err != nil {
		t.Fatal(err)
	}
	legacyRead(t, admin, 2, 3, 4)
}

func TestCutoverConfirmation(t *testing.T) {
	s, admin := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	legacyInsert(t, s)
	check := func(want ...int64) {
		t.Helper()
		legacyRead(t, admin, want...)
		var dates []int64
		err := s.pool.QueryRow(t.Context(), "SELECT ARRAY(SELECT id FROM jobs.published_job_dates ORDER BY id)").Scan(&dates)
		if err != nil || !slices.Equal(dates, want) {
			t.Fatalf("companion IDs %v want %v: %v", dates, want, err)
		}
	}
	check(1, 2, 3, 4, 5, 6, 7, 8)
	// Inclusive India midnights on both sides of the cutover. One microsecond
	// earlier is stale. A null confirmation is never sufficient here.
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET last_seen_at=CASE WHEN job_id<>3 THEN
			(((now() AT TIME ZONE 'Asia/Kolkata')::date-
				CASE WHEN board_id=4 THEN 14 ELSE 7 END)::timestamp AT TIME ZONE 'Asia/Kolkata')
			- CASE WHEN job_id>4 THEN interval '1 microsecond' ELSE interval '0' END END`)
	check(1, 2, 4)
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET last_seen_at=now();
		INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES(1,'synthetic hold','cutover');
		INSERT INTO jobs.board_quarantine(board_id,reason) VALUES(4,'synthetic quarantine')`)
	check(2, 3, 5, 6, 7)
	cutoverExec(t, s, "DELETE FROM jobs.publication_holds; DELETE FROM jobs.board_quarantine")
	check(1, 2, 3, 4, 5, 6, 7, 8)
	checkCutoverDates(t, s, 1, "2024-02-01 18:30Z", "2024-02-02")
}
