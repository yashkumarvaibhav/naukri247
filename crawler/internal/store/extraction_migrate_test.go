package store

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

const crawlerMigrationVersions = "001,002,003,006,007,009,010,011,012,013,014,015,016,017,018,019,020,021,022,023,024,026,027,028,029,031,032,033,034,035,036,037,038,039,040,041,042,043,044,045,046,047,048,049,050,051,052,053,054,055,056,057,058,059,060"

func TestFreshExtractionMigration(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `DROP SCHEMA IF EXISTS jobs CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var versions []string
	rows, err := s.pool.Query(ctx, `SELECT version FROM jobs.schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		versions = append(versions, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	got := stringsJoin(versions, ",")
	if got != crawlerMigrationVersions {
		t.Fatalf("versions %s", got)
	}
	assertPlatformCheckAndPublishedView(t, ctx, s)
	assertNewPlatformsStored(t, ctx, s)
	var details bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'jobs' AND table_name = 'jobs' AND column_name = 'details'
		)`).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if !details {
		t.Fatal("missing details")
	}

	// The version write follows the DDL. Simulate an interruption between them.
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.schema_migrations WHERE version = '024'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var reapplied bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM jobs.schema_migrations WHERE version = '024')`).Scan(&reapplied); err != nil || !reapplied {
		t.Fatalf("reapply migration 024: applied=%v err=%v", reapplied, err)
	}
}

func TestClosurePruneUsesDatabaseClockAsUpperBound(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO jobs.job_closures (id, closed_at)
		VALUES (1931001, now() - interval '8 months'), (1931002, now() - interval '6 months')`); err != nil {
		t.Fatal(err)
	}
	var pruned int
	if err := tx.QueryRow(ctx, `SELECT jobs.prune_job_closures('infinity'::timestamptz)`).Scan(&pruned); err != nil || pruned < 1 {
		t.Fatalf("prune old closure: rows=%d err=%v", pruned, err)
	}
	var old, recent bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT FROM jobs.job_closures WHERE id = 1931001),
		       EXISTS (SELECT FROM jobs.job_closures WHERE id = 1931002)`).Scan(&old, &recent); err != nil || old || !recent {
		t.Fatalf("closure markers after future cutoff: old=%v recent=%v err=%v", old, recent, err)
	}
}

func TestUpgradeFrom003PreservesRows(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	installMigrationFixture(t, ctx, s, []string{"001_init.sql", "002_board_effort.sql", "003_domains.sql"})
	var companyID int64
	if err := s.pool.QueryRow(ctx, `INSERT INTO jobs.companies (name, domain) VALUES ('Acme', 'acme.example') RETURNING id`).Scan(&companyID); err != nil {
		t.Fatal(err)
	}
	desc := []byte{1, 2, 3, 4}
	hash := []byte{9, 9, 9, 9}
	var jobID int64
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs.jobs (
			company_id, title, work_mode, job_type, salary_min, salary_currency,
			description, description_hash, content_hash, domains, subdomains, fresher_friendly)
		VALUES ($1, 'Keep me', 'onsite', 'full-time', 100, 'INR', $2, $3, $3, '{software_it}', '{software_general}', false)
		RETURNING id`, companyID, desc, hash).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.job_search (job_id, subdomains, job_type, work_mode, fresher_friendly, salary_min)
		VALUES ($1, '{software_general}', 'full-time', 'onsite', false, 100)`, jobID); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var title string
	var salary int
	var gotDesc []byte
	var seniority, details string
	if err := s.pool.QueryRow(ctx, `
		SELECT title, salary_min, description, seniority, details::text
		FROM jobs.jobs WHERE id = $1`, jobID).Scan(&title, &salary, &gotDesc, &seniority, &details); err != nil {
		t.Fatal(err)
	}
	if title != "Keep me" || salary != 100 || string(gotDesc) != string(desc) || seniority != "" || details != "{}" {
		t.Fatalf("preserved title=%s salary=%d seniority=%q details=%s desc=%v", title, salary, seniority, details, gotDesc)
	}
	var searchSeniority string
	var searchSalary int
	if err := s.pool.QueryRow(ctx, `SELECT seniority, salary_min FROM jobs.job_search WHERE job_id = $1`, jobID).Scan(&searchSeniority, &searchSalary); err != nil {
		t.Fatal(err)
	}
	if searchSeniority != "" || searchSalary != 100 {
		t.Fatalf("search seniority=%q salary=%d", searchSeniority, searchSalary)
	}
	var versions []string
	rows, err := s.pool.Query(ctx, `SELECT version FROM jobs.schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		versions = append(versions, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if got := stringsJoin(versions, ","); got != crawlerMigrationVersions {
		t.Fatalf("upgrade versions %s", got)
	}
	assertPlatformCheckAndPublishedView(t, ctx, s)
	assertNewPlatformsStored(t, ctx, s)
}

func installMigrationFixture(t *testing.T, ctx context.Context, s *Store, names []string) {
	t.Helper()
	if _, err := s.pool.Exec(ctx, `DROP SCHEMA IF EXISTS jobs CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `CREATE SCHEMA jobs`); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		sqlText, err := migrations.FS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		conn, err := s.pool.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		err = execSQL(ctx, conn.Conn(), string(sqlText))
		conn.Release()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ver := name[:3]
		if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING`, ver); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMigrationFillsPlatformGapAfter016(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	// Recreate the two characteristics of the deployed schema before 010.
	if _, err := s.pool.Exec(ctx, `
		ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
		ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
			CHECK (platform IN ('greenhouse', 'lever', 'ashby', 'smartrecruiters', 'workday', 'workable', 'jsonld'));
		DELETE FROM jobs.schema_migrations WHERE version IN ('010', '019', '020', '021', '026', '027');
	`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var versions string
	if err := s.pool.QueryRow(ctx, "SELECT string_agg(version, ',' ORDER BY version) FROM jobs.schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != crawlerMigrationVersions {
		t.Fatalf("versions %s", versions)
	}
	assertPlatformCheckAndPublishedView(t, ctx, s)
}

func assertPlatformCheckAndPublishedView(t *testing.T, ctx context.Context, s *Store) {
	t.Helper()
	var def string
	if err := s.pool.QueryRow(ctx, `
		SELECT pg_get_constraintdef(oid)
		FROM pg_constraint
		WHERE conname = 'boards_platform_check'
		  AND conrelid = 'jobs.boards'::regclass`).Scan(&def); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"greenhouse", "lever", "ashby", "smartrecruiters", "workday", "workable", "jsonld", "keka", "zohorecruit", "eightfold", "phenom", "freshteam", "recruitee", "teamtailor"} {
		if !strings.Contains(def, "'"+name+"'") {
			t.Fatalf("platform check missing %s: %s", name, def)
		}
	}
	if strings.Contains(def, "darwinbox") {
		t.Fatalf("paused platform admitted: %s", def)
	}
	var opts string
	if err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(array_to_string(c.reloptions, ','), '')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'jobs' AND c.relname = 'published_jobs'`).Scan(&opts); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(opts, "security_barrier=true") {
		t.Fatalf("published_jobs options %q", opts)
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs`).Scan(&n); err != nil {
		t.Fatal(err)
	}
}

func assertNewPlatformsStored(t *testing.T, ctx context.Context, s *Store) {
	t.Helper()
	for _, tc := range []struct{ platform, token, site string }{
		{"oracle", "acme.fa.oraclecloud.com", "CX_1"},
		{"successfactors", "jobs.acme.test", ""},
		{"careerpage", "https://acme.test/careers", "page"},
	} {
		if _, _, err := s.EnsureBoard(ctx, "Acme", "acme.test", tc.platform, tc.token, "", tc.site, "", true); err != nil {
			t.Fatalf("store %s board: %v", tc.platform, err)
		}
	}
}

func TestExtractionSearchParityAndNoRewrite(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.extract", "greenhouse", "acme-extract", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	days := int16(3)
	cgpa := 7.5
	notice := int16(30)
	stipend := int32(25000)
	bond := int16(0)
	apply := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	p := sample("ex1", "https://example.com/jobs/9", "REQ-9")
	p.WorkMode = "hybrid"
	p.Seniority = "senior"
	p.OfficeDays = &days
	p.Shift = "US shift"
	p.EducationLevel = "bachelor's"
	p.MinCGPA = &cgpa
	p.BatchYears = []int16{2025, 2026}
	p.NoticeDays = &notice
	p.StipendMin = &stipend
	p.StipendMax = &stipend
	p.BondMonths = &bond
	p.ViaAgency = true
	p.ApplyBy = &apply
	p.Details = []byte(`{"work_mode":{"value":"hybrid","source":"rules","confidence":"high"}}`)
	res, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ETag: "e", Postings: []Posting{p}})
	if err != nil {
		t.Fatal(err)
	}
	if res.New != 1 {
		t.Fatalf("new %+v", res)
	}
	var jobID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM jobs.jobs WHERE title = 'Software Engineer' AND seniority = 'senior'`).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	jobCTID, err := s.jobCTID(ctx, jobID)
	if err != nil {
		t.Fatal(err)
	}
	assertParity(t, ctx, s, jobID)
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ETag: "e", Postings: []Posting{p}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Unchanged != 1 || res.Updated != 0 {
		t.Fatalf("second %+v", res)
	}
	jobCTID2, _ := s.jobCTID(ctx, jobID)
	if jobCTID != jobCTID2 {
		t.Fatalf("rewrote %s -> %s", jobCTID, jobCTID2)
	}
}

func assertParity(t *testing.T, ctx context.Context, s *Store, jobID int64) {
	t.Helper()
	var jSeniority, sSeniority, jShift, sShift, jEdu, sEdu, jMode, sMode string
	var jDays, sDays *int16
	var jCGPA, sCGPA *float64
	var jBatch, sBatch []int16
	var jNotice, sNotice *int16
	var jStipend, sStipend *int32
	var jBond, sBond *int16
	var jAgency, sAgency bool
	if err := s.pool.QueryRow(ctx, `
		SELECT j.seniority, s.seniority, j.office_days, s.office_days, j.shift, s.shift,
		       j.education_level, s.education_level, j.min_cgpa, s.min_cgpa,
		       j.batch_years, s.batch_years, j.notice_period_max_days, s.notice_period_max_days,
		       j.stipend_min, s.stipend_min, j.bond_months, s.bond_months,
		       j.via_agency, s.via_agency, j.work_mode, s.work_mode
		FROM jobs.jobs j
		JOIN jobs.job_search s ON s.job_id = j.id
		WHERE j.id = $1`, jobID).Scan(
		&jSeniority, &sSeniority, &jDays, &sDays, &jShift, &sShift,
		&jEdu, &sEdu, &jCGPA, &sCGPA, &jBatch, &sBatch, &jNotice, &sNotice,
		&jStipend, &sStipend, &jBond, &sBond, &jAgency, &sAgency, &jMode, &sMode,
	); err != nil {
		t.Fatal(err)
	}
	if jSeniority != sSeniority || jShift != sShift || jEdu != sEdu || jMode != sMode || jAgency != sAgency {
		t.Fatalf("text mismatch job %s/%s/%s search %s/%s/%s", jSeniority, jShift, jEdu, sSeniority, sShift, sEdu)
	}
	if !sameI16(jDays, sDays) || !sameF(jCGPA, sCGPA) || !sameI16(jNotice, sNotice) || !sameI32(jStipend, sStipend) || !sameI16(jBond, sBond) {
		t.Fatal("numeric mismatch")
	}
	if len(jBatch) != 2 || len(sBatch) != 2 || jBatch[0] != 2025 || sBatch[0] != 2025 {
		t.Fatalf("batch %v %v", jBatch, sBatch)
	}
}

func sameI16(a, b *int16) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameI32(a, b *int32) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameF(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func stringsJoin(v []string, sep string) string {
	out := ""
	for i, s := range v {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}

func TestPublicationMigrationPreservesLegacyRows(t *testing.T) {
	defer publicationFailure(t)
	st := testStore(t)
	ctx := t.Context()
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	installMigrationFixture(t, ctx, st, slices.DeleteFunc(names, func(name string) bool { return name[:3] > "047" }))
	if _, err := st.pool.Exec(ctx, `
 INSERT INTO jobs.companies(name,domain) VALUES('Old','old.test');
 INSERT INTO jobs.boards(company_id,platform,token) VALUES (1,'lever','old');
 INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,content_hash,description_hash,posted_at,first_seen_at)
 SELECT 1,'Engineer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}','','',
 CASE WHEN i<6 THEN '2023-02-01'::timestamptz WHEN i=6 THEN '2024-03-01'::timestamptz END,'2024-01-01'
 FROM generate_series(1,7) i;
 INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,source_posted_at,last_seen_at)
 SELECT id,1,id::text,'',posted_at,now() FROM jobs.jobs;`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := st.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT count(*)=7 AND bool_and(j.date_fact IS NULL AND s.date_fact IS NULL AND NOT d.creation_cluster
 AND d.raw_posted_at IS NOT DISTINCT FROM s.source_posted_at AND d.publication_instant IS NULL)
 AND count(*) FILTER(WHERE d.date_source='legacy.posted_at' AND d.date_precision='unknown' AND d.date_kind='posted')=6
 AND count(*) FILTER(WHERE d.after_first_seen AND NOT d.newness_eligible AND d.effective_posted_at IS NULL)=1
 AND count(*) FILTER(WHERE d.date_kind='first_seen')=1
 AND count(*) FILTER(WHERE d.effective_posted_at IS NOT NULL)=5
 AND bool_and(d.posted_within_eligible=(d.effective_posted_at IS NOT NULL)
 AND d.freshness_eligible=(d.effective_posted_at IS NOT NULL)
 AND d.newness_eligible=(d.effective_posted_at IS NOT NULL))
 FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.published_job_dates d ON d.id=j.id`).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
}
