package store

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

const dateVersion = 1

// Anchor on the cards so that a missing companion row remains observable.
// last_seen_at is a positive confirmation, unlike a board attempt or failure.
const dateCheckSQL = `
WITH links AS (
 SELECT s.job_id,b.platform,max(s.last_seen_at) AS checked
 FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
 GROUP BY s.job_id,b.platform
)
SELECT p.id,j.company_id,p.company,coalesce(l.platform,'unknown'),
 coalesce(l.checked>$1,false),coalesce(nullif(d.date_kind,''),'missing'),
 coalesce(to_char(d.date_value,'YYYY-MM-DD'),''),coalesce(d.date_period,''),
 coalesce(d.date_precision,''),
 coalesce(d.effective_posted_at IS NOT NULL AND NOT d.approximate
   AND NOT d.creation_cluster AND NOT d.after_first_seen
   AND d.date_value=(d.effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date,false),
 coalesce(d.freshness_eligible OR d.posted_within_eligible,false)
FROM jobs.published_jobs p JOIN jobs.jobs j ON j.id=p.id
LEFT JOIN jobs.published_job_dates d ON d.id=p.id
LEFT JOIN links l ON l.job_id=p.id
ORDER BY p.id,l.platform COLLATE "C"`

func (s *Store) readDates(ctx context.Context, since time.Time) (dateSnapshot, error) {
	snapshot := dateSnapshot{Version: dateVersion, Rows: []dateRow{}}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly, IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return snapshot, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, "SET LOCAL statement_timeout = '50s'"); err != nil {
		return snapshot, err
	}
	if err = tx.QueryRow(ctx, `SELECT now()`).Scan(&snapshot.At); err != nil {
		return snapshot, err
	}
	rows, err := tx.Query(ctx, dateCheckSQL, since)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	for rows.Next() {
		var r dateRow
		var value, period, precision string
		var effective, eligible bool
		if err = rows.Scan(&r.ID, &r.Company, &r.name, &r.System, &r.read, &r.Kind, &value, &period, &precision, &effective, &eligible); err != nil {
			return snapshot, err
		}
		known := r.Kind == "posted" || r.Kind == "online_since" || r.Kind == "first_seen"
		r.missing = !known || value == "" && !validDatePeriod(period, precision)
		r.display = value
		if effective && r.Kind == "posted" && (precision == "instant" || precision == "day" || precision == "unknown") {
			r.Day = value
		}
		r.invalid = eligible && r.Day == ""
		snapshot.Rows = append(snapshot.Rows, r)
	}
	if err = rows.Err(); err != nil {
		return snapshot, err
	}
	return snapshot, tx.Commit(ctx)
}

func validDatePeriod(period, precision string) bool {
	layout := "2006-01"
	if precision == "year" {
		layout = "2006"
	} else if precision != "month" {
		return false
	}
	_, err := time.Parse(layout, period)
	return err == nil
}

// Lock the stable parent directory, since renaming replaces the state inode.
// No lock file to remove after a crash. Keep the lock through both renames.
func lockDateState(path string) (func(), error) {
	dir, err := os.Open(filepath.Dir(path)) // #nosec G304 G703 -- operator-selected directory
	if err != nil {
		return nil, err
	}
	closeDir := func() { _ = dir.Close() }
	if err = syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil { // #nosec G115 -- Linux file descriptor
		closeDir()
		return nil, err
	}
	return closeDir, nil
}

func loadDates(path string) (dateSnapshot, error) {
	var old dateSnapshot
	file, err := os.Open(path) // #nosec G304 G703 -- explicit local CLI input
	if errors.Is(err, os.ErrNotExist) {
		return old, nil
	}
	if err != nil {
		return old, err
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return old, err
	}
	defer reader.Close()
	limited := &io.LimitedReader{R: reader, N: 64 << 20}
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	if err = dec.Decode(&old); err != nil {
		return old, err
	}
	// Force gzip CRC and trailer verification, including truncation after valid JSON.
	if dec.Decode(new(any)) != io.EOF || limited.N == 0 || old.Version != dateVersion || old.At.IsZero() || old.Rows == nil {
		return old, errors.New("invalid or unsupported date state")
	}
	for i, r := range old.Rows {
		if r.ID <= 0 || r.Company <= 0 || r.System == "" || r.Kind == "" {
			return old, errors.New("invalid date state row")
		}
		if i > 0 {
			prev := old.Rows[i-1]
			if prev.ID > r.ID || prev.ID == r.ID && (prev.System >= r.System || prev.Company != r.Company || prev.Day != r.Day || prev.Kept != r.Kept || prev.Kind != r.Kind) {
				return old, errors.New("inconsistent date state rows")
			}
		}
		if r.Kept != "" {
			if _, err = time.Parse(time.DateOnly, r.Kept); err != nil {
				return old, errors.New("invalid kept posting day")
			}
		}
		if r.Day != "" {
			if _, err = time.Parse(time.DateOnly, r.Day); err != nil || r.Kind != "posted" {
				return old, errors.New("invalid posting day")
			}
		}
	}
	return old, nil
}

func writeDateFile(path string, value any, compressed bool) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".date-check-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	defer file.Close()
	if compressed {
		writer := gzip.NewWriter(file)
		err = json.NewEncoder(writer).Encode(value)
		if closeErr := writer.Close(); err == nil {
			err = closeErr
		}
	} else {
		err = json.NewEncoder(file).Encode(value)
	}
	if err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path) // #nosec G703 -- operator-selected output
}

func datePath(path string) (string, error) {
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(parent, filepath.Base(path)))
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return abs, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("expected regular file")
	}
	return abs, nil
}

// DateCheck advances the baseline only after a complete read and requested report.
func (s *Store) DateCheck(ctx context.Context, state, report string) (string, bool, error) {
	state, err := datePath(state)
	if err != nil {
		return "", false, err
	}
	unlock, err := lockDateState(state)
	if err != nil {
		return "", false, fmt.Errorf("lock state: %w", err)
	}
	defer unlock()
	if report != "" {
		report, err = datePath(report)
		if err != nil || state == report {
			return "", false, errors.New("invalid report destination")
		}
	}
	old, err := loadDates(state)
	if err != nil {
		return "", false, fmt.Errorf("read state: %w", err)
	}
	now, err := s.readDates(ctx, old.At)
	if err != nil {
		return "", false, errors.New("database read failed (requires migration 048)")
	}
	result := compareDates(old, now)
	if report != "" {
		if err = writeDateFile(report, result, false); err != nil {
			return "", false, fmt.Errorf("write report: %w", err)
		}
	}
	if err = ctx.Err(); err != nil {
		return "", false, err
	}
	if err = writeDateFile(state, now, true); err != nil {
		return "", false, fmt.Errorf("write state: %w", err)
	}
	return result.summary(), result.dirty(), nil
}
