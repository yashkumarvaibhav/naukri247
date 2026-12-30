package store

import (
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

const matchingDefinition = "SELECT pg_get_functiondef('jobs.refresh_matching()'::regprocedure)"

func TestMatchingLookupUpgrade(t *testing.T) {
	s, _ := cutover047(t)
	ctx := t.Context()
	const identity = `SELECT jsonb_build_array(oid,proowner,proacl,prosecdef,proconfig)::text
		FROM pg_proc WHERE oid='jobs.refresh_matching()'::regprocedure`
	original, contract := cutoverText(t, s, matchingDefinition), cutoverText(t, s, identity)
	views, data := cutoverText(t, s, oldViewContract), cutoverText(t, s, cutoverRows)
	check := func() {
		t.Helper()
		if cutoverText(t, s, identity) != contract || cutoverText(t, s, oldViewContract) != views ||
			cutoverText(t, s, cutoverRows) != data {
			t.Fatal("changed function identity, grants, views or source data")
		}
		requireWriterState(t, s, `SELECT proowner=current_user::regrole AND prosecdef
			AND proconfig=ARRAY['search_path=pg_catalog']
			AND NOT has_function_privilege('naukri247_api',oid,'EXECUTE')
			AND NOT EXISTS (SELECT FROM aclexplode(coalesce(proacl,acldefault('f',proowner))) WHERE grantee=0)
			FROM pg_proc WHERE oid='jobs.refresh_matching()'::regprocedure`)
	}
	// Interrupt after function replacement commits, before the separate ledger write.
	cutoverExec(t, s, `CREATE FUNCTION jobs.stop_lookup() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'interrupted lookup version' USING ERRCODE='P0500'; END $$;
		CREATE TRIGGER stop_lookup BEFORE INSERT ON jobs.schema_migrations
		FOR EACH ROW WHEN (NEW.version='050') EXECUTE FUNCTION jobs.stop_lookup()`)
	expectCutoverFailure(t, s, "P0500", "interrupted lookup version")
	requireWriterState(t, s, "SELECT max(version)='049' FROM jobs.schema_migrations")
	check()
	installed := cutoverText(t, s, matchingDefinition)
	prefix, suffix, ok := strings.Cut(original, "SELECT * FROM jobs.matching_expected WHERE id=ANY(affected)")
	// Ignore the fixed EXECUTE wrapper and map the sole bound parameter
	// back to its PL/pgSQL name when comparing the untouched suffix.
	prefix, _, _ = strings.Cut(prefix, "    WITH wanted AS MATERIALIZED (")
	normalized := strings.ReplaceAll(installed, "$1", "affected")
	normalized = strings.Replace(normalized, "    $refresh$ USING affected;\n", "", 1)
	if !ok || installed == original || !strings.HasPrefix(installed, prefix) || !strings.HasSuffix(normalized, suffix) {
		t.Fatal("expected only 043's wanted lookup to change")
	}
	cutoverExec(t, s, "DROP FUNCTION jobs.stop_lookup() CASCADE")
	var catalog string
	for pass := range 2 {
		if err := s.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
		check()
		requireWriterState(t, s, "SELECT count(*)=1 FROM jobs.schema_migrations WHERE version='050'")
		if cutoverText(t, s, matchingDefinition) != installed {
			t.Fatal("retry changed function body")
		}
		if pass == 0 {
			catalog = cutoverText(t, s, cutoverCatalog)
		} else if cutoverText(t, s, cutoverCatalog) != catalog {
			t.Fatal("second migration changed catalog or version history")
		}
	}

	// Restore just the saved 043 definition without dropping dependent triggers.
	cutoverExec(t, s, original)
	check()
	if cutoverText(t, s, matchingDefinition) != original {
		t.Fatal("043 definition differs after rollback")
	}
	cutoverExec(t, s, "UPDATE jobs.companies SET name='Restored'")
	requireWriterState(t, s, "SELECT count(*)=4 AND bool_and(company='Restored') FROM jobs.ready_matching")

	// Inspect the migration in its own transaction, then abort the DDL.
	ddl, err := migrations.FS.ReadFile("050_matching_lookup.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, string(ddl)); err != nil {
		t.Fatal(err)
	}
	var locks int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_class c ON c.oid=l.relation
		WHERE l.pid=pg_backend_pid() AND c.relnamespace='jobs'::regnamespace`).Scan(&locks); err != nil || locks != 0 {
		t.Fatalf("050 acquired %d jobs relation locks: %v", locks, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if cutoverText(t, s, matchingDefinition) != original {
		t.Fatal("aborted 050 changed the function")
	}
	cutoverExec(t, s, string(ddl))
	if cutoverText(t, s, matchingDefinition) != installed {
		t.Fatal("050 reinstallation failed")
	}
}
