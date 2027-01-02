// Package store is the jobs schema: migrations, dedup, expiry, and stats.
package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/skills"
)

// Snapshot is what the pre-delete hook receives before a canonical job is removed.
// The tracker (a later milestone) copies this into a user's application.
type Snapshot struct {
	JobID            int64
	Title            string
	Company          string
	Location         string
	ApplyURL         string
	ShortDescription string
}

// PreDeleteHook runs before a canonical job with no sources left is deleted.
// A hook error aborts the delete.
type PreDeleteHook func(ctx context.Context, snaps []Snapshot) error

// Store talks to the jobs schema.
type Store struct {
	pool    *pgxpool.Pool
	dict    *skills.Dictionary
	skillID map[string]int32
	hook    PreDeleteHook
	mu      sync.Mutex
	applyMu sync.Mutex // one apply at a time so two boards cannot insert the same job
}

// Open connects with a small pool. The DSN is never logged.
func Open(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, &OpenError{stage: "parse", cause: "configuration"}
	}
	cfg.MaxConns = 4
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 2 * time.Minute
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, `SET search_path TO jobs`)
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, &OpenError{stage: "pool", cause: DatabaseCause(err)}
	}
	if err := pingOrClose(ctx, pool); err != nil {
		return nil, err
	}
	return &Store{
		pool:    pool,
		dict:    skills.LoadExtraction(),
		skillID: map[string]int32{},
		hook:    func(context.Context, []Snapshot) error { return nil },
	}, nil
}

func pingOrClose(ctx context.Context, pool interface {
	Ping(context.Context) error
	Close()
}) error {
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return PingFailure(err)
	}
	return nil
}

// Close releases the pool.
func (s *Store) Close() { s.pool.Close() }

// SetPreDeleteHook replaces the no-op hook. Tests and the future tracker use this.
func (s *Store) SetPreDeleteHook(h PreDeleteHook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h == nil {
		h = func(context.Context, []Snapshot) error { return nil }
	}
	s.hook = h
}

func (s *Store) callHook(ctx context.Context, snaps []Snapshot) error {
	s.mu.Lock()
	h := s.hook
	s.mu.Unlock()
	return h(ctx, snaps)
}

// Posting is a filtered job ready to store.
type Posting struct {
	Evidence                platform.DetailEvidence `json:"-"`
	DateFact                *platform.DateFact      `json:"date_fact,omitempty"`
	Republication           bool                    `json:"-"`
	SourceJobID             string
	ListSignature           string `json:"-"`
	RequisitionID           string
	Title                   string
	Locations               []string
	CountryCodes            []string
	IndiaRegions            []string `json:"-"` // confirmed subdivision fields for this observation
	WorkMode                string
	RemoteScope             string
	LocationUnknown         bool
	JobType                 string
	ExpMin                  *int16
	ExpMax                  *int16
	SalaryMin               *int32
	SalaryMax               *int32
	SalaryCurrency          string
	SalaryPeriod            string
	PostedAt                *time.Time
	LegacyDate              *time.Time `json:"-"` // Old field comparison only. Never a posting.
	ApplyURL                string
	ApplyNorm               string
	Plain                   string
	DisplayPlain            string `json:"-"` // Optional rendering with structural separators only.
	textPlatform            string
	HasPlain                bool
	careerPage              bool // Storage presentation only. Never change Plain for identity or extraction.
	startCut                int
	keepSuffix              bool
	Department              string
	Team                    string
	Domains                 []string
	Subdomains              []string
	TechUnsure              bool
	Fresher                 bool
	Seniority               string
	OfficeDays              *int16
	Shift                   string
	EducationLevel          string
	MinCGPA                 *float64
	BatchYears              []int16
	NoticeDays              *int16
	StipendMin              *int32
	StipendMax              *int32
	BondMonths              *int16
	ViaAgency               bool
	ApplyBy                 *time.Time
	Details                 []byte
	ExtractionVersion       int
	StoredExtractionVersion int // Version of the fields read by KnownSources.
	InternalOnly            bool
}

// ApplyInput is one successful board observation.
type ApplyInput struct {
	BoardID     int64
	CompanyID   int64
	Company     string
	Platform    string
	ETag        string
	NotModified bool
	Truncated   bool
	Postings    []Posting
	Ladder      *extract.CompanyLadder
	// ListExcluded holds signatures for detail-checked, filtered postings.
	// Nil leaves the previous observation untouched; an empty slice clears it.
	ListExcluded  []string
	DetailWaiting []string
	// ConfirmedPartialIDs are retained list rows with fresh or reused text.
	// They confirm only themselves, never board success or any absence.
	ConfirmedPartialIDs []string
	// PresentSourceIDs were in this complete response, including postings that
	// failed scope. They must not accrue absence misses. Nil leaves miss
	// behaviour unchanged for callers that only pass Postings.
	PresentSourceIDs []string
	// RawLocations contains public list location fields keyed by source ID, including rejected rows.
	RawLocations map[string]string
	// ListCities fills missing locations on presence-only enterprise rows.
	ListCities map[string][]string
	// ScopeUpdates rewrite eligibility for a source that is still present.
	// They do not insert or delete the canonical job.
	ScopeUpdates []ScopeUpdate
}

// ScopeUpdate is an in-place eligibility change for a source that remained present.
type ScopeUpdate struct {
	SourceJobID      string
	Domains          []string
	Subdomains       []string
	Unsure           bool
	RoleEvidence     []byte
	ReplaceGeography bool
	CountryCodes     []string
	RemoteScope      string
	LocationUnknown  bool
	WorkMode         string
}

// ApplyResult counts writes.
type ApplyResult struct {
	CityConflicts, CityForeign int
	New                        int
	Updated                    int
	Unchanged                  int
	Expired                    int
	SkippedFingerprint         int
	Merged                     int
}

// SourceInfo says whether we already stored a posting and still need its description.
// When Stored is set, the classification fields are the ones already in the database.
// A later crawl that does not refetch the description must keep them: classifying
// the title alone would wipe labels that came from the JD and rewrite the row.
type SourceInfo struct {
	RawLocation       string
	ListSignature     string
	ExtractionVersion int
	DescriptionEmpty  bool
	Title             string
	JobType           string
	Stored            bool
	GeoRejected       bool
	Domains           []string
	Subdomains        []string
	Unsure            bool
	Fresher           bool
	ExpMin            *int16
	ExpMax            *int16
	SalaryMin         *int32
	SalaryMax         *int32
	SalaryCurrency    string
	SalaryPeriod      string
	Department        string
	Team              string
	Locations         []string
	CountryCodes      []string
	WorkMode          string
	RemoteScope       string
	LocationUnknown   bool
	RequisitionID     string
	ApplyURL          string
	ApplyNorm         string
	Seniority         string
	OfficeDays        *int16
	Shift             string
	EducationLevel    string
	MinCGPA           *float64
	BatchYears        []int16
	NoticeDays        *int16
	StipendMin        *int32
	StipendMax        *int32
	BondMonths        *int16
	ViaAgency         bool
	ApplyBy           *time.Time
	Details           []byte
	// PostedMissing is true when the canonical job has no publication date.
	PostedMissing bool
	Missed        int
}

var emptyDescHash = sha256.Sum256(nil)

// ListExclusions uses the column introduced for Workday in migration 017.
func (s *Store) ListExclusions(ctx context.Context, boardID int64) ([]string, error) {
	var signatures []string
	err := s.pool.QueryRow(ctx, `SELECT ARRAY(SELECT k FROM unnest(workday_excluded) k
		WHERE k NOT LIKE 'workday-intake:%' AND k NOT LIKE 'eightfold-intake:%') FROM jobs.boards WHERE id = $1`, boardID).Scan(&signatures)
	return signatures, err
}

// KnownSources returns source ids already stored for a board.
func (s *Store) KnownSources(ctx context.Context, boardID int64) (map[string]SourceInfo, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.source_job_id, CASE WHEN legacy.shared OR s.scope_evidence->>'reason' IN ('closed','internal_only') OR (
                -- A fresh list can still reuse a pre-cutover detail. On a rules
                -- change, let the reader prove the sibling's stamp itself.
                b.rules_version<>$3 AND b.platform IN ('jsonld','phenom','careerpage')
                AND s.list_signature<>'' AND s.source_posted_at IS NOT NULL
                -- 047 has no date_fact column. A late day also has no fact,
                -- so remember a successful detail read on partial boards.
                AND to_jsonb(s)->>'date_fact' IS NULL
                AND split_part(s.list_signature,'@date-v',2)<>$3
                AND EXISTS (SELECT FROM jobs.job_sources wd JOIN jobs.boards wb ON wb.id=wd.board_id
                            WHERE wd.job_id=s.job_id AND wb.platform='workday')
            ) THEN '' ELSE split_part(s.list_signature,'@date-v',1) END,
               legacy.shared OR j.description_hash = $2, COALESCE(s.source_title,j.title), j.job_type,
		       j.domains, j.subdomains, j.tech_unsure, j.fresher_friendly,
		       j.experience_min, j.experience_max,
		       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
		       j.department, j.team,
		       COALESCE(s.source_locations,CASE WHEN j.details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE j.locations END), j.country_codes, j.work_mode, j.remote_scope, j.location_unknown,
		       s.requisition_id, s.apply_url, s.apply_url_norm,
		       j.seniority, j.office_days, j.shift, j.education_level, j.min_cgpa,
		       j.batch_years, j.notice_period_max_days, j.stipend_min, j.stipend_max,
		       j.bond_months, j.via_agency, j.apply_by, j.details, j.extraction_version,
		       j.posted_at IS NULL, s.scope_geo, s.missed_runs, COALESCE(s.raw_location, '')
		FROM jobs.job_sources s
		JOIN jobs.jobs j ON j.id = s.job_id
        JOIN jobs.boards b ON b.id=s.board_id
        CROSS JOIN LATERAL (SELECT s.source_title IS NULL AND EXISTS (
            SELECT FROM jobs.job_sources sibling WHERE sibling.job_id=s.job_id AND sibling.id<>s.id
        ) AS shared) legacy
		WHERE s.board_id = $1`, boardID, emptyDescHash[:], filter.RulesVersion)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]SourceInfo{}
	for rows.Next() {
		var info SourceInfo
		var id string
		if err := rows.Scan(
			&id, &info.ListSignature, &info.DescriptionEmpty, &info.Title, &info.JobType,
			&info.Domains, &info.Subdomains, &info.Unsure, &info.Fresher,
			&info.ExpMin, &info.ExpMax,
			&info.SalaryMin, &info.SalaryMax, &info.SalaryCurrency, &info.SalaryPeriod,
			&info.Department, &info.Team,
			&info.Locations, &info.CountryCodes, &info.WorkMode, &info.RemoteScope, &info.LocationUnknown,
			&info.RequisitionID, &info.ApplyURL, &info.ApplyNorm,
			&info.Seniority, &info.OfficeDays, &info.Shift, &info.EducationLevel, &info.MinCGPA,
			&info.BatchYears, &info.NoticeDays, &info.StipendMin, &info.StipendMax,
			&info.BondMonths, &info.ViaAgency, &info.ApplyBy, &info.Details, &info.ExtractionVersion,
			&info.PostedMissing, &info.GeoRejected, &info.Missed, &info.RawLocation,
		); err != nil {
			return nil, err
		}
		info.Stored = true
		info.Details = extract.CanonicalDetails(info.Details)
		out[id] = info
	}
	return out, rows.Err()
}

// EnsureBoard upserts a company and board and returns their ids. Unchanged rows are not rewritten.
func (s *Store) EnsureBoard(ctx context.Context, company, domain, platform, token, tenant, site, wd string, india bool) (int64, int64, error) {
	var companyID int64
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var oldName *string
		err := tx.QueryRow(ctx, `
			INSERT INTO jobs.companies (name, domain, india_based)
			VALUES ($1, $2, $3)
			ON CONFLICT (domain) DO UPDATE SET
				name = EXCLUDED.name,
				india_based = jobs.companies.india_based OR EXCLUDED.india_based,
				catalog_changed_at = clock_timestamp()
			WHERE jobs.companies.name IS DISTINCT FROM EXCLUDED.name
			   OR jobs.companies.india_based IS DISTINCT FROM (jobs.companies.india_based OR EXCLUDED.india_based)
			RETURNING NEW.id, OLD.name`, company, domain, india).Scan(&companyID, &oldName)
		if errors.Is(err, pgx.ErrNoRows) {
			return tx.QueryRow(ctx, `SELECT id FROM jobs.companies WHERE domain = $1`, domain).Scan(&companyID)
		}
		if err != nil || oldName == nil || *oldName == company {
			return err
		}
		// The upsert holds the company row lock. A fresh snapshot here sees
		// fingerprints moved by any preceding rename that held that lock.
		_, err = tx.Exec(ctx, `UPDATE jobs.expired_jobs SET company_name = $2 WHERE company_name = $1`, *oldName, company)
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	var boardID int64
	err = s.pool.QueryRow(ctx, `
		INSERT INTO jobs.boards (company_id, platform, token, tenant, site, wd)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (platform, token, tenant, site) DO NOTHING
		RETURNING id`, companyID, platform, token, tenant, site, wd).Scan(&boardID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `
			SELECT id FROM jobs.boards
			WHERE platform = $1 AND token = $2 AND tenant = $3 AND site = $4`,
			platform, token, tenant, site).Scan(&boardID)
	}
	if err != nil {
		return 0, 0, err
	}
	return companyID, boardID, nil
}

// MarkBoardFailure records a failed crawl. It does not touch job rows, so misses do not advance.
func (s *Store) MarkBoardFailure(ctx context.Context, boardID int64, status, msg string) error {
	if len(msg) > 400 {
		msg = msg[:400]
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE jobs.boards SET
			last_status = $2,
			last_error = $3,
			last_run_at = now(),
			consecutive_failures = consecutive_failures + 1,
			failing = (consecutive_failures + 1) >= 3
		WHERE id = $1`, boardID, status, msg)
	return err
}

// NoteBoardEffort stores how long the last crawl of this board took and how
// many HTTP attempts it made.
func (s *Store) NoteBoardEffort(ctx context.Context, boardID int64, duration time.Duration, requests int) error {
	if requests < 0 {
		requests = 0
	}
	ms := int(duration.Milliseconds())
	if ms < 0 {
		ms = 0
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_duration_ms = $2, last_request_count = $3
		WHERE id = $1`, boardID, ms, requests)
	return err
}

// Housekeep drops fingerprints older than 90 days and crawl logs older than 14 days,
// preserving the last qualifying catalog refresh.
func (s *Store) Housekeep(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.expired_jobs WHERE expired_at < now() - interval '90 days'`); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM jobs.crawl_runs
		WHERE started_at < now() - interval '14 days'
		  AND id IS DISTINCT FROM (
			SELECT id FROM jobs.crawl_runs
			WHERE catalog_refreshed_at IS NOT NULL
			ORDER BY catalog_refreshed_at DESC, id DESC
			LIMIT 1
		  )`); err != nil {
		return err
	}
	// Expired leases are not a history. A live row belongs to a crawl still
	// heartbeating and is left for that run to finish.
	_, err := s.pool.Exec(ctx, `DELETE FROM jobs.catalog_leases WHERE expires_at <= clock_timestamp()`)
	return err
}

// RunRecord is one crawl summary row.
type RunRecord struct {
	Started                time.Time
	Platform, Board        string
	BoardsOK               int
	BoardsNotModified      int
	BoardsFailed           int
	Seen, Kept             int
	New, Updated, Expired  int
	Bytes                  int64
	DropLocation, DropTech int
	Duration               time.Duration
	Notes, Err             string
	// CatalogRefresh is set by the crawl writer. SaveRun does not infer it.
	CatalogRefresh bool
	// Partial is a graceful stop: in-flight boards finished, later boards did not start.
	Partial bool
	// Boards holds per-board failures and published changes for this run.
	Boards []RunBoard
}

// RunBoard is one board's outcome inside a crawl run.
type RunBoard struct {
	Company, Platform, Board, Outcome, Reason string
	New, Updated, Closed                      int
}

// SaveRun inserts the summary and, when the writer supplied them, the per-board
// failures and published changes. catalog_refreshed_at equals finished_at only
// when the writer set CatalogRefresh; otherwise it stays null.
func (s *Store) SaveRun(ctx context.Context, r RunRecord) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id int64
	err = tx.QueryRow(ctx, `
		WITH stamp AS (SELECT now() AS finished)
		INSERT INTO jobs.crawl_runs (
			started_at, finished_at, platform, board, boards_ok, boards_not_modified, boards_failed,
			postings_seen, postings_kept, jobs_new, jobs_updated, jobs_expired, bytes_downloaded,
			drop_location, drop_tech, duration_ms, notes, error, catalog_refreshed_at, partial)
		SELECT $1, finished, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			CASE WHEN $18 THEN finished ELSE NULL END, $19
		FROM stamp
		RETURNING id`,
		r.Started, r.Platform, r.Board, r.BoardsOK, r.BoardsNotModified, r.BoardsFailed,
		r.Seen, r.Kept, r.New, r.Updated, r.Expired, r.Bytes, r.DropLocation, r.DropTech,
		int(r.Duration.Milliseconds()), r.Notes, r.Err, r.CatalogRefresh, r.Partial).Scan(&id)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(r.Boards))
	for _, b := range r.Boards {
		if b.Outcome != "ok" && b.Outcome != "not_modified" && b.Outcome != "failed" {
			continue
		}
		rows = append(rows, []any{id, b.Company, b.Platform, b.Board, b.Outcome, b.Reason, b.New, b.Updated, b.Closed})
	}
	if len(rows) > 0 {
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"jobs", "crawl_run_boards"},
			[]string{"run_id", "company", "platform", "board", "outcome", "reason", "jobs_new", "jobs_updated", "jobs_closed"},
			pgx.CopyFromRows(rows)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func gzipText(s string) ([]byte, []byte) {
	if len(s) > 80000 {
		s = s[:80000]
	}
	sum := sha256.Sum256([]byte(s))
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_, _ = zw.Write([]byte(s))
	_ = zw.Close()
	return buf.Bytes(), sum[:]
}

func gunzipText(b []byte) string {
	text, _ := readDescription(b)
	return text
}

func readDescription(b []byte) (string, error) {
	if len(b) == 0 {
		return "", nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, 200001))
	if err != nil {
		return "", err
	}
	if len(out) > 200000 {
		return "", errors.New("stored description exceeds the decompression limit")
	}
	return string(out), nil
}

func hashPosting(p Posting, descHash []byte, skillIDs []int32) []byte {
	h := sha256.New()
	write := func(s string) {
		_, _ = io.WriteString(h, s)
		_, _ = h.Write([]byte{0})
	}
	locs := append([]string(nil), p.Locations...)
	codes := append([]string(nil), p.CountryCodes...)
	sort.Strings(locs)
	sort.Strings(codes)
	ids := append([]int32(nil), skillIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	write(p.Title)
	write(strings.Join(locs, "|"))
	write(strings.Join(codes, "|"))
	write(p.WorkMode)
	write(p.RemoteScope)
	write(boolStr(p.LocationUnknown))
	write(p.JobType)
	write(i16(p.ExpMin))
	write(i16(p.ExpMax))
	write(i32(p.SalaryMin))
	write(i32(p.SalaryMax))
	write(p.SalaryCurrency)
	write(p.SalaryPeriod)
	doms := append([]string(nil), p.Domains...)
	subs := append([]string(nil), p.Subdomains...)
	sort.Strings(doms)
	sort.Strings(subs)
	write(strings.Join(doms, "|"))
	write(strings.Join(subs, "|"))
	write(p.Department)
	write(p.Team)
	write(boolStr(p.TechUnsure))
	write(boolStr(p.Fresher))
	write(p.ApplyNorm)
	write(p.RequisitionID)
	write(p.Seniority)
	write(i16(p.OfficeDays))
	write(p.Shift)
	write(p.EducationLevel)
	write(f64(p.MinCGPA))
	write(join16(p.BatchYears))
	write(i16(p.NoticeDays))
	write(i32(p.StipendMin))
	write(i32(p.StipendMax))
	write(i16(p.BondMonths))
	write(boolStr(p.ViaAgency))
	write(day(p.ApplyBy))
	if p.ExtractionVersion > 0 {
		write(strconv.Itoa(p.ExtractionVersion))
	}
	_, _ = h.Write(extract.CityDetails(p.Details, ""))
	_, _ = h.Write(descHash)
	for _, id := range ids {
		write(strconv.FormatInt(int64(id), 10))
	}
	return h.Sum(nil)
}

func textSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func i16Slice(s []int16) []int16 {
	if s == nil {
		return []int16{}
	}
	return s
}

func boolStr(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func i16(p *int16) string {
	if p == nil {
		return ""
	}
	return strconv.Itoa(int(*p))
}

func i32(p *int32) string {
	if p == nil {
		return ""
	}
	return strconv.FormatInt(int64(*p), 10)
}

func f64(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}

func join16(v []int16) string {
	cp := append([]int16(nil), v...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	parts := make([]string, len(cp))
	for i, n := range cp {
		parts[i] = strconv.Itoa(int(n))
	}
	return strings.Join(parts, ",")
}

func day(p *time.Time) string {
	if p == nil {
		return ""
	}
	return p.UTC().Format("2006-01-02")
}

func isDenied(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "42501"
}

// DetailWaiting returns source IDs in first-deferred order for one site.
func (s *Store) DetailWaiting(ctx context.Context, boardID int64) ([]string, error) {
	var ids []string
	err := s.pool.QueryRow(ctx, "SELECT detail_waiting FROM jobs.boards WHERE id=$1", boardID).Scan(&ids)
	return ids, err
}
