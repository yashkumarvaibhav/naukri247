package store

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func cutoverText(t *testing.T, s *Store, query string) string {
	t.Helper()
	var got string
	if err := s.pool.QueryRow(t.Context(), query).Scan(&got); err != nil {
		t.Fatal(err)
	}
	return got
}

func expectCutoverFailure(t *testing.T, s *Store, code, detail string) {
	t.Helper()
	err := s.Migrate(t.Context())
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != code || !strings.Contains(err.Error(), detail) {
		t.Fatalf("expected %s (%s), got %v", code, detail, err)
	}
}

// Include indexes, sequences, functions, triggers and both added columns.
// Compare identities too: a repeat should skip the recorded version.
const cutoverCatalog = `
	SELECT jsonb_build_array(
		(SELECT jsonb_agg(jsonb_build_array(c.oid,c.relname,c.relkind,c.relacl,c.reloptions,
			a.attnum,a.attname,a.atttypid,a.atttypmod,a.attacl) ORDER BY c.oid,a.attnum)
		 FROM pg_class c LEFT JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0
		 WHERE c.relnamespace='jobs'::regnamespace),
		(SELECT jsonb_agg(jsonb_build_array(oid,proname,proacl,xmin::text) ORDER BY oid)
		 FROM pg_proc WHERE pronamespace='jobs'::regnamespace),
		(SELECT jsonb_agg(jsonb_build_array(t.oid,t.tgname) ORDER BY t.oid)
		 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid WHERE c.relnamespace='jobs'::regnamespace),
		(SELECT jsonb_agg(m ORDER BY version) FROM jobs.schema_migrations m)
	)::text`

// Remove only the two new keys. xmin detects a rewrite to identical values.
const cutoverRows = `
	SELECT jsonb_agg(jsonb_build_array(CASE WHEN to_jsonb(j)->>'place_line' IS NULL AND to_jsonb(j)->>'wide_city' IS NULL
        THEN to_jsonb(j)-'date_fact'-'place_line'-'wide_city' ELSE to_jsonb(j)-'date_fact' END,j.xmin::text,
		to_jsonb(s)-'date_fact',s.xmin::text,to_jsonb(q),q.xmin::text) ORDER BY j.id,s.id)::text
	FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id`

const cutoverHistory = `
	SELECT jsonb_build_array(
		(SELECT jsonb_agg(jsonb_build_array(l,l.xmin::text) ORDER BY job_id) FROM jobs.legacy_job_dates l),
		(SELECT jsonb_agg(jsonb_build_array(l,l.xmin::text) ORDER BY source_id) FROM jobs.legacy_source_dates l)
	)::text`

func checkInstallation(t *testing.T, s *Store, recorded bool) {
	t.Helper()
	var ok bool
	err := s.pool.QueryRow(t.Context(), `
		SELECT current_user='naukri247_crawler'
			AND NOT has_database_privilege(current_database(),'CREATE')
			AND (SELECT count(*) FROM jobs.schema_migrations WHERE version='047')=1
			AND EXISTS(SELECT FROM jobs.schema_migrations WHERE version='048')=$1
			AND (SELECT count(*) FROM pg_attribute WHERE attrelid IN ('jobs.jobs'::regclass,
				'jobs.job_sources'::regclass) AND attname='date_fact' AND atttypid='jsonb'::regtype
				AND NOT attnotnull AND NOT atthasdef)=2
			AND (SELECT reloptions @> ARRAY['security_barrier=true'] FROM pg_class
				WHERE oid='jobs.published_job_dates'::regclass)
			AND (SELECT count(*) FROM jobs.legacy_job_dates)=3
			AND (SELECT count(*) FROM jobs.legacy_source_dates)=3
			AND (SELECT count(*) FROM jobs.legacy_job_dates l
				JOIN jobs.job_sources s ON s.job_id=l.job_id
				JOIN jobs.legacy_source_dates h ON h.source_id=s.id
				WHERE h.source_key=s.source_job_id AND h.board_id=s.board_id AND l.company_id=1
				AND h.stamp=s.source_posted_at AND l.stamp=h.stamp AND l.fact=h.fact
				AND l.fact->>'source'=CASE l.job_id WHEN 2 THEN 'legacy.greenhouse.updated_at'
					WHEN 3 THEN 'legacy.careerpage.json' WHEN 4 THEN 'legacy.workday.postedOn' END)=3`,
		recorded).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("048 installation (recorded=%t): %v", recorded, err)
	}
	checkCutoverDates(t, s, 1, "2024-02-01 18:30Z", "2024-02-02")
}

func TestCutoverMigration(t *testing.T) {
	s, _ := cutover047(t)
	if got := cutoverText(t, s, `SELECT max(version) FROM jobs.schema_migrations`); got != "047" {
		t.Fatalf("starting at %s", got)
	}
	before, rows := cutoverText(t, s, cutoverCatalog), cutoverText(t, s, cutoverRows)
	// Fail the last function definition, after the snapshot, trigger, view
	// and undo table. Run the exact embedded file via Store.Migrate.
	cutoverExec(t, s, `CREATE FUNCTION jobs.undo_publication(bigint,bigint)
		RETURNS boolean LANGUAGE sql AS 'SELECT false'`)
	expectCutoverFailure(t, s, "42P13", "apply migration 048")
	cutoverExec(t, s, "DROP FUNCTION jobs.undo_publication(bigint,bigint)")
	if cutoverText(t, s, cutoverCatalog) != before || cutoverText(t, s, cutoverRows) != rows {
		t.Fatal("failed 048 changed the 047 catalog, ledger or stored rows")
	}

	var installed, history string
	for pass := range 2 {
		if err := s.Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
		checkInstallation(t, s, true)
		if cutoverText(t, s, cutoverRows) != rows {
			t.Fatalf("pass %d rewrote 047 data", pass)
		}
		if pass == 0 {
			installed, history = cutoverText(t, s, cutoverCatalog), cutoverText(t, s, cutoverHistory)
		} else if cutoverText(t, s, cutoverCatalog) != installed || cutoverText(t, s, cutoverHistory) != history {
			t.Fatal("repeat changed catalog, ledger or snapshot rows")
		}
	}
}

// The version insert is a separate statement. Distinguish that interruption
// from a failure inside the migration. Retry with ingestion still paused.
func TestCutoverInterruptedVersionRecord(t *testing.T) {
	s, _ := cutover047(t)
	cutoverExec(t, s, `
		CREATE FUNCTION jobs.stop_record() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'interrupted version record' USING ERRCODE='P0480'; END $$;
		CREATE TRIGGER stop_record BEFORE INSERT ON jobs.schema_migrations
		FOR EACH ROW WHEN (NEW.version='048') EXECUTE FUNCTION jobs.stop_record()`)
	expectCutoverFailure(t, s, "P0480", "interrupted version record")
	checkInstallation(t, s, false)
	history := cutoverText(t, s, cutoverHistory)
	cutoverExec(t, s, "DROP FUNCTION jobs.stop_record() CASCADE")
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	checkInstallation(t, s, true)
	if cutoverText(t, s, cutoverHistory) != history {
		t.Fatal("retry replaced existing snapshots")
	}
}
