package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// Only the token leaves the process. The basis includes private identity
// fields, both raw facts (before snapshot substitution) and the search day.
type partialBasis struct {
	ID              int64
	First           time.Time
	URL             string
	Identity        bool
	SharedURL       bool
	Landing         bool
	DescriptionHash []byte
	Skills          []int32
	SkillNames      []string
	Locations       []string
	Version         int
	ApplyBy         *time.Time
	Closing         []byte
	Stored          string
}

func partialIdentities(ctx context.Context, tx pgx.Tx, rows []PublicationRow, lock bool) ([]partialBasis, error) {
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].SourceID
	}
	const query = `SELECT s.id,s.first_seen_at,s.apply_url,
 coalesce(b.company_id=j.company_id AND s.source_title=j.title AND s.content_hash=j.content_hash
 AND s.apply_url=j.apply_url AND s.apply_url<>''
 AND s.source_posted_at=j.posted_at AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date,false),
 EXISTS(SELECT FROM jobs.job_sources x WHERE x.apply_url_norm<>'' AND x.apply_url_norm=s.apply_url_norm AND x.id<>s.id),
 coalesce(s.apply_url_norm='' AND s.apply_url=b.tenant AND s.source_locations=j.locations AND NOT s.scope_geo,false),
 j.description_hash, ARRAY(SELECT skill_id FROM jobs.job_skills WHERE job_id=j.id ORDER BY skill_id),
 ARRAY(SELECT k.name FROM jobs.job_skills js JOIN jobs.skills k ON k.id=js.skill_id WHERE js.job_id=j.id ORDER BY k.id),
 j.locations, j.extraction_version, j.apply_by,
 jsonb_strip_nulls(jsonb_build_object('apply_by',j.details->'apply_by','closing_incomplete',j.details->'closing_incomplete')),
 jsonb_build_array(b.platform,b.token,b.tenant,b.site,b.wd,c.domain,b.company_id,j.company_id,s.source_title,j.title,s.apply_url,s.apply_url_norm,j.apply_url,
 s.requisition_id,s.content_hash,j.content_hash,s.date_fact,j.date_fact,q.posted_on,s.job_id,s.board_id,s.source_job_id,
 j.first_seen_at,s.source_posted_at,j.posted_at)::text
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.boards b ON b.id=s.board_id
 JOIN jobs.companies c ON c.id=b.company_id JOIN jobs.job_search q ON q.job_id=j.id
 WHERE s.id=ANY($1) AND b.enabled AND NOT EXISTS(SELECT FROM jobs.staged_sources x
 WHERE x.platform=b.platform AND x.token=b.token AND x.tenant=b.tenant AND x.site=b.site AND x.status<>'enrolled')
 ORDER BY s.id`
	statement := query
	if lock {
		statement = query + " FOR UPDATE OF s,j,q,b"
	}
	result, err := tx.Query(ctx, statement, ids)
	if err != nil {
		return nil, err
	}
	basis, err := pgx.CollectRows(result, pgx.RowToStructByPos[partialBasis])
	if err != nil {
		return nil, err
	}
	if len(basis) != len(rows) {
		return nil, errors.New("incomplete publication basis")
	}
	return basis, nil
}

// The landing URL is only a consistency check. Independently reproduce
// the current posting's content using the same encoder as ingestion.
func (r *PublicationRow) landingMatches(b seed.Board, basis partialBasis, p platform.Posting, convert func(platform.Posting) Posting) bool {
	if !basis.Landing || !basis.Identity || r.ApplyNorm != "" || basis.URL != b.Tenant || convert == nil ||
		p.ApplyURL != b.Tenant || p.SourceJobID != r.SourceJobID || p.Title == "" || p.Title != r.title ||
		p.RequisitionID != r.req {
		return false
	}
	current := cleanPosting(convert(p))
	if current.ApplyNorm != "" || current.Plain == "" || len(current.Plain) > 80000 {
		return false
	}
	if r.req == "" {
		// No registry sync on review. Check the stored skill IDs against
		// independently extracted names through the read-only registry join.
		names := extract.CoverageSkills(current.Details)
		slices.Sort(names)
		if current.RequisitionID != "" || current.SourceJobID != r.SourceJobID || current.ApplyURL != b.Tenant ||
			len(current.Locations) == 0 || !slices.Equal(current.Locations, basis.Locations) ||
			len(basis.Skills) != len(basis.SkillNames) || !sameSet(slices.Compact(names), basis.SkillNames) {
			return false
		}
	}
	stored, err := readDescription(r.description)
	sum := sha256.Sum256([]byte(current.Plain))
	return err == nil && stored == current.Plain && bytes.Equal(sum[:], basis.DescriptionHash) &&
		basis.matchesContent(current, sum[:], r.hash)
}

// Reproduce the stored encoder inputs for fields outside the landing
// observation. The independently read body and every other content field
// must still match the original digest exactly.
func (basis partialBasis) matchesContent(current Posting, desc, want []byte) bool {
	if basis.Version > extract.Version {
		return false
	}
	var fresh, stored extract.Details
	if json.Unmarshal(current.Details, &fresh) != nil || json.Unmarshal(basis.Closing, &stored) != nil {
		return false
	}
	fresh.ApplyBy, fresh.ClosingIncomplete = stored.ApplyBy, stored.ClosingIncomplete
	details, err := json.Marshal(fresh)
	if err != nil {
		return false
	}
	current.ExtractionVersion, current.ApplyBy, current.Details = basis.Version, basis.ApplyBy, details
	return bytes.Equal(hashPosting(current, desc, basis.Skills), want)
}

func (r *PublicationRow) assessPartial(b seed.Board, basis partialBasis, p platform.Posting, observed careerpage.JSONReview, convert func(platform.Posting) Posting) {
	r.PartialList = true
	switch {
	case observed.Duplicate(r.SourceJobID):
		r.Status = "duplicate"
	case p.SourceJobID == "":
		r.Status = "missing"
	case r.shared || basis.SharedURL:
		r.Status = "shared_review"
	case p.SharedApply:
		bulk := r.req == "" && observed.BulkCreation(p, b.Token, b.Tenant)
		if r.req != "" {
			p.RequisitionID = observed.LandingRequisition(p, b.Tenant)
		} else if !bulk && !observed.FallbackLanding(p, b.Token, b.Tenant) {
			r.Status = "shared_review"
			return
		}
		if !r.landingMatches(b, basis, p, convert) {
			r.Status = "shared_review"
			return
		}
		r.confirmLanding(basis, p, observed, bulk)
	case !basis.Identity || !observed.Direct(r.SourceJobID) || p.SourceJobID != r.SourceJobID ||
		strings.TrimSpace(p.Title) == "" || p.Title != r.title || r.req != p.RequisitionID ||
		len(r.hash) == 0 || r.ApplyNorm == "" || normalize.ApplyURL(basis.URL) != r.ApplyNorm || normalize.ApplyURL(p.ApplyURL) != r.ApplyNorm ||
		r.ApplyNorm == normalize.ApplyURL(b.Token) || r.ApplyNorm == normalize.ApplyURL(b.Tenant):
		r.Status = "identity_conflict"
	case !sameDate(r.Stored, r.SourceDate) || !sameFact(r.StoredFact, r.SourceFact) || !sameFact(r.rawSourceFact, r.rawJobFact) ||
		p.DateConflict || observed.Conflict(p) || strings.HasSuffix(p.DateEvidence, "+reposted"):
		r.Status = "conflict"
	default:
		// No wall clock for ages in a replay. Never turn an edit comparison
		// alone into a write, or upgrade a period to an absolute date.
		r.assessAt(b.Platform, p, time.Time{})
		switch {
		case r.Status == "mark_edit":
			r.Status = "edit_only"
		case r.Fact == nil || r.Proposed == nil || r.Fact.Approximate || r.Fact.Kind != "posted" ||
			(r.Fact.Precision != "day" && r.Fact.Precision != "instant"):
			r.Status = "insufficient_evidence"
		case !dateAllowed(r.Proposed, r.Fact, basis.First, time.Now(), false):
			r.Status = "after_first_seen"
		case r.Fact.Creation && (!sameDate(r.Proposed, r.Stored) || r.Fact.Precision != "instant"):
			r.Status = "insufficient_evidence"
		case r.Eligible() && (r.LegacyReview != "legacy.careerpage.json" && r.LegacyReview != "legacy.careerpage.edit"):
			r.Status = "conflict"
		}
	}
}

// Shared destinations never authorize a fill, correction or precision
// guess. Both cutover snapshots must still apply to the exact raw instant.
func (r *PublicationRow) confirmLanding(basis partialBasis, p platform.Posting, observed careerpage.JSONReview, bulk bool) {
	if r.Stored == nil || r.SourceDate == nil || !r.Stored.Equal(*r.SourceDate) ||
		!sameFact(r.StoredFact, r.SourceFact) || !sameFact(r.rawJobFact, r.rawSourceFact) ||
		p.DateConflict || observed.Conflict(p) || (!bulk && !observed.LandingInstant(p)) || !r.Stored.Equal(*p.PostedAt) {
		r.Status = "conflict"
		return
	}
	r.assessAt(platform.CareerPage, p, time.Time{})
	switch {
	case r.Fact == nil || r.Fact.Kind != "posted" || r.Fact.Approximate || r.Fact.Precision != "instant" ||
		r.Proposed == nil || !r.Proposed.Equal(*r.Stored) || r.Evidence != p.DateEvidence:
		r.Status = "insufficient_evidence"
	case !dateAllowed(r.Proposed, r.Fact, basis.First, time.Now(), false):
		r.Status = "after_first_seen"
	case bulk && !r.Fact.Creation:
		r.Status = "conflict"
	case r.Status == "unchanged" || r.Status == "after_first_seen":
		if bulk && r.Status == "unchanged" {
			r.Fact = r.StoredFact
		}
		return
	case r.Status != "verify_legacy" || r.LegacyReview != "legacy.careerpage.json" || r.rawJobFact != nil || r.rawSourceFact != nil:
		r.Status = "conflict"
	case bulk:
		// Both facts must be the exact withheld cutover evidence. The
		// creation instant is retained only as an existence bound.
		if !sameFact(r.StoredFact, &platform.DateFact{Kind: "first_seen", Source: "legacy.careerpage.json", Precision: "instant"}) {
			r.Status = "conflict"
			return
		}
		r.Fact.Kind = "online_since"
	}
}

// A stored or expired vote can affect the catalogue projection, but it
// cannot complete a short review. Count only new, fully checked bounds.
func requireBulkProof(rows []PublicationRow, threshold int) {
	type group struct {
		company int64
		day     string
	}
	groups := make(map[group][]*PublicationRow)
	for i := range rows {
		r := &rows[i]
		if !r.PartialList || r.Status != "verify_legacy" || r.Fact == nil || !r.Fact.Creation || r.Fact.Kind != "online_since" {
			continue
		}
		g := group{r.company, r.Proposed.In(indiaDay).Format(time.DateOnly)}
		groups[g] = append(groups[g], r)
	}
	for _, candidates := range groups {
		jobs := make(map[int64]bool)
		for _, r := range candidates {
			jobs[r.JobID] = true
		}
		if len(jobs) < threshold {
			for _, r := range candidates {
				r.Status = "insufficient_evidence"
				r.Proposed, r.Fact = nil, nil
			}
		}
	}
}

// PartialJSONPublication receives one ordinary list response. Re-read the
// entire cursor window under the writer lock on replay, including refusals.
// No caller-provided row or proposed timestamp is trusted for the write.
func (s *Store) PartialJSONPublication(ctx context.Context, b seed.Board, board, after int64, limit int,
	list platform.Result, observed careerpage.JSONReview, convert func(platform.Posting) Posting, apply bool, reviewed string) ([]PublicationRow, string, error) {
	if b.Platform != platform.CareerPage || b.Site != "json" || !list.Truncated || list.NotModified ||
		apply != (reviewed != "") || observed.Digest == [sha256.Size]byte{} {
		return nil, "", errors.New("expected incomplete career JSON and explicit review on apply")
	}
	var rows []PublicationRow
	var token string
	var batch int64
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	if apply {
		options = pgx.TxOptions{}
	}
	err := pgx.BeginTxFunc(ctx, s.pool, options, func(tx pgx.Tx) error {
		if apply {
			if err := lockJobWrites(ctx, tx); err != nil {
				return err
			}
		}
		var err error
		rows, err = publicationWindow(ctx, tx, b, board, after, limit)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return errors.New("missing publication window")
		}
		basis, err := partialIdentities(ctx, tx, rows, apply)
		if err != nil {
			return err
		}
		selected := make(map[string]platform.Posting, len(rows))
		for _, r := range rows {
			selected[r.SourceJobID] = platform.Posting{}
		}
		for _, p := range list.Postings {
			if _, ok := selected[p.SourceJobID]; ok {
				selected[p.SourceJobID] = p
			}
		}
		for i := range rows {
			if basis[i].ID != rows[i].SourceID {
				return errors.New("publication identity changed")
			}
			rows[i].assessPartial(b, basis[i], selected[rows[i].SourceJobID], observed, convert)
		}
		if err := planPublication(ctx, tx, rows); err != nil {
			return err
		}
		// Bind the exact response as well as every projection. Even an
		// alternative alias with the same value requires a new review.
		h := sha256.New()
		if err := json.NewEncoder(h).Encode([]any{"partial-json-v1", b, board, after, limit, observed.Digest, basis, rows}); err != nil {
			return err
		}
		token = hex.EncodeToString(h.Sum(nil))
		if !apply {
			return nil
		}
		if token != reviewed {
			return errors.New("publication review changed")
		}
		return writePublicationWindow(ctx, tx, rows, &batch)
	})
	if err != nil {
		return nil, "", err
	}
	setPublicationBatch(rows, batch)
	return rows, token, nil
}
