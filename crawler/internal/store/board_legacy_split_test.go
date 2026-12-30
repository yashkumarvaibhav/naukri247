package store

import (
	"context"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Exercise the cbcfadb1 moving, no-duplicate branch with the predecessor's
// actual INSERT and ON CONFLICT column lists. A plain UPDATE would miss the
// distinction between omitted and explicitly supplied evidence.
func TestLegacyWriterSplit(t *testing.T) {
	for _, tc := range []struct {
		id           int64
		reader, kind string
	}{{2, platform.Greenhouse, "first_seen"}, {3, platform.CareerPage, "online_since"}, {4, platform.Workday, "first_seen"}} {
		t.Run(tc.reader, func(t *testing.T) {
			s, _ := cutover047(t)
			ctx := t.Context()
			if err := s.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			// Model a live exclusion or a reviewed bound, plus an undated
			// anchor that keeps the original ID when the titles diverge.
			_, err := s.pool.Exec(ctx, `UPDATE jobs.job_sources s SET date_fact=CASE WHEN s.board_id=3 THEN
				'{"kind":"online_since","creation":true,"source":"careerpage.createdAt","precision":"instant","date":"2024-02-02"}'::jsonb
				ELSE l.fact END FROM jobs.legacy_source_dates l WHERE l.source_id=s.id AND s.job_id=$1`, tc.id)
			if err != nil {
				t.Fatal(err)
			}
			cutoverExec(t, s, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,content_hash,first_seen_at,last_seen_at)
				SELECT id,id,'anchor',title,content_hash,first_seen_at,now() FROM jobs.jobs WHERE id BETWEEN 2 AND 4`)
			key := strconv.FormatInt(tc.id, 10)
			p := cleanPosting(sample(key, "https://cutover.test/jobs/"+key, ""))
			p.Title, p.ApplyNorm = "Different Engineer", p.ApplyURL
			in := ApplyInput{CompanyID: 1, Company: "Cutover", Platform: tc.reader, BoardID: tc.id, Postings: []Posting{p}}
			tx, err := s.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if err = lockJobWrites(ctx, tx); err != nil {
				t.Fatal(err)
			}
			// Partition and findDup are unchanged from cbcfadb1. The newer
			// loader also reads facts. The legacy branch only uses posted.
			c, err := loadCatalog(ctx, tx, in)
			if err != nil {
				t.Fatal(err)
			}
			move, moving := c.moved[key]
			anchor := c.repair[tc.id]
			if !moving || move.job != tc.id || move.posted == nil || move.fact == nil || move.fact.Kind != tc.kind ||
				anchor.id != "anchor" || anchor.posted != nil || anchor.fact != nil {
				t.Fatal("expected split with unchanged stamp and undated anchor")
			}
			p.PostedAt = move.posted
			if dup, err := c.findDup(ctx, tx, in.BoardID, p); err != nil || dup != 0 {
				t.Fatal("unexpected duplicate", dup, err)
			}
			id, err := s.insertJob047(ctx, tx, in, p, map[string]int16{})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = tx.Exec(ctx, "UPDATE jobs.jobs SET first_seen_at=$2 WHERE id=$1", id, move.first); err != nil {
				t.Fatal(err)
			}
			if err = c.restore(ctx, tx); err != nil {
				t.Fatal(err)
			}
			if err = tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			var intact, within, fresh, notify, effective bool
			var kind, source string
			err = s.pool.QueryRow(ctx, `SELECT s.source_job_id=$2 AND s.board_id=$3 AND s.date_fact->>'kind'=$4
				AND s.first_seen_at=j.first_seen_at AND j.first_seen_at='2024-05-01 18:30Z'
				AND j.posted_at=s.source_posted_at AND j.posted_at='2024-02-01 18:30Z'
				AND q.posted_on='2024-02-01' AND d.raw_posted_at=j.posted_at,
				d.date_kind,d.date_source,d.posted_within_eligible,d.freshness_eligible,d.newness_eligible,d.effective_posted_at IS NOT NULL
				FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id
				JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id=$1`, id, key, tc.id, tc.kind).Scan(&intact, &kind, &source, &within, &fresh, &notify, &effective)
			if err != nil || !intact || id == tc.id || kind == "posted" || within || fresh || notify || effective {
				t.Fatalf("split %d->%d source fact=%s intact=%t got %s/%s within=%t fresh=%t new=%t effective=%t err=%v", tc.id, id, tc.kind, intact, kind, source, within, fresh, notify, effective, err)
			}
		})
	}
}

// cbcfadb115ad472ddcdef0d5b739e72d103f374a apply.go:509-541,634-653.
// Only the two function names are suffixed for coexistence with 048.

func (s *Store) insertJob047(ctx context.Context, tx pgx.Tx, in ApplyInput, p Posting, cities map[string]int16) (int64, error) {
	desc, descHash, skillIDs := s.materialize(p, nil)
	sum := hashPosting(p, descHash, skillIDs)
	var jobID int64
	err := tx.QueryRow(ctx, `
		INSERT INTO jobs.jobs (
			company_id, title, locations, country_codes, work_mode, remote_scope, location_unknown,
			job_type, experience_min, experience_max, salary_min, salary_max, salary_currency, salary_period,
			posted_at, apply_url, description, description_hash, domains, subdomains, tech_unsure,
			fresher_friendly, content_hash, department, team,
			seniority, office_days, shift, education_level, min_cgpa, batch_years,
			notice_period_max_days, stipend_min, stipend_max, bond_months, via_agency, apply_by, details, extraction_version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,
			$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38::jsonb,$39)
		RETURNING id`,
		in.CompanyID, p.Title, p.Locations, p.CountryCodes, p.WorkMode, p.RemoteScope, p.LocationUnknown,
		p.JobType, p.ExpMin, p.ExpMax, p.SalaryMin, p.SalaryMax, p.SalaryCurrency, p.SalaryPeriod,
		p.PostedAt, p.ApplyURL, desc, descHash, textSlice(p.Domains), textSlice(p.Subdomains),
		p.TechUnsure, p.Fresher, sum, p.Department, p.Team,
		p.Seniority, p.OfficeDays, p.Shift, p.EducationLevel, p.MinCGPA, i16Slice(p.BatchYears),
		p.NoticeDays, p.StipendMin, p.StipendMax, p.BondMonths, p.ViaAgency, p.ApplyBy,
		string(extract.CanonicalDetails(p.Details)), p.ExtractionVersion).Scan(&jobID)
	if err != nil {
		return 0, err
	}
	if err := insertSource047(ctx, tx, in.BoardID, jobID, p, sum); err != nil {
		return 0, err
	}
	var writes pgx.Batch
	queueSkills(&writes, jobID, skillIDs)
	return jobID, writeSearch(ctx, tx, &writes, jobID, p, p.Locations, skillIDs, cities)
}

func insertSource047(ctx context.Context, tx pgx.Tx, boardID, jobID int64, p Posting, sum []byte) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO jobs.job_sources (
			job_id, board_id, source_job_id, requisition_id, apply_url, apply_url_norm, content_hash, list_signature,
			scope_decision, scope_domains, scope_subdomains, scope_unsure, scope_evidence,
			scope_country_codes, scope_remote_scope, scope_location_unknown, scope_work_mode, scope_geo,source_title,source_posted_at,source_locations)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'keep',$9,$10,$11,$12::jsonb,$13,$14,$15,$16,false,$17,$18,$19)
 ON CONFLICT (board_id,source_job_id) DO UPDATE SET
 job_id=excluded.job_id,requisition_id=excluded.requisition_id,apply_url=excluded.apply_url,
 apply_url_norm=excluded.apply_url_norm,content_hash=excluded.content_hash,list_signature=excluded.list_signature,
 missed_runs=0,source_title=excluded.source_title,source_posted_at=excluded.source_posted_at,
 source_locations=excluded.source_locations,scope_decision='keep',scope_domains=excluded.scope_domains,
 scope_subdomains=excluded.scope_subdomains,scope_unsure=excluded.scope_unsure,scope_evidence=excluded.scope_evidence,
 scope_country_codes=excluded.scope_country_codes,scope_remote_scope=excluded.scope_remote_scope,
 scope_location_unknown=excluded.scope_location_unknown,scope_work_mode=excluded.scope_work_mode,scope_geo=false`,
		jobID, boardID, p.SourceJobID, p.RequisitionID, p.ApplyURL, p.ApplyNorm, sum, p.ListSignature,
		textSlice(p.Domains), textSlice(p.Subdomains), p.TechUnsure, string(scopeEvidence(p.Details)),
		textSlice(p.CountryCodes), p.RemoteScope, p.LocationUnknown, p.WorkMode, p.Title, p.PostedAt, p.Locations)
	return err
}
