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

// Both snapshots are immutable and primary-keyed. Subsequent verified
// facts override them. Never reconstruct history from today's siblings.
const legacySourceJoin = ` LEFT JOIN jobs.legacy_source_dates ls ON ls.source_id=s.id
 AND ls.board_id=s.board_id AND ls.source_key=s.source_job_id AND ls.stamp=s.source_posted_at `
const legacyJoins = legacySourceJoin + `
 LEFT JOIN jobs.legacy_job_dates lj ON lj.job_id=j.id AND lj.company_id=j.company_id AND lj.stamp=j.posted_at `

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
	BatchID                      int64 `json:",omitempty"`
	Fact, StoredFact, SourceFact *platform.DateFact
	EffectiveKind                string
	LegacyReview                 string `json:",omitempty"`
	MatchedEdit                  bool   `json:",omitempty"`
	rawJobFact, rawSourceFact    *platform.DateFact
	CreationCluster              bool
	CreationVotes                int `json:",omitempty"`
	company                      int64
	description                  []byte
	req                          string
	shared                       bool
	hash                         []byte
	title                        string
	PartialList                  bool `json:",omitempty"`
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
	return publicationWindow(ctx, s.pool, b, board, after, limit)
}

func publicationWindow(ctx context.Context, db heldQuery, b seed.Board, board, after int64, limit int) ([]PublicationRow, error) {
	if board <= 0 || after < 0 || limit < 1 || limit > 40 || b.InactiveReason != "" || b.Valid() != nil {
		return nil, errors.New("invalid board or publication window")
	}
	rows, err := db.Query(ctx, `
 SELECT s.id,j.id,s.source_job_id,j.posted_at,s.source_posted_at,j.first_seen_at,
 EXISTS(SELECT FROM jobs.job_sources other WHERE other.job_id=j.id AND other.id<>s.id),
 s.content_hash,COALESCE(s.source_title,j.title),s.apply_url_norm,j.date_fact,s.date_fact,coalesce(j.date_fact,lj.fact),coalesce(s.date_fact,ls.fact),j.company_id,j.description,s.requisition_id
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id
 `+legacyJoins+`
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
		if err := rows.Scan(&r.SourceID, &r.JobID, &r.SourceJobID, &r.Stored, &r.SourceDate, &r.FirstSeen, &r.shared, &r.hash, &r.title, &r.ApplyNorm, &r.rawJobFact, &r.rawSourceFact, &r.StoredFact, &r.SourceFact, &r.company, &r.description, &r.req); err != nil {
			return nil, err
		}
		if excludedLegacy(r.StoredFact) {
			r.LegacyReview = r.StoredFact.Source
		} else if b.Platform == platform.Workday && r.Stored == nil && excludedLegacy(r.SourceFact) {
			r.LegacyReview = r.SourceFact.Source
		} else if b.Platform == platform.Lever && r.Stored != nil && r.StoredFact == nil {
			r.LegacyReview = "legacy.lever.unverified"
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
	r.assessAt(name, p, p.Observation())
}

func (r *PublicationRow) assessAt(name string, p platform.Posting, observed time.Time) {
	r.Fact = p.ResolveDate(observed)
	r.Proposed, r.Evidence = p.PostedAt, p.DateEvidence
	if unprovedWorkdayClock(name, r.Proposed, r.Fact) {
		r.Proposed, r.Fact, r.Evidence = nil, nil, ""
	}
	if r.Fact != nil {
		if r.Fact.Source == "" {
			r.Fact.Source = name + ".publication"
		}
		r.Evidence = r.Fact.Source
	}
	r.MatchedEdit = false
	switch {
	case p.SourceJobID != r.SourceJobID || titleKey(p.Title) != titleKey(r.title) || r.req != "" && p.RequisitionID != "" && r.req != p.RequisitionID:
		r.Status = "identity_conflict"
	case p.DateConflict:
		r.Status = "conflict"
	case r.shared:
		r.Status = "shared_review"
	default:
		r.MatchedEdit = (name == platform.Greenhouse || name == platform.CareerPage) &&
			p.LegacyDate != nil && sameDate(r.Stored, p.LegacyDate) && sameDate(r.SourceDate, r.Stored) &&
			(r.StoredFact == nil || excludedLegacy(r.StoredFact)) && (r.SourceFact == nil || excludedLegacy(r.SourceFact))
		r.Status = r.assessProof(name, p)
	}
}

func (r *PublicationRow) assessProof(name string, p platform.Posting) string {
	if r.Fact == nil {
		switch {
		case knownEdit(r.StoredFact):
			return "edit_only"
		case r.MatchedEdit && excludedLegacy(r.StoredFact) && excludedLegacy(r.SourceFact):
			// Retain the raw value. This writes only an exclusion, never an
			// edit-derived posting or an invented discovery date.
			r.Evidence = "legacy.careerpage.edit"
			if name == platform.Greenhouse {
				r.Evidence = "legacy.greenhouse.updated_at"
			}
			r.Fact = &platform.DateFact{Kind: "first_seen", Source: r.Evidence, Precision: "instant"}
			return "mark_edit"
		case r.LegacyReview != "":
			return "review_legacy"
		default:
			return "unsupported"
		}
	}
	if !dateAllowed(r.Proposed, r.Fact, r.FirstSeen, time.Now(), false) {
		return "after_first_seen"
	}
	if r.Proposed != nil && !mayBeRepost(r.Fact) {
		if r.MatchedEdit || knownEdit(r.StoredFact) && sameDate(r.Stored, r.SourceDate) {
			return "correct_edit"
		}
		// Retain the older Greenhouse correction path for source facts
		// missing before 045, only with a matching edit and original field.
		if name == platform.Greenhouse && r.StoredFact == nil && r.SourceFact == nil &&
			strings.HasPrefix(r.Evidence, "original.") && p.LegacyDate != nil && sameDate(r.Stored, p.LegacyDate) &&
			r.Proposed.Before(*r.Stored) && (r.SourceDate == nil || sameDate(r.SourceDate, r.Proposed)) {
			return "correct_edit"
		}
	}
	if r.Stored != nil && r.SourceDate != nil && !sameDate(r.Stored, r.SourceDate) {
		return "conflict"
	}
	if r.Proposed != nil && sameDate(r.Stored, r.Proposed) && sameDate(r.SourceDate, r.Proposed) &&
		r.StoredFact == nil && r.SourceFact == nil && !r.Fact.Creation && r.Fact.Precision == "unknown" {
		return "unchanged"
	}
	return r.change()
}

func (r PublicationRow) change() string {
	at, f := chooseDate(r.Stored, r.StoredFact, r.Proposed, r.Fact)
	src, sf := chooseDate(r.SourceDate, r.SourceFact, r.Proposed, r.Fact)
	if !sameDate(at, src) || !sameFact(f, sf) {
		return "conflict"
	}
	if sameDate(r.Stored, at) && sameDate(r.SourceDate, src) && sameFact(r.StoredFact, f) && sameFact(r.SourceFact, sf) {
		if r.Proposed != nil && !sameDate(r.Stored, r.Proposed) {
			return "conflict"
		}
		return "unchanged"
	}
	if !sameDate(at, r.Proposed) || !sameFact(f, r.Fact) {
		return "conflict"
	}
	if excludedLegacy(r.StoredFact) {
		return "verify_legacy"
	}
	if r.Stored != nil && sameDate(r.Stored, r.Proposed) && sameDate(r.SourceDate, r.Proposed) {
		return "verify_legacy"
	}
	if r.Stored != nil && !sameDate(r.Stored, r.Proposed) {
		if r.StoredFact == nil && !r.StoredAfterFirstSeen {
			return "conflict"
		}
		if r.StoredFact != nil && r.StoredFact.Creation && !r.Fact.Creation {
			return "stronger"
		}
		return "earlier"
	}
	return "fill"
}

func (r PublicationRow) Eligible() bool {
	switch r.Status {
	case "fill", "correct_edit", "earlier", "stronger", "verify_legacy", "mark_edit":
		return true
	}
	return false
}

// PlanPublication projects the whole employer's creation-day totals after
// replacing only eligible identities. This read never takes a writer lock.
func (s *Store) PlanPublication(ctx context.Context, rows []PublicationRow) error {
	return planPublication(ctx, s.pool, rows)
}

func planPublication(ctx context.Context, db heldQuery, rows []PublicationRow) error {
	if len(rows) == 0 {
		return nil
	}
	var threshold int
	if err := db.QueryRow(ctx, "SELECT jobs.creation_day_threshold()").Scan(&threshold); err != nil {
		return err
	}
	requireBulkProof(rows, threshold)
	key := func(at *time.Time, f *platform.DateFact, first time.Time) string {
		// Match creation_day_counts even when a split restored an earlier discovery.
		if at != nil && f != nil && f.Creation && (!at.After(first) || f.Precision == "day" && !laterDay(at, first)) {
			return at.In(indiaDay).Format(time.DateOnly)
		}
		return ""
	}
	// Count the employer across boards, but only for days touched by this
	// window. No unbounded history is returned to the preview process.
	days := make([]string, 0, 2*len(rows))
	for _, r := range rows {
		if day := key(r.Stored, r.StoredFact, r.FirstSeen); day != "" {
			days = append(days, day)
		}
		if day := key(r.Proposed, r.Fact, r.FirstSeen); day != "" && r.Eligible() {
			days = append(days, day)
		}
	}
	counts := map[string]int{}
	groups, err := db.Query(ctx, `SELECT creation_day::text,votes
 FROM jobs.creation_day_counts WHERE company_id=$1 AND creation_day=ANY($2::text[]::date[])`, rows[0].company, days)
	if err != nil {
		return err
	}
	defer groups.Close()
	for groups.Next() {
		var day string
		var n int
		if err := groups.Scan(&day, &n); err != nil {
			return err
		}
		counts[day] = n
	}
	if err := groups.Err(); err != nil {
		return err
	}
	for _, r := range rows {
		if r.Eligible() {
			counts[key(r.Stored, r.StoredFact, r.FirstSeen)]--
			counts[key(r.Proposed, r.Fact, r.FirstSeen)]++
		}
	}
	for i := range rows {
		r := &rows[i]
		at, f := r.Stored, r.StoredFact
		if r.Eligible() {
			at, f = r.Proposed, r.Fact
		}
		r.EffectiveKind = "first_seen"
		if at != nil {
			r.EffectiveKind = "posted"
		}
		if f != nil {
			r.EffectiveKind = f.Kind
		}
		day := key(at, f, r.FirstSeen)
		r.CreationCluster = day != "" && counts[day] >= threshold
		if r.PartialList && day != "" {
			r.CreationVotes = counts[day]
		}
		if r.CreationCluster {
			r.EffectiveKind = "online_since"
		}
	}
	return nil
}

// StoredPublication uses no client or validator. Cached text has no trustworthy
// observation time for relative ages. Shared jobs cannot attribute cached text.
func (s *Store) StoredPublication(ctx context.Context, b seed.Board, board, after int64, limit int, apply bool) ([]PublicationRow, error) {
	rows, err := s.PublicationWindow(ctx, b, board, after, limit)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		r := &rows[i]
		if r.shared {
			r.Status = "shared_review"
			continue
		}
		p := platform.Posting{SourceJobID: r.SourceJobID, Title: r.title, DescriptionPlain: gunzipText(r.description), SharedApply: r.ApplyNorm == ""}
		r.assessAt(b.Platform, p, time.Time{})
	}
	if err := s.PlanPublication(ctx, rows); err != nil {
		return nil, err
	}
	if apply {
		err = s.ApplyPublicationWindow(ctx, rows)
	}
	return rows, err
}

// Revalidate the full write basis, capture rollback values and change the
// three raw projections atomically. No listing observation or updated_at.
func (s *Store) ApplyPublicationWindow(ctx context.Context, rows []PublicationRow) error {
	if len(rows) > 40 {
		return errors.New("publication window too large")
	}
	var batch int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockJobWrites(ctx, tx); err != nil {
			return err
		}
		for _, r := range rows {
			if r.PartialList {
				return errors.New("partial JSON requires reviewed replay")
			}
		}
		return writePublicationWindow(ctx, tx, rows, &batch)
	})
	if err == nil {
		setPublicationBatch(rows, batch)
	}
	return err
}

func setPublicationBatch(rows []PublicationRow, batch int64) {
	for i := range rows {
		if rows[i].Eligible() {
			rows[i].BatchID = batch
		}
	}
}

// Caller holds the job writer lock. Assign batch IDs to results only after commit.
func writePublicationWindow(ctx context.Context, tx pgx.Tx, rows []PublicationRow, batch *int64) error {
	for _, r := range rows {
		if !r.Eligible() {
			continue
		}
		stamp := r.Proposed
		valid := dateAllowed(stamp, r.Fact, r.FirstSeen, time.Now(), false)
		if r.Status == "mark_edit" {
			stamp = r.Stored
			valid = r.MatchedEdit && knownEdit(r.Fact) && excludedLegacy(r.StoredFact) && excludedLegacy(r.SourceFact) && stamp != nil && r.Proposed == nil && sameDate(stamp, r.SourceDate)
		}
		if r.BoardID != rows[0].BoardID || !valid {
			return errors.New("invalid publication proposal")
		}
		if *batch == 0 {
			if err := tx.QueryRow(ctx, "SELECT nextval('jobs.publication_batch')").Scan(batch); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `INSERT INTO jobs.publication_undo
 (batch_id,board_id,source_id,job_id,source_key,source_hash,first_seen,old_job,old_source,old_search,old_job_fact,old_source_fact,new_stamp,new_fact)
 SELECT $1,s.board_id,s.id,j.id,s.source_job_id,s.content_hash,j.first_seen_at,j.posted_at,s.source_posted_at,q.posted_on,j.date_fact,s.date_fact,$12,$13
 FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id JOIN jobs.job_search q ON q.job_id=j.id
 JOIN jobs.boards b ON b.id=s.board_id
 WHERE s.id=$2 AND s.board_id=$3 AND j.id=$4 AND s.source_job_id=$5 AND b.enabled
 AND s.content_hash=$6 AND j.first_seen_at=$7 AND j.posted_at IS NOT DISTINCT FROM $8
 AND s.source_posted_at IS NOT DISTINCT FROM $9
 AND j.date_fact IS NOT DISTINCT FROM $10 AND s.date_fact IS NOT DISTINCT FROM $11
 AND NOT EXISTS(SELECT FROM jobs.board_quarantine h WHERE h.board_id=b.id AND h.active)
 AND NOT EXISTS(SELECT FROM jobs.job_sources sibling WHERE sibling.job_id=j.id AND sibling.id<>s.id)
 FOR UPDATE OF s,j,q`, *batch, r.SourceID, r.BoardID, r.JobID, r.SourceJobID, r.hash, r.FirstSeen, r.Stored, r.SourceDate, r.rawJobFact, r.rawSourceFact, stamp, r.Fact)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errors.New("publication basis changed, repeat preview")
		}
		if _, err := tx.Exec(ctx, "UPDATE jobs.job_sources SET source_posted_at=$1,date_fact=$2 WHERE id=$3", stamp, r.Fact, r.SourceID); err != nil {
			return err
		}
		if sameDate(stamp, r.Stored) {
			if _, err := tx.Exec(ctx, "UPDATE jobs.jobs SET date_fact=$2 WHERE id=$1", r.JobID, r.Fact); err != nil {
				return err
			}
		} else if err := writePublicationDate(ctx, tx, r.JobID, stamp, r.Fact); err != nil {
			return err
		}
	}
	return nil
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

type PublicationCounts struct {
	PartialList                                bool   `json:",omitempty"`
	Review                                     string `json:",omitempty"`
	System                                     string
	Kind, Evidence, Status                     map[string]int
	Conflicts, StoredAfterFirstSeen, Clustered int
}

func CountPublication(system string, rows []PublicationRow) PublicationCounts {
	c := PublicationCounts{System: system, Kind: map[string]int{}, Evidence: map[string]int{}, Status: map[string]int{}}
	for _, r := range rows {
		c.PartialList = c.PartialList || r.PartialList
		c.Kind[r.EffectiveKind]++
		evidence := r.Evidence
		if evidence == "" {
			evidence = r.LegacyReview
		}
		if evidence == "" {
			evidence = "none"
		}
		c.Evidence[evidence]++
		c.Status[r.Status]++
		switch r.Status {
		case "conflict", "identity_conflict", "duplicate", "after_first_seen", "shared_review", "review_legacy":
			c.Conflicts++
		}
		if r.StoredAfterFirstSeen {
			c.StoredAfterFirstSeen++
		}
		if r.CreationCluster {
			c.Clustered++
		}
	}
	return c
}

func (s *Store) UndoPublication(ctx context.Context, board, batch int64) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, "SELECT jobs.undo_publication($1,$2)", board, batch).Scan(&n)
	return n, err
}
