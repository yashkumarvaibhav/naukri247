package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

const (
	leaseA = "11111111-1111-4111-8111-111111111111"
	leaseB = "22222222-2222-4222-8222-222222222222"
)

func TestCatalogLeaseIsRunScopedAndExpires(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if err := s.StartCatalogLease(ctx, leaseA, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := s.StartCatalogLease(ctx, leaseB, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.catalog_leases (run_id, expires_at)
		VALUES ('33333333-3333-4333-8333-333333333333', clock_timestamp() - interval '1 minute')`); err != nil {
		t.Fatal(err)
	}
	var before time.Time
	if err := s.pool.QueryRow(ctx, `SELECT expires_at FROM jobs.catalog_leases WHERE run_id = $1`, leaseA).Scan(&before); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := s.BeatCatalogLease(ctx, leaseA, time.Minute); err != nil {
		t.Fatal(err)
	}
	var after time.Time
	var rows int
	if err := s.pool.QueryRow(ctx, `
		SELECT expires_at, (SELECT count(*) FROM jobs.catalog_leases)
		FROM jobs.catalog_leases WHERE run_id = $1`, leaseA).Scan(&after, &rows); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) || rows != 2 {
		t.Fatalf("expires %s -> %s, rows=%d want 2 live rows", before, after, rows)
	}
	if err := s.FinishCatalogLease(ctx, leaseA); err != nil {
		t.Fatal(err)
	}
	var live string
	if err := s.pool.QueryRow(ctx, `SELECT run_id::text FROM jobs.catalog_leases`).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != leaseB {
		t.Fatalf("finishing A left %s", live)
	}
	if err := s.BeatCatalogLease(ctx, leaseA, time.Minute); err != nil {
		t.Fatal(err)
	}
	var revived int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.catalog_leases WHERE run_id = $1`, leaseA).Scan(&revived); err != nil {
		t.Fatal(err)
	}
	if revived != 0 {
		t.Fatal("a finished run was heartbeated back to life")
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.catalog_leases SET expires_at = clock_timestamp() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	var until *time.Time
	if err := s.pool.QueryRow(ctx, `SELECT live_until FROM jobs.catalog_activity`).Scan(&until); err != nil {
		t.Fatal(err)
	}
	if until != nil {
		t.Fatalf("expired lease still live at %s", until)
	}
	if err := s.Housekeep(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.catalog_leases`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("housekeep left %d leases", rows)
	}
}

func TestCatalogActivityUsesCommittedChangesOnly(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.job_closures`); err != nil {
		t.Fatal(err)
	}
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", NotModified: true,
	}); err != nil {
		t.Fatal(err)
	}
	confirmed := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.boards SET last_ok_at = $2 WHERE id = $1`, boardID, confirmed); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.companies SET catalog_changed_at = $2 WHERE id = $1`, companyID, confirmed.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	activity, live := catalogTimes(t, s)
	if activity == nil || !activity.Equal(confirmed) || live != nil {
		t.Fatalf("304 activity=%v live=%v", activity, live)
	}

	var unchanged time.Time
	if err := s.pool.QueryRow(ctx, `SELECT catalog_changed_at FROM jobs.companies WHERE id = $1`, companyID).Scan(&unchanged); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true); err != nil {
		t.Fatal(err)
	}
	var afterNoop time.Time
	if err := s.pool.QueryRow(ctx, `SELECT catalog_changed_at FROM jobs.companies WHERE id = $1`, companyID).Scan(&afterNoop); err != nil {
		t.Fatal(err)
	}
	if !afterNoop.Equal(unchanged) {
		t.Fatalf("no-op employer write moved catalog_changed_at from %s to %s", unchanged, afterNoop)
	}

	if err := s.MarkBoardFailure(ctx, boardID, "forbidden", "denied"); err != nil {
		t.Fatal(err)
	}
	var okAt time.Time
	if err := s.pool.QueryRow(ctx, `SELECT last_ok_at FROM jobs.boards WHERE id = $1`, boardID).Scan(&okAt); err != nil {
		t.Fatal(err)
	}
	if !okAt.Equal(confirmed) {
		t.Fatalf("failure moved last_ok_at to %s", okAt)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Truncated: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT last_ok_at FROM jobs.boards WHERE id = $1`, boardID).Scan(&okAt); err != nil {
		t.Fatal(err)
	}
	if !okAt.Equal(confirmed) {
		t.Fatalf("truncated scan moved last_ok_at to %s", okAt)
	}

	var hiddenID int64
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs.jobs (
			company_id, title, work_mode, job_type, description_hash, content_hash, domains, updated_at)
		VALUES ($1, 'Hidden role', 'onsite', 'full-time', '\x01', '\x02', '{}', $2)
		RETURNING id`, companyID, confirmed.Add(-2*time.Hour)).Scan(&hiddenID); err != nil {
		t.Fatal(err)
	}
	before := publishedCount(t, s)
	hiddenEdited := confirmed.Add(2 * time.Hour)
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET title = 'Hidden role revised', updated_at = $2 WHERE id = $1`, hiddenID, hiddenEdited); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(confirmed) || publishedCount(t, s) != before {
		t.Fatalf("hidden edit activity=%v published %d -> %d", activity, before, publishedCount(t, s))
	}

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.boards SET last_ok_at = $2 WHERE id = $1`, boardID, past); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(past) {
		t.Fatalf("hidden job edit still counted as activity %v", activity)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = $1`, hiddenID); err != nil {
		t.Fatal(err)
	}
	var hiddenCatalog *time.Time
	if err := s.pool.QueryRow(ctx, `SELECT catalog_at FROM jobs.job_closures WHERE id = $1`, hiddenID).Scan(&hiddenCatalog); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if hiddenCatalog != nil || activity == nil || !activity.Equal(past) || publishedCount(t, s) != before {
		t.Fatalf("hidden delete activity=%v catalog_at=%v published %d -> %d", activity, hiddenCatalog, before, publishedCount(t, s))
	}

	var visibleID int64
	visibleAt := past.Add(time.Hour)
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs.jobs (
			company_id, title, work_mode, job_type, country_codes, domains, description_hash, content_hash, updated_at)
		VALUES ($1, 'Visible role', 'onsite', 'full-time', '{IN}', '{software_it}', '\x11', '\x12', $2)
		RETURNING id`, companyID, visibleAt).Scan(&visibleID); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(visibleAt) || publishedCount(t, s) != before+1 {
		t.Fatalf("visible add activity=%v published=%d", activity, publishedCount(t, s))
	}
	edited := confirmed
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET title = 'Visible role revised', updated_at = $2 WHERE id = $1`, visibleID, edited); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(edited) || publishedCount(t, s) != before+1 {
		t.Fatalf("visible edit activity=%v published=%d", activity, publishedCount(t, s))
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET title = title WHERE id = $1`, visibleID); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(edited) {
		t.Fatalf("no-op job write moved activity to %v", activity)
	}

	if _, err := s.pool.Exec(ctx, `UPDATE jobs.boards SET last_ok_at = $2 WHERE id = $1`, boardID, past); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = $1`, visibleID); err != nil {
		t.Fatal(err)
	}
	var closed time.Time
	if err := s.pool.QueryRow(ctx, `SELECT catalog_at FROM jobs.job_closures WHERE id = $1`, visibleID).Scan(&closed); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(closed) || !closed.After(past) || publishedCount(t, s) != before {
		t.Fatalf("published closure activity=%v closed=%s published=%d", activity, closed, publishedCount(t, s))
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.job_closures SET catalog_at = $2 WHERE id = $1`, visibleID, past); err != nil {
		t.Fatal(err)
	}

	roster := []seed.Board{{Company: "Acme", Domain: "acme.example", Platform: "greenhouse", Token: "acme"}}
	if err := s.PublishCoverageRoster(ctx, roster); err != nil {
		t.Fatal(err)
	}
	var employer time.Time
	if err := s.pool.QueryRow(ctx, `SELECT changed_at FROM jobs.coverage_roster`).Scan(&employer); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(employer) || !employer.After(past) {
		t.Fatalf("roster activity=%v changed=%s", activity, employer)
	}
	if err := s.PublishCoverageRoster(ctx, roster); err != nil {
		t.Fatal(err)
	}
	var again time.Time
	if err := s.pool.QueryRow(ctx, `SELECT changed_at FROM jobs.coverage_roster`).Scan(&again); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if !again.Equal(employer) || activity == nil || !activity.Equal(employer) {
		t.Fatalf("no-op roster sync moved activity to %v (changed %s -> %s)", activity, employer, again)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE jobs.boards SET last_ok_at = $2 WHERE id = $1`, boardID, confirmed.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	activity, _ = catalogTimes(t, s)
	if activity == nil || !activity.Equal(employer) {
		t.Fatalf("rolled-back scan moved activity to %v", activity)
	}

	beforeSave := time.Now().Add(-time.Second)
	if err := s.SaveRun(ctx, RunRecord{Started: beforeSave, BoardsOK: 2, CatalogRefresh: true}); err != nil {
		t.Fatal(err)
	}
	var refreshed time.Time
	var leases int
	if err := s.pool.QueryRow(ctx, `
		SELECT refreshed_at, (SELECT count(*) FROM jobs.catalog_leases) FROM jobs.catalog_status`).Scan(&refreshed, &leases); err != nil {
		t.Fatal(err)
	}
	if refreshed.Before(beforeSave) || leases != 0 {
		t.Fatalf("qualifying sweep %s leases %d", refreshed, leases)
	}
}

func TestCatalogActivityGrantIsAggregateOnly(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN
		IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.schema_migrations WHERE version = '028'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `GRANT USAGE ON SCHEMA jobs TO naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var columns int
	var names string
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*), coalesce(string_agg(column_name, ',' ORDER BY column_name), '')
		FROM information_schema.columns
		WHERE table_schema = 'jobs' AND table_name = 'catalog_activity'`).Scan(&columns, &names); err != nil {
		t.Fatal(err)
	}
	if columns != 2 || names != "activity_at,live_until" {
		t.Fatalf("columns=%d names=%s", columns, names)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var activity, live *time.Time
	if err := tx.QueryRow(ctx, `SELECT activity_at, live_until FROM jobs.catalog_activity`).Scan(&activity, &live); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`SELECT run_id FROM jobs.catalog_leases`,
		`SELECT last_ok_at FROM jobs.boards`,
		`SELECT catalog_changed_at FROM jobs.companies`,
		`SELECT updated_at FROM jobs.jobs`,
		`SELECT closed_at FROM jobs.job_closures`,
		`SELECT catalog_at FROM jobs.job_closures`,
		`SELECT changed_at FROM jobs.coverage_roster`,
		`INSERT INTO jobs.catalog_activity (activity_at) VALUES (now())`,
	} {
		if _, err := tx.Exec(ctx, `SAVEPOINT probe`); err != nil {
			t.Fatal(err)
		}
		_, err := tx.Exec(ctx, sql)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || (pg.Code != "42501" && pg.Code != "55000") {
			t.Fatalf("%s: want permission denied, got %v", sql, err)
		}
		if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT probe`); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Fatal(err)
	}
}

func TestSourceExpiryKeepsAPublishedClosure(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	// Job ids restart with the fixture, and closures are not removed by that reset.
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.job_closures`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`); err != nil {
		t.Fatal(err)
	}
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	visible := sample("published-role", "https://example.com/published-role", "PUB")
	visible.ApplyNorm = visible.ApplyURL
	hidden := sample("never-published", "https://example.com/never-published", "HID")
	hidden.ApplyNorm = hidden.ApplyURL
	hidden.Title = "Never published"
	hidden.Domains = []string{}
	hidden.CountryCodes = []string{"US"}
	hidden.RemoteScope = ""
	hidden.LocationUnknown = false
	in := ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		ETag: "seen", Postings: []Posting{visible, hidden},
	}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var visibleID, hiddenID int64
	var visiblePublic, hiddenPublic bool
	if err := s.pool.QueryRow(ctx, `
		SELECT s.job_id,
		       EXISTS (SELECT 1 FROM jobs.published_jobs p WHERE p.id = s.job_id)
		FROM jobs.job_sources s WHERE s.source_job_id = 'published-role'`).Scan(&visibleID, &visiblePublic); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT s.job_id,
		       EXISTS (SELECT 1 FROM jobs.published_jobs p WHERE p.id = s.job_id)
		FROM jobs.job_sources s WHERE s.source_job_id = 'never-published'`).Scan(&hiddenID, &hiddenPublic); err != nil {
		t.Fatal(err)
	}
	if !visiblePublic || hiddenPublic {
		t.Fatalf("published=%t hidden=%t", visiblePublic, hiddenPublic)
	}

	in.Postings = nil
	in.ETag = "miss-1"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	beforeExpiry := time.Now().Add(-time.Second)
	in.ETag = "miss-2"
	res, err := s.ApplyBoard(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Expired != 2 {
		t.Fatalf("expired=%d", res.Expired)
	}
	var jobsLeft, prints int
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM jobs.jobs WHERE id IN ($1, $2)),
		       (SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id IN ('published-role', 'never-published'))`,
		visibleID, hiddenID).Scan(&jobsLeft, &prints); err != nil {
		t.Fatal(err)
	}
	if jobsLeft != 0 || prints != 2 {
		t.Fatalf("jobs left=%d fingerprints=%d", jobsLeft, prints)
	}
	var visibleCatalog, hiddenCatalog *time.Time
	var visibleClosed, hiddenClosed time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT catalog_at, closed_at FROM jobs.job_closures WHERE id = $1`, visibleID).Scan(&visibleCatalog, &visibleClosed); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT catalog_at, closed_at FROM jobs.job_closures WHERE id = $1`, hiddenID).Scan(&hiddenCatalog, &hiddenClosed); err != nil {
		t.Fatal(err)
	}
	if visibleCatalog == nil || !visibleCatalog.Equal(visibleClosed) || !visibleClosed.After(beforeExpiry) ||
		hiddenCatalog != nil || !hiddenClosed.After(beforeExpiry) {
		t.Fatalf("published catalog=%v closed=%s hidden catalog=%v closed=%s", visibleCatalog, visibleClosed, hiddenCatalog, hiddenClosed)
	}
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.boards SET last_ok_at = $2 WHERE id = $1`, boardID, past); err != nil {
		t.Fatal(err)
	}
	activity, _ := catalogTimes(t, s)
	if activity == nil || !activity.Equal(*visibleCatalog) || publishedCount(t, s) != 0 {
		t.Fatalf("activity=%v catalog=%s published=%d", activity, visibleCatalog, publishedCount(t, s))
	}

	kept := sample("kept-role", "https://example.com/kept-role", "KEEP")
	kept.ApplyNorm = kept.ApplyURL
	in.Postings = []Posting{kept}
	in.ETag = "kept"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var keptID int64
	if err := s.pool.QueryRow(ctx, `
		SELECT job_id FROM jobs.job_sources WHERE source_job_id = 'kept-role'`).Scan(&keptID); err != nil {
		t.Fatal(err)
	}
	in.Postings = nil
	in.ETag = "kept-miss-1"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error {
		return errors.New("stop")
	})
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.boards SET rules_version = 'old' WHERE id = $1", in.BoardID); err != nil {
		t.Fatal(err)
	}
	in.ETag = "kept-miss-2"
	if _, err := s.ApplyBoard(ctx, in); err == nil {
		t.Fatal("hook error committed the expiry")
	}
	if tag, version, err := s.BoardETag(ctx, in.BoardID); err != nil || tag != "kept-miss-1" || version != "old" {
		t.Fatalf("failed apply changed validator: tag=%q version=%q err=%v", tag, version, err)
	}
	var stillThere, closures int
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM jobs.jobs WHERE id = $1),
		       (SELECT count(*) FROM jobs.job_closures WHERE id = $1)`, keptID).Scan(&stillThere, &closures); err != nil {
		t.Fatal(err)
	}
	if stillThere != 1 || closures != 0 {
		t.Fatalf("rolled-back expiry left job=%d closures=%d", stillThere, closures)
	}
}

func catalogTimes(t *testing.T, s *Store) (activity, live *time.Time) {
	t.Helper()
	if err := s.pool.QueryRow(context.Background(), `SELECT activity_at, live_until FROM jobs.catalog_activity`).Scan(&activity, &live); err != nil {
		t.Fatal(err)
	}
	return activity, live
}

func publishedCount(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM jobs.published_jobs`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
