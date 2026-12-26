package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// PublicationRow is both the preview and the optimistic write basis. The
// source row ID is the keyset cursor, never an offset into changing nulls.
type PublicationRow struct {
	BoardID, SourceID, JobID     int64
	SourceJobID                  string
	ApplyNorm                    string `json:"-"`
	Stored, SourceDate, Proposed *time.Time
	FirstSeen                    time.Time
	Evidence, Status             string
	StoredAfterFirstSeen         bool
	shared                       bool
	hash                         []byte
	title                        string
}

var indiaDay = time.FixedZone("IST", 19800)

func laterDay(t *time.Time, first time.Time) bool {
	if t == nil {
		return false
	}
	return t.In(indiaDay).Format(time.DateOnly) > first.In(indiaDay).Format(time.DateOnly)
}

// PublicationWindow never provisions boards, runs migrations or touches
// validators. Use only a currently enabled board matching the active seed.
func (s *Store) PublicationWindow(ctx context.Context, b seed.Board, board, after int64, limit int) ([]PublicationRow, error) {
	if board <= 0 || after < 0 || limit < 1 || limit > 40 || b.InactiveReason != "" || b.Valid() != nil {
		return nil, errors.New("invalid board or publication window")
	}
	rows, err := s.pool.Query(ctx, `
 SELECT s.id,j.id,s.source_job_id,j.posted_at,s.source_posted_at,j.first_seen_at,
 EXISTS(SELECT FROM jobs.job_sources other WHERE other.job_id=j.id AND other.id<>s.id),
 s.content_hash,COALESCE(s.source_title,j.title),s.apply_url_norm
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id
 JOIN jobs.boards b ON b.id=s.board_id JOIN jobs.companies c ON c.id=b.company_id
 WHERE b.enabled AND b.id=$1 AND b.platform=$2 AND b.token=$3 AND b.tenant=$4 AND b.site=$5 AND b.wd=$6 AND c.domain=$7
 AND NOT EXISTS(SELECT FROM jobs.board_quarantine q WHERE q.board_id=b.id AND q.active)
 AND s.id>$8 ORDER BY s.id LIMIT $9`, board, b.Platform, b.Token, b.Tenant, b.Site, b.WD, b.Domain, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PublicationRow, 0, limit)
	for rows.Next() {
		r := PublicationRow{BoardID: board, Status: "unverified"}
		if err := rows.Scan(&r.SourceID, &r.JobID, &r.SourceJobID, &r.Stored, &r.SourceDate, &r.FirstSeen, &r.shared, &r.hash, &r.title, &r.ApplyNorm); err != nil {
			return nil, err
		}
		r.StoredAfterFirstSeen = laterDay(r.Stored, r.FirstSeen) || laterDay(r.SourceDate, r.FirstSeen)
		out = append(out, r)
	}
	return out, rows.Err()
}

func sameDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Truncate(time.Microsecond).Equal(b.Truncate(time.Microsecond))
}

func (r *PublicationRow) Assess(name string, p platform.Posting) {
	r.Proposed, r.Evidence = p.PostedAt, p.DateEvidence
	if r.Proposed != nil && r.Evidence == "" {
		r.Evidence = name + ".publication"
	}
	switch {
	case p.SourceJobID != r.SourceJobID || titleKey(p.Title) != titleKey(r.title):
		r.Status = "identity_conflict"
	case p.DateConflict:
		r.Status = "conflict"
	case r.Proposed == nil:
		r.Status = "unsupported"
	case laterDay(r.Proposed, time.Now()) || laterDay(r.Proposed, r.FirstSeen) && !(name == platform.Ashby && p.DateEvidence == "ashby.publishedAt"):
		r.Status = "after_first_seen"
	case sameDate(r.Proposed, r.Stored) && sameDate(r.Proposed, r.SourceDate):
		r.Status = "unchanged"
	case r.shared:
		r.Status = "shared_review"
	case name == platform.Greenhouse && strings.HasPrefix(r.Evidence, "original.") && p.LegacyDate != nil && sameDate(r.Stored, p.LegacyDate) && r.Proposed.Before(*r.Stored) && (r.SourceDate == nil || sameDate(r.SourceDate, r.Stored) || sameDate(r.SourceDate, r.Proposed)):
		r.Status = "correct_edit"
	case r.Stored != nil && r.SourceDate != nil && !sameDate(r.Stored, r.SourceDate):
		r.Status = "conflict"
	case (r.Stored == nil || sameDate(r.Stored, r.Proposed)) && (r.SourceDate == nil || sameDate(r.SourceDate, r.Proposed)):
		r.Status = "fill"
	default:
		r.Status = "conflict"
	}
}

// ApplyPublicationWindow changes dates only. Revalidate under the same writer
// lock as ApplyBoard. A concurrent change rolls back the entire small window.
func (s *Store) ApplyPublicationWindow(ctx context.Context, rows []PublicationRow) error {
	if len(rows) > 40 {
		return errors.New("publication window too large")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockJobWrites(ctx, tx); err != nil {
			return err
		}
		for _, r := range rows {
			if r.Status != "fill" && r.Status != "correct_edit" {
				continue
			}
			tag, err := tx.Exec(ctx, `UPDATE jobs.job_sources s SET source_posted_at=$1
 FROM jobs.jobs j WHERE j.id=s.job_id AND s.id=$2 AND s.board_id=$3 AND j.id=$4 AND s.source_job_id=$5
 AND s.content_hash=$6 AND j.first_seen_at=$7 AND j.posted_at IS NOT DISTINCT FROM $8
 AND s.source_posted_at IS NOT DISTINCT FROM $9
 AND NOT EXISTS(SELECT FROM jobs.job_sources sibling WHERE sibling.job_id=j.id AND sibling.id<>s.id)`,
				r.Proposed, r.SourceID, r.BoardID, r.JobID, r.SourceJobID, r.hash, r.FirstSeen, r.Stored, r.SourceDate)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return errors.New("publication basis changed, repeat preview")
			}
			if err := writePublicationDate(ctx, tx, r.JobID, r.Proposed); err != nil {
				return err
			}
		}
		return nil
	})
}

// PublicationBoard resolves a numeric board only against the active roster.
// Never turn an arbitrary stored URL into an outbound request.
func (s *Store) PublicationBoard(ctx context.Context, id int64, seeds []seed.Board) (seed.Board, error) {
	var name, token, tenant, site, wd, domain string
	if err := s.pool.QueryRow(ctx, `SELECT b.platform,b.token,b.tenant,b.site,b.wd,c.domain FROM jobs.boards b JOIN jobs.companies c ON c.id=b.company_id WHERE b.id=$1 AND b.enabled`, id).Scan(&name, &token, &tenant, &site, &wd, &domain); err != nil {
		return seed.Board{}, err
	}
	for _, b := range seeds {
		if b.Platform == name && b.Token == token && b.Tenant == tenant && b.Site == site && b.WD == wd && b.Domain == domain && b.InactiveReason == "" {
			return b, nil
		}
	}
	return seed.Board{}, errors.New("board missing from active seed roster")
}
