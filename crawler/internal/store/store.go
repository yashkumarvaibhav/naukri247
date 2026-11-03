// Package store is the jobs schema: migrations, dedup, expiry, and stats.
package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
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
	pool            *pgxpool.Pool
	dict            *skills.Dictionary
	skillID         map[string]int32
	hook            PreDeleteHook
	mu              sync.Mutex
	applyMu         sync.Mutex // one apply at a time inside this process
	classifyBarrier func(phase string)
}

// writerLockClass and writerLockObj identify the one transaction advisory lock
// shared by every job, source, and classify-queue writer. The two-argument
// form is a different key space from the session lock tests use (247001).
// Readers do not take this lock. It is released when the transaction ends.
const (
	writerLockClass = 247
	writerLockObj   = 2
)

// Open connects with a small pool. The DSN is never logged.
func Open(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database url")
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
		return nil, fmt.Errorf("connect to database")
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed")
	}
	return &Store{
		pool:    pool,
		dict:    skills.Load(),
		skillID: map[string]int32{},
		hook:    func(context.Context, []Snapshot) error { return nil },
	}, nil
}

// beginWriter starts a transaction and takes the shared writer lock before any
// read or materialization. The before-lock barrier lets a test commit the other
// writer first. The after-lock barrier is only for the holder: the waiter blocks
// on this lock and must not need a second barrier to proceed.
func (s *Store) beginWriter(ctx context.Context) (pgx.Tx, error) {
	s.barrier("writer-before-lock")
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1::int, $2::int)`, writerLockClass, writerLockObj); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	s.barrier("writer-locked")
	return tx, nil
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
	SourceJobID     string
	RequisitionID   string
	Title           string
	Locations       []string
	CountryCodes    []string
	WorkMode        string
	RemoteScope     string
	LocationUnknown bool
	JobType         string
	ExpMin          *int16
	ExpMax          *int16
	SalaryMin       *int32
	SalaryMax       *int32
	SalaryCurrency  string
	SalaryPeriod    string
	PostedAt        *time.Time
	ApplyURL        string
	ApplyNorm       string
	Plain           string
	HasPlain        bool
	Department      string
	Team            string
	Domains         []string
	Subdomains      []string
	TechUnsure      bool
	Fresher         bool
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
	// Observed lists source ids present in this full response, including ones
	// classification did not store. Absence is "not listed", not "not kept".
	Observed []string
}

// ApplyResult counts writes.
type ApplyResult struct {
	New                int
	Updated            int
	Unchanged          int
	Expired            int
	SkippedFingerprint int
}

// SourceInfo says whether we already stored a posting and still need its description.
// When Stored is set, the classification fields are the ones already in the database.
// A later crawl that does not refetch the description must keep them: classifying
// the title alone would wipe labels that came from the JD and rewrite the row.
type SourceInfo struct {
	DescriptionEmpty bool
	JobType          string
	Stored           bool
	Domains          []string
	Subdomains       []string
	Unsure           bool
	Fresher          bool
	ExpMin           *int16
	ExpMax           *int16
	SalaryMin        *int32
	SalaryMax        *int32
	SalaryCurrency   string
	SalaryPeriod     string
	Department       string
	Team             string
	Locations        []string
	CountryCodes     []string
	WorkMode         string
	RemoteScope      string
	LocationUnknown  bool
	RequisitionID    string
	ApplyURL         string
	ApplyNorm        string
}

var emptyDescHash = sha256.Sum256(nil)

// KnownSources returns source ids already stored for a board.
func (s *Store) KnownSources(ctx context.Context, boardID int64) (map[string]SourceInfo, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.source_job_id, j.description_hash = $2, j.job_type,
		       j.domains, j.subdomains, j.tech_unsure, j.fresher_friendly,
		       j.experience_min, j.experience_max,
		       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
		       j.department, j.team,
		       j.locations, j.country_codes, j.work_mode, j.remote_scope, j.location_unknown,
		       s.requisition_id, s.apply_url, s.apply_url_norm
		FROM jobs.job_sources s
		JOIN jobs.jobs j ON j.id = s.job_id
		WHERE s.board_id = $1`, boardID, emptyDescHash[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]SourceInfo{}
	for rows.Next() {
		var info SourceInfo
		var id string
		if err := rows.Scan(
			&id, &info.DescriptionEmpty, &info.JobType,
			&info.Domains, &info.Subdomains, &info.Unsure, &info.Fresher,
			&info.ExpMin, &info.ExpMax,
			&info.SalaryMin, &info.SalaryMax, &info.SalaryCurrency, &info.SalaryPeriod,
			&info.Department, &info.Team,
			&info.Locations, &info.CountryCodes, &info.WorkMode, &info.RemoteScope, &info.LocationUnknown,
			&info.RequisitionID, &info.ApplyURL, &info.ApplyNorm,
		); err != nil {
			return nil, err
		}
		info.Stored = true
		out[id] = info
	}
	return out, rows.Err()
}

// EnsureBoard upserts a company and board and returns their ids. Unchanged rows are not rewritten.
func (s *Store) EnsureBoard(ctx context.Context, company, domain, platform, token, tenant, site, wd string, india bool) (int64, int64, error) {
	var companyID int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs.companies (name, domain, india_based)
		VALUES ($1, $2, $3)
		ON CONFLICT (domain) DO UPDATE SET
			name = EXCLUDED.name,
			india_based = jobs.companies.india_based OR EXCLUDED.india_based
		WHERE jobs.companies.name IS DISTINCT FROM EXCLUDED.name
		   OR jobs.companies.india_based IS DISTINCT FROM (jobs.companies.india_based OR EXCLUDED.india_based)
		RETURNING id`, company, domain, india).Scan(&companyID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `SELECT id FROM jobs.companies WHERE domain = $1`, domain).Scan(&companyID)
	}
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

// Housekeep drops fingerprints older than 90 days and crawl logs older than 14 days.
func (s *Store) Housekeep(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.expired_jobs WHERE expired_at < now() - interval '90 days'`); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM jobs.crawl_runs WHERE started_at < now() - interval '14 days'`)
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
}

// SaveRun inserts the summary.
func (s *Store) SaveRun(ctx context.Context, r RunRecord) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.crawl_runs (
			started_at, finished_at, platform, board, boards_ok, boards_not_modified, boards_failed,
			postings_seen, postings_kept, jobs_new, jobs_updated, jobs_expired, bytes_downloaded,
			drop_location, drop_tech, duration_ms, notes, error)
		VALUES ($1, now(), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		r.Started, r.Platform, r.Board, r.BoardsOK, r.BoardsNotModified, r.BoardsFailed,
		r.Seen, r.Kept, r.New, r.Updated, r.Expired, r.Bytes, r.DropLocation, r.DropTech,
		int(r.Duration.Milliseconds()), r.Notes, r.Err)
	return err
}

func gzipText(s string) ([]byte, []byte) {
	s = filter.ClipPlain(s)
	sum := filter.DescriptionHash(s)
	buf := bytes.Buffer{}
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_, _ = zw.Write([]byte(s))
	_ = zw.Close()
	return buf.Bytes(), sum[:]
}

func gunzipText(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, 200000))
	if err != nil {
		return ""
	}
	return string(out)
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

func isDenied(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "42501"
}
