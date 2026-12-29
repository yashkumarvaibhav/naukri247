package store

import (
	"context"
	"io/fs"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

// Only the disposable store service in crawler.yml. Use the image login for
// fixture setup and role switching, never for the upgrade or writer probes.
func cutover047(t *testing.T) (owner, admin *Store) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("requires disposable Actions PostgreSQL")
	}
	ctx := t.Context()
	dsn := os.Getenv("DATABASE_URL")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || cfg.ConnConfig.Host != "localhost" || cfg.ConnConfig.Port != 5432 ||
		cfg.ConnConfig.Database != "naukri247" || cfg.ConnConfig.User != "naukri247" {
		t.Fatal("expected the crawler workflow's local service")
	}
	admin, err = Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	cutoverExec(t, admin, `
		DO $$ BEGIN
			IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF;
		END $$;
		CREATE ROLE naukri247_crawler NOLOGIN;
		GRANT CREATE ON DATABASE naukri247 TO naukri247_crawler;
		DROP SCHEMA IF EXISTS jobs CASCADE`)
	t.Cleanup(func() {
		_, err := admin.pool.Exec(context.Background(), `
			DROP SCHEMA IF EXISTS jobs CASCADE;
			REVOKE CREATE ON DATABASE naukri247 FROM naukri247_crawler;
			DROP ROLE naukri247_crawler`)
		if err != nil {
			t.Error(err)
		}
	})
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, "SET ROLE naukri247_crawler; SET search_path TO jobs")
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	owner = &Store{pool: pool, dict: admin.dict}
	t.Cleanup(owner.Close)
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, ctx, owner, slices.DeleteFunc(names, func(n string) bool { return n[:3] > "047" }))
	cutoverExec(t, admin, "REVOKE CREATE ON DATABASE naukri247 FROM naukri247_crawler")
	cutoverExec(t, owner, `
		INSERT INTO jobs.companies(name,domain) VALUES ('Cutover','cutover.test');
		INSERT INTO jobs.boards(company_id,platform,token,tenant,site) VALUES
			(1,'ashby','cutover','',''),(1,'greenhouse','cutover','',''),
			(1,'careerpage','https://cutover.test/api','https://cutover.test/jobs','json'),
			(1,'workday','','cutover','Careers');
		INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`)
	legacyInsert(t, owner)
	return owner, admin
}

func cutoverExec(t *testing.T, s *Store, sql string) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

// b040d92 apply.go: explicit columns, no date_fact. In each group of four
// only Ashby supplied a publication. Greenhouse supplied updated_at, career
// JSON an ambiguous alias and Workday a clock minus a relative age.
func legacyInsert(t *testing.T, s *Store) {
	t.Helper()
	cutoverExec(t, s, `
		INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
			content_hash,description_hash,posted_at,first_seen_at,apply_url)
		SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
			'x','x','2024-02-01 18:30Z','2024-05-01 18:30Z','https://cutover.test/jobs/'||i
		FROM (SELECT count(*) AS base FROM jobs.jobs) n, generate_series(1,4) k,
			LATERAL (SELECT base+k AS i) ids ORDER BY i;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,apply_url_norm,
			content_hash,source_posted_at,first_seen_at,last_seen_at)
		SELECT id,(id-1)%4+1,id::text,title,apply_url,apply_url,content_hash,posted_at,first_seen_at,now()
		FROM jobs.jobs j WHERE NOT EXISTS (SELECT FROM jobs.job_sources WHERE job_id=j.id) ORDER BY j.id;
		INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
		SELECT id,subdomains,job_type,work_mode,false,(posted_at AT TIME ZONE 'UTC')::date
		FROM jobs.jobs j WHERE NOT EXISTS (SELECT FROM jobs.job_search WHERE job_id=j.id)`)
}

// Exercise the safety requirement even when the old SQL succeeds. Keep each
// board independent so a false positive cannot hide another affected reader.
func checkCutoverDates(t *testing.T, s *Store, first int, stamp, day string) {
	t.Helper()
	for offset, board := range []string{"ashby", "greenhouse", "career-json", "workday"} {
		id := first + offset
		var intact, within, fresh, newJob bool
		var kind, source, precision, value, effective string
		err := s.pool.QueryRow(t.Context(), `
			SELECT j.posted_at=$2::text::timestamptz AND s.source_posted_at=j.posted_at
				AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date
				AND j.date_fact IS NULL AND s.date_fact IS NULL
				AND j.first_seen_at='2024-05-01 18:30Z' AND s.first_seen_at=j.first_seen_at
				AND d.first_seen_at=j.first_seen_at AND d.raw_posted_at=j.posted_at
				AND p.posted_at=j.posted_at AND p.listed_at=j.posted_at AND p.last_checked_at=s.last_seen_at
				AND m.posted_at=j.posted_at AND r.posted_at=j.posted_at
				AND m.first_seen_at=j.first_seen_at AND r.first_seen_at=j.first_seen_at
				AND NOT (d.creation_cluster OR d.approximate OR d.after_first_seen)
				AND d.publication_instant IS NULL AND d.date_period IS NULL,
				d.date_kind,d.date_source,d.date_precision,d.date_value::text,
				coalesce((d.effective_posted_at=$2::text::timestamptz)::text,'null'),
				d.posted_within_eligible,d.freshness_eligible,d.newness_eligible
			FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
			JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.published_jobs p ON p.id=j.id
			JOIN jobs.published_matching_jobs m ON m.id=j.id
			JOIN jobs.published_ready_matching_jobs r ON r.id=j.id
			JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id=$1`, id, stamp).
			Scan(&intact, &kind, &source, &precision, &value, &effective, &within, &fresh, &newJob)
		if err != nil || !intact {
			t.Errorf("%s id=%d raw, discovery or visibility mismatch: %v", board, id, err)
			continue
		}
		wantKind, wantSource, wantPrecision, wantDay, wantEffective := "first_seen", "first_seen_at", "instant", "2024-05-02", "null"
		genuine := offset == 0
		if genuine {
			wantKind, wantSource, wantPrecision, wantDay, wantEffective = "posted", "legacy.posted_at", "unknown", day, "true"
		}
		if kind != wantKind || source != wantSource || precision != wantPrecision || value != wantDay ||
			effective != wantEffective || within != genuine || fresh != genuine || newJob != genuine {
			t.Errorf("%s id=%d want %s %s eligible=%t, got %s %s %s %s effective=raw(%s) within=%t freshness=%t newness=%t",
				board, id, wantKind, wantDay, genuine, kind, source, precision, value, effective, within, fresh, newJob)
		}
	}
}

func TestCutoverLegacyWriter(t *testing.T) {
	s, _ := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	checkCutoverDates(t, s, 1, "2024-02-01 18:30Z", "2024-02-02")
	// Unchanged content can change a source alone. The job snapshot must survive.
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_posted_at='2024-03-01 18:29Z' WHERE job_id>1`)
	for _, id := range []int{2, 3, 4} {
		expectLegacy(t, s, id, "first_seen", "2024-05-02", false, false)
	}
	// Changed content rewrites the canonical and search dates too. Both
	// stamps precede discovery, so the clock guard cannot mask bad evidence.
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET source_posted_at='2024-03-01 18:29Z',content_hash='y',last_seen_at=now();
		UPDATE jobs.jobs SET posted_at='2024-03-01 18:29Z',content_hash='y',updated_at=now();
		UPDATE jobs.job_search SET posted_on='2024-03-01'`)
	legacyInsert(t, s)
	for _, stage := range []string{"after_write", "after_repeat"} {
		if stage == "after_repeat" {
			if err := s.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		t.Run(stage+"/update", func(t *testing.T) { checkCutoverDates(t, s, 1, "2024-03-01 18:29Z", "2024-03-01") })
		t.Run(stage+"/insert", func(t *testing.T) { checkCutoverDates(t, s, 5, "2024-02-01 18:30Z", "2024-02-02") })
	}
}

// Controls for the unsafe writes. A missing value, a real instant just
// after discovery and a later India day must all fail closed independently
// of any historical snapshot. An exact discovery tie remains inclusive.
func TestCutoverLegacyClocks(t *testing.T) {
	s, _ := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	legacyInsert(t, s)
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET posted_at=CASE id
			WHEN 5 THEN first_seen_at
			WHEN 6 THEN first_seen_at+interval '1 microsecond'
			WHEN 7 THEN first_seen_at+interval '1 day' END WHERE id>4;
		UPDATE jobs.job_sources s SET source_posted_at=j.posted_at
			FROM jobs.jobs j WHERE j.id=s.job_id AND j.id>4;
		UPDATE jobs.job_search q SET posted_on=(j.posted_at AT TIME ZONE 'UTC')::date
			FROM jobs.jobs j WHERE j.id=q.job_id AND j.id>4`)
	var ok bool
	err := s.pool.QueryRow(t.Context(), `
		SELECT array_agg(d.id ORDER BY d.id)=ARRAY[5,6,7,8]::bigint[] AND bool_and(
			d.first_seen_at='2024-05-01 18:30Z' AND p.listed_at=coalesce(d.raw_posted_at,d.first_seen_at)
			AND d.after_first_seen=(d.id=7)
			AND d.effective_posted_at IS NOT DISTINCT FROM CASE WHEN d.id=5 THEN d.first_seen_at END
			AND d.posted_within_eligible=(d.id=5) AND d.freshness_eligible=(d.id=5)
			AND d.newness_eligible=(d.id=5)
			AND (d.id<>8 OR (d.date_kind='first_seen' AND d.date_source='first_seen_at'
				AND d.raw_posted_at IS NULL AND d.date_value='2024-05-02')))
		FROM jobs.published_job_dates d JOIN jobs.published_jobs p USING(id) WHERE d.id>4`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("legacy discovery clock or fallback mismatch: %v", err)
	}
}
