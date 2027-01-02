package store

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
)

// CrawlTestStore shares the database fixture with external tests that import crawl.
func CrawlTestStore(t *testing.T) (*Store, *pgxpool.Pool) {
	s := testStore(t)
	return s, s.pool
}

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	s, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.reset(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *Store) reset(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		TRUNCATE jobs.companies, jobs.cities, jobs.expired_jobs, jobs.crawl_runs,
			jobs.crawl_run_boards, jobs.crawl_control_requests, jobs.staged_sources,
			jobs.job_moderation, jobs.apply_link_overrides, jobs.board_quarantine,
			jobs.job_closures, jobs.last_checked_backfill, jobs.coverage_roster,
			jobs.catalog_leases, jobs.job_vector_state
		RESTART IDENTITY CASCADE`)
	return err
}

func (s *Store) jobCTID(ctx context.Context, id int64) (string, error) {
	var ctid string
	err := s.pool.QueryRow(ctx, `SELECT ctid::text FROM jobs.jobs WHERE id = $1`, id).Scan(&ctid)
	return ctid, err
}

func sample(id, url, req string) Posting {
	min := int32(2000000)
	max := int32(4000000)
	expMin := int16(2)
	expMax := int16(4)
	return Posting{
		SourceJobID:    id,
		RequisitionID:  req,
		Title:          "Software Engineer",
		Locations:      []string{"Bengaluru"},
		CountryCodes:   []string{"IN"},
		WorkMode:       "onsite",
		JobType:        "full-time",
		ExpMin:         &expMin,
		ExpMax:         &expMax,
		SalaryMin:      &min,
		SalaryMax:      &max,
		SalaryCurrency: "INR",
		SalaryPeriod:   "year",
		ApplyURL:       url,
		ApplyNorm:      "https://example.com/jobs/1",
		Plain:          "We use Go and PostgreSQL. 2-4 years. 20-40 LPA.",
		HasPlain:       true,
		Domains:        []string{"software_it"},
		Subdomains:     []string{"software_general"},
		Fresher:        false,
	}
}

func TestMigrateLivesInJobsSchema(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var schema string
	if err := s.pool.QueryRow(ctx, `
		SELECT table_schema FROM information_schema.tables
		WHERE table_name = 'jobs' AND table_schema = 'jobs'`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public'
		  AND table_name IN ('companies', 'boards', 'jobs', 'job_sources', 'expired_jobs')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("public schema has job tables: %d", n)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var effort bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'jobs' AND table_name = 'boards' AND column_name = 'last_request_count'
		)`).Scan(&effort); err != nil {
		t.Fatal(err)
	}
	if !effort {
		t.Fatal("missing last_request_count")
	}
}

func TestDedupAndChurn(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, board1, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	_, board2, err := s.EnsureBoard(ctx, "Acme", "acme.test", "lever", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p1 := sample("g1", "https://example.com/jobs/1?utm_source=x", "REQ-1")
	res, err := s.ApplyBoard(ctx, ApplyInput{BoardID: board1, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ETag: "a", Postings: []Posting{p1}})
	if err != nil {
		t.Fatal(err)
	}
	if res.New != 1 {
		t.Fatalf("new=%d", res.New)
	}
	var jobID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM jobs.jobs`).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	jobCTID, err := s.jobCTID(ctx, jobID)
	if err != nil {
		t.Fatal(err)
	}
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: board1, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ETag: "a", Postings: []Posting{p1}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Unchanged != 1 || res.Updated != 0 || res.New != 0 {
		t.Fatalf("second apply %+v", res)
	}
	jobCTID2, _ := s.jobCTID(ctx, jobID)
	if jobCTID != jobCTID2 {
		t.Fatalf("unchanged posting rewrote job row %s->%s", jobCTID, jobCTID2)
	}
	p2 := sample("l1", "https://example.com/jobs/1?gh_src=y", "REQ-1")
	p2.ApplyNorm = "https://example.com/jobs/1"
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: board2, CompanyID: companyID, Company: "Acme", Platform: "lever", Postings: []Posting{p2}})
	if err != nil {
		t.Fatal(err)
	}
	if res.New != 0 || res.Updated != 1 {
		t.Fatalf("dedup %+v", res)
	}
	var jobs, sources int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources`).Scan(&sources); err != nil {
		t.Fatal(err)
	}
	if jobs != 1 || sources != 2 {
		t.Fatalf("jobs=%d sources=%d", jobs, sources)
	}
	st, err := s.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.DupURL != 0 || st.DupReq != 0 {
		t.Fatalf("dups url=%d req=%d", st.DupURL, st.DupReq)
	}
	var skills int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_skills WHERE job_id = $1`, jobID).Scan(&skills); err != nil {
		t.Fatal(err)
	}
	if skills < 2 {
		t.Fatalf("skills=%d", skills)
	}
	var header []byte
	if err := s.pool.QueryRow(ctx, `SELECT substring(description from 1 for 2) FROM jobs.jobs WHERE id = $1`, jobID).Scan(&header); err != nil {
		t.Fatal(err)
	}
	if len(header) != 2 || header[0] != 0x1f || header[1] != 0x8b {
		t.Fatalf("description is not gzip: %v", header)
	}
}

func TestWorkdayListSignaturePersistsIndependentlyOfJobContent(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "workday", "", "acme", "Careers", "wd1", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("job1", "https://example.com/jobs/1", "REQ-1")
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "workday", Postings: []Posting{p}}
	for i, sig := range []string{"", "first", "changed", ""} {
		in.Postings[0].ListSignature = sig
		res, err := s.ApplyBoard(ctx, in)
		if err != nil || i > 0 && (res.Unchanged != 1 || res.Updated != 0) {
			t.Fatalf("pass=%d result=%+v error=%v", i, res, err)
		}
		known, err := s.KnownSources(ctx, boardID)
		want := sig
		if i == 3 {
			want = "changed"
		}
		if err != nil || !known[p.SourceJobID].Stored || known[p.SourceJobID].ListSignature != want {
			t.Fatalf("pass=%d known=%+v error=%v", i, known, err)
		}
	}
	if err := s.SaveWorkdayIntake(ctx, "", "first"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveWorkdayIntake(ctx, "", "stale"); err == nil {
		t.Fatal("accepted stale intake")
	}
	in.ListExcluded = []string{"internal-role"}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	excluded, err := s.ListExclusions(ctx, boardID)
	if err != nil || len(excluded) != 1 || excluded[0] != "internal-role" {
		t.Fatalf("stored exclusions=%v error=%v", excluded, err)
	}
	in.ListExcluded = []string{}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	excluded, err = s.ListExclusions(ctx, boardID)
	if err != nil || len(excluded) != 0 {
		t.Fatalf("cleared exclusions=%v error=%v", excluded, err)
	}
	if state, err := s.LoadWorkdayIntake(ctx); err != nil || state != "first" {
		t.Fatalf("lost intake state=%q err=%v", state, err)
	}
}

func TestExpiryHookAndFingerprint(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	a := sample("a", "https://example.com/a", "A")
	a.ApplyNorm = "https://example.com/a"
	b := sample("b", "https://example.com/b", "B")
	b.ApplyNorm = "https://example.com/b"
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ETag: "1", Postings: []Posting{a, b}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Postings = []Posting{a}
	in.ETag = "2"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var missed int
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 1 {
		t.Fatalf("missed=%d", missed)
	}
	var jobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 2 {
		t.Fatalf("jobs after one miss=%d", jobs)
	}
	if err := s.MarkBoardFailure(ctx, boardID, "error", "boom"); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 1 {
		t.Fatalf("failed crawl advanced missed to %d", missed)
	}
	hooked := 0
	s.SetPreDeleteHook(func(ctx context.Context, snaps []Snapshot) error {
		hooked = len(snaps)
		if len(snaps) != 1 || snaps[0].Title == "" || snaps[0].Company != "Acme" {
			t.Errorf("snapshot %+v", snaps)
		}
		return nil
	})
	res, err := s.ApplyBoard(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Expired != 1 || hooked != 1 {
		t.Fatalf("expired=%d hooked=%d", res.Expired, hooked)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 1 {
		t.Fatalf("jobs=%d", jobs)
	}
	var prints int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id = 'b'`).Scan(&prints); err != nil {
		t.Fatal(err)
	}
	if prints != 1 {
		t.Fatalf("fingerprints=%d", prints)
	}
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	if res.SkippedFingerprint != 1 || res.New != 0 {
		t.Fatalf("re-add %+v", res)
	}
}

func TestCompanyRenamePreservesExpiryFingerprints(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.expired_jobs (company_name, platform, source_job_id)
		VALUES ('acme', 'greenhouse', 'expired'),
		       ('acme', 'lever', 'expired-lever'),
		       ('Other Co', 'greenhouse', 'expired')`); err != nil {
		t.Fatal(err)
	}

	newCompanyID, newBoardID, err := s.EnsureBoard(ctx, "Acme Labs", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if newCompanyID != companyID || newBoardID != boardID {
		t.Fatalf("rename changed company or board IDs to %d, %d", newCompanyID, newBoardID)
	}
	var old, renamed, other int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE company_name = 'acme'),
		       count(*) FILTER (WHERE company_name = 'Acme Labs'),
		       count(*) FILTER (WHERE company_name = 'Other Co')
		FROM jobs.expired_jobs`).Scan(&old, &renamed, &other); err != nil {
		t.Fatal(err)
	}
	if old != 0 || renamed != 2 || other != 1 {
		t.Fatalf("fingerprints old=%d renamed=%d other=%d", old, renamed, other)
	}

	repost := sample("expired", "https://example.com/repost", "")
	res, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme Labs", Platform: "greenhouse", Postings: []Posting{repost},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.SkippedFingerprint != 1 || res.New != 0 {
		t.Fatalf("repost after rename %+v", res)
	}
}

func TestHookRollbackAnd304AndTruncation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "ashby", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	a := sample("a", "https://example.com/a", "")
	a.ApplyNorm = "https://example.com/a"
	b := sample("b", "https://example.com/b", "")
	b.ApplyNorm = "https://example.com/b"
	full := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "ashby", ETag: "v1", Postings: []Posting{a, b}}
	if _, err := s.ApplyBoard(ctx, full); err != nil {
		t.Fatal(err)
	}
	var jobID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM jobs.jobs WHERE apply_url LIKE '%/a'`).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	ctid, err := s.jobCTID(ctx, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "ashby", ETag: "v1", NotModified: true}); err != nil {
		t.Fatal(err)
	}
	ctid2, err := s.jobCTID(ctx, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if ctid != ctid2 {
		t.Fatalf("304 rewrote a present job %s -> %s", ctid, ctid2)
	}
	onlyA := full
	onlyA.Postings = []Posting{a}
	onlyA.ETag = "v2"
	if _, err := s.ApplyBoard(ctx, onlyA); err != nil {
		t.Fatal(err)
	}
	onlyA.Truncated = true
	onlyA.ETag = "v3"
	if _, err := s.ApplyBoard(ctx, onlyA); err != nil {
		t.Fatal(err)
	}
	var missed int
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 1 {
		t.Fatalf("truncated crawl changed missed to %d", missed)
	}
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error { return errors.New("stop") })
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "ashby", ETag: "v2", NotModified: true}); err == nil {
		t.Fatal("expected hook error")
	}
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 1 {
		t.Fatalf("rolled back miss is %d", missed)
	}
	var jobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 2 {
		t.Fatalf("hook rollback left %d jobs", jobs)
	}
}

func TestFingerprintPurge(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.expired_jobs (company_name, platform, source_job_id, expired_at)
		VALUES ('Old', 'greenhouse', 'old', now() - interval '91 days'),
		       ('New', 'greenhouse', 'new', now())`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO jobs.crawl_runs (started_at) VALUES (now() - interval '15 days'), (now())`); err != nil {
		t.Fatal(err)
	}
	if err := s.Housekeep(ctx); err != nil {
		t.Fatal(err)
	}
	var oldLeft, runs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs WHERE source_job_id = 'old'`).Scan(&oldLeft); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.crawl_runs`).Scan(&runs); err != nil {
		t.Fatal(err)
	}
	if oldLeft != 0 || runs != 1 {
		t.Fatalf("old fingerprints=%d crawl_runs=%d", oldLeft, runs)
	}
}

func TestDuplicateSourceIDInOneBatch(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "BrowserStack", "browserstack.com", "workday", "", "browserstack", "External", "wd3", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("/job/Mumbai/Engineer_JR1", "https://example.com/jobs/1", "JR1")
	copy := p
	copy.Title = "Engineer listed twice"
	res, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "BrowserStack", Platform: "workday",
		Postings: []Posting{p, copy},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.New != 1 || res.Updated != 0 {
		t.Fatalf("new=%d updated=%d", res.New, res.Updated)
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources WHERE board_id = $1`, boardID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("sources=%d", n)
	}
}

func TestMarkBoardFailureSetsLastError(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	_, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.MarkBoardFailure(ctx, boardID, "error", "apply: duplicate source"); err != nil {
		t.Fatal(err)
	}
	var status, msg string
	var failing bool
	var n int
	if err := s.pool.QueryRow(ctx, `
		SELECT last_status, last_error, failing, consecutive_failures
		FROM jobs.boards WHERE id = $1`, boardID).Scan(&status, &msg, &failing, &n); err != nil {
		t.Fatal(err)
	}
	if status != "error" || msg != "apply: duplicate source" || failing || n != 1 {
		t.Fatalf("status=%s error=%s failing=%v n=%d", status, msg, failing, n)
	}
}

func TestReclassifyAndBoardEffort(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.NoteBoardEffort(ctx, boardID, 1500*time.Millisecond, 4); err != nil {
		t.Fatal(err)
	}
	var ms, requests int
	if err := s.pool.QueryRow(ctx, `SELECT last_duration_ms, last_request_count FROM jobs.boards WHERE id = $1`, boardID).Scan(&ms, &requests); err != nil {
		t.Fatal(err)
	}
	if ms != 1500 || requests != 4 {
		t.Fatalf("ms=%d requests=%d", ms, requests)
	}
	keep := sample("eng", "https://example.com/a", "A")
	keep.ApplyNorm = "https://example.com/a"
	drop := sample("pharm", "https://example.com/b", "B")
	drop.Title = "Pharmacy Intern"
	drop.TechUnsure = true
	drop.ApplyURL = "https://example.com/b"
	drop.ApplyNorm = "https://example.com/b"
	unsure := sample("con", "https://example.com/c", "C")
	unsure.Title = "Consultant"
	unsure.TechUnsure = false
	unsure.ApplyURL = "https://example.com/c"
	unsure.ApplyNorm = "https://example.com/c"
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{keep, drop, unsure},
	}); err != nil {
		t.Fatal(err)
	}
	res, err := s.ReclassifyTech(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Deleted != 1 || res.UnsureAfter != 1 {
		t.Fatalf("deleted=%d\n%s", res.Deleted, res.Format())
	}
	var jobs, prints int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 2 {
		t.Fatalf("jobs=%d", jobs)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs`).Scan(&prints); err != nil {
		t.Fatal(err)
	}
	if prints != 0 {
		t.Fatalf("fingerprints=%d", prints)
	}
	var subs []string
	var uns bool
	if err := s.pool.QueryRow(ctx, `SELECT subdomains, tech_unsure FROM jobs.jobs WHERE title = 'Software Engineer'`).Scan(&subs, &uns); err != nil {
		t.Fatal(err)
	}
	if uns || len(subs) != 1 || subs[0] != "software_general" {
		t.Fatalf("software engineer subs=%v unsure=%v", subs, uns)
	}
	if err := s.pool.QueryRow(ctx, `SELECT subdomains, tech_unsure FROM jobs.jobs WHERE title = 'Consultant'`).Scan(&subs, &uns); err != nil {
		t.Fatal(err)
	}
	if !uns || !sameSet(subs, []string{"software_general"}) {
		t.Fatalf("consultant subs=%v unsure=%v", subs, uns)
	}
	text := res.Format()
	if !strings.Contains(text, "deleted=1") || !strings.Contains(text, "before ") || !strings.Contains(text, "after ") {
		t.Fatalf("format %s", text)
	}
	stats, err := s.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stats.Format(), "board greenhouse/acme duration_ms=1500 requests=4") {
		t.Fatalf("stats %s", stats.Format())
	}
}

func TestCoveragePlatformsDedupExpiryAndIncompleteObservations(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, ats, err := s.EnsureBoard(ctx, "Acme", "acme.test", "workable", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	_, career, err := s.EnsureBoard(ctx, "Acme", "acme.test", "jsonld", "https://acme.test/careers", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("widget-1", "https://acme.test/jobs/1?utm_source=widget", "REQ1")
	res, err := s.ApplyBoard(ctx, ApplyInput{BoardID: ats, CompanyID: company, Company: "Acme", Platform: "workable", Postings: []Posting{p}})
	if err != nil || res.New != 1 {
		t.Fatalf("initial %+v %v", res, err)
	}
	p.SourceJobID = "schema-1"
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: career, CompanyID: company, Company: "Acme", Platform: "jsonld", Postings: []Posting{p}})
	if err != nil || res.Merged != 1 || res.New != 0 {
		t.Fatalf("merge %+v %v", res, err)
	}
	// Neither capped/broken JSON-LD nor a failed board can advance misses.
	for i := 0; i < 2; i++ {
		if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: career, CompanyID: company, Company: "Acme", Platform: "jsonld", Truncated: true}); err != nil {
			t.Fatal(err)
		}
		if err = s.MarkBoardFailure(ctx, career, "forbidden", "http 403"); err != nil {
			t.Fatal(err)
		}
	}
	var missed int
	if err = s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE board_id=$1`, career).Scan(&missed); err != nil || missed != 0 {
		t.Fatalf("missed=%d err=%v", missed, err)
	}
	// Expiring one source leaves the cross-platform canonical job alive.
	for i := 0; i < 2; i++ {
		if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: career, CompanyID: company, Company: "Acme", Platform: "jsonld"}); err != nil {
			t.Fatal(err)
		}
	}
	var jobs int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil || jobs != 1 {
		t.Fatalf("jobs=%d err=%v", jobs, err)
	}
	hooks := 0
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error { hooks++; return nil })
	for i := 0; i < 2; i++ {
		if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: ats, CompanyID: company, Company: "Acme", Platform: "workable"}); err != nil {
			t.Fatal(err)
		}
	}
	if hooks != 1 {
		t.Fatalf("hooks=%d", hooks)
	}
	st, err := s.Stats(ctx)
	if err != nil || st.OpenJobs != 0 || st.DupURL != 0 || st.DupReq != 0 {
		t.Fatalf("stats=%+v err=%v", st, err)
	}
	var fingerprints int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs`).Scan(&fingerprints); err != nil || fingerprints < 1 {
		t.Fatalf("fingerprints=%d err=%v", fingerprints, err)
	}
}

func TestCatalogSyncPreservesRowsAndRepairsOnlyMissingOrChangedEntries(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var id int32
	var category, beforeCTID string
	if err := s.pool.QueryRow(ctx, `SELECT id,category,ctid::text FROM jobs.skills WHERE name='Go'`).Scan(&id, &category, &beforeCTID); err != nil {
		t.Fatal(err)
	}
	var aliasCTID string
	if err := s.pool.QueryRow(ctx, `SELECT ctid::text FROM jobs.skill_aliases WHERE alias='go'`).Scan(&aliasCTID); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncSkills(ctx); err != nil {
		t.Fatal(err)
	}
	var afterCTID, afterAliasCTID string
	if err := s.pool.QueryRow(ctx, `SELECT ctid::text FROM jobs.skills WHERE id=$1`, id).Scan(&afterCTID); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT ctid::text FROM jobs.skill_aliases WHERE alias='go'`).Scan(&afterAliasCTID); err != nil {
		t.Fatal(err)
	}
	if beforeCTID != afterCTID || aliasCTID != afterAliasCTID {
		t.Fatal("unchanged catalog rows rewritten")
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.skills SET category='wrong' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.skill_aliases WHERE alias='go'`); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncSkills(ctx); err != nil {
		t.Fatal(err)
	}
	var repairedCategory string
	var mappedID int32
	if err := s.pool.QueryRow(ctx, `SELECT category FROM jobs.skills WHERE id=$1`, id).Scan(&repairedCategory); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT skill_id FROM jobs.skill_aliases WHERE alias='go'`).Scan(&mappedID); err != nil {
		t.Fatal(err)
	}
	if repairedCategory != category || mappedID != id || s.skillID["Go"] != id {
		t.Fatalf("category=%s id=%d map=%d", repairedCategory, mappedID, s.skillID["Go"])
	}
}

func TestEightfoldReconfirmsPausedWorkdayJobsWithoutDuplicates(t *testing.T) {
	testCareerReconfirm(t, "eightfold", "https://careers.acme.test", "acme.test",
		sample("896397676109", "https://careers.acme.test/careers/job/896397676109", "R-288001"),
		sample("896397676110", "https://acme.test/job/72?source=career", "ATS72"))
}

func TestPhenomReconfirmsPausedWorkdayJobsWithoutDuplicates(t *testing.T) {
	testCareerReconfirm(t, "phenom", "https://careers.acme.test/us/en/search-results?qcountry=India", "",
		sample("R-288001", "https://careers.acme.test/us/en/job/R-288001", "R-288001"),
		sample("R-288072", "https://acme.test/job/72?source=career", "ATS72"))
}

func TestRadancyReconfirmsPausedWorkdayJobsWithoutDuplicates(t *testing.T) {
	testCareerReconfirm(t, "jsonld", "https://careers.acme.test/location/india-jobs/87/1269750/2/1", "radancy",
		sample("896397676109", "https://careers.acme.test/job/pune/engineer/87/896397676109", "R-288001"),
		sample("896397676110", "https://acme.test/job/72?source=career", "ATS72"))
}

func testCareerReconfirm(t *testing.T, source, token, site string, career1, career2 Posting) {
	t.Helper()
	s := testStore(t)
	ctx := context.Background()
	companyID, workdayID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "workday", "", "acme", "Careers", "wd5", false)
	if err != nil {
		t.Fatal(err)
	}
	sameCompanyID, careerID, err := s.EnsureBoard(ctx, "Acme", "acme.test", source, token, "", site, "", false)
	if err != nil || sameCompanyID != companyID || careerID == workdayID {
		t.Fatalf("company %d/%d boards %d/%d: %v", companyID, sameCompanyID, workdayID, careerID, err)
	}
	const url = "https://acme.test/job/72"
	first := sample("workday-1", "https://acme.wd5.myworkdayjobs.com/Careers/job/R-288001", "R-288001")
	second := sample("workday-2", url+"?utm_source=workday", "JR72")
	first.ApplyNorm, second.ApplyNorm = normalize.ApplyURL(first.ApplyURL), normalize.ApplyURL(second.ApplyURL)
	result, err := s.ApplyBoard(ctx, ApplyInput{CompanyID: companyID, Company: "Acme", BoardID: workdayID, Platform: "workday", Postings: []Posting{first, second}})
	if err != nil || result.New != 2 {
		t.Fatalf("initial apply %+v %v", result, err)
	}
	// Past the 14-day Workday window (D-100), so the paused Workday jobs are hidden.
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.job_sources SET last_seen_at=now()-interval '16 days' WHERE board_id=$1`, workdayID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`); err != nil {
		t.Fatal(err)
	}
	var published int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.published_jobs WHERE company = 'Acme'").Scan(&published); err != nil || published != 0 {
		t.Fatalf("prior publication count=%d err=%v", published, err)
	}
	career1.ApplyNorm, career2.ApplyNorm = normalize.ApplyURL(career1.ApplyURL), normalize.ApplyURL(career2.ApplyURL)
	result, err = s.ApplyBoard(ctx, ApplyInput{CompanyID: companyID, Company: "Acme", BoardID: careerID, Platform: source, Postings: []Posting{career1, career2}})
	if err != nil || result.New != 0 || result.Merged != 2 {
		t.Fatalf("career apply %+v %v", result, err)
	}
	var canonical, sources, recent int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(DISTINCT job_id), count(*),
		       count(*) FILTER (WHERE last_seen_at > now()-interval '1 day')
		FROM jobs.job_sources
		WHERE board_id IN ($1, $2)
	`, workdayID, careerID).Scan(&canonical, &sources, &recent); err != nil || canonical != 2 || sources != 4 || recent != 2 {
		t.Fatalf("canonical=%d sources=%d recent=%d err=%v", canonical, sources, recent, err)
	}
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.published_jobs WHERE company = 'Acme'").Scan(&published); err != nil || published != 2 {
		t.Fatalf("final publication count=%d err=%v", published, err)
	}
}

func TestSyncRepairsAliasOwnerOnce(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.skill_aliases SET skill_id=(SELECT id FROM jobs.skills WHERE name='Presto') WHERE alias='trino'`); err != nil {
		t.Fatal(err)
	}
	var previous string
	for range 2 {
		if err := s.SyncSkills(ctx); err != nil {
			t.Fatal(err)
		}
		var name, version string
		if err := s.pool.QueryRow(ctx, `SELECT s.name,a.ctid::text FROM jobs.skill_aliases a JOIN jobs.skills s ON a.skill_id=s.id WHERE a.alias='trino'`).Scan(&name, &version); err != nil {
			t.Fatal(err)
		}
		if name != "Trino" || previous != "" && previous != version {
			t.Fatalf("owner=%q row=%s previous=%s", name, version, previous)
		}
		previous = version
	}
}

// LegacyCrawlTestStore exposes the same pre-048 fixture to signed-reader path tests.
func LegacyCrawlTestStore(t *testing.T) (*Store, *pgxpool.Pool) {
	s := legacyDates(t)
	return s, s.pool
}

func TestEightfoldIntakeSurvivesApply(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if got, err := s.LoadEightfoldIntake(ctx); err != nil || got != "" {
		t.Fatalf("first intake %q %v", got, err)
	}
	company, board, err := s.EnsureBoard(ctx, "Acme", "acme.test", "eightfold", "https://careers.acme.test", "", "acme.test", "", false)
	if err != nil {
		t.Fatal(err)
	}
	const state = `{"Refusals":{"acme.test":2}}`
	if err = s.SaveEightfoldIntake(ctx, "", state); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ApplyBoard(ctx, ApplyInput{CompanyID: company, BoardID: board, Company: "Acme", Platform: "eightfold", ListExcluded: []string{"ef1:sample"}}); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveEightfoldIntake(ctx, "", "stale"); err == nil {
		t.Fatal("stale writer replaced hold")
	}
	if got, e := s.LoadEightfoldIntake(ctx); e != nil || got != state {
		t.Fatalf("lost pause %q %v", got, e)
	}
	if got, e := s.ListExclusions(ctx, board); e != nil || len(got) != 1 || got[0] != "ef1:sample" {
		t.Fatalf("leaked marker %v %v", got, e)
	}
}
