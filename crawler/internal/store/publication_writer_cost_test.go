package store

import "testing"

// Exercise the exact SELECTs used inside the trigger. A Function Scan would
// hide a full catalogue pass even if its outer filter returned just one row.
func TestCutoverWriterCost(t *testing.T) {
	s, _ := cutover047(t)
	cutoverExec(t, s, `
		INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
			content_hash,description_hash,posted_at,first_seen_at,apply_url)
		SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x','2024-02-01 18:30Z','2024-05-01 18:30Z','https://cutover.test/jobs/'||i
		FROM generate_series(5,4100) i;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
			content_hash,source_posted_at,first_seen_at,last_seen_at)
		SELECT id,2,id::text,title,apply_url,content_hash,posted_at,first_seen_at,now()
		FROM jobs.jobs WHERE id>4`)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET source_posted_at='2024-03-01' WHERE job_id BETWEEN 5 AND 68;
		UPDATE jobs.jobs SET posted_at='2024-03-01' WHERE id BETWEEN 5 AND 68;
		ANALYZE jobs.jobs,jobs.job_sources,jobs.legacy_job_dates,jobs.legacy_source_dates`)
	requireWriterState(t, s, `SELECT count(*)=4100 AND count(DISTINCT id)=4100
		AND count(effective_posted_at)=1 AND min(id) FILTER (WHERE newness_eligible)=1
		FROM jobs.published_job_dates`)

	type node struct {
		Type     string `json:"Node Type"`
		Relation string `json:"Relation Name"`
		Rows     int    `json:"Actual Rows"`
		Loops    int    `json:"Actual Loops"`
		Buffers  int    `json:"Shared Hit Blocks"`
		Plans    []node
	}
	for _, q := range []string{
		"SELECT * FROM jobs.legacy_source_candidates() WHERE owner_id=42",
		"SELECT * FROM jobs.legacy_job_candidates(false) WHERE job_id=42",
		"SELECT * FROM jobs.job_date_basis WHERE id=42",
	} {
		var plans []struct{ Plan node }
		if err := s.pool.QueryRow(t.Context(), "EXPLAIN (ANALYZE,BUFFERS,TIMING OFF,FORMAT JSON) "+q).
			Scan(&plans); err != nil || len(plans) != 1 || plans[0].Plan.Rows != 1 {
			t.Fatalf("%s: %v %v", q, plans, err)
		}
		var inspect func(node)
		inspect = func(n node) {
			if n.Loops > 0 && (n.Type == "Function Scan" || n.Type == "Seq Scan" &&
				(n.Relation == "jobs" || n.Relation == "job_sources" ||
					n.Relation == "legacy_source_dates" || n.Relation == "legacy_job_dates")) {
				t.Errorf("%s: unexpected %s on %s", q, n.Type, n.Relation)
			}
			for _, child := range n.Plans {
				inspect(child)
			}
		}
		inspect(plans[0].Plan)
		t.Logf("%s: %d shared hits", q, plans[0].Plan.Buffers)
	}
}
