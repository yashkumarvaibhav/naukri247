package store

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

func wideScripts(t *testing.T) (string, string) {
	t.Helper()
	up, err := migrations.FS.ReadFile("059_wide_places.sql")
	if err != nil {
		t.Fatal(err)
	}
	down, err := os.ReadFile("../../../ops/rollback-059.sql")
	if err != nil {
		t.Fatal(err)
	}
	return string(up), string(down)
}

// Fresh fixtures have no automatic career holds. Restore the 055 index
// before testing historical rollbacks, including the 059 downgrade guard.
const removeCareerTextFixture = `
 DROP INDEX jobs.publication_holds_one_active;
 CREATE UNIQUE INDEX publication_holds_one_active ON jobs.publication_holds
 (job_id,(batch_id='automatic-age'),(batch_id='automatic-judge')) WHERE active;
 DELETE FROM jobs.schema_migrations WHERE version='060';`

func rollbackWide(t *testing.T, s *Store) {
	t.Helper()
	cutoverExec(t, s, removeCareerTextFixture)
	_, down := wideScripts(t)
	cutoverExec(t, s, down)
	t.Cleanup(func() {
		if err := s.Migrate(context.Background()); err != nil {
			t.Fatal(err)
		}
	})
}

func install058(t *testing.T, s *Store) {
	t.Helper()
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, t.Context(), s, slices.DeleteFunc(names, func(n string) bool { return n[:3] > "058" }))
	requireWriterState(t, s, "SELECT max(version)='058' FROM jobs.schema_migrations")
}

func TestWideRollback(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	install058(t, s)
	up, down := wideScripts(t)
	exec := func(sql string) { cutoverExec(t, s, sql) }
	check := func(sql string) { requireWriterState(t, s, sql) }
	exec("GRANT SELECT (id) ON jobs.published_jobs TO PUBLIC")
	const views = `SELECT jsonb_agg(jsonb_build_array(c.relname,pg_get_viewdef(c.oid),c.reloptions,
		(SELECT jsonb_agg(jsonb_build_array(attname,atttypid,attacl) ORDER BY attnum)
		 FROM pg_attribute WHERE attrelid=c.oid AND attnum>0 AND NOT attisdropped)) ORDER BY c.relname)::text
		FROM pg_class c WHERE relnamespace='jobs'::regnamespace AND relkind='v'`
	before := cutoverText(t, s, views)
	exec(up)
	if err := s.SyncSkills(ctx); err != nil {
		t.Fatal(err)
	}
	vectorBoard(t, s, 1)
	exec(`UPDATE jobs.jobs SET locations='{}',place_line='Kerala',wide_city='Kochi';
		SELECT jobs.prepare_browse()`)
	const projected = `SELECT place_line='Kerala' AND locations=ARRAY['Kochi'] FROM jobs.published_jobs`
	check(projected)
	_, err := s.pool.Exec(ctx, "INSERT INTO jobs.schema_migrations(version) VALUES ('060');"+down)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "P0001" || pg.Message != "Later migrations installed" {
		t.Fatalf("expected later migration refusal, got %v", err)
	}
	check(projected)
	exec(down)
	check(`SELECT max(version)='058' AND NOT EXISTS (SELECT FROM pg_attribute
		WHERE attrelid='jobs.jobs'::regclass AND attname IN ('place_line','wide_city') AND NOT attisdropped)
		FROM jobs.schema_migrations`)
	if cutoverText(t, s, views) != before {
		t.Fatal("059 rollback changed 058 view definitions, options or columns")
	}
	exec("REVOKE SELECT (id) ON jobs.published_jobs FROM PUBLIC")
	check("SELECT NOT complete FROM jobs.published_browse_status")
	check("SELECT cardinality(locations)=0 FROM jobs.published_jobs")
	exec("SELECT jobs.prepare_browse()")
	checkBrowseIDs(t, s)
	exec(up)
	check("SELECT NOT complete FROM jobs.published_browse_status")
	check("SELECT place_line IS NULL AND wide_city IS NULL FROM jobs.jobs")
	exec("UPDATE jobs.jobs SET place_line='Kerala',wide_city='Kochi'; SELECT jobs.prepare_browse()")
	check(projected)
	checkBrowseIDs(t, s)
}
