package store

import (
	_ "embed"
	"os"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

const browseScale = `
-- Isolated store database. Represent the synthetic user's empty history.
SET LOCAL jit=off;
-- Model cached index lookups on SSD without disabling any plan types.
SET LOCAL random_page_cost=1.1;
CREATE TEMP TABLE job_actions(user_id bigint,job_id bigint) ON COMMIT DROP;
CREATE TEMP TABLE applications(user_id bigint,job_id bigint) ON COMMIT DROP;
INSERT INTO jobs.companies(name,domain)
SELECT 'Example '||n,n||'.example.test' FROM generate_series(1,769) n;
INSERT INTO jobs.boards(company_id,platform,token)
SELECT id,'greenhouse','example-'||id FROM jobs.companies ORDER BY id;
INSERT INTO jobs.jobs(company_id,title,locations,domains,country_codes,job_type,work_mode,
    posted_at,first_seen_at,description,description_hash,content_hash,tech_unsure,fresher_friendly,details)
-- Group siblings share one employer. Spread the creation votes across
-- 769 company-days, including repeated votes on already populated days.
SELECT 1+k%769,CASE WHEN k%34=0 THEN 'Java Engineer ' WHEN k%5=0 THEN 'Python Developer '
              ELSE 'Data Engineer ' END||k,
    ARRAY[CASE WHEN k%2=0 THEN 'Bengaluru' ELSE 'Pune' END],
    ARRAY[CASE WHEN k%7=0 THEN 'hardware_electronics' ELSE 'software_it' END],
    CASE WHEN i<=35836 THEN '{IN}' ELSE '{US}' END::text[],
    CASE WHEN k%179=0 THEN 'internship' ELSE 'full-time' END,'onsite',
    CASE WHEN i=26134 THEN now() ELSE now()-(1+k%769)*interval '1 day' END,now(),body,sha256(body),sha256(i::text::bytea),
    -- Exercise lazy role lookups inside candidates and on the internship
    -- page, but not the Java page. Also reject 1916 unsure jobs outright.
    i<=1915 OR i=26134 OR i BETWEEN 26309 AND 28224,
    k%3=0 OR k%179=0,'{"fresher_friendly_reason":{"value":"internship"}}'
FROM generate_series(1,41853) i
-- 644 triples and 197 pairs. Another 1445 held siblings share these keys.
CROSS JOIN LATERAL (SELECT CASE WHEN i<=1932 THEN (i+2)/3 WHEN i<=2326 THEN 644+(i-1931)/2
    WHEN i BETWEEN 28225 AND 29669 THEN 1+i%841 ELSE i END AS k) x
CROSS JOIN LATERAL (SELECT (SELECT string_agg(sha256((k||'-'||n)::bytea),''::bytea)
    FROM generate_series(1,42) n) AS body) d;
INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
SELECT j.id,j.company_id,i::text,sha256(i::text::bytea),now()
FROM generate_series(1,43081) i JOIN jobs.jobs j ON j.id=1+(i-1)%41853;
INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
INSERT INTO jobs.publication_holds(job_id,reason,batch_id)
SELECT i,'fixture','speed' FROM generate_series(28225,35836) i;
INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),
       decode(repeat('01',384),'hex'),200 FROM jobs.jobs WHERE id<=40209;
INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
SELECT id,'{backend}','backend',0.1,'test',CASE WHEN id<=26308
    OR id BETWEEN 28225 AND 28263 THEN 0.3 ELSE 0 END FROM jobs.jobs WHERE id<=40209;
UPDATE jobs.hidden_tech SET enabled=true;
INSERT INTO jobs.legacy_job_dates
SELECT id,company_id,posted_at,'{"kind":"posted","source":"lever.createdAt","creation":true,"precision":"instant"}'
FROM jobs.jobs WHERE id IN (
    -- One vote per employer, plus four more for the first 73 clusters.
    -- Each run lies outside the candidate ranges so its key equals its ID.
    SELECT 3076+n+769*(n%27) FROM generate_series(1,769) n
    UNION ALL
    SELECT 769*r+n FROM generate_series(42,45) r,generate_series(1,73) n
);
-- As in the live plan, legacy evidence also contains non-voters. Keep
-- the creation subset sparse and distributed across the heap.
INSERT INTO jobs.legacy_job_dates
SELECT id,company_id,posted_at,'{"kind":"posted","source":"jsonld.datePosted","precision":"instant"}'
FROM jobs.jobs WHERE id%3=0 ON CONFLICT DO NOTHING;
UPDATE jobs.jobs SET date_fact='{"kind":"posted","source":"lever.createdAt","creation":true,"precision":"instant"}'
WHERE id BETWEEN 30001 AND 30297 AND id%3=1;
ANALYZE jobs.jobs, jobs.job_sources, jobs.job_roles, jobs.legacy_job_dates, jobs.publication_holds,
        jobs.companies, jobs.boards, jobs.expired_creation_counts;
-- Discard bulk-load events only in this isolated fixture. TRUNCATE
-- invalidates certification and forces a full build without dead events.
TRUNCATE jobs.browse_dirty;
DELETE FROM jobs.browse_state;
SELECT jobs.prepare_browse();
ANALYZE jobs.browse_order, jobs.browse_dirty, jobs.browse_state;
DO $$
BEGIN
    IF (SELECT count(*) FROM jobs.jobs)<>41853
       OR (SELECT count(*) FROM jobs.job_roles)<>40209
       OR (SELECT count(*) FROM jobs.job_sources)<>43081
       OR (SELECT count(*) FROM jobs.publication_holds)<>7612
       OR (SELECT count(*) FROM jobs.jobs WHERE tech_unsure)<>3832
       OR (SELECT count(*) FROM jobs.browse_order)<>26308
       OR (SELECT count(*) FROM jobs.hidden_tech_picks)<>1916
       OR (SELECT count(*) FROM jobs.hidden_tech_roles)<>26347
       OR (SELECT sum(jsonb_array_length(g)) FROM jobs.browse_state,
           jsonb_array_elements(candidates) g)<>3771
       OR NOT (SELECT count(*)=841 AND sum(cardinality(members))=2326 FROM jobs.published_openings)
    THEN RAISE EXCEPTION 'Wrong publication fixture'; END IF;
END $$;
`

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
	if err := lockJobWrites(ctx, tx); err != nil {
		t.Fatal(err)
	}
	up, down := speedScripts(t)
	_, removeIndex := companyIndexScripts(t)
	// Measure the rollback and upgrade on identical rows. Preserve 056's
	// ordinary answer independently of changes to either 057 reader.
	for _, sql := range []string{
		removeIndex, down, browseScale,
		"CREATE TEMP TABLE oracle(label text PRIMARY KEY, card jsonb, ids bigint[]) ON COMMIT DROP",
		browseCompare,
		up, "SELECT jobs.prepare_browse(); ANALYZE jobs.browse_order, jobs.browse_dirty",
		browseCompare,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%+v", err)
		}
	}
	plans, err := tx.Query(ctx, `WITH RECURSIVE nodes AS (
 SELECT label,doc->0->'Plan' AS node,0 AS depth FROM wide_plans
 UNION ALL SELECT label,child,depth+1 FROM nodes CROSS JOIN LATERAL jsonb_array_elements(node->'Plans') child)
 SELECT label,depth,node->>'Node Type',coalesce(node->>'Relation Name',''),node->>'Actual Rows',node->>'Shared Hit Blocks',node->>'Shared Read Blocks'
 FROM nodes WHERE depth<4 OR node->>'Relation Name'='browse_order' ORDER BY label,depth`)
	if err != nil {
		t.Fatal(err)
	}
	for plans.Next() {
		v, err := plans.Values()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("wide plan [version depth node relation rows hit read] %v", v)
	}
	if err := plans.Err(); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx, "SELECT version,label,ms::float8,blocks,probes FROM measurements ORDER BY version,seq")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var version, label string
		var ms float64
		var blocks, probes int64
		if err := rows.Scan(&version, &label, &ms, &blocks, &probes); err != nil {
			t.Fatal(err)
		}
		t.Logf("browse %s %s %.2f ms %d buffers jobs_pkey probes=%d", version, label, ms, blocks, probes)
		// A benchmark that silently skips the role or date subplans can
		// pass the ceiling without exercising the expensive live case.
		if version == "056" && (label == "one word" || label == "type") {
			want := int64(26347 + 21*1061)
			if label == "type" {
				want += 2 * 26347
			}
			if probes < want {
				t.Errorf("056 %s only exercised %d jobs_pkey probes, want >= %d", label, probes, want)
			}
		}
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
	// Isolate the 056/057 comparison in this fixture. Keep both 059
	// display expressions on each side, including the town projection.
	wide, err := migrations.FS.ReadFile("059_wide_places.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, expr, ok := strings.Cut(string(wide), "CASE WHEN cardinality(p.locations)=0")
	if !ok {
		t.Fatal("missing location projection")
	}
	locations, _, ok := strings.Cut(expr, " AS locations,")
	if !ok {
		t.Fatal("missing location alias")
	}
	preserve := func(script []byte) string {
		body := strings.Replace(string(script), "AS resolved_tech", "AS resolved_tech, p.place_line", 1)
		return strings.Replace(body, "p.locations,", "CASE WHEN cardinality(p.locations)=0"+locations+" AS locations,", 1)
	}
	return preserve(up), strings.Replace(preserve(down), "version>'057'", "version>'057' AND version<>'059'", 1)
}

func TestBrowseSpeedRollback(t *testing.T) {
	s := testStore(t)
	up, down := speedScripts(t)
	addIndex, removeIndex := companyIndexScripts(t)
	cutoverExec(t, s, removeIndex)
	defer cutoverExec(t, s, addIndex)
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
	exec(`INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(1,true,'moderate sibling')`)
	check(ready)
	check(`SELECT group_id=2 AND cardinality(members)=2 AND members @> ARRAY[2,3]::bigint[]
		FROM jobs.published_browse_openings`)
	exec("DELETE FROM jobs.job_moderation WHERE job_id=1")
	check(triple)
}
