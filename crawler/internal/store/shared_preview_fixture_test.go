package store

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SharedPreview047 exposes the existing Actions-only cutover harness to
// store_test, which can import crawl. Keep confirmation and ready matching
// active. Disjoint ID ranges catch confusion between sources and jobs.
func SharedPreview047(t *testing.T) (*Store, *pgxpool.Pool) {
	t.Helper()
	s, _ := cutover047(t)
	cutoverExec(t, s, `
		DELETE FROM jobs.jobs;
		ALTER TABLE jobs.jobs ALTER COLUMN id RESTART WITH 11;
		ALTER TABLE jobs.job_sources ALTER COLUMN id RESTART WITH 101`)
	if err := s.SyncSkills(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s, s.pool
}

// InsertShared047 retains the ordinary reader's converted content but writes
// only predecessor columns. Neither the contemporary date facts nor any
// private history enter this fixture. The last, absent control is also stale.
func InsertShared047(t *testing.T, s *Store, in ApplyInput) {
	t.Helper()
	ctx := t.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	cities := map[string]int16{}
	for i, row := range in.Postings {
		p := cleanPosting(row)
		desc, digest, skills := s.materialize(p, nil)
		hash := hashPosting(p, digest, skills)
		if !p.HasPlain || len(skills) == 0 || p.ApplyNorm != "" || p.RequisitionID != "" {
			t.Fatalf("unexpected 047 content for %s", p.SourceJobID)
		}
		var job int64
		err := tx.QueryRow(ctx, `
			INSERT INTO jobs.jobs(company_id,title,locations,country_codes,work_mode,job_type,
				posted_at,first_seen_at,apply_url,description,description_hash,content_hash,
				domains,subdomains,tech_unsure,department,details,extraction_version)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'2024-05-01 18:30Z',$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
			RETURNING id`, in.CompanyID, p.Title, p.Locations, p.CountryCodes, p.WorkMode, p.JobType,
			p.PostedAt, p.ApplyURL, desc, digest, hash, textSlice(p.Domains), textSlice(p.Subdomains), p.TechUnsure,
			p.Department, p.Details, p.ExtractionVersion).Scan(&job)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,source_locations,
				apply_url,apply_url_norm,requisition_id,content_hash,source_posted_at,
				first_seen_at,last_seen_at,scope_decision,scope_domains,scope_subdomains,scope_country_codes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'2024-05-02 08:00Z',
				CASE WHEN $11 THEN now()-interval '10 days' ELSE now()-interval '1 day' END,
				'keep',$12,$13,$14)`, job, in.BoardID, p.SourceJobID, p.Title, p.Locations,
			p.ApplyURL, p.ApplyNorm, p.RequisitionID, hash, p.PostedAt,
			i == len(in.Postings)-1, textSlice(p.Domains), textSlice(p.Subdomains), p.CountryCodes)
		if err != nil {
			t.Fatal(err)
		}
		var writes pgx.Batch
		queueSkills(&writes, job, skills)
		if err := writeSearch(ctx, tx, &writes, job, p, p.Locations, skills, cities); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}
