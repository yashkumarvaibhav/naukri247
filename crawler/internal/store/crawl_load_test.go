package store

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

const originalEmployerSQL = `
 SELECT j.company_id,j.description FROM jobs.published_jobs published JOIN jobs.jobs j USING(id)
 WHERE ($1::bigint=0 OR j.company_id=$1) AND j.description IS NOT NULL
 AND ($2::bigint=0 OR NOT EXISTS (
 SELECT 1 FROM jobs.job_sources s WHERE s.job_id=j.id AND s.board_id=$2 AND s.source_job_id=ANY($3::text[])))`

// Capture the actual statement and bindings before Observe collapses duplicate clauses.
type crawlStatement struct {
	pgx.Tx
	sql  string
	args []any
}

func (q *crawlStatement) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	q.sql, q.args = sql, args
	return q.Tx.Query(ctx, "SELECT 1 WHERE false")
}

func TestCrawlEmployerRows(t *testing.T) {
	ctx := t.Context()
	tx, err := testStore(t).pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
 INSERT INTO jobs.companies(name,domain) SELECT 'Employer '||i,i||'.example.test' FROM generate_series(1,3) i;
 INSERT INTO jobs.boards(company_id,platform,token) VALUES(2,'greenhouse','one'),(3,'greenhouse','two'),(3,'greenhouse','three');
 INSERT INTO jobs.jobs(company_id,title,domains,country_codes,job_type,work_mode,description,description_hash,content_hash,apply_by)
 SELECT CASE WHEN i=1 THEN 2 ELSE 3 END,'Engineer','{software_it}','{IN}','full-time','onsite',i::text::bytea,
 sha256(i::text::bytea),sha256(i::text::bytea),CASE WHEN i=6 THEN current_date-3 END FROM generate_series(1,7) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
 SELECT i,b,k,sha256(i::text::bytea),now() FROM (VALUES(1,1,'x'),(2,2,'x'),(2,3,'alias'),(3,3,'x'),(4,2,'y'),(5,2,'h'),(6,2,'c'),(7,3,'m')) v(i,b,k);
 INSERT INTO jobs.publication_holds(job_id,reason,batch_id) VALUES(5,'fixture','crawl');
 INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(7,true,'moderation');`)
	if err != nil {
		t.Fatal(err)
	}
	bodies := func(sql string, args ...any) []string {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var id int64
			var body []byte
			if err := rows.Scan(&id, &body); err != nil {
				t.Fatal(err)
			}
			out = append(out, string(body))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		slices.Sort(out)
		return out
	}
	for _, tc := range []struct {
		company, board int64
		refreshed      []string
		count          int
	}{
		{1, 0, nil, 0}, {2, 1, nil, 1}, {3, 0, []string{"x"}, 3}, {3, 2, []string{}, 3},
		{3, 2, []string{"y", "x", "x"}, 1}, {3, 3, []string{"alias"}, 2}, {0, 0, nil, 4}, {0, 2, []string{"x"}, 3},
	} {
		q := &crawlStatement{Tx: tx}
		if _, err := readEmployerBoilerplate(ctx, q, tc.company, tc.board, tc.refreshed); err != nil {
			t.Fatal(err)
		}
		want := bodies(originalEmployerSQL, tc.company, tc.board, tc.refreshed)
		got := bodies(q.sql, q.args...)
		if len(want) != tc.count || !slices.Equal(got, want) {
			t.Errorf("%+v: got %v old %v", tc, got, want)
		}
	}
}

func TestCrawlEmployerLoad(t *testing.T) {
	ctx := t.Context()
	tx, err := testStore(t).pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	exec := func(sql string) {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(browseScale)
	measure := func(label, sql string, args ...any) int {
		var raw []byte
		if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE,BUFFERS,FORMAT JSON) "+sql, args...).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var plan []struct {
			Plan struct {
				Hit  int     `json:"Shared Hit Blocks"`
				Read int     `json:"Shared Read Blocks"`
				Cost float64 `json:"Total Cost"`
				Rows int     `json:"Actual Rows"`
			}
			Time float64 `json:"Execution Time"`
		}
		if err := json.Unmarshal(raw, &plan); err != nil {
			t.Fatal(err)
		}
		p := plan[0].Plan
		t.Logf("crawl %s rows=%d cost=%.2f blocks=%d ms=%.3f", label, p.Rows, p.Cost, p.Hit+p.Read, plan[0].Time)
		return p.Hit + p.Read
	}
	measure("IDs", "SELECT id FROM jobs.jobs WHERE company_id=$1", 300)
	measure("catalog", entrySQL+" WHERE j.company_id=$1 ORDER BY j.id,s.first_seen_at,s.id", 300)
	closure := &crawlStatement{Tx: tx}
	if _, err := publishedLosingLastSource(ctx, closure, []int64{3076}, []int64{3076}); err != nil {
		t.Fatal(err)
	}
	measure("expiry", closure.sql, closure.args...)
	check := func(label string, id int64) {
		q := &crawlStatement{Tx: tx}
		ids := []string{"3076"}
		if _, err := readEmployerBoilerplate(ctx, q, id, id, ids); err != nil {
			t.Fatal(err)
		}
		measure(label+" old", originalEmployerSQL, id, id, ids)
		if blocks := measure(label+" current", q.sql, q.args...); id != 771 && blocks > 2000 {
			t.Errorf("%s exceeded 2000 buffers: %d", label, blocks)
		}
	}
	check("ordinary", 300)
	exec(`INSERT INTO jobs.companies(name,domain) VALUES('Small','small.test'),('Large','large.test');
 UPDATE jobs.jobs SET company_id=CASE WHEN id=4000 THEN 770 ELSE 771 END WHERE id BETWEEN 4000 AND 5500;`)
	for _, phase := range []string{"stale", "analyzed"} {
		if phase == "analyzed" {
			exec("ANALYZE jobs.jobs")
		}
		for _, mode := range []string{"force_custom_plan", "force_generic_plan"} {
			exec("SET LOCAL plan_cache_mode=" + mode)
			check(phase+" "+mode+" small", 770)
			check(phase+" "+mode+" large", 771)
		}
	}
}
