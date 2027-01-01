package store

import (
	_ "embed"
	"os"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

//go:embed testdata/browse_scale.sql
var browseScale string

//go:embed testdata/browse_compare.sql
var browseCompare string

func TestBrowseSpeed(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	up, down := speedScripts(t)
	// Measure the rollback and upgrade on identical rows. Preserve 056's
	// ordinary answer independently of changes to either 057 reader.
	for _, sql := range []string{
		down, browseScale,
		"CREATE TEMP TABLE oracle(label text PRIMARY KEY, card jsonb, ids bigint[]) ON COMMIT DROP",
		browseCompare,
		up, "SELECT jobs.prepare_browse(); ANALYZE jobs.browse_order, jobs.browse_dirty",
		browseCompare,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%+v", err)
		}
	}
	rows, err := tx.Query(ctx, "SELECT version,label,ms::float8,blocks FROM measurements ORDER BY version,seq")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var version, label string
		var ms float64
		var blocks int64
		if err := rows.Scan(&version, &label, &ms, &blocks); err != nil {
			t.Fatal(err)
		}
		t.Logf("browse %s %s %.2f ms %d buffers", version, label, ms, blocks)
		if version == "057" && blocks > 60000 {
			t.Errorf("%s exceeded 60000 buffers", label)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func speedScripts(t *testing.T) (string, string) {
	t.Helper()
	up, err := migrations.FS.ReadFile("057_prepared_speed.sql")
	if err != nil {
		t.Fatal(err)
	}
	down, err := os.ReadFile("../../../ops/rollback-057.sql")
	if err != nil {
		t.Fatal(err)
	}
	return string(up), string(down)
}

func TestBrowseSpeedRollback(t *testing.T) {
	s := testStore(t)
	up, down := speedScripts(t)
	vectorBoard(t, s, 4)
	exec := func(sql string) { cutoverExec(t, s, sql) }
	check := func(sql string) { requireWriterState(t, s, sql) }
	exec(`UPDATE jobs.jobs SET title='same',description='body',description_hash=sha256('body'::bytea),
		locations='{Pune}',apply_by=CASE WHEN id=4 THEN '2001-01-01'::date END;
		SELECT jobs.prepare_browse()`)
	const triple = `SELECT group_id=1 AND cardinality(members)=3 AND members @> ARRAY[1,2,3]::bigint[]
		FROM jobs.published_browse_openings`
	const invalid = "SELECT NOT complete FROM jobs.published_browse_status"
	const ready = "SELECT complete AND NOT live_regroup FROM jobs.published_browse_status"
	check(triple)
	exec(down)
	check(invalid)
	check(triple)
	exec("SELECT jobs.prepare_browse()")
	check(ready)
	check(`SELECT NOT EXISTS (SELECT FROM jobs.published_job_dates WHERE id=4)
		AND NOT EXISTS (SELECT FROM jobs.published_jobs WHERE id=4)`)
	// Hold the second view open. A failed install must undo even the first replacement.
	ctx := t.Context()
	holder, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	if _, err := holder.Exec(ctx, "SELECT id FROM jobs.published_job_dates LIMIT 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, up); err == nil {
		t.Fatal("expected lock timeout")
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	check(`SELECT NOT EXISTS (SELECT FROM jobs.schema_migrations WHERE version='057')
		AND pg_get_viewdef('jobs.published_jobs'::regclass) LIKE '%hidden_tech_picks%'`)
	check(ready)
	exec(up)
	check(invalid)
	exec(up)
	exec("SELECT jobs.prepare_browse()")
	check(ready)
	check(triple)
	exec(`INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'test')`)
	check(ready)
	check(`SELECT group_id=2 AND cardinality(members)=2 AND members @> ARRAY[2,3]::bigint[]
		FROM jobs.published_browse_openings`)
	exec("DELETE FROM jobs.job_moderation WHERE job_id=1")
	check(triple)
}
