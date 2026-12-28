package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/careerpage"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// Only the token leaves the process. The basis includes private identity
// fields, both raw facts (before snapshot substitution) and the search day.
type partialBasis struct {
	ID        int64
	First     time.Time
	URL       string
	Identity  bool
	SharedURL bool
	Stored    string
}

func partialIdentities(ctx context.Context, tx pgx.Tx, rows []PublicationRow, lock bool) ([]partialBasis, error) {
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].SourceID
	}
	const query = `SELECT s.id,s.first_seen_at,s.apply_url,
 coalesce(b.company_id=j.company_id AND s.source_title=j.title AND s.content_hash=j.content_hash
 AND s.apply_url=j.apply_url AND s.apply_url<>'' AND s.apply_url_norm<>''
 AND s.source_posted_at=j.posted_at AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date,false),
 EXISTS(SELECT FROM jobs.job_sources x WHERE x.apply_url_norm<>'' AND x.apply_url_norm=s.apply_url_norm AND x.id<>s.id),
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

func (r *PublicationRow) assessPartial(b seed.Board, basis partialBasis, p platform.Posting, observed careerpage.JSONReview) {
	r.PartialList = true
	switch {
	case observed.Duplicate(r.SourceJobID):
		r.Status = "duplicate"
	case p.SourceJobID == "":
		r.Status = "missing"
	case r.shared || basis.SharedURL || p.SharedApply:
		r.Status = "shared_review"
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

// PartialJSONPublication receives one ordinary list response. Re-read the
// entire cursor window under the writer lock on replay, including refusals.
// No caller-provided row or proposed timestamp is trusted for the write.
func (s *Store) PartialJSONPublication(ctx context.Context, b seed.Board, board, after int64, limit int,
	list platform.Result, observed careerpage.JSONReview, apply bool, reviewed string) ([]PublicationRow, string, error) {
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
			rows[i].assessPartial(b, basis[i], selected[rows[i].SourceJobID], observed)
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
