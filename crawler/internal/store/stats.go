package store

import (
	"context"
	"fmt"
	"strings"
)

// Stats is the open-job picture printed by `naukri247 stats`.
type Stats struct {
	SchemaVersions   []Count
	OpenJobs         int
	ByPlatform       []Count
	ByWorkMode       []Count
	ByTech           []Count
	FailingBoards    int
	DBBytes          int64
	AvgJobBytes      float64
	DupURL           int
	DupReq           int
	Relations        []Relation
	ByJobType        []Count
	PlatformEffort   []PlatformEffort
	Boards           []BoardEffort
	EffortDurationMS int
	EffortRequests   int
	LatestRunMS      int
}

// PlatformEffort is one platform's sum of the last crawl.
type PlatformEffort struct {
	Platform   string
	Boards     int
	DurationMS int
	Requests   int
}

// BoardEffort is one board's last crawl.
type BoardEffort struct {
	Label      string
	DurationMS int
	Requests   int
}

// Count is a labelled total.
type Count struct {
	Label string
	N     int
}

// Relation is one table's total size, indexes included.
type Relation struct {
	Name  string
	Bytes int64
}

// Stats reads counts. It does not write.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&st.OpenJobs); err != nil {
		return st, err
	}
	var err error
	if st.SchemaVersions, err = s.counts(ctx, `SELECT version, 1 FROM jobs.schema_migrations ORDER BY version`); err != nil {
		return st, err
	}
	if st.ByWorkMode, err = s.counts(ctx, `SELECT work_mode, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return st, err
	}
	if st.ByTech, err = s.counts(ctx, `
		SELECT subdomain, count(*)
		FROM jobs.jobs
		CROSS JOIN LATERAL unnest(subdomains) AS subdomain
		GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return st, err
	}
	if st.ByJobType, err = s.counts(ctx, `SELECT job_type, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return st, err
	}
	if st.ByPlatform, err = s.counts(ctx, `
		SELECT b.platform, count(DISTINCT s.job_id)
		FROM jobs.job_sources s
		JOIN jobs.boards b ON b.id = s.board_id
		GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.boards WHERE failing`).Scan(&st.FailingBoards); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT pg_database_size(current_database())`).Scan(&st.DBBytes); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE(avg(pg_column_size(j)), 0) FROM jobs.jobs j`).Scan(&st.AvgJobBytes); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM (
			SELECT j.company_id, s.apply_url_norm
			FROM jobs.job_sources s
			JOIN jobs.jobs j ON j.id = s.job_id
			WHERE s.apply_url_norm <> ''
			GROUP BY 1, 2
			HAVING count(DISTINCT s.job_id) > 1
		) d`).Scan(&st.DupURL); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM (
			SELECT j.company_id, s.requisition_id
			FROM jobs.job_sources s
			JOIN jobs.jobs j ON j.id = s.job_id
			WHERE s.requisition_id <> ''
			GROUP BY 1, 2
			HAVING count(DISTINCT s.job_id) > 1
		) d`).Scan(&st.DupReq); err != nil {
		return st, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT n.nspname || '.' || c.relname, pg_total_relation_size(c.oid)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'jobs' AND c.relkind = 'r'
		ORDER BY 2 DESC, 1`)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var rel Relation
		if err := rows.Scan(&rel.Name, &rel.Bytes); err != nil {
			return st, err
		}
		st.Relations = append(st.Relations, rel)
	}
	if err := rows.Err(); err != nil {
		return st, err
	}
	prows, err := s.pool.Query(ctx, `
		SELECT platform, count(*), COALESCE(sum(last_duration_ms), 0), COALESCE(sum(last_request_count), 0)
		FROM jobs.boards
		GROUP BY 1
		ORDER BY 3 DESC, 1`)
	if err != nil {
		return st, err
	}
	defer prows.Close()
	for prows.Next() {
		var p PlatformEffort
		if err := prows.Scan(&p.Platform, &p.Boards, &p.DurationMS, &p.Requests); err != nil {
			return st, err
		}
		st.PlatformEffort = append(st.PlatformEffort, p)
		st.EffortDurationMS += p.DurationMS
		st.EffortRequests += p.Requests
	}
	if err := prows.Err(); err != nil {
		return st, err
	}
	brows, err := s.pool.Query(ctx, `
		SELECT CASE WHEN platform = 'workday' THEN platform || '/' || tenant ELSE platform || '/' || token END,
		       last_duration_ms, last_request_count
		FROM jobs.boards
		ORDER BY last_duration_ms DESC, last_request_count DESC, 1`)
	if err != nil {
		return st, err
	}
	defer brows.Close()
	for brows.Next() {
		var b BoardEffort
		if err := brows.Scan(&b.Label, &b.DurationMS, &b.Requests); err != nil {
			return st, err
		}
		st.Boards = append(st.Boards, b)
	}
	if err := brows.Err(); err != nil {
		return st, err
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT duration_ms FROM jobs.crawl_runs ORDER BY id DESC LIMIT 1), 0)`).Scan(&st.LatestRunMS); err != nil {
		return st, err
	}
	return st, nil
}

func (s *Store) counts(ctx context.Context, sql string) ([]Count, error) {
	rows, err := s.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Count
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Label, &c.N); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Format renders stats as plain text.
func (st Stats) Format() string {
	var b strings.Builder
	writeCounts(&b, "schema_version", st.SchemaVersions)
	fmt.Fprintf(&b, "open_jobs=%d failing_boards=%d db_bytes=%d avg_job_bytes=%.1f dup_url=%d dup_req=%d\n",
		st.OpenJobs, st.FailingBoards, st.DBBytes, st.AvgJobBytes, st.DupURL, st.DupReq)
	writeCounts(&b, "platform", st.ByPlatform)
	writeCounts(&b, "work_mode", st.ByWorkMode)
	writeCounts(&b, "tech", st.ByTech)
	writeCounts(&b, "job_type", st.ByJobType)
	fmt.Fprintf(&b, "board_duration_sum_ms=%d board_requests=%d latest_run_ms=%d\n", st.EffortDurationMS, st.EffortRequests, st.LatestRunMS)
	for _, p := range st.PlatformEffort {
		fmt.Fprintf(&b, "platform_time %s boards=%d duration_ms=%d requests=%d\n", p.Platform, p.Boards, p.DurationMS, p.Requests)
	}
	for _, board := range st.Boards {
		fmt.Fprintf(&b, "board %s duration_ms=%d requests=%d\n", board.Label, board.DurationMS, board.Requests)
	}
	for _, rel := range st.Relations {
		fmt.Fprintf(&b, "relation %s bytes=%d\n", rel.Name, rel.Bytes)
	}
	return b.String()
}

func writeCounts(b *strings.Builder, kind string, rows []Count) {
	for _, c := range rows {
		fmt.Fprintf(b, "%s %s=%d\n", kind, c.Label, c.N)
	}
}
