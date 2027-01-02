package store

import (
	"context"
	"fmt"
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
			out = append(out, fmt.Sprintf("%d/%s", id, body))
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
	// The second job retains an alias. Held, closed and moderated jobs
	// must not acquire a published closure even on their last source.
	losing, err := publishedLosingLastSource(ctx, tx, []int64{1, 2, 5, 6, 7}, []int64{1, 2, 6, 7, 8})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := losing[1]; !ok || len(losing) != 1 {
		t.Fatalf("unexpected published closures: %v", losing)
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
	addIndex, removeIndex := companyIndexScripts(t)
	_, removeWide := wideScripts(t)
	exec(removeCareerTextFixture)
	exec(removeWide)
	exec(removeIndex)
	exec(browseScale)
	type node struct {
		Hit      int     `json:"Shared Hit Blocks"`
		Read     int     `json:"Shared Read Blocks"`
		Cost     float64 `json:"Total Cost"`
		Rows     float64 `json:"Actual Rows"`
		Loops    int     `json:"Actual Loops"`
		Index    string  `json:"Index Name"`
		Relation string  `json:"Relation Name"`
		Type     string  `json:"Node Type"`
		Plans    []node
	}
	measure := func(label, sql string, args ...any) node {
		var plan []struct {
			Plan node
			Time float64 `json:"Execution Time"`
		}
		if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE,BUFFERS,TIMING OFF,FORMAT JSON) "+sql, args...).Scan(&plan); err != nil {
			t.Fatal(err)
		}
		p := plan[0].Plan
		t.Logf("crawl %s rows=%.0f cost=%.2f blocks=%d ms=%.3f", label, p.Rows, p.Cost, p.Hit+p.Read, plan[0].Time)
		return p
	}
	// browseScale has no city or expired history distribution. Exercise
	// both at explicit synthetic sizes instead of costing empty tables.
	exec(`INSERT INTO jobs.cities(name) SELECT 'City '||n FROM generate_series(1,1000) n;
	 INSERT INTO jobs.expired_jobs(company_name,platform,source_job_id,requisition_id,apply_url_hash)
	 SELECT 'Example '||(1+n%769),'greenhouse',n::text,n::text,sha256(n::text::bytea) FROM generate_series(1,41853) n;
	 ANALYZE jobs.cities,jobs.expired_jobs;`)
	measure("cities", "SELECT name,id FROM jobs.cities")
	blocked := &crawlStatement{Tx: tx}
	if _, err := blockedSources(ctx, blocked, ApplyInput{Company: "Example 300", Platform: "greenhouse", Postings: []Posting{{SourceJobID: "new", RequisitionID: "R"}}}, nil, map[string]int{"new": 0}); err != nil {
		t.Fatal(err)
	}
	measure("fingerprints", blocked.sql, blocked.args...)
	// Require the actual index, and reject a full jobs or sources scan
	// even if the planner puts one underneath a hash join.
	requireIndex := func(label string, p node) {
		t.Helper()
		found := false
		var visit func(node)
		visit = func(n node) {
			if n.Loops > 0 && n.Index == "jobs_company_id" {
				found = true
			}
			if n.Loops > 0 && n.Type == "Seq Scan" && (n.Relation == "jobs" || n.Relation == "job_sources") {
				t.Errorf("%s scanned %s", label, n.Relation)
			}
			for _, child := range n.Plans {
				visit(child)
			}
		}
		visit(p)
		if !found {
			t.Errorf("%s missing company index", label)
		}
	}
	const originalCatalogSQL = entrySQL + " WHERE j.company_id=$1 ORDER BY j.id,s.first_seen_at,s.id"
	measure("IDs before", "SELECT id FROM jobs.jobs WHERE company_id=$1", 300)
	before := measure("catalog before", originalCatalogSQL, 300)
	measure("ordinary original", originalEmployerSQL, 300, 300, []string{"3076"})
	measure("ordinary lateral before", companyDescriptions, 300, 300, []string{"3076"})
	exec(addIndex)
	if ids := measure("IDs after", "SELECT id FROM jobs.jobs WHERE company_id=$1", 300); ids.Rows != 54 {
		t.Fatalf("expected 54 candidates, got %.0f", ids.Rows)
	}
	after := measure("catalog after", catalogSQL, 300)
	requireIndex("catalog", after)
	if before.Rows != after.Rows {
		t.Fatal("catalog cardinality changed")
	}
	var source int64
	if err := tx.QueryRow(ctx, "SELECT id FROM jobs.job_sources WHERE job_id=3076").Scan(&source); err != nil {
		t.Fatal(err)
	}
	closure := &crawlStatement{Tx: tx}
	if _, err := publishedLosingLastSource(ctx, closure, []int64{3076}, []int64{source}); err != nil {
		t.Fatal(err)
	}
	measure("expiry old", `SELECT j.id FROM unnest($1::bigint[]) AS j(id)
		WHERE NOT EXISTS (SELECT 1 FROM jobs.job_sources s WHERE s.job_id=j.id AND NOT(s.id=ANY($2::bigint[])))
		AND EXISTS (SELECT 1 FROM jobs.published_jobs p WHERE p.id=j.id)`, closure.args...)
	if p := measure("expiry", closure.sql, closure.args...); p.Rows != 1 || p.Hit+p.Read > 2000 {
		t.Errorf("expiry rows=%.0f blocks=%d", p.Rows, p.Hit+p.Read)
	}
	// PREPARE the underlying SELECT, not an EXPLAIN utility statement.
	exec("PREPARE old_cohort AS " + originalEmployerSQL)
	exec("PREPARE new_cohort AS " + companyDescriptions)
	exec("PREPARE employer_catalog AS " + catalogSQL)
	check := func(label string, id int64) {
		params := fmt.Sprintf("(%d,%d,ARRAY['3076'])", id, id)
		old := measure(label+" old", "EXECUTE old_cohort"+params)
		p := measure(label+" current", "EXECUTE new_cohort"+params)
		requireIndex(label, p)
		catalog := measure(label+" catalog", fmt.Sprintf("EXECUTE employer_catalog(%d)", id))
		requireIndex(label+" catalog", catalog)
		var probes int
		var visit func(node)
		visit = func(n node) {
			if n.Index == "jobs_pkey" {
				probes += n.Loops
			}
			for _, child := range n.Plans {
				visit(child)
			}
		}
		visit(p)
		t.Logf("%s jobs_pkey probes=%d", label, probes)
		if old.Rows != p.Rows || float64(probes) < p.Rows || probes > 2*1500 {
			t.Errorf("%s visibility rows=%.0f old=%.0f probes=%d", label, p.Rows, old.Rows, probes)
		}
		limit := map[int64]int{300: 2500, 770: 300}[id]
		if blocks := p.Hit + p.Read; limit > 0 && blocks > limit {
			t.Errorf("%s exceeded %d buffers: %d", label, limit, blocks)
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
	exec("DEALLOCATE old_cohort; DEALLOCATE new_cohort; DEALLOCATE employer_catalog")
}
