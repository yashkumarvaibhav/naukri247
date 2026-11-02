package store

import (
	"context"
	"fmt"
	"strings"
)

// Stats is the open-job picture printed by `naukri247 stats`.
type Stats struct {
	OpenJobs      int
	ByPlatform    []Count
	ByWorkMode    []Count
	ByTech        []Count
	FailingBoards int
	DBBytes       int64
	AvgJobBytes   float64
	DupURL        int
	DupReq        int
	Relations     []Relation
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
	if st.ByWorkMode, err = s.counts(ctx, `SELECT work_mode, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
		return st, err
	}
	if st.ByTech, err = s.counts(ctx, `SELECT tech_category, count(*) FROM jobs.jobs GROUP BY 1 ORDER BY 2 DESC, 1`); err != nil {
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
	return st, rows.Err()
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
	fmt.Fprintf(&b, "open_jobs=%d failing_boards=%d db_bytes=%d avg_job_bytes=%.1f dup_url=%d dup_req=%d\n",
		st.OpenJobs, st.FailingBoards, st.DBBytes, st.AvgJobBytes, st.DupURL, st.DupReq)
	writeCounts(&b, "platform", st.ByPlatform)
	writeCounts(&b, "work_mode", st.ByWorkMode)
	writeCounts(&b, "tech", st.ByTech)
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
