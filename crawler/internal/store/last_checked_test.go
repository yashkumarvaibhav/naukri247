package store

import (
	"context"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store/migrations"
)

func confirmFixtureJobs(t *testing.T, s *Store, companyID int64) {
	t.Helper()
	_, err := s.pool.Exec(context.Background(), `
		WITH board AS (
			INSERT INTO jobs.boards (company_id, platform, token) VALUES ($1, 'greenhouse', 'fixture') RETURNING id
		)
		INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, last_seen_at)
		SELECT job.id, board.id, job.id::text, job.content_hash, statement_timestamp()
		FROM jobs.jobs AS job CROSS JOIN board WHERE job.company_id = $1`, companyID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLastCheckedTracksCompletePassesAndNewestSource(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	company, gh, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	_, lever, err := s.EnsureBoard(ctx, "Acme", "acme.example", "lever", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	apply := func(board int64, platform string, partial, unchanged bool, p ...Posting) {
		t.Helper()
		_, err := s.ApplyBoard(ctx, ApplyInput{
			BoardID: board, CompanyID: company, Company: "Acme", Platform: platform,
			ETag: "fixture", Truncated: partial, NotModified: unchanged, Postings: p,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	visibility := func(want int) {
		t.Helper()
		var jobs, matching, stored int
		err := s.pool.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM jobs.published_jobs),
			       (SELECT count(*) FROM jobs.published_matching_jobs),
			       (SELECT count(*) FROM jobs.jobs)`).Scan(&jobs, &matching, &stored)
		if err != nil || jobs != want || matching != want || stored != 1 {
			t.Fatalf("published=%d matching=%d stored=%d want published=%d: %v", jobs, matching, stored, want, err)
		}
	}
	p := sample("g1", "https://acme.example/job", "req")
	apply(gh, "greenhouse", true, false, p)
	visibility(0)
	if etag, version, err := s.BoardETag(ctx, gh); err != nil || etag != "" || version != "" {
		t.Fatalf("partial pass saved ETag %q or rules version %q: %v", etag, version, err)
	}
	apply(gh, "greenhouse", false, false, p)
	visibility(1)
	p.SourceJobID = "l1"
	apply(lever, "lever", false, false, p)
	_, err = s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_ok_at=now()-interval '8 days';
		UPDATE jobs.job_sources
		  SET last_seen_at=now()-interval '8 days' WHERE source_job_id='g1'`)
	if err != nil {
		t.Fatal(err)
	}
	var latest, leverCheck time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT last_checked_at FROM jobs.published_jobs),
		       (SELECT last_seen_at FROM jobs.job_sources WHERE source_job_id='l1')`).Scan(&latest, &leverCheck); err != nil || !latest.Equal(leverCheck) {
		t.Fatalf("published %v, newest %v: %v", latest, leverCheck, err)
	}
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.job_sources SET last_seen_at=now()-interval '8 days'"); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkBoardFailure(ctx, gh, "http_503", "fixture"); err != nil {
		t.Fatal(err)
	}
	apply(lever, "lever", true, false, p)
	visibility(0)
	var recentBoards int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.boards WHERE last_ok_at > now()-interval '7 days'").Scan(&recentBoards); err != nil || recentBoards != 0 {
		t.Fatalf("failed or partial board became recent: %d, %v", recentBoards, err)
	}
	// The Greenhouse validator still represents a complete list; the failed pass
	// did not erase it. A 304 restores the existing canonical row.
	apply(gh, "greenhouse", false, true)
	visibility(1)
	var synced bool
	if err := s.pool.QueryRow(ctx, `
		SELECT b.last_ok_at = s.last_seen_at
		FROM jobs.boards b JOIN jobs.job_sources s ON b.id=s.board_id
		WHERE s.source_job_id='g1'`).Scan(&synced); err != nil || !synced {
		t.Fatalf("304 did not confirm the source and board together: %v", err)
	}
}

func TestPartialPhenomConfirmsOnlyObservedSources(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "acme.example", "phenom", "https://careers.acme.example/us/en/search-results?qcountry=India", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	seen := sample("seen", "https://acme.example/job/seen", "seen")
	unseen := sample("unseen", "https://acme.example/job/unseen", "unseen")
	fresh := sample("fresh", "https://acme.example/job/fresh", "fresh")
	seen.ApplyNorm, unseen.ApplyNorm, fresh.ApplyNorm = seen.ApplyURL, unseen.ApplyURL, fresh.ApplyURL
	apply := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "phenom",
		Postings: []Posting{seen, unseen}}
	if _, err := s.ApplyBoard(ctx, apply); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_ok_at = now()-interval '9 days';
		UPDATE jobs.job_sources SET last_seen_at = now()-interval '9 days';
		UPDATE jobs.job_sources SET missed_runs = 1 WHERE source_job_id = 'unseen'`); err != nil {
		t.Fatal(err)
	}
	apply.Truncated = true
	apply.Postings = []Posting{seen, fresh}
	apply.ConfirmedPartialIDs = []string{"seen", "fresh"}
	if result, err := s.ApplyBoard(ctx, apply); err != nil || result.Expired != 0 {
		t.Fatalf("partial pass: %+v %v", result, err)
	}
	var published, missed int
	var boardStayedOld bool
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM jobs.published_jobs),
		       (SELECT missed_runs FROM jobs.job_sources WHERE source_job_id='unseen'),
		       (SELECT last_ok_at < now()-interval '8 days' FROM jobs.boards WHERE id=$1)`, board).
		Scan(&published, &missed, &boardStayedOld); err != nil || published != 2 || missed != 1 || !boardStayedOld {
		t.Fatalf("published=%d unseen misses=%d board stayed old=%t: %v", published, missed, boardStayedOld, err)
	}
}

func TestLastCheckedBackfillIsReadOnlyThenPreservesLiveEvidence(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	apply := func() {
		t.Helper()
		_, err := s.ApplyBoard(ctx, ApplyInput{
			BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse",
			Postings: []Posting{sample("g1", "https://acme.example/job", "req")},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	apply()
	_, err = s.pool.Exec(ctx, `
		UPDATE jobs.boards SET last_ok_at=NULL;
		UPDATE jobs.job_sources SET last_seen_at=NULL, first_seen_at=now()-interval '10 days'`)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = s.EnsureBoard(ctx, "Acme", "acme.example", "workday", "", "unknown", "Careers", "wd1", true)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().AddDate(0, 0, -4).UTC().Truncate(time.Second)
	evidence := map[seed.ReportBoard]time.Time{{Platform: "greenhouse", Key: "acme"}: at}
	backfill := func(dry bool) []BackfillBoard {
		t.Helper()
		plan, err := s.BackfillLastChecked(ctx, evidence, dry)
		if err != nil || len(plan) != 2 {
			t.Fatalf("plan=%+v err=%v", plan, err)
		}
		return plan
	}
	if plan := backfill(true); !plan[0].LastOKAt.Equal(at) || plan[1].LastOKAt.Unix() != 0 {
		t.Fatalf("dry-run plan %+v", plan)
	}
	var last *time.Time
	if err := s.pool.QueryRow(ctx, "SELECT last_seen_at FROM jobs.job_sources").Scan(&last); err != nil || last != nil {
		t.Fatalf("dry run wrote source: %v, %v", last, err)
	}
	backfill(false)
	if err := s.pool.QueryRow(ctx, "SELECT last_checked_at FROM jobs.published_jobs").Scan(&last); err != nil || last == nil || !last.Equal(at) {
		t.Fatalf("backfill did not populate the view: %v, %v", last, err)
	}
	apply()
	if plan := backfill(false); plan[0].Evidence != "stored" || !plan[0].LastOKAt.After(at) {
		t.Fatalf("backfill reverted a live confirmation: %+v", plan)
	}
}

func TestMigration018ActivatesOnlyAfterCommittedBackfill(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	// A 017 database: 018 and the later migrations (023 replaces the 018 view)
	// run through Migrate below.
	installMigrationFixture(t, ctx, s, slices.DeleteFunc(names, func(name string) bool {
		return name >= "018"
	}))
	exec := func(sql string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`
		WITH company AS (
		    INSERT INTO jobs.companies (name, domain) VALUES ('Acme', 'acme.example') RETURNING id
		), boards AS (
		    INSERT INTO jobs.boards (company_id, platform, token)
		    SELECT id, 'greenhouse', token FROM company
		    CROSS JOIN unnest(ARRAY['two', 'four', 'eight', 'unknown']) AS board(token)
		    RETURNING id, token
		), listings AS (
		    INSERT INTO jobs.jobs (company_id, title, work_mode, job_type, country_codes, domains, description_hash, content_hash)
		    SELECT id, title, 'onsite', 'full-time', '{IN}', '{software_it}', '', ''
		    FROM company CROSS JOIN unnest(ARRAY['two', 'four', 'eight', 'unknown', 'no-source']) AS listing(title)
		    RETURNING id, title
		)
		INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, first_seen_at)
		SELECT j.id, b.id, j.title, '', now()-interval '10 days'
		FROM listings j JOIN boards b ON j.title=b.token`)
	checkFeed := func(want []string) {
		t.Helper()
		var browse, matching []string
		err := s.pool.QueryRow(ctx, `
			SELECT ARRAY(SELECT title FROM jobs.published_jobs ORDER BY title),
			       ARRAY(SELECT title FROM jobs.published_matching_jobs ORDER BY title)`).Scan(&browse, &matching)
		if err != nil || !slices.Equal(browse, want) || !slices.Equal(matching, want) {
			t.Fatalf("browse=%v matching=%v want=%v: %v", browse, matching, want, err)
		}
	}
	legacyFeed := []string{"eight", "four", "no-source", "two", "unknown"}
	checkFeed(legacyFeed)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	checkFeed(legacyFeed)

	var midnight time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT date_trunc('day', statement_timestamp(), 'Asia/Kolkata')`).Scan(&midnight); err != nil {
		t.Fatal(err)
	}
	evidence := map[seed.ReportBoard]time.Time{
		{Platform: "greenhouse", Key: "two"}:   midnight.AddDate(0, 0, -2),
		{Platform: "greenhouse", Key: "four"}:  midnight.AddDate(0, 0, -4),
		{Platform: "greenhouse", Key: "eight"}: midnight.AddDate(0, 0, -8),
	}
	if _, err := s.BackfillLastChecked(ctx, evidence, true); err != nil {
		t.Fatal(err)
	}
	checkFeed(legacyFeed)

	// Fail the final write after the board and source updates have run.
	exec(`ALTER TABLE jobs.last_checked_backfill ADD CONSTRAINT fixture_abort CHECK (NOT singleton)`)
	if _, err := s.BackfillLastChecked(ctx, evidence, false); err == nil {
		t.Fatal("backfill unexpectedly committed")
	}
	checkFeed(legacyFeed)
	var stamped int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(last_seen_at) FROM jobs.job_sources`).Scan(&stamped); err != nil || stamped != 0 {
		t.Fatalf("failed backfill left %d source timestamps: %v", stamped, err)
	}
	exec(`ALTER TABLE jobs.last_checked_backfill DROP CONSTRAINT fixture_abort`)

	if _, err := s.BackfillLastChecked(ctx, evidence, false); err != nil {
		t.Fatal(err)
	}
	checkFeed([]string{"four", "two"})
	for _, key := range []string{"two", "four"} {
		var at time.Time
		if err := s.pool.QueryRow(ctx, "SELECT last_checked_at FROM jobs.published_jobs WHERE title=$1", key).
			Scan(&at); err != nil || !at.Equal(evidence[seed.ReportBoard{Platform: "greenhouse", Key: key}]) {
			t.Fatalf("%s confirmation %v: %v", key, at, err)
		}
	}
	var stored int
	var unknown time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM jobs.jobs),
		       (SELECT last_seen_at FROM jobs.job_sources WHERE source_job_id='unknown')`).
		Scan(&stored, &unknown); err != nil || stored != len(legacyFeed) || unknown.Unix() != 0 {
		t.Fatalf("stored=%d unknown=%v: %v", stored, unknown, err)
	}
}

func TestWorkdaySourcesStayVisibleFourteenDays(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO jobs.last_checked_backfill DEFAULT VALUES`)
	// One job per (platform, age). Ages are whole IST calendar days: each source
	// was confirmed one hour into the IST day that many days before today.
	exec(`
		WITH company AS (
		    INSERT INTO jobs.companies (name, domain) VALUES ('Acme', 'acme.example') RETURNING id
		), boards AS (
		    INSERT INTO jobs.boards (company_id, platform, token, tenant, site, wd)
		    SELECT id, b.platform, b.token, b.tenant, b.site, b.wd FROM company CROSS JOIN (VALUES
		        ('greenhouse', 'acme', '', '', ''), ('workday', '', 'acme', 'External', 'wd1')
		    ) AS b(platform, token, tenant, site, wd)
		    RETURNING id, platform
		), ages AS (
		    SELECT age FROM unnest(ARRAY[6, 7, 8, 13, 14, 15]) AS a(age)
		), listings AS (
		    INSERT INTO jobs.jobs (company_id, title, work_mode, job_type, country_codes, domains, description_hash, content_hash)
		    SELECT company.id, b.platform || '-' || ages.age, 'onsite', 'full-time', '{IN}', '{software_it}', '', ''
		    FROM company CROSS JOIN boards AS b CROSS JOIN ages
		    RETURNING id, title
		)
		INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, last_seen_at)
		SELECT j.id, b.id, j.title, '',
		       date_trunc('day', statement_timestamp(), 'Asia/Kolkata')
		           - make_interval(days => split_part(j.title, '-', 2)::int) + interval '1 hour'
		FROM listings AS j JOIN boards AS b ON split_part(j.title, '-', 1) = b.platform`)
	visible := func() []string {
		t.Helper()
		var browse, matching []string
		if err := s.pool.QueryRow(ctx, `
			SELECT ARRAY(SELECT title FROM jobs.published_jobs ORDER BY title),
			       ARRAY(SELECT title FROM jobs.published_matching_jobs ORDER BY title)`).Scan(&browse, &matching); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(browse, matching) {
			t.Fatalf("browse %v, matching %v", browse, matching)
		}
		return browse
	}
	want := []string{"greenhouse-6", "greenhouse-7", "workday-13", "workday-14", "workday-6", "workday-7", "workday-8"}
	if got := visible(); !slices.Equal(got, want) {
		t.Fatalf("visible %v, want %v", got, want)
	}

	// A job with sources on both systems shows the newest source still inside
	// its own window: a 9-day Greenhouse source no longer counts, a 12-day
	// Workday source does, and a fresh Greenhouse source wins over Workday.
	exec(`
		WITH company AS (SELECT id FROM jobs.companies WHERE domain = 'acme.example'),
		listing AS (
		    INSERT INTO jobs.jobs (company_id, title, work_mode, job_type, country_codes, domains, description_hash, content_hash)
		    SELECT id, 'both', 'onsite', 'full-time', '{IN}', '{software_it}', '', '' FROM company RETURNING id
		)
		INSERT INTO jobs.job_sources (job_id, board_id, source_job_id, content_hash, last_seen_at)
		SELECT listing.id, b.id, 'both', '',
		       date_trunc('day', statement_timestamp(), 'Asia/Kolkata')
		           - CASE b.platform WHEN 'workday' THEN interval '12 days' ELSE interval '9 days' END
		FROM listing CROSS JOIN jobs.boards AS b`)
	var checked, workdaySeen time.Time
	query := `
		SELECT (SELECT last_checked_at FROM jobs.published_jobs WHERE title = 'both'),
		       (SELECT s.last_seen_at FROM jobs.job_sources s JOIN jobs.boards b ON b.id = s.board_id
		         WHERE s.source_job_id = 'both' AND b.platform = $1)`
	if err := s.pool.QueryRow(ctx, query, "workday").Scan(&checked, &workdaySeen); err != nil || !checked.Equal(workdaySeen) {
		t.Fatalf("mixed job checked %v, workday source %v: %v", checked, workdaySeen, err)
	}
	exec(`UPDATE jobs.job_sources s SET last_seen_at = statement_timestamp() - interval '3 days'
		FROM jobs.boards b WHERE b.id = s.board_id AND s.source_job_id = 'both' AND b.platform = 'greenhouse'`)
	var greenhouseSeen time.Time
	if err := s.pool.QueryRow(ctx, query, "greenhouse").Scan(&checked, &greenhouseSeen); err != nil || !checked.Equal(greenhouseSeen) {
		t.Fatalf("mixed job checked %v, greenhouse source %v: %v", checked, greenhouseSeen, err)
	}
}

func TestPartialListVisibilityAndClosure(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	if _, err := s.BackfillLastChecked(ctx, nil, false); err != nil {
		t.Fatal(err)
	}
	company, board, err := s.EnsureBoard(ctx, "Fable", "fable.example", "greenhouse", "fable", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	in := ApplyInput{CompanyID: company, BoardID: board, Company: "Fable", Platform: "greenhouse", ETag: "test", Truncated: true}
	for _, id := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "empty"} {
		p := sample(id, "https://fable.example/job/"+id, id)
		p.ApplyNorm = p.ApplyURL
		p.Title += " " + id
		if id == "empty" {
			p.Plain = ""
		} else {
			in.ConfirmedPartialIDs = append(in.ConfirmedPartialIDs, id)
		}
		in.Postings = append(in.Postings, p)
	}
	apply := func() {
		t.Helper()
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	apply()
	var count int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.published_jobs").Scan(&count); err != nil || count != 9 {
		t.Fatalf("published=%d err=%v", count, err)
	}
	in.Postings = slices.Delete(in.Postings, 2, 3)
	in.ConfirmedPartialIDs = slices.Delete(in.ConfirmedPartialIDs, 2, 3)
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.job_sources SET last_seen_at='2000-01-01' WHERE last_seen_at IS NOT NULL"); err != nil {
		t.Fatal(err)
	}
	apply()
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources s JOIN jobs.boards b ON b.id=s.board_id
 WHERE missed_runs=0 AND last_status='truncated' AND last_ok_at IS NULL AND etag='' AND rules_version=''
 AND CASE source_job_id WHEN '3' THEN last_seen_at='2000-01-01' WHEN 'empty' THEN last_seen_at IS NULL ELSE last_seen_at=last_run_at END`).Scan(&count); err != nil || count != 10 {
		t.Fatalf("partial source state: %d %v", count, err)
	}
	in.Truncated = false
	apply()
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.boards SET last_ok_at='2001-01-01', rules_version='previous'"); err != nil {
		t.Fatal(err)
	}
	in.Truncated = true
	apply()
	var preserved bool
	if err := s.pool.QueryRow(ctx, `SELECT last_ok_at='2001-01-01' AND last_status='truncated' AND etag='' AND rules_version='previous' AND missed_runs=1
 FROM jobs.boards b JOIN jobs.job_sources s ON b.id=s.board_id WHERE source_job_id='3'`).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("last good pass or miss changed: %v", err)
	}
	in.Truncated = false
	apply()
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.job_sources WHERE source_job_id='3'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("remaining after two complete misses: %d %v", count, err)
	}
}
