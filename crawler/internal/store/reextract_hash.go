package store

import (
	"bytes"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

// Only advance hashes that can be reproduced with the crawl's own encoder.
// A canonical row can contain a union of locations or a different source's
// description. In that case leave the original source comparison intact.
func verifiedHashes(ctx context.Context, tx pgx.Tx, changed map[int64]reextractRow) (map[int64]hashInput, error) {
	ids := make([]int64, 0, len(changed))
	for id := range changed {
		ids = append(ids, id)
	}
	rows, err := tx.Query(ctx, `
		SELECT j.id, j.content_hash, j.description_hash, s.requisition_id, s.apply_url_norm,
		       CASE WHEN j.details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE j.locations END, j.country_codes, j.work_mode, j.remote_scope, j.location_unknown,
		       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
		       j.domains, j.subdomains, j.department, j.team, j.tech_unsure,
		       j.seniority, j.office_days, j.shift, j.education_level, j.min_cgpa,
		       j.batch_years, j.notice_period_max_days, j.stipend_min, j.stipend_max,
		       j.bond_months, j.via_agency, j.apply_by,
		       ARRAY(SELECT skill_id FROM jobs.job_skills WHERE job_id=j.id ORDER BY skill_id)
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id AND s.content_hash=j.content_hash
		WHERE j.id=ANY($1) AND NOT s.scope_geo`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]hashInput)
	for rows.Next() {
		var id int64
		var h hashInput
		p := &h.posting
		if err := rows.Scan(&id, &h.old, &h.description, &p.RequisitionID, &p.ApplyNorm,
			&p.Locations, &p.CountryCodes, &p.WorkMode, &p.RemoteScope, &p.LocationUnknown,
			&p.SalaryMin, &p.SalaryMax, &p.SalaryCurrency, &p.SalaryPeriod,
			&p.Domains, &p.Subdomains, &p.Department, &p.Team, &p.TechUnsure,
			&p.Seniority, &p.OfficeDays, &p.Shift, &p.EducationLevel, &p.MinCGPA,
			&p.BatchYears, &p.NoticeDays, &p.StipendMin, &p.StipendMax,
			&p.BondMonths, &p.ViaAgency, &p.ApplyBy, &h.skills); err != nil {
			return nil, err
		}
		row := changed[id]
		p.Title, p.JobType, p.ExtractionVersion = row.Title, row.JobType, row.Version
		p.ExpMin, p.ExpMax, p.Fresher, p.Details = row.Min, row.Max, row.Fresher, row.Details
		if bytes.Equal(hashPosting(*p, h.description, h.skills), h.old) {
			out[id] = h
		}
	}
	return out, rows.Err()
}

type hashInput struct {
	posting          Posting
	old, description []byte
	skills           []int32
}

func (h hashInput) refresh(writes *pgx.Batch, id int64, facts reextractFacts, skills []int32) []byte {
	if h.old == nil {
		return nil
	}
	p := h.posting
	if p.ExtractionVersion < extract.Version {
		p.ExpMin, p.ExpMax = facts.Min, facts.Max
		p.Fresher, p.Seniority = facts.Fresher, facts.Seniority
		p.Title = facts.UpdatedTitle
		p.ApplyBy = facts.ApplyBy
		p.ExtractionVersion = extract.Version
		h.skills = skills
	}
	p.Details = facts.Details
	sum := hashPosting(p, h.description, h.skills)
	writes.Queue(`UPDATE jobs.job_sources SET content_hash=$3
		WHERE job_id=$1 AND content_hash=$2 AND NOT scope_geo`, id, h.old, sum)
	return sum
}
