package store

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func writerFixture(t *testing.T) *Store {
	t.Helper()
	s, _ := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	legacyInsert(t, s)
	return s
}

func requireWriterState(t *testing.T, s *Store, query string) {
	t.Helper()
	var ok bool
	if err := s.pool.QueryRow(t.Context(), query).Scan(&ok); err != nil || !ok {
		t.Fatalf("writer state mismatch (%v) in %s", err, query)
	}
}

func TestCutoverInheritedEvidence(t *testing.T) {
	s := writerFixture(t)
	// An instant fact stores its India day, not the instant. Preserve a
	// deliberate same-day correction even if its JSON is byte-identical.
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET date_fact='{"kind":"posted","source":"original.first_published",
			"precision":"instant","date":"2024-02-02"}' WHERE id=6;
		UPDATE jobs.job_sources SET date_fact=(SELECT date_fact FROM jobs.jobs WHERE id=6) WHERE job_id=6;
		UPDATE jobs.jobs SET posted_at=posted_at+interval '1 second',date_fact=date_fact WHERE id=6;
		UPDATE jobs.job_sources SET source_posted_at=source_posted_at+interval '1 second',date_fact=date_fact WHERE job_id=6`)
	expectLegacy(t, s, 6, "posted", "2024-02-02", true, false)
	requireWriterState(t, s, `SELECT j.date_fact=s.date_fact AND d.date_source='original.first_published'
		AND d.publication_instant='2024-02-01 18:30:01Z'
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
		JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id=6`)

	// A 047 write omitting both facts must not carry either proof across
	// another one-microsecond change. The two clocks move independently.
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_posted_at=source_posted_at+interval '1 microsecond'
		WHERE job_id=6`)
	t.Run("source only", func(t *testing.T) {
		expectLegacy(t, s, 6, "posted", "2024-02-02", true, false)
		requireWriterState(t, s, `SELECT s.date_fact IS NULL AND j.date_fact IS NOT NULL
			AND s.source_posted_at=j.posted_at+interval '1 microsecond'
			FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id WHERE j.id=6`)
	})
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at=posted_at+interval '1 microsecond' WHERE id=6`)
	t.Run("canonical", func(t *testing.T) {
		expectLegacy(t, s, 6, "first_seen", "2024-05-02", false, false)
		requireWriterState(t, s, `SELECT j.date_fact IS NULL AND s.date_fact IS NULL
			AND s.source_posted_at=j.posted_at AND j.posted_at='2024-02-01 18:30:01.000001Z'
			AND j.first_seen_at=s.first_seen_at AND j.first_seen_at='2024-05-01 18:30Z'
			AND q.posted_on='2024-02-01' AND b.date_fact->>'kind'='first_seen'
			FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
			JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.job_date_basis b ON b.id=j.id WHERE j.id=6`)
	})
}

func TestCutoverSourceChanges(t *testing.T) {
	s := writerFixture(t)
	// Canonical-first write. Neither a missing source date nor an equal
	// stamp on another risky reader establishes independent publication.
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET posted_at='2024-03-01 12:00Z' WHERE id=8;
		UPDATE jobs.job_search SET posted_on='2024-03-01' WHERE job_id=8;
		UPDATE jobs.job_sources SET source_posted_at=NULL WHERE job_id=8;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
			content_hash,source_posted_at,last_seen_at)
		SELECT id,2,'edit',title,apply_url,content_hash,posted_at,now() FROM jobs.jobs WHERE id=8;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
			content_hash,source_posted_at,last_seen_at)
		SELECT id,1,'independent',title,apply_url,content_hash,posted_at+interval '1 microsecond',now()
		FROM jobs.jobs WHERE id=8`)
	withheld := func(t *testing.T) { expectLegacy(t, s, 8, "first_seen", "2024-05-02", false, false) }
	t.Run("near match", withheld)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_title='Different',source_posted_at='2024-03-01 12:00Z'
		WHERE source_job_id='independent'`)
	t.Run("wrong job", withheld)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_title='Engineer 8' WHERE source_job_id='independent'`)
	expectLegacy(t, s, 8, "posted", "2024-03-01", true, false)
	cutoverExec(t, s, `DELETE FROM jobs.job_sources WHERE source_job_id='independent'`)
	expectLegacy(t, s, 8, "posted", "2024-03-01", true, false)
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at='2024-03-01 12:00:01Z' WHERE id=8`)
	t.Run("proof bound to exact stamp", withheld)
	cutoverExec(t, s, `UPDATE jobs.jobs SET posted_at='2024-03-01 12:00Z' WHERE id=8`)
	expectLegacy(t, s, 8, "posted", "2024-03-01", true, false)
}

func TestCutoverWriterRecoveryUndo(t *testing.T) {
	s := writerFixture(t)
	ctx := t.Context()
	b := seed.Board{Company: "Cutover", Domain: "cutover.test", Platform: platform.Greenhouse, Token: "cutover"}
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET source_posted_at='2024-03-01 18:29Z' WHERE job_id=2;
		UPDATE jobs.jobs SET posted_at='2024-03-01 18:29Z' WHERE id=2;
		UPDATE jobs.job_search SET posted_on='2024-03-01' WHERE job_id=2`)
	window := func() []PublicationRow {
		t.Helper()
		rows, err := s.PublicationWindow(ctx, b, 2, 0, 2)
		if err != nil || len(rows) != 2 {
			t.Fatal(len(rows), err)
		}
		for _, r := range rows {
			if !excludedLegacy(r.StoredFact) || !excludedLegacy(r.SourceFact) ||
				r.rawJobFact != nil || r.rawSourceFact != nil || r.LegacyReview == "" {
				t.Fatalf("missing private exclusion for %d", r.JobID)
			}
		}
		return rows
	}
	rows := window()
	for i := range rows {
		r := &rows[i]
		p := platform.Posting{Title: r.title, SourceJobID: r.SourceJobID, ApplyURL: r.ApplyNorm}
		p.OfferDate("original.first_published", "2024-04-10")
		r.Assess(b.Platform, p)
		if !r.Eligible() {
			t.Fatal(r.Status)
		}
	}
	if err := s.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{2, 6} {
		expectLegacy(t, s, id, "posted", "2024-04-10", true, false)
	}
	// A 047 edit after recovery invalidates the entire undo batch. Let the
	// first row restore inside the statement before the second one fails.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE jobs.job_sources SET source_posted_at='2024-04-11' WHERE job_id=6;
		UPDATE jobs.jobs SET posted_at='2024-04-11' WHERE id=6;
		UPDATE jobs.job_search SET posted_on='2024-04-11' WHERE job_id=6;
		SAVEPOINT edited`); err != nil {
		t.Fatal(err)
	}
	var restored int
	err = tx.QueryRow(ctx, "SELECT jobs.undo_publication(2,$1)", rows[0].BatchID).Scan(&restored)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Message != "publication undo basis changed" {
		t.Fatalf("unexpected undo result: %d %v", restored, err)
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO edited"); err != nil {
		t.Fatal(err)
	}
	var intact bool
	err = tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs.publication_undo)=2
		AND (SELECT effective_posted_at='2024-04-10' FROM jobs.published_job_dates WHERE id=2)
		AND (SELECT raw_posted_at='2024-04-11' AND date_kind='first_seen' AND effective_posted_at IS NULL
			AND NOT (posted_within_eligible OR freshness_eligible OR newness_eligible)
			FROM jobs.published_job_dates WHERE id=6)`).Scan(&intact)
	if err != nil || !intact {
		t.Fatalf("partial undo or stale live proof: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{2, 0} {
		if n, err := s.UndoPublication(ctx, 2, rows[0].BatchID); err != nil || n != want {
			t.Fatal(n, err)
		}
	}
	window()
	for _, id := range []int{2, 6} {
		expectLegacy(t, s, id, "first_seen", "2024-05-02", false, false)
	}
	requireWriterState(t, s, `SELECT count(*)=2 AND bool_and(j.posted_at=s.source_posted_at
		AND j.posted_at=CASE j.id WHEN 2 THEN '2024-03-01 18:29Z'::timestamptz ELSE '2024-02-01 18:30Z' END
		AND q.posted_on=(j.posted_at AT TIME ZONE 'UTC')::date
		AND j.first_seen_at=s.first_seen_at AND j.first_seen_at='2024-05-01 18:30Z')
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
		JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id IN (2,6)`)
}

func TestCutoverWriterBetweenFileAndMarker(t *testing.T) {
	s, _ := cutover047(t)
	cutoverExec(t, s, `CREATE FUNCTION jobs.reject_marker() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'reject marker' USING ERRCODE='P0481'; END $$;
		CREATE TRIGGER reject_marker BEFORE INSERT ON jobs.schema_migrations
		FOR EACH ROW WHEN (NEW.version='048') EXECUTE FUNCTION jobs.reject_marker()`)
	expectCutoverFailure(t, s, "P0481", "reject marker")
	legacyInsert(t, s)
	checkCutoverDates(t, s, 5, "2024-02-01 18:30Z", "2024-02-02")
	before, history := cutoverText(t, s, cutoverRows), cutoverText(t, s, cutoverHistory)
	cutoverExec(t, s, "DROP FUNCTION jobs.reject_marker() CASCADE")
	for range 2 {
		if err := s.Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
		checkCutoverDates(t, s, 5, "2024-02-01 18:30Z", "2024-02-02")
		if cutoverText(t, s, cutoverRows) != before || cutoverText(t, s, cutoverHistory) != history {
			t.Fatal("marker retry changed interleaved writes or history")
		}
	}
}

func TestCutoverWriterSourceIdentity(t *testing.T) {
	s := writerFixture(t)
	// A confirmation link with no title, URL or stamp is not itself a
	// Greenhouse edit. A Workday history is suspect even without a stamp.
	cutoverExec(t, s, `
		DELETE FROM jobs.job_sources WHERE job_id=5;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		VALUES(5,2,'confirmation','x',now())`)
	expectLegacy(t, s, 5, "posted", "2024-02-02", true, false)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET board_id=4 WHERE job_id=5`)
	expectLegacy(t, s, 5, "first_seen", "2024-05-02", false, false)
	// The safe reader must match the company as well as key, title and exact stamp.
	cutoverExec(t, s, `
		INSERT INTO jobs.companies(name,domain) VALUES ('Elsewhere','elsewhere.test');
		INSERT INTO jobs.boards(company_id,platform,token) VALUES (2,'ashby','elsewhere');
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,content_hash,
			source_posted_at,last_seen_at)
		SELECT id,5,'unrelated',title,content_hash,posted_at,now() FROM jobs.jobs WHERE id=5`)
	expectLegacy(t, s, 5, "first_seen", "2024-05-02", false, false)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET board_id=1,source_job_id=' ' WHERE board_id=5`)
	expectLegacy(t, s, 5, "first_seen", "2024-05-02", false, false)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_job_id='matched' WHERE source_job_id=' '`)
	expectLegacy(t, s, 5, "posted", "2024-02-02", true, false)
	// Source proof belongs to the original board and key. Reassigning a
	// row cannot relabel an unproved Workday clock as an explicit instant.
	cutoverExec(t, s, `
		UPDATE jobs.job_sources SET date_fact='{"kind":"posted","source":"original.first_published",
			"precision":"instant","date":"2024-02-02"}' WHERE job_id=6;
		UPDATE jobs.job_sources SET board_id=4,source_job_id='moved' WHERE job_id=6`)
	requireWriterState(t, s, `SELECT s.date_fact IS NULL AND l.fact->>'source'='legacy.workday.postedOn'
		AND s.source_posted_at='2024-02-01 18:30Z' AND s.first_seen_at='2024-05-01 18:30Z'
		FROM jobs.job_sources s JOIN jobs.legacy_source_dates l ON l.source_id=s.id
		  AND l.board_id=s.board_id AND l.source_key=s.source_job_id AND l.stamp=s.source_posted_at
		WHERE s.job_id=6`)
	expectLegacy(t, s, 6, "first_seen", "2024-05-02", false, false)
}

func TestCutoverLiveCorroboration(t *testing.T) {
	s := writerFixture(t)
	cutoverExec(t, s, `
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,content_hash,
			source_posted_at,last_seen_at,date_fact)
		SELECT id,1,'other',title,content_hash,posted_at,now(),
			'{"kind":"posted","source":"relative","precision":"day","approximate":true}'
		FROM jobs.jobs WHERE id=7`)
	expectLegacy(t, s, 7, "first_seen", "2024-05-02", false, false)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET date_fact='{"kind":"posted","source":"ashby.publishedAt",
		"precision":"instant","date":"2024-02-02"}' WHERE source_job_id='other'`)
	expectLegacy(t, s, 7, "posted", "2024-02-02", true, false)
}
