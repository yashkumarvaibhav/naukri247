package store

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jobtext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

type existingSource struct {
	fields              jobFields
	ApplyBy             *time.Time
	SourceFact, JobFact *platform.DateFact
	FirstSeen           time.Time
	RowID               int64
	CompanyID           int64
	SourceID            string
	JobID               int64
	Missed              int
	Hash                []byte
	ListSignature       string
	Req                 string
	ApplyNorm           string
	ApplyURL            string
	Title               string
	PostedAt            *time.Time
	Version             int
	Desc                []byte
	DescHash            []byte
	Details             []byte
	SkillIDs            []int32
	SourceTitle         string
	SourceDate          *time.Time
	SourceLocations     []string
}

// ApplyBoard merges one successful board observation. It is the only writer of job rows.
// A hook error rolls the whole board back, including the miss that would have deleted the job.
func (s *Store) ApplyBoard(ctx context.Context, in ApplyInput) (ApplyResult, error) {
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
		n, err := s.confirmMisses(ctx, tx, in)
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
		res, err = s.applyFull(ctx, tx, in)
		if err != nil {
			return ApplyResult{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ApplyResult{}, err
	}
	return res, nil
}

func touchBoard(ctx context.Context, tx pgx.Tx, in ApplyInput) error {
	if in.DetailWaiting != nil {
		if _, err := tx.Exec(ctx, "UPDATE jobs.boards SET detail_waiting=$2 WHERE id=$1", in.BoardID, in.DetailWaiting); err != nil {
			return err
		}
	}
	status := "ok"
	etag := in.ETag
	switch {
	case in.Truncated:
		status = "truncated"
		etag = ""
	case in.NotModified:
		status = "not_modified"
	}
	_, err := tx.Exec(ctx, `
		UPDATE jobs.boards SET
			etag = $2,
			rules_version = CASE WHEN $3 = 'ok' THEN $5 ELSE rules_version END,
			last_status = $3,
			last_error = '',
			last_run_at = clock_timestamp(),
			last_ok_at = CASE WHEN $3 <> 'truncated' THEN clock_timestamp() ELSE last_ok_at END,
			consecutive_failures = 0,
			failing = false,
			workday_excluded = COALESCE($4, workday_excluded)
		WHERE id = $1`,
		in.BoardID, etag, status, in.ListExcluded, filter.RulesVersion)
	return err
}

func (s *Store) applyFull(ctx context.Context, tx pgx.Tx, in ApplyInput) (ApplyResult, error) {
	existing, err := loadSources(ctx, tx, in.BoardID)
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
	var writes boardWrites
	touched := map[int64]bool{}
	seen := map[string]struct{}{}
	cities := cityWrites{map[string]int16{}, &res}
	blocked, err := blockedSources(ctx, tx, in, existing, firstByID)
	if err != nil {
		return ApplyResult{}, err
	}
	var pending newJobs
	flushNew := func() error {
		err := s.insertJobs(ctx, tx, in, catalog, cities, pending)
		pending = nil
		return err
	}
	var startCuts map[string]int
	var partial bool
	if in.Platform == platform.CareerPage {
		startCuts, partial = boardStartCuts(in, existing)
	}
	for _, p := range in.Postings {
		p = cleanPosting(p)
		p.textPlatform = in.Platform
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
			if err := flushNew(); err != nil {
				return ApplyResult{}, err
			}
			// A sibling in this response may already have contributed earlier
			// evidence. The initial board snapshot predates that write.
			if writes.count >= boardGroupSize || touched[ex.JobID] {
				if err := writes.flush(ctx, tx); err != nil {
					return ApplyResult{}, err
				}
			}
			if touched[ex.JobID] {
				if err := tx.QueryRow(ctx, `SELECT d.posted_at,d.date_fact,`+jobFieldsSQL+` FROM jobs.jobs j JOIN jobs.job_date_basis d ON j.id=d.id WHERE j.id=$1`, ex.JobID).Scan(&ex.PostedAt, &ex.JobFact, &ex.fields.locations, &ex.fields.codes, &ex.fields.domains, &ex.fields.subs, &ex.fields.unsure, &ex.fields.remote, &ex.fields.unknown, &ex.fields.origin); err != nil {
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
			writes.count++
			changed, err := s.touchSource(ctx, tx, &writes, ex, p, cities, in.Ladder)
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
		if err := writes.flush(ctx, tx); err != nil {
			return ApplyResult{}, err
		}
		if !moving && blocked[p.SourceJobID] {
			res.SkippedFingerprint++
			continue
		}
		if len(pending) >= boardGroupSize || pending.mayMatch(in.BoardID, p) {
			if err := flushNew(); err != nil {
				return ApplyResult{}, err
			}
		}
		dupID, err := catalog.findDup(ctx, tx, in.BoardID, p)
		if err != nil {
			return ApplyResult{}, err
		}
		if dupID != 0 {
			if err := flushNew(); err != nil {
				return ApplyResult{}, err
			}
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
		pending = append(pending, &pendingJob{p: p, key: identify(in.BoardID, 0, p)})
		res.New++
	}
	if err := writes.flush(ctx, tx); err != nil {
		return ApplyResult{}, err
	}
	if err := flushNew(); err != nil {
		return ApplyResult{}, err
	}
	if err := catalog.restore(ctx, tx); err != nil {
		return ApplyResult{}, err
	}
	// Unchanged enterprise lists skip the detail and normal posting write.
	// Fill cities only, leaving the stored scope, body and signature intact.
	fields, err := listCityFields(ctx, tx, in, existing)
	if err != nil {
		return ApplyResult{}, err
	}
	for id, names := range in.ListCities {
		ex, ok := existing[id]
		if !ok || len(ex.SourceLocations) != 0 || len(names) == 0 {
			continue
		}
		if len(names) > 20 {
			names = names[:20]
		}
		cur, ok := fields[ex.JobID]
		if !ok {
			// A sibling may have updated this canonical job in the same list.
			if err := writes.flush(ctx, tx); err != nil {
				return ApplyResult{}, err
			}
			if err := tx.QueryRow(ctx, "SELECT locations, coalesce(details->>'city_source','') FROM jobs.jobs WHERE id=$1 FOR UPDATE", ex.JobID).Scan(&cur.locations, &cur.origin); err != nil {
				return ApplyResult{}, err
			}
		}
		delete(fields, ex.JobID)
		locs := unionStrings(sourceLocations(cur.locations, cur.origin), names)
		ids, err := cityIDs(ctx, tx, locs, cities.ids)
		if err != nil {
			return ApplyResult{}, err
		}
		writes.Queue(`
			WITH source AS (
				UPDATE jobs.job_sources SET source_locations=$2 WHERE id=$1 RETURNING job_id
			), changed AS (
				UPDATE jobs.jobs SET locations=$3, updated_at=now(),
                    details=CASE WHEN work_mode='remote' OR remote_scope<>'' THEN details
                                 ELSE details || '{"city_source":"source"}'::jsonb END
				WHERE id IN (SELECT job_id FROM source) RETURNING id
			)
			UPDATE jobs.job_search SET city_ids=$4 WHERE job_id IN (SELECT id FROM changed)`,
			ex.RowID, names, locs, ids)
		res.Updated++
		if writes.Len() >= boardGroupSize {
			if err := writes.flush(ctx, tx); err != nil {
				return ApplyResult{}, err
			}
		}
	}
	if err := writes.flush(ctx, tx); err != nil {
		return ApplyResult{}, err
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
	if err := s.applyScopeUpdates(ctx, tx, in); err != nil {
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
		n, err := s.missUnseen(ctx, tx, in, existing, seen)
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

// A nil list is the 304 case: zero-miss sources belong to the stored complete
// response. An empty non-nil list is a full response that confirmed no postings.
func confirmSources(ctx context.Context, tx pgx.Tx, boardID int64, ids []string, partial bool) error {
	_, err := tx.Exec(ctx, `
		WITH observation AS (
			SELECT id, CASE WHEN $3 THEN last_run_at ELSE last_ok_at END AS checked
			FROM jobs.boards WHERE id = $1
		)
		UPDATE jobs.job_sources AS s
		SET last_seen_at = observation.checked, missed_runs = 0
		FROM observation
		WHERE s.board_id = observation.id AND ($3 OR s.missed_runs = 0)
		  AND ($2::text[] IS NULL OR s.source_job_id = ANY ($2))
		  AND (s.last_seen_at IS NULL OR s.last_seen_at < observation.checked)`, boardID, ids, partial)
	return err
}

func cleanPosting(p Posting) Posting {
	if p.Locations == nil {
		p.Locations = []string{}
	}
	if p.CountryCodes == nil {
		p.CountryCodes = []string{}
	}
	if len(p.Locations) > 20 {
		p.Locations = p.Locations[:20]
	}
	if p.BatchYears == nil {
		p.BatchYears = []int16{}
	}
	p.Details = extract.CanonicalDetails(p.Details)
	return p
}

// A geo-rejected source must reapply its facts if it becomes eligible again,
// even if the listing matches the hash from before the rejection.
func loadSources(ctx context.Context, tx pgx.Tx, boardID int64) (map[string]existingSource, error) {
	rows, err := tx.Query(ctx, `
		SELECT s.id, j.company_id, s.source_job_id, s.job_id, s.missed_runs,
		       CASE WHEN NOT s.scope_geo AND COALESCE(s.scope_evidence->>'reason','') NOT IN ('closed','internal_only') THEN s.content_hash END, s.list_signature,
		       s.requisition_id, s.apply_url_norm, s.apply_url,COALESCE(s.source_title,''),s.source_posted_at,s.source_locations,
		       j.title, j.apply_by, j.posted_at,coalesce(s.date_fact,ls.fact),coalesce(j.date_fact,lj.fact),j.first_seen_at, j.extraction_version, j.description, j.description_hash, j.details, `+jobFieldsSQL+`,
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
			&ex.Req, &ex.ApplyNorm, &ex.ApplyURL, &ex.SourceTitle, &ex.SourceDate, &ex.SourceLocations, &ex.Title, &ex.ApplyBy, &ex.PostedAt, &ex.SourceFact, &ex.JobFact, &ex.FirstSeen, &ex.Version, &ex.Desc, &ex.DescHash, &ex.Details, &ex.fields.locations, &ex.fields.codes, &ex.fields.domains, &ex.fields.subs, &ex.fields.unsure, &ex.fields.remote, &ex.fields.unknown, &ex.fields.origin, &ex.SkillIDs); err != nil {
			return nil, err
		}
		if ex.SkillIDs == nil {
			ex.SkillIDs = []int32{}
		}
		out[ex.SourceID] = ex
	}
	return out, rows.Err()
}

func (s *Store) touchSource(ctx context.Context, tx pgx.Tx, writes *boardWrites, ex existingSource, p Posting, cities cityWrites, ladder *extract.CompanyLadder) (bool, error) {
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
	// Correct only proven subdivisions. A sibling may still name the
	// same code as a real country, even on a different board.
	var remove []string
	for _, region := range p.IndiaRegions {
		if !slices.Contains(ex.fields.codes, region) || slices.Contains(p.CountryCodes, region) {
			continue
		}
		var other bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM jobs.job_sources WHERE job_id=$1 AND id<>$2 AND (scope_decision IS NULL OR $3=ANY(scope_country_codes)))`, ex.JobID, ex.RowID, region).Scan(&other); err != nil {
			return false, err
		}
		if !other {
			remove = append(remove, region)
			unchanged = false
		}
	}
	p.IndiaRegions = remove
	countriesChanged := false
	if unchanged && slices.Contains(p.CountryCodes, "IN") {
		// The source hash can still match after another observation
		// cleared the canonical countries. Restore only the missing codes.
		codes := unionStrings(ex.fields.codes, p.CountryCodes)
		if len(codes) > len(ex.fields.codes) {
			countriesChanged = true
			writes.Queue(`UPDATE jobs.jobs SET country_codes=$2,updated_at=now() WHERE id=$1`, ex.JobID, codes)
			writes.Queue(bumpHoldSQL).QueryRow(func(row pgx.Row) error {
				var revision int64
				return row.Scan(&revision)
			})
		}
	}
	if unchanged {
		// Listing text can change without changing the source hash. Only
		// refresh display fields on a single-source own page.
		refreshed := false
		if p.careerPage && p.CareerCard != "" && len(p.Locations) == 0 && len(sourceLocations(ex.fields.locations, ex.fields.origin)) == 0 && ex.fields.remote == "" && p.RemoteScope == "" && p.WorkMode != "remote" {
			names, origin := displayLocations(p, desc)
			if !slices.Equal(names, ex.fields.locations) && origin != "ineligible" {
				ids, err := cityIDs(ctx, tx, names, cities.ids)
				if err != nil {
					return false, err
				}
				if len(names) == 0 {
					origin = ""
				}
				writes.Queue(`WITH changed AS (
 UPDATE jobs.jobs j SET locations=$2, details=CASE WHEN $3::text='' THEN details-'city_source'
 ELSE jsonb_set(details,'{city_source}',to_jsonb($3::text)) END, updated_at=now()
 WHERE j.id=$1 AND j.remote_scope='' AND j.work_mode<>'remote'
 AND NOT EXISTS(SELECT FROM jobs.job_sources s WHERE s.job_id=j.id AND s.id<>$5)
 RETURNING id)
 UPDATE jobs.job_search SET city_ids=$4 WHERE job_id IN (SELECT id FROM changed)`, ex.JobID, names, origin, ids, ex.RowID)
				refreshed = true
			}
		}
		// A source date can change independently of the content hash.
		dateChanged := !sameDate(sourceDate, ex.SourceDate) || !sameFact(sourceFact, ex.SourceFact)
		if p.Title != ex.SourceTitle || !slices.Equal(p.Locations, ex.SourceLocations) || dateChanged {
			writes.Queue(`UPDATE jobs.job_sources SET source_title=$2,source_posted_at=$3,source_locations=$4,date_fact=$5 WHERE id=$1`, ex.RowID, p.Title, sourceDate, p.Locations, sourceFact)
		}
		writes.Queue(noteOverrideSQL, ex.JobID, p.ApplyURL)
		if ex.Missed != 0 || p.ListSignature != ex.ListSignature {
			writes.Queue(`UPDATE jobs.job_sources SET missed_runs = 0, list_signature = $2 WHERE id = $1`, ex.RowID, p.ListSignature)
		}
		// Publication time is outside the content hash. Write a date-only change
		// without reapplying this source's other fields to a shared canonical job.
		if !sameDate(ex.PostedAt, p.PostedAt) || !sameFact(ex.JobFact, p.DateFact) {
			writes.Queue(publicationDateSQL, ex.JobID, p.PostedAt, p.DateFact)
			return true, nil
		}
		return ex.Missed != 0 || countriesChanged || refreshed, nil
	}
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
	if err := updateJob(ctx, tx, writes, ex.fields, ex.JobID, p, desc, descHash, sum, skillIDs, cities); err != nil {
		return false, err
	}
	return true, nil
}

func writePublicationDate(ctx context.Context, tx pgx.Tx, jobID int64, posted *time.Time, fact *platform.DateFact) error {
	_, err := tx.Exec(ctx, publicationDateSQL, jobID, posted, fact)
	return err
}

const publicationDateSQL = `
		WITH dated AS (
			UPDATE jobs.jobs SET posted_at = $2, date_fact=$3
			WHERE id = $1
			RETURNING id, posted_at
		)
		UPDATE jobs.job_search AS s
		SET posted_on = (dated.posted_at AT TIME ZONE 'UTC')::date
		FROM dated WHERE s.job_id = dated.id`

func (s *Store) materialize(p Posting, ex *existingSource) (desc, descHash []byte, skillIDs []int32) {
	if p.HasPlain {
		plain := p.Plain
		if p.careerPage {
			plain = cleanCareerText(plain[p.startCut:])
			if p.keepSuffix && ex != nil && isSuffixCut(plain, gunzipText(ex.Desc)) {
				desc, descHash = ex.Desc, ex.DescHash
			}
		}
		if desc == nil {
			// Apply display repairs only after the original career cuts and reuse decision.
			if plain == p.Plain && p.DisplayPlain != "" {
				plain = p.DisplayPlain
			}
			desc, descHash = gzipText(jobtext.Stored(p.textPlatform, plain))
		}
	} else if ex != nil {
		desc, descHash = ex.Desc, ex.DescHash
	} else {
		desc, descHash = gzipText("")
	}
	if p.ExtractionVersion > 0 {
		return desc, descHash, s.skillIDs(extract.CoverageSkills(p.Details))
	}
	if !p.HasPlain && ex != nil && p.Title == ex.Title {
		return desc, descHash, append([]int32{}, ex.SkillIDs...)
	}
	plain := p.Plain
	if !p.HasPlain && ex != nil {
		plain = gunzipText(ex.Desc)
	}
	return desc, descHash, s.skillIDs(s.dict.Extract(p.Title + "\n" + plain))
}

func (s *Store) skillIDs(names []string) []int32 {
	ids := make([]int32, 0, len(names))
	s.mu.Lock()
	for _, name := range names {
		if id, ok := s.skillID[name]; ok {
			ids = append(ids, id)
		}
	}
	s.mu.Unlock()
	slices.Sort(ids)
	return slices.Compact(ids)
}

func updateJob(ctx context.Context, tx pgx.Tx, writes *boardWrites, cur jobFields, jobID int64, p Posting, desc, descHash, sum []byte, skillIDs []int32, cities cityWrites) error {
	if err := writes.rememberCities(ctx, tx, cities.ids, cur.locations, p.Locations); err != nil {
		return err
	}
	p.Locations = unionStrings(sourceLocations(cur.locations, cur.origin), p.Locations)
	locs, details := cities.canonicalLocations(p, desc)
	codes := unionStrings(cur.codes, p.CountryCodes)
	if len(p.IndiaRegions) > 0 {
		codes = slices.DeleteFunc(codes, func(c string) bool { return slices.Contains(p.IndiaRegions, c) })
	}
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
	if !sameSet(cur.domains, p.Domains) || !sameSet(cur.subs, p.Subdomains) || cur.unsure != p.TechUnsure ||
		cur.unknown != p.LocationUnknown || cur.remote != p.RemoteScope || !sameSet(cur.codes, codes) {
		writes.Queue(bumpHoldSQL).QueryRow(func(row pgx.Row) error {
			var revision int64
			return row.Scan(&revision)
		})
	}
	queueSkills(&writes.Batch, jobID, skillIDs)
	return queueSearch(ctx, tx, &writes.Batch, jobID, p, locs, skillIDs, cities.ids)
}

func (s *Store) insertJob(writes *pgx.Batch, companyID int64, j *pendingJob, cities cityWrites) {
	p := j.p
	desc, descHash, skillIDs := s.materialize(p, nil)
	sum := hashPosting(p, descHash, skillIDs)
	locs, details := cities.canonicalLocations(p, desc)
	j.sum, j.locs, j.skills = sum, locs, skillIDs
	writes.Queue(`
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
		companyID, p.Title, locs, p.CountryCodes, p.WorkMode, p.RemoteScope, p.LocationUnknown,
		p.JobType, p.ExpMin, p.ExpMax, p.SalaryMin, p.SalaryMax, p.SalaryCurrency, p.SalaryPeriod,
		p.PostedAt, p.ApplyURL, desc, descHash, textSlice(p.Domains), textSlice(p.Subdomains),
		p.TechUnsure, p.Fresher, sum, p.Department, p.Team,
		p.Seniority, p.OfficeDays, p.Shift, p.EducationLevel, p.MinCGPA, i16Slice(p.BatchYears),
		p.NoticeDays, p.StipendMin, p.StipendMax, p.BondMonths, p.ViaAgency, p.ApplyBy,
		details, p.ExtractionVersion, p.DateFact).QueryRow(func(row pgx.Row) error { return row.Scan(&j.id) })
}

func (s *Store) attach(ctx context.Context, tx pgx.Tx, boardID, jobID int64, p Posting, cities cityWrites, ladder *extract.CompanyLadder) error {
	desc, descHash, skillIDs := s.materialize(p, nil)
	sum := hashPosting(p, descHash, skillIDs)
	var curLocs, curCodes []string
	var curDescHash []byte
	var curTitle, curType, origin, mode, scope string
	var unknown bool
	var curDetails []byte
	var curVersion int
	var companyID int64
	var current, deadline *time.Time
	var prior *platform.DateFact
	var first time.Time
	if err := tx.QueryRow(ctx, `
 SELECT j.posted_at,coalesce(j.date_fact,lj.fact),j.first_seen_at,j.locations,j.country_codes,j.description_hash,j.title,j.job_type,j.details,j.extraction_version,j.company_id,j.apply_by,coalesce(j.details->>'city_source',''),j.work_mode,j.remote_scope,j.location_unknown
 FROM jobs.jobs j LEFT JOIN jobs.legacy_job_dates lj ON lj.job_id=j.id AND lj.company_id=j.company_id AND lj.stamp=j.posted_at
 WHERE j.id=$1`, jobID).Scan(&current, &prior, &first, &curLocs, &curCodes, &curDescHash, &curTitle, &curType, &curDetails, &curVersion, &companyID, &deadline, &origin, &mode, &scope, &unknown); err != nil {
		return err
	}
	if !dateAllowed(p.PostedAt, p.DateFact, first, time.Now(), false) && p.DateFact != nil {
		p.PostedAt, p.DateFact = nil, nil
	}
	if err := insertSource(ctx, tx, boardID, jobID, p, sum); err != nil {
		return err
	}
	if err := noteApplyOverride(ctx, tx, jobID, p.ApplyURL); err != nil {
		return err
	}
	if p.DateFact != nil {
		stamp, fact := chooseDate(current, prior, p.PostedAt, p.DateFact)
		if !sameDate(stamp, current) || !sameFact(fact, prior) {
			if err := writePublicationDate(ctx, tx, jobID, stamp, fact); err != nil {
				return err
			}
		}
	}
	locs := unionStrings(sourceLocations(curLocs, origin), p.Locations)
	codes := unionStrings(curCodes, p.CountryCodes)
	var err error
	fillDesc := bytesEqual(curDescHash, emptyDescHash[:]) && p.HasPlain
	if mode == "remote" || scope != "" {
		origin = ""
	} else if len(locs) > 0 {
		origin = "source"
	} else if fillDesc {
		locs, origin = displayLocations(Posting{Title: curTitle, CountryCodes: codes, WorkMode: mode, RemoteScope: scope, LocationUnknown: unknown, HasPlain: true, Plain: p.Plain, careerPage: p.careerPage, CareerCard: p.CareerCard}, nil)
		cities.count(origin)
		if len(locs) == 0 {
			origin = ""
		}
	} else {
		locs = curLocs
	}
	curDetails = extract.CityDetails(curDetails, origin)
	if fillDesc {
		_, err = tx.Exec(ctx, `
			UPDATE jobs.jobs SET locations = $2, country_codes = $3, description = $4, description_hash = $5, details=$6::jsonb, updated_at = now()
			WHERE id = $1 AND (locations IS DISTINCT FROM $2 OR country_codes IS DISTINCT FROM $3 OR description_hash IS DISTINCT FROM $5)`,
			jobID, locs, codes, desc, descHash, string(curDetails))
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE jobs.jobs SET locations = $2, country_codes = $3, details=$4::jsonb, updated_at = now()
 WHERE id = $1 AND (locations IS DISTINCT FROM $2 OR country_codes IS DISTINCT FROM $3 OR details IS DISTINCT FROM $4::jsonb)`,
			jobID, locs, codes, string(curDetails))
	}
	if err != nil {
		return err
	}
	if fillDesc && p.ExtractionVersion > 0 {
		if curVersion > p.ExtractionVersion {
			return errors.New("stored extraction version is newer than this crawler")
		}
		curTitle = normalize.StoredTitle(curTitle, curVersion)
		// A newly attached body may carry its own structured deadline.
		if p.ApplyBy != nil && (current == nil || !p.ApplyBy.Before(extract.IndiaDay(*current))) {
			var incoming extract.Details
			if err := json.Unmarshal(p.Details, &incoming); err != nil {
				return err
			}
			if incoming.ApplyBy != nil && incoming.ApplyBy.Source == "jsonld.validThrough" {
				curDetails, err = extract.WithClosing(curDetails, p.Details)
				if err != nil {
					return err
				}
				deadline = p.ApplyBy
			}
		}
		facts, err := reextractPosting(curTitle, curType, desc, curDetails, current, deadline, p.ApplyNorm == "")
		if err != nil {
			return err
		}
		if ladder != nil {
			facts.Details, _, err = ladder.RefreshSuggestion(companyID, curTitle, curType, facts.Details,
				facts.Min != nil || facts.Max != nil, extract.StoredSuggestion(curDetails), func() (string, error) { return p.Plain, nil })
			if err != nil {
				return err
			}
		}
		if err := s.writeCoverage(ctx, tx, jobID, facts); err != nil {
			return err
		}
	} else if fillDesc {
		if err := replaceSkills(ctx, tx, jobID, skillIDs); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE jobs.job_search SET skill_ids = $2
			WHERE job_id = $1 AND skill_ids IS DISTINCT FROM $2`, jobID, skillIDs); err != nil {
			return err
		}
	}
	ids, err := cityIDs(ctx, tx, locs, cities.ids)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE jobs.job_search SET city_ids = $2
		WHERE job_id = $1 AND city_ids IS DISTINCT FROM $2`, jobID, ids)
	return err
}

const noteOverrideSQL = `
		UPDATE jobs.apply_link_overrides
		SET needs_review = true, updated_at = clock_timestamp()
		WHERE job_id = $1
		  AND NOT needs_review
		  AND source_apply_url IS DISTINCT FROM $2`

// noteApplyOverride flags an existing replacement when the source link the
// crawl just read is no longer the link that was current at override time.
func noteApplyOverride(ctx context.Context, tx pgx.Tx, jobID int64, sourceURL string) error {
	_, err := tx.Exec(ctx, noteOverrideSQL, jobID, sourceURL)
	return err
}

func insertSource(ctx context.Context, tx pgx.Tx, boardID, jobID int64, p Posting, sum []byte) error {
	var writes pgx.Batch
	queueSource(&writes, boardID, jobID, p, sum)
	return tx.SendBatch(ctx, &writes).Close()
}

func queueSource(writes *pgx.Batch, boardID, jobID int64, p Posting, sum []byte) {
	writes.Queue(`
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
}

func replaceSkills(ctx context.Context, tx pgx.Tx, jobID int64, ids []int32) error {
	var writes pgx.Batch
	queueSkills(&writes, jobID, ids)
	return tx.SendBatch(ctx, &writes).Close()
}

func queueSkills(writes *pgx.Batch, jobID int64, ids []int32) {
	writes.Queue(`DELETE FROM jobs.job_skills WHERE job_id = $1`, jobID)
	writes.Queue(`
		INSERT INTO jobs.job_skills (job_id, skill_id)
		SELECT $1, unnest($2::integer[]) ON CONFLICT DO NOTHING`, jobID, ids)
}

func queueSearch(ctx context.Context, tx pgx.Tx, writes *pgx.Batch, jobID int64, p Posting, locs []string, skillIDs []int32, cities map[string]int16) error {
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
	return nil
}

func cityIDs(ctx context.Context, tx pgx.Tx, names []string, cache map[string]int16) ([]int16, error) {
	out := make([]int16, 0, len(names))
	seen := map[int16]struct{}{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if id, ok := cache[name]; ok {
			if _, dup := seen[id]; !dup {
				out = append(out, id)
				seen[id] = struct{}{}
			}
			continue
		}
		var id int16
		err := tx.QueryRow(ctx, `
			INSERT INTO jobs.cities (name) VALUES ($1)
			ON CONFLICT (name) DO NOTHING
			RETURNING id`, name).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `SELECT id FROM jobs.cities WHERE name = $1`, name).Scan(&id)
		}
		if err != nil {
			return nil, err
		}
		cache[name] = id
		if _, dup := seen[id]; !dup {
			out = append(out, id)
			seen[id] = struct{}{}
		}
	}
	return out, nil
}

func acknowledgePresent(ctx context.Context, tx pgx.Tx, boardID int64, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		UPDATE jobs.job_sources
		SET missed_runs = 0
		WHERE board_id = $1 AND source_job_id = ANY($2) AND missed_runs <> 0`, boardID, ids)
	return err
}

func (s *Store) missUnseen(ctx context.Context, tx pgx.Tx, in ApplyInput, existing map[string]existingSource, seen map[string]struct{}) (int, error) {
	var doomed, missed []existingSource
	for _, ex := range existing {
		if _, ok := seen[ex.SourceID]; ok {
			continue
		}
		next := ex.Missed + 1
		if next >= 2 {
			doomed = append(doomed, ex)
			continue
		}
		missed = append(missed, ex)
	}
	slices.SortFunc(missed, func(a, b existingSource) int { return cmp.Compare(a.RowID, b.RowID) })
	if err := sendGroups(ctx, tx, missed, func(b *pgx.Batch, ex existingSource) {
		b.Queue(`UPDATE jobs.job_sources SET missed_runs = $2 WHERE id = $1 AND missed_runs IS DISTINCT FROM $2`, ex.RowID, ex.Missed+1)
	}); err != nil {
		return 0, err
	}
	return s.expire(ctx, tx, in.Company, in.Platform, doomed)
}

func (s *Store) confirmMisses(ctx context.Context, tx pgx.Tx, in ApplyInput) (int, error) {
	rows, err := tx.Query(ctx, `
		SELECT s.id, s.source_job_id, s.job_id, s.missed_runs, s.requisition_id, s.apply_url_norm, s.apply_url
		FROM jobs.job_sources s
		WHERE s.board_id = $1 AND s.missed_runs > 0`, in.BoardID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var doomed []existingSource
	for rows.Next() {
		var ex existingSource
		if err := rows.Scan(&ex.RowID, &ex.SourceID, &ex.JobID, &ex.Missed, &ex.Req, &ex.ApplyNorm, &ex.ApplyURL); err != nil {
			return 0, err
		}
		// The query selects only prior misses, so this is the second or later.
		doomed = append(doomed, ex)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	return s.expire(ctx, tx, in.Company, in.Platform, doomed)
}

func (s *Store) expire(ctx context.Context, tx pgx.Tx, company, platform string, doomed []existingSource) (int, error) {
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
	slices.Sort(sourceIDs)
	slices.Sort(jobIDs)
	if err := sendGroups(ctx, tx, sourceIDs, func(b *pgx.Batch, id int64) {
		b.Queue("DELETE FROM jobs.job_sources WHERE id = $1", id)
	}); err != nil {
		return 0, err
	}
	links, current, err := remainingScopes(ctx, tx, jobIDs)
	if err != nil {
		return 0, err
	}
	var dying []int64
	changed := false
	if err := sendGroups(ctx, tx, jobIDs, func(b *pgx.Batch, id int64) {
		if len(links[id]) == 0 {
			dying = append(dying, id)
			return
		}
		if queueScopeChange(b, id, links[id], current[id]) {
			changed = true
		}
	}); err != nil {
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
	if err := sendGroups(ctx, tx, doomed, func(b *pgx.Batch, ex existingSource) {
		if len(links[ex.JobID]) == 0 {
			b.Queue(`INSERT INTO jobs.expired_jobs (company_name, platform, source_job_id, requisition_id, apply_url_hash)
VALUES ($1,$2,$3,$4,$5)`, company, platform, ex.SourceID, ex.Req, applyHash(ex.ApplyNorm))
		}
	}); err != nil {
		return 0, err
	}
	if err := sendGroups(ctx, tx, dying, func(b *pgx.Batch, id int64) {
		b.Queue("DELETE FROM jobs.jobs WHERE id = $1", id)
	}); err != nil {
		return 0, err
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

// A job is public only while published_jobs can still see it. That check has
// to run before the confirming source row is removed.
func publishedLosingLastSource(ctx context.Context, tx pgx.Tx, jobIDs, sourceRowIDs []int64) (map[int64]struct{}, error) {
	rows, err := tx.Query(ctx, `
		SELECT j.id
		FROM unnest($1::bigint[]) AS j(id)
		WHERE NOT EXISTS (
			SELECT 1 FROM jobs.job_sources AS s
			WHERE s.job_id = j.id AND NOT (s.id = ANY($2::bigint[]))
		)
		AND EXISTS (SELECT 1 FROM jobs.published_jobs AS p WHERE p.id = j.id)`, jobIDs, sourceRowIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]struct{}{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = struct{}{}
	}
	return out, rows.Err()
}

func loadSnapshots(ctx context.Context, tx pgx.Tx, company string, ids []int64) ([]Snapshot, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, title, locations, apply_url, description
		FROM jobs.jobs WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Snapshot
	for rows.Next() {
		var snap Snapshot
		var locs []string
		var desc []byte
		if err := rows.Scan(&snap.JobID, &snap.Title, &locs, &snap.ApplyURL, &desc); err != nil {
			return nil, err
		}
		snap.Company = company
		snap.Location = strings.Join(locs, ", ")
		text := gunzipText(desc)
		if utf8.RuneCountInString(text) > 400 {
			r := []rune(text)
			text = string(r[:400])
		}
		snap.ShortDescription = text
		out = append(out, snap)
	}
	return out, rows.Err()
}

func applyHash(norm string) []byte {
	if norm == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(norm))
	return sum[:]
}

func unionStrings(a, b []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(a)+len(b))
	for _, s := range append(append([]string{}, a...), b...) {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// BoardETag reads the validator and rules version from the same observation.
func (s *Store) BoardETag(ctx context.Context, boardID int64) (string, string, error) {
	var etag, version string
	err := s.pool.QueryRow(ctx, `SELECT etag, rules_version FROM jobs.boards WHERE id = $1`, boardID).Scan(&etag, &version)
	return etag, version, err
}

// aliasKey keeps a skill alias key and drops single letters such as "C".
func aliasKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || utf8.RuneCountInString(s) <= 1 {
		return ""
	}
	return s
}
