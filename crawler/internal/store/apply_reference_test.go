// Frozen board writer from 60a6f5e7. Shared policy helpers remain identical.
package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// oldApplyBoard merges one successful board observation. It is the only writer of job rows.
// A hook error rolls the whole board back, including the miss that would have deleted the job.
func (s *Store) oldApplyBoard(ctx context.Context, in ApplyInput) (ApplyResult, error) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ApplyResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockJobWrites(ctx, tx); err != nil {
		return ApplyResult{}, err
	}

	if err := touchBoard(ctx, tx, in); err != nil {
		return ApplyResult{}, err
	}
	var res ApplyResult
	if in.NotModified {
		n, err := s.oldConfirmMisses(ctx, tx, in)
		if err != nil {
			return ApplyResult{}, err
		}
		res.Expired = n
		if !in.Truncated {
			if err := confirmSources(ctx, tx, in.BoardID, nil, false); err != nil {
				return ApplyResult{}, err
			}
		}
	} else {
		res, err = s.oldApplyFull(ctx, tx, in)
		if err != nil {
			return ApplyResult{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ApplyResult{}, err
	}
	return res, nil
}

func (s *Store) oldApplyFull(ctx context.Context, tx pgx.Tx, in ApplyInput) (ApplyResult, error) {
	existing, err := oldLoadSources(ctx, tx, in.BoardID)
	if err != nil {
		return ApplyResult{}, err
	}
	// Resolve source dates before CR-8 considers a partition. An edit or a
	// conflicting new observation must not follow a source into another job.
	in.Postings = slices.Clone(in.Postings)
	now := time.Now()
	firstByID := make(map[string]int, len(in.Postings))
	for i := range in.Postings {
		p := &in.Postings[i]
		p.resolveSource(in.Platform, existing[p.SourceJobID], now)
		if idx, ok := firstByID[p.SourceJobID]; ok {
			prior := &in.Postings[idx]
			if prior.Title == p.Title && prior.RequisitionID == p.RequisitionID && prior.ApplyNorm == p.ApplyNorm {
				prior.PostedAt, prior.DateFact = chooseDate(prior.PostedAt, prior.DateFact, p.PostedAt, p.DateFact)
			}
		} else {
			firstByID[p.SourceJobID] = i
		}
	}
	catalog, err := loadCatalog(ctx, tx, in)
	if err != nil {
		return ApplyResult{}, err
	}
	var res ApplyResult
	touched := map[int64]bool{}
	seen := map[string]struct{}{}
	cities := cityWrites{map[string]int16{}, &res}
	var startCuts map[string]int
	var partial bool
	if in.Platform == platform.CareerPage {
		startCuts, partial = boardStartCuts(in, existing)
	}
	for _, p := range in.Postings {
		p = cleanPosting(p)
		p.careerPage = in.Platform == platform.CareerPage
		p.startCut, p.keepSuffix = startCuts[p.SourceJobID], partial
		if p.SourceJobID == "" {
			continue
		}
		// One response can list the same source id twice (Workday does). A second
		// insert would abort the whole board on job_sources_board_source.
		if _, dup := seen[p.SourceJobID]; dup {
			continue
		}
		seen[p.SourceJobID] = struct{}{}
		move, moving := catalog.moved[p.SourceJobID]
		if moving && p.PostedAt == nil && p.DateFact == nil {
			p.PostedAt, p.DateFact = move.posted, move.fact
		}
		if ex, ok := existing[p.SourceJobID]; ok && !moving {
			// A sibling in this response may already have contributed earlier
			// evidence. The initial board snapshot predates that write.
			if touched[ex.JobID] {
				if err := tx.QueryRow(ctx, "SELECT posted_at,date_fact FROM jobs.job_date_basis WHERE id=$1", ex.JobID).Scan(&ex.PostedAt, &ex.JobFact); err != nil {
					return ApplyResult{}, err
				}
			}
			touched[ex.JobID] = true
			if anchor, split := catalog.repair[ex.JobID]; split && anchor.board == in.BoardID && anchor.id == p.SourceJobID {
				// Its own hash may still match even when a sibling overwrote the job.
				ex.Hash = nil
				if p.PostedAt == nil {
					p.PostedAt, p.DateFact = ex.PostedAt, ex.JobFact
				}
			}
			// A partial board never advances rules_version. If the detail
			// supplied no usable proof, cache the read, never a fabricated fact.
			if p.HasPlain && p.ListSignature != "" && ex.SourceDate != nil && (p.DateFact == nil || excludedLegacy(p.DateFact)) {
				switch in.Platform {
				case platform.JSONLD, platform.Phenom, platform.CareerPage:
					p.ListSignature += "@date-v" + filter.RulesVersion
				}
			}
			changed, err := s.oldTouchSource(ctx, tx, ex, p, cities, in.Ladder)
			if err != nil {
				return ApplyResult{}, err
			}
			if changed {
				res.Updated++
			} else {
				res.Unchanged++
			}
			continue
		}
		if !moving {
			blocked, err := s.oldFingerprinted(ctx, tx, in.Company, in.Platform, p)
			if err != nil {
				return ApplyResult{}, err
			}
			if blocked {
				res.SkippedFingerprint++
				continue
			}
		}
		dupID, err := catalog.findDup(ctx, tx, in.BoardID, p)
		if err != nil {
			return ApplyResult{}, err
		}
		if dupID != 0 {
			touched[dupID] = true
			if err := s.attach(ctx, tx, in.BoardID, dupID, p, cities, in.Ladder); err != nil {
				return ApplyResult{}, err
			}
			res.Updated++
			catalog.add(identify(in.BoardID, dupID, p))
			res.Merged++
			continue
		}
		if err := calibratePosting(&p, in.Ladder, in.CompanyID, nil, nil); err != nil {
			return ApplyResult{}, err
		}
		jobID, err := s.oldInsertJob(ctx, tx, in, p, cities)
		if err != nil {
			return ApplyResult{}, err
		}
		catalog.add(identify(in.BoardID, jobID, p))
		if moving {
			if _, err := tx.Exec(ctx, "UPDATE jobs.jobs SET first_seen_at=$2 WHERE id=$1", jobID, move.first); err != nil {
				return ApplyResult{}, err
			}
		}
		res.New++
	}
	if err := catalog.restore(ctx, tx); err != nil {
		return ApplyResult{}, err
	}
	// Unchanged enterprise lists skip the detail and normal posting write.
	// Fill cities only, leaving the stored scope, body and signature intact.
	for id, names := range in.ListCities {
		ex, ok := existing[id]
		if !ok || len(ex.SourceLocations) != 0 || len(names) == 0 {
			continue
		}
		if len(names) > 20 {
			names = names[:20]
		}
		var locs []string
		var origin string
		if err := tx.QueryRow(ctx, "SELECT locations, coalesce(details->>'city_source','') FROM jobs.jobs WHERE id=$1 FOR UPDATE", ex.JobID).Scan(&locs, &origin); err != nil {
			return ApplyResult{}, err
		}
		locs = unionStrings(sourceLocations(locs, origin), names)
		ids, err := cityIDs(ctx, tx, locs, cities.ids)
		if err != nil {
			return ApplyResult{}, err
		}
		if _, err := tx.Exec(ctx, `
			WITH source AS (
				UPDATE jobs.job_sources SET source_locations=$2 WHERE id=$1 RETURNING job_id
			), changed AS (
				UPDATE jobs.jobs SET locations=$3, updated_at=now(),
                    details=CASE WHEN work_mode='remote' OR remote_scope<>'' THEN details
                                 ELSE details || '{"city_source":"source"}'::jsonb END
				WHERE id IN (SELECT job_id FROM source) RETURNING id
			)
			UPDATE jobs.job_search SET city_ids=$4 WHERE job_id IN (SELECT id FROM changed)`,
			ex.RowID, names, locs, ids); err != nil {
			return ApplyResult{}, err
		}
		res.Updated++
	}
	// One write per board, including unchanged and newly ineligible sources.
	// No source is created for a filtered listing.
	if len(in.RawLocations) > 0 {
		ids := make([]string, 0, len(in.RawLocations))
		values := make([]string, 0, len(in.RawLocations))
		for id, raw := range in.RawLocations {
			ids = append(ids, id)
			values = append(values, strings.ReplaceAll(raw, "\x00", ""))
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_sources AS s SET raw_location = left(r.val, 2048)
			FROM unnest($2::text[], $3::text[]) AS r(id, val)
			WHERE s.board_id = $1 AND s.source_job_id = r.id
			  AND s.raw_location IS DISTINCT FROM left(r.val, 2048)`, in.BoardID, ids, values); err != nil {
			return ApplyResult{}, err
		}
	}
	if err := s.oldApplyScopeUpdates(ctx, tx, in); err != nil {
		return ApplyResult{}, err
	}
	if !in.Truncated {
		for _, id := range in.PresentSourceIDs {
			if id != "" {
				seen[id] = struct{}{}
			}
		}
		if err := acknowledgePresent(ctx, tx, in.BoardID, in.PresentSourceIDs); err != nil {
			return ApplyResult{}, err
		}
		n, err := s.oldMissUnseen(ctx, tx, in, existing, seen)
		if err != nil {
			return ApplyResult{}, err
		}
		res.Expired += n
		ids := make([]string, 0, len(seen))
		for id := range seen {
			ids = append(ids, id)
		}
		if err := confirmSources(ctx, tx, in.BoardID, ids, false); err != nil {
			return ApplyResult{}, err
		}
	} else if len(in.ConfirmedPartialIDs) > 0 {
		if err := confirmSources(ctx, tx, in.BoardID, in.ConfirmedPartialIDs, true); err != nil {
			return ApplyResult{}, err
		}
	}
	return res, nil
}

func oldLoadSources(ctx context.Context, tx pgx.Tx, boardID int64) (map[string]existingSource, error) {
	rows, err := tx.Query(ctx, `
		SELECT s.id, j.company_id, s.source_job_id, s.job_id, s.missed_runs,
		       CASE WHEN NOT s.scope_geo THEN s.content_hash END, s.list_signature,
		       s.requisition_id, s.apply_url_norm, s.apply_url,COALESCE(s.source_title,''),s.source_posted_at,s.source_locations,
		       j.title, j.apply_by, j.posted_at,coalesce(s.date_fact,ls.fact),coalesce(j.date_fact,lj.fact),j.first_seen_at, j.extraction_version, j.description, j.description_hash, j.details,
		       COALESCE((SELECT array_agg(skill_id ORDER BY skill_id) FROM jobs.job_skills js WHERE js.job_id = j.id), '{}')
		FROM jobs.job_sources s
		JOIN jobs.jobs j ON j.id = s.job_id
 `+legacyJoins+`
 WHERE s.board_id = $1`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]existingSource{}
	for rows.Next() {
		var ex existingSource
		if err := rows.Scan(&ex.RowID, &ex.CompanyID, &ex.SourceID, &ex.JobID, &ex.Missed, &ex.Hash, &ex.ListSignature,
			&ex.Req, &ex.ApplyNorm, &ex.ApplyURL, &ex.SourceTitle, &ex.SourceDate, &ex.SourceLocations, &ex.Title, &ex.ApplyBy, &ex.PostedAt, &ex.SourceFact, &ex.JobFact, &ex.FirstSeen, &ex.Version, &ex.Desc, &ex.DescHash, &ex.Details, &ex.SkillIDs); err != nil {
			return nil, err
		}
		if ex.SkillIDs == nil {
			ex.SkillIDs = []int32{}
		}
		out[ex.SourceID] = ex
	}
	return out, rows.Err()
}

func (s *Store) oldTouchSource(ctx context.Context, tx pgx.Tx, ex existingSource, p Posting, cities cityWrites, ladder *extract.CompanyLadder) (bool, error) {
	if p.ExtractionVersion > 0 && ex.Version > p.ExtractionVersion {
		return false, errors.New("stored extraction version is newer than this crawler")
	}
	sourceDate, sourceFact := p.PostedAt, p.DateFact
	p.PostedAt, p.DateFact = chooseDate(ex.PostedAt, p.comparedFact(ex.PostedAt, ex.JobFact), sourceDate, sourceFact)
	// A matching Lever source can have a private creation proof while a
	// sibling disputes it. Leave attribution of that raw canonical stamp
	// to 048's all-link check, even on an unchanged or omitted clock.
	if ex.JobFact == nil && ex.PostedAt != nil && sameDate(ex.PostedAt, sourceDate) &&
		sourceFact != nil && sourceFact.Creation && sourceFact.Source == "lever.createdAt" {
		p.DateFact = nil
	}
	// Board completeness governs missing sources. Only the individual
	// job tells us whether there is new closing evidence.
	if !p.HasPlain && p.ApplyBy == nil && ex.ApplyBy != nil {
		details, err := extract.WithClosing(p.Details, ex.Details)
		if err != nil {
			return false, err
		}
		p.ApplyBy, p.Details = ex.ApplyBy, details
	}
	if !p.HasPlain && p.ExtractionVersion > 0 {
		if p.Title != ex.Title || p.StoredExtractionVersion != ex.Version || ex.Version < p.ExtractionVersion {
			facts, err := reextractPosting(p.Title, p.JobType, ex.Desc, p.Details, p.PostedAt, p.ApplyBy, true)
			if err != nil {
				return false, err
			}
			p.ExpMin, p.ExpMax = facts.Min, facts.Max
			p.Fresher, p.Seniority, p.Details = facts.Fresher, facts.Seniority, facts.Details
		}
	}
	// The canonical posting day can survive a missing source date.
	if p.ApplyBy != nil && p.PostedAt != nil && p.ApplyBy.Before(extract.IndiaDay(*p.PostedAt)) {
		p.ApplyBy = nil
		raw, err := extract.WithClosing(p.Details, nil)
		if err != nil {
			return false, err
		}
		p.Details = raw
	}
	previous := extract.StoredSuggestion(ex.Details)
	if err := calibratePosting(&p, ladder, ex.CompanyID, ex.Desc, previous); err != nil {
		return false, err
	}
	desc, descHash, skillIDs := s.materialize(p, &ex)
	sum := hashPosting(p, descHash, skillIDs)
	unchanged := bytesEqual(sum, ex.Hash) && (ladder == nil || p.ExtractionVersion == 0 ||
		extract.EqualSuggestions(previous, extract.StoredSuggestion(p.Details)))
	if p.ListSignature == "" {
		p.ListSignature = ex.ListSignature
	}
	if unchanged {
		// A source date can change independently of the content hash.
		dateChanged := !sameDate(sourceDate, ex.SourceDate) || !sameFact(sourceFact, ex.SourceFact)
		if p.Title != ex.SourceTitle || !slices.Equal(p.Locations, ex.SourceLocations) || dateChanged {
			if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET source_title=$2,source_posted_at=$3,source_locations=$4,date_fact=$5 WHERE id=$1`, ex.RowID, p.Title, sourceDate, p.Locations, sourceFact); err != nil {
				return false, err
			}
		}
		if err := noteApplyOverride(ctx, tx, ex.JobID, p.ApplyURL); err != nil {
			return false, err
		}
		if ex.Missed != 0 || p.ListSignature != ex.ListSignature {
			if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET missed_runs = 0, list_signature = $2 WHERE id = $1`, ex.RowID, p.ListSignature); err != nil {
				return false, err
			}
		}
		// Publication time is outside the content hash. Write a date-only change
		// without reapplying this source's other fields to a shared canonical job.
		if !sameDate(ex.PostedAt, p.PostedAt) || !sameFact(ex.JobFact, p.DateFact) {
			err := oldWritePublicationDate(ctx, tx, ex.JobID, p.PostedAt, p.DateFact)
			return err == nil, err
		}
		return ex.Missed != 0, nil
	}
	var writes pgx.Batch
	writes.Queue(noteOverrideSQL, ex.JobID, p.ApplyURL)
	writes.Queue(`
		UPDATE jobs.job_sources SET
			requisition_id = $2, apply_url = $3, apply_url_norm = $4, content_hash = $5, missed_runs = 0, list_signature = $6,
			scope_decision = 'keep', scope_domains = $7, scope_subdomains = $8, scope_unsure = $9,
			scope_evidence = $10::jsonb, scope_country_codes = $11, scope_remote_scope = $12,
			scope_location_unknown = $13, scope_work_mode = $14, scope_geo = false,
			source_title = $15, source_posted_at = $16, source_locations = $17,date_fact=$18
		WHERE id = $1`, ex.RowID, p.RequisitionID, p.ApplyURL, p.ApplyNorm, sum, p.ListSignature,
		textSlice(p.Domains), textSlice(p.Subdomains), p.TechUnsure, string(scopeEvidence(p.Details)),
		textSlice(p.CountryCodes), p.RemoteScope, p.LocationUnknown, p.WorkMode, p.Title, sourceDate, p.Locations, sourceFact)
	if err := oldUpdateJob(ctx, tx, &writes, ex.JobID, p, desc, descHash, sum, skillIDs, cities); err != nil {
		return false, err
	}
	return true, nil
}

func oldWritePublicationDate(ctx context.Context, tx pgx.Tx, jobID int64, posted *time.Time, fact *platform.DateFact) error {
	_, err := tx.Exec(ctx, `
		WITH dated AS (
			UPDATE jobs.jobs SET posted_at = $2, date_fact=$3
			WHERE id = $1
			RETURNING id, posted_at
		)
		UPDATE jobs.job_search AS s
		SET posted_on = (dated.posted_at AT TIME ZONE 'UTC')::date
		FROM dated WHERE s.job_id = dated.id`, jobID, posted, fact)
	return err
}

func oldUpdateJob(ctx context.Context, tx pgx.Tx, writes *pgx.Batch, jobID int64, p Posting, desc, descHash, sum []byte, skillIDs []int32, cities cityWrites) error {
	var curLocs, curCodes, curDomains, curSubs []string
	var curUnsure, curUnknown bool
	var curRemote, origin string
	// Resolve existing city names with the union inputs. Only genuinely new
	// cities need the normal dictionary insert before the write batch.
	var known map[string]int16
	if err := tx.QueryRow(ctx, `
		SELECT locations, country_codes, domains, subdomains, tech_unsure, remote_scope, location_unknown, coalesce(details->>'city_source',''),
           (SELECT jsonb_object_agg(c.name, c.id) FROM jobs.cities c
		        WHERE c.name = ANY(j.locations || $2::text[]))
		FROM jobs.jobs j WHERE j.id = $1`, jobID, p.Locations).Scan(
		&curLocs, &curCodes, &curDomains, &curSubs, &curUnsure, &curRemote, &curUnknown, &origin, &known); err != nil {
		return err
	}
	for name, id := range known {
		cities.ids[name] = id
	}
	p.Locations = unionStrings(sourceLocations(curLocs, origin), p.Locations)
	locs, details := cities.canonicalLocations(p, desc)
	codes := unionStrings(curCodes, p.CountryCodes)
	writes.Queue(`
		UPDATE jobs.jobs SET
			title = $2, locations = $3, country_codes = $4, work_mode = $5, remote_scope = $6,
			location_unknown = $7, job_type = $8, experience_min = $9, experience_max = $10,
			salary_min = $11, salary_max = $12, salary_currency = $13, salary_period = $14,
			posted_at = $15, apply_url = $16, description = $17, description_hash = $18,
			domains = $19, subdomains = $20, tech_unsure = $21, fresher_friendly = $22, content_hash = $23,
			department = $24, team = $25,
			seniority = $26, office_days = $27, shift = $28, education_level = $29, min_cgpa = $30,
			batch_years = $31, notice_period_max_days = $32, stipend_min = $33, stipend_max = $34,
			bond_months = $35, via_agency = $36, apply_by = $37, details = $38::jsonb, extraction_version = $39,date_fact=$40,
			updated_at = now()
		WHERE id = $1`,
		jobID, p.Title, locs, codes, p.WorkMode, p.RemoteScope, p.LocationUnknown, p.JobType,
		p.ExpMin, p.ExpMax, p.SalaryMin, p.SalaryMax, p.SalaryCurrency, p.SalaryPeriod,
		p.PostedAt, p.ApplyURL, desc, descHash, textSlice(p.Domains), textSlice(p.Subdomains),
		p.TechUnsure, p.Fresher, sum, p.Department, p.Team,
		p.Seniority, p.OfficeDays, p.Shift, p.EducationLevel, p.MinCGPA,
		i16Slice(p.BatchYears), p.NoticeDays, p.StipendMin, p.StipendMax,
		p.BondMonths, p.ViaAgency, p.ApplyBy, details, p.ExtractionVersion, p.DateFact)
	if !sameSet(curDomains, p.Domains) || !sameSet(curSubs, p.Subdomains) || curUnsure != p.TechUnsure ||
		curUnknown != p.LocationUnknown || curRemote != p.RemoteScope || !sameSet(curCodes, codes) {
		writes.Queue(bumpHoldSQL).QueryRow(func(row pgx.Row) error {
			var revision int64
			return row.Scan(&revision)
		})
	}
	queueSkills(writes, jobID, skillIDs)
	return oldWriteSearch(ctx, tx, writes, jobID, p, locs, skillIDs, cities.ids)
}

func (s *Store) oldInsertJob(ctx context.Context, tx pgx.Tx, in ApplyInput, p Posting, cities cityWrites) (int64, error) {
	desc, descHash, skillIDs := s.materialize(p, nil)
	sum := hashPosting(p, descHash, skillIDs)
	locs, details := cities.canonicalLocations(p, desc)
	var jobID int64
	err := tx.QueryRow(ctx, `
 INSERT INTO jobs.jobs (
			company_id, title, locations, country_codes, work_mode, remote_scope, location_unknown,
			job_type, experience_min, experience_max, salary_min, salary_max, salary_currency, salary_period,
			posted_at, apply_url, description, description_hash, domains, subdomains, tech_unsure,
			fresher_friendly, content_hash, department, team,
			seniority, office_days, shift, education_level, min_cgpa, batch_years,
			notice_period_max_days, stipend_min, stipend_max, bond_months, via_agency, apply_by, details, extraction_version,date_fact)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,
			$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38::jsonb,$39,$40)
		RETURNING id`,
		in.CompanyID, p.Title, locs, p.CountryCodes, p.WorkMode, p.RemoteScope, p.LocationUnknown,
		p.JobType, p.ExpMin, p.ExpMax, p.SalaryMin, p.SalaryMax, p.SalaryCurrency, p.SalaryPeriod,
		p.PostedAt, p.ApplyURL, desc, descHash, textSlice(p.Domains), textSlice(p.Subdomains),
		p.TechUnsure, p.Fresher, sum, p.Department, p.Team,
		p.Seniority, p.OfficeDays, p.Shift, p.EducationLevel, p.MinCGPA, i16Slice(p.BatchYears),
		p.NoticeDays, p.StipendMin, p.StipendMax, p.BondMonths, p.ViaAgency, p.ApplyBy,
		details, p.ExtractionVersion, p.DateFact).Scan(&jobID)
	if err != nil {
		return 0, err
	}
	if err := oldInsertSource(ctx, tx, in.BoardID, jobID, p, sum); err != nil {
		return 0, err
	}
	var writes pgx.Batch
	queueSkills(&writes, jobID, skillIDs)
	return jobID, oldWriteSearch(ctx, tx, &writes, jobID, p, locs, skillIDs, cities.ids)
}

func oldInsertSource(ctx context.Context, tx pgx.Tx, boardID, jobID int64, p Posting, sum []byte) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO jobs.job_sources (
			job_id, board_id, source_job_id, requisition_id, apply_url, apply_url_norm, content_hash, list_signature,
			scope_decision, scope_domains, scope_subdomains, scope_unsure, scope_evidence,
			scope_country_codes, scope_remote_scope, scope_location_unknown, scope_work_mode, scope_geo,source_title,source_posted_at,source_locations,date_fact)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'keep',$9,$10,$11,$12::jsonb,$13,$14,$15,$16,false,$17,$18,$19,$20)
 ON CONFLICT (board_id,source_job_id) DO UPDATE SET
 job_id=excluded.job_id,requisition_id=excluded.requisition_id,apply_url=excluded.apply_url,
 apply_url_norm=excluded.apply_url_norm,content_hash=excluded.content_hash,list_signature=excluded.list_signature,
 missed_runs=0,source_title=excluded.source_title,source_posted_at=excluded.source_posted_at,
 source_locations=excluded.source_locations,date_fact=excluded.date_fact,scope_decision='keep',scope_domains=excluded.scope_domains,
 scope_subdomains=excluded.scope_subdomains,scope_unsure=excluded.scope_unsure,scope_evidence=excluded.scope_evidence,
 scope_country_codes=excluded.scope_country_codes,scope_remote_scope=excluded.scope_remote_scope,
 scope_location_unknown=excluded.scope_location_unknown,scope_work_mode=excluded.scope_work_mode,scope_geo=false`,
		jobID, boardID, p.SourceJobID, p.RequisitionID, p.ApplyURL, p.ApplyNorm, sum, p.ListSignature,
		textSlice(p.Domains), textSlice(p.Subdomains), p.TechUnsure, string(scopeEvidence(p.Details)),
		textSlice(p.CountryCodes), p.RemoteScope, p.LocationUnknown, p.WorkMode, p.Title, p.PostedAt, p.Locations, p.DateFact)
	return err
}

func oldWriteSearch(ctx context.Context, tx pgx.Tx, writes *pgx.Batch, jobID int64, p Posting, locs []string, skillIDs []int32, cities map[string]int16) error {
	ids, err := cityIDs(ctx, tx, locs, cities)
	if err != nil {
		return err
	}
	// Both callers materialize the complete replacement before queuing it.
	if skillIDs == nil {
		skillIDs = []int32{}
	}
	var posted any
	if p.PostedAt != nil {
		posted = p.PostedAt.UTC()
	}
	writes.Queue(`
		INSERT INTO jobs.job_search (
			job_id, subdomains, experience_min, experience_max, job_type, work_mode,
			city_ids, location_unknown, fresher_friendly, posted_on, salary_min, salary_max, skill_ids,
			seniority, office_days, shift, education_level, min_cgpa, batch_years,
			notice_period_max_days, stipend_min, stipend_max, bond_months, via_agency, apply_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12,$13,
			$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25::date)
		ON CONFLICT (job_id) DO UPDATE SET
			subdomains = EXCLUDED.subdomains,
			experience_min = EXCLUDED.experience_min,
			experience_max = EXCLUDED.experience_max,
			job_type = EXCLUDED.job_type,
			work_mode = EXCLUDED.work_mode,
			city_ids = EXCLUDED.city_ids,
			location_unknown = EXCLUDED.location_unknown,
			fresher_friendly = EXCLUDED.fresher_friendly,
			posted_on = EXCLUDED.posted_on,
			salary_min = EXCLUDED.salary_min,
			salary_max = EXCLUDED.salary_max,
			skill_ids = EXCLUDED.skill_ids,
			seniority = EXCLUDED.seniority,
			office_days = EXCLUDED.office_days,
			shift = EXCLUDED.shift,
			education_level = EXCLUDED.education_level,
			min_cgpa = EXCLUDED.min_cgpa,
			batch_years = EXCLUDED.batch_years,
			notice_period_max_days = EXCLUDED.notice_period_max_days,
			stipend_min = EXCLUDED.stipend_min,
			stipend_max = EXCLUDED.stipend_max,
			bond_months = EXCLUDED.bond_months,
			via_agency = EXCLUDED.via_agency,
			apply_by = EXCLUDED.apply_by
		WHERE jobs.job_search.subdomains IS DISTINCT FROM EXCLUDED.subdomains
		   OR jobs.job_search.experience_min IS DISTINCT FROM EXCLUDED.experience_min
		   OR jobs.job_search.experience_max IS DISTINCT FROM EXCLUDED.experience_max
		   OR jobs.job_search.job_type IS DISTINCT FROM EXCLUDED.job_type
		   OR jobs.job_search.work_mode IS DISTINCT FROM EXCLUDED.work_mode
		   OR jobs.job_search.city_ids IS DISTINCT FROM EXCLUDED.city_ids
		   OR jobs.job_search.location_unknown IS DISTINCT FROM EXCLUDED.location_unknown
		   OR jobs.job_search.fresher_friendly IS DISTINCT FROM EXCLUDED.fresher_friendly
		   OR jobs.job_search.posted_on IS DISTINCT FROM EXCLUDED.posted_on
		   OR jobs.job_search.salary_min IS DISTINCT FROM EXCLUDED.salary_min
		   OR jobs.job_search.salary_max IS DISTINCT FROM EXCLUDED.salary_max
		   OR jobs.job_search.skill_ids IS DISTINCT FROM EXCLUDED.skill_ids
		   OR jobs.job_search.seniority IS DISTINCT FROM EXCLUDED.seniority
		   OR jobs.job_search.office_days IS DISTINCT FROM EXCLUDED.office_days
		   OR jobs.job_search.shift IS DISTINCT FROM EXCLUDED.shift
		   OR jobs.job_search.education_level IS DISTINCT FROM EXCLUDED.education_level
		   OR jobs.job_search.min_cgpa IS DISTINCT FROM EXCLUDED.min_cgpa
		   OR jobs.job_search.batch_years IS DISTINCT FROM EXCLUDED.batch_years
		   OR jobs.job_search.notice_period_max_days IS DISTINCT FROM EXCLUDED.notice_period_max_days
		   OR jobs.job_search.stipend_min IS DISTINCT FROM EXCLUDED.stipend_min
		   OR jobs.job_search.stipend_max IS DISTINCT FROM EXCLUDED.stipend_max
		   OR jobs.job_search.bond_months IS DISTINCT FROM EXCLUDED.bond_months
		   OR jobs.job_search.via_agency IS DISTINCT FROM EXCLUDED.via_agency
		   OR jobs.job_search.apply_by IS DISTINCT FROM EXCLUDED.apply_by`,
		jobID, textSlice(p.Subdomains), p.ExpMin, p.ExpMax, p.JobType, p.WorkMode,
		ids, p.LocationUnknown, p.Fresher, posted, p.SalaryMin, p.SalaryMax, skillIDs,
		p.Seniority, p.OfficeDays, p.Shift, p.EducationLevel, p.MinCGPA, i16Slice(p.BatchYears),
		p.NoticeDays, p.StipendMin, p.StipendMax, p.BondMonths, p.ViaAgency, p.ApplyBy)
	return tx.SendBatch(ctx, writes).Close()
}

func (s *Store) oldMissUnseen(ctx context.Context, tx pgx.Tx, in ApplyInput, existing map[string]existingSource, seen map[string]struct{}) (int, error) {
	var doomed []existingSource
	for _, ex := range existing {
		if _, ok := seen[ex.SourceID]; ok {
			continue
		}
		next := ex.Missed + 1
		if next >= 2 {
			doomed = append(doomed, ex)
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET missed_runs = $2 WHERE id = $1 AND missed_runs IS DISTINCT FROM $2`, ex.RowID, next); err != nil {
			return 0, err
		}
	}
	return s.oldExpire(ctx, tx, in.Company, in.Platform, doomed)
}

func (s *Store) oldConfirmMisses(ctx context.Context, tx pgx.Tx, in ApplyInput) (int, error) {
	rows, err := tx.Query(ctx, `
		SELECT s.id, s.source_job_id, s.job_id, s.missed_runs, s.requisition_id, s.apply_url_norm, s.apply_url
		FROM jobs.job_sources s
		WHERE s.board_id = $1 AND s.missed_runs > 0`, in.BoardID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var doomed []existingSource
	var bump []existingSource
	for rows.Next() {
		var ex existingSource
		if err := rows.Scan(&ex.RowID, &ex.SourceID, &ex.JobID, &ex.Missed, &ex.Req, &ex.ApplyNorm, &ex.ApplyURL); err != nil {
			return 0, err
		}
		if ex.Missed+1 >= 2 {
			doomed = append(doomed, ex)
		} else {
			bump = append(bump, ex)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, ex := range bump {
		if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET missed_runs = missed_runs + 1 WHERE id = $1`, ex.RowID); err != nil {
			return 0, err
		}
	}
	return s.oldExpire(ctx, tx, in.Company, in.Platform, doomed)
}

func (s *Store) oldExpire(ctx context.Context, tx pgx.Tx, company, platform string, doomed []existingSource) (int, error) {
	if len(doomed) == 0 {
		return 0, nil
	}
	// Once the confirmation backfill is committed, published_jobs requires a
	// source. Capture publication before the last source disappears, then
	// stamp catalog_at in this same transaction after the job row is removed.
	jobIDs := make([]int64, 0, len(doomed))
	sourceIDs := make([]int64, 0, len(doomed))
	seenJob := map[int64]struct{}{}
	for _, ex := range doomed {
		sourceIDs = append(sourceIDs, ex.RowID)
		if _, ok := seenJob[ex.JobID]; ok {
			continue
		}
		seenJob[ex.JobID] = struct{}{}
		jobIDs = append(jobIDs, ex.JobID)
	}
	published, err := publishedLosingLastSource(ctx, tx, jobIDs, sourceIDs)
	if err != nil {
		return 0, err
	}
	byJob := map[int64][]existingSource{}
	for _, ex := range doomed {
		if _, err := tx.Exec(ctx, `DELETE FROM jobs.job_sources WHERE id = $1`, ex.RowID); err != nil {
			return 0, err
		}
		byJob[ex.JobID] = append(byJob[ex.JobID], ex)
	}
	var dying []int64
	var dyingSources []existingSource
	var survivors []int64
	for jobID, sources := range byJob {
		var left int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources WHERE job_id = $1`, jobID).Scan(&left); err != nil {
			return 0, err
		}
		if left == 0 {
			dying = append(dying, jobID)
			dyingSources = append(dyingSources, sources...)
			continue
		}
		survivors = append(survivors, jobID)
	}
	changed, err := reconcileJobs(ctx, tx, survivors)
	if err != nil {
		return 0, err
	}
	if len(dying) == 0 {
		if changed {
			if _, err = bumpHoldRevision(ctx, tx); err != nil {
				return 0, err
			}
		}
		return 0, nil
	}
	snaps, err := loadSnapshots(ctx, tx, company, dying)
	if err != nil {
		return 0, err
	}
	if err := s.callHook(ctx, snaps); err != nil {
		return 0, err
	}
	for _, ex := range dyingSources {
		var urlHash []byte
		if ex.ApplyNorm != "" {
			sum := sha256.Sum256([]byte(ex.ApplyNorm))
			urlHash = sum[:]
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO jobs.expired_jobs (company_name, platform, source_job_id, requisition_id, apply_url_hash)
			VALUES ($1, $2, $3, $4, $5)`, company, platform, ex.SourceID, ex.Req, urlHash); err != nil {
			return 0, err
		}
	}
	for _, id := range dying {
		if _, err := tx.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = $1`, id); err != nil {
			return 0, err
		}
	}
	stamp := make([]int64, 0, len(dying))
	for _, id := range dying {
		if _, ok := published[id]; ok {
			stamp = append(stamp, id)
		}
	}
	if len(stamp) > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_closures
			SET catalog_at = closed_at
			WHERE id = ANY($1) AND catalog_at IS NULL`, stamp); err != nil {
			return 0, err
		}
		var recorded int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM jobs.job_closures
			WHERE id = ANY($1) AND catalog_at IS NOT NULL`, stamp).Scan(&recorded); err != nil {
			return 0, err
		}
		if recorded != len(stamp) {
			return 0, errors.New("published closure was not recorded")
		}
	}
	if changed || len(stamp) > 0 {
		if _, err = bumpHoldRevision(ctx, tx); err != nil {
			return 0, err
		}
	}
	return len(dying), nil
}

func (s *Store) oldFingerprinted(ctx context.Context, tx pgx.Tx, company, platform string, p Posting) (bool, error) {
	var urlHash []byte
	if p.ApplyNorm != "" {
		sum := sha256.Sum256([]byte(p.ApplyNorm))
		urlHash = sum[:]
	}
	var hit bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM jobs.expired_jobs
			WHERE company_name = $1
			  AND expired_at > now() - interval '90 days'
			  AND (
			    (platform = $2 AND source_job_id = $3)
			    OR ($4 <> '' AND requisition_id = $4)
			    OR ($5::bytea IS NOT NULL AND apply_url_hash = $5)
			  )
		)`, company, platform, p.SourceJobID, p.RequisitionID, urlHash).Scan(&hit)
	return hit, err
}

// Single-job adapter for legacy fixture builders.
func writeSearch(ctx context.Context, tx pgx.Tx, writes *pgx.Batch, jobID int64, p Posting, locs []string, skillIDs []int32, cities map[string]int16) error {
	if err := queueSearch(ctx, tx, writes, jobID, p, locs, skillIDs, cities); err != nil {
		return err
	}
	return tx.SendBatch(ctx, writes).Close()
}

func (s *Store) oldApplyScopeUpdates(ctx context.Context, tx pgx.Tx, in ApplyInput) error {
	seen := map[int64]struct{}{}
	var jobs []int64
	for _, u := range in.ScopeUpdates {
		id, err := recordSourceScope(ctx, tx, in.BoardID, u)
		if err != nil {
			return err
		}
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		jobs = append(jobs, id)
	}
	changed, err := reconcileJobs(ctx, tx, jobs)
	if err != nil || !changed {
		return err
	}
	_, err = bumpHoldRevision(ctx, tx)
	return err
}

func recordSourceScope(ctx context.Context, tx pgx.Tx, boardID int64, u ScopeUpdate) (int64, error) {
	if u.SourceJobID == "" {
		return 0, nil
	}
	decision := "keep"
	if len(u.Domains) == 0 {
		decision = "drop"
	}
	evidence := u.RoleEvidence
	if len(evidence) == 0 {
		evidence = []byte(`{}`)
	}
	var id int64
	err := tx.QueryRow(ctx, `
		UPDATE jobs.job_sources
		SET scope_decision = $3,
		    scope_domains = $4,
		    scope_subdomains = $5,
		    scope_unsure = $6,
		    scope_evidence = $7::jsonb,
		    scope_country_codes = $8,
		    scope_remote_scope = $9,
		    scope_location_unknown = $10,
		    scope_work_mode = $11,
		    scope_geo = $12
		WHERE board_id = $1 AND source_job_id = $2
		  AND (
		    scope_decision IS DISTINCT FROM $3 OR scope_domains IS DISTINCT FROM $4
		    OR scope_subdomains IS DISTINCT FROM $5 OR scope_unsure IS DISTINCT FROM $6
		    OR scope_evidence IS DISTINCT FROM $7::jsonb OR scope_country_codes IS DISTINCT FROM $8
		    OR scope_remote_scope IS DISTINCT FROM $9 OR scope_location_unknown IS DISTINCT FROM $10
		    OR scope_work_mode IS DISTINCT FROM $11 OR scope_geo IS DISTINCT FROM $12
		  )
		RETURNING job_id`,
		boardID, u.SourceJobID, decision, textSlice(u.Domains), textSlice(u.Subdomains), u.Unsure, string(evidence),
		textSlice(u.CountryCodes), u.RemoteScope, u.LocationUnknown, u.WorkMode, u.ReplaceGeography).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			SELECT job_id FROM jobs.job_sources
			WHERE board_id = $1 AND source_job_id = $2`, boardID, u.SourceJobID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return id, err
	}
	return id, err
}

func reconcileJobs(ctx context.Context, tx pgx.Tx, ids []int64) (bool, error) {
	changed := false
	for _, id := range ids {
		ok, err := reconcileJob(ctx, tx, id)
		if err != nil {
			return false, err
		}
		changed = changed || ok
	}
	return changed, nil
}
