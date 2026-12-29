package store

import (
	"context"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// Four proven creations and a fifth job with two Lever links. Both clocks
// fall on the same India day and both are valid millisecond values.
const leverBoundary = `
	INSERT INTO jobs.boards(company_id,platform,token) VALUES
		(1,'lever','primary'),(1,'lever','sibling');
	INSERT INTO jobs.jobs(company_id,title,work_mode,job_type,country_codes,domains,subdomains,
		content_hash,description_hash,posted_at,first_seen_at,apply_url)
	SELECT 1,'Developer '||i,'hybrid','full-time','{IN}','{software_it}','{backend}',
		'x','x','2024-02-01 18:30Z','2024-05-01 18:30Z','https://cutover.test/dev/'||i
	FROM generate_series(5,9) i ORDER BY i;
	INSERT INTO jobs.job_search(job_id,subdomains,job_type,work_mode,fresher_friendly,posted_on)
	SELECT id,subdomains,job_type,work_mode,false,'2024-02-01' FROM jobs.jobs WHERE id>=5;
	INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
		content_hash,source_posted_at,first_seen_at,last_seen_at)
	SELECT id,5,'main-'||id,title,apply_url,content_hash,posted_at,first_seen_at,now()
	FROM jobs.jobs WHERE id BETWEEN 5 AND 8 ORDER BY id`

const leverMatch = `
	INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
		content_hash,source_posted_at,first_seen_at,last_seen_at)
	SELECT id,5,'main-9',title,apply_url,content_hash,posted_at,first_seen_at,now()
	FROM jobs.jobs WHERE id=9`

const leverConflict = `
	INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
		content_hash,source_posted_at,first_seen_at,last_seen_at)
	SELECT id,6,'second',title,apply_url,content_hash,posted_at+interval '1 millisecond',first_seen_at,now()
	FROM jobs.jobs WHERE id=9`

func leverVotes(t *testing.T, s *Store, want int) {
	t.Helper()
	var votes, clustered, eligible int
	err := s.pool.QueryRow(t.Context(), `
		SELECT (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02'),
			count(*) FILTER (WHERE creation_cluster),count(effective_posted_at)
		FROM jobs.published_job_dates WHERE id BETWEEN 5 AND 9`).Scan(&votes, &clustered, &eligible)
	if err != nil || votes != want || (want == 4 && (clustered != 0 || eligible != 5)) ||
		(want == 5 && (clustered != 5 || eligible != 0)) {
		t.Errorf("want %d votes, got %d votes, %d clustered, %d eligible: %v", want, votes, clustered, eligible, err)
	}
	b := seed.Board{Company: "Cutover", Domain: "cutover.test", Platform: platform.Lever, Token: "primary"}
	rows, err := s.StoredPublication(t.Context(), b, 5, 0, 5, false)
	if err != nil || len(rows) != 5 {
		t.Fatal("Lever preview", len(rows), err)
	}
	kind := "posted"
	if want == 5 {
		kind = "online_since"
	}
	for _, r := range rows {
		creation := r.JobID != 9 || want == 5
		if (r.StoredFact != nil && r.StoredFact.Creation) != creation ||
			r.CreationCluster != (want == 5) || r.EffectiveKind != kind || r.Eligible() ||
			(r.JobID == 9 && !creation && (r.StoredFact != nil || r.LegacyReview != "legacy.lever.unverified")) {
			t.Errorf("preview id=%d fact=%v cluster=%t kind=%s review=%s status=%s",
				r.JobID, r.StoredFact, r.CreationCluster, r.EffectiveKind, r.LegacyReview, r.Status)
		}
	}
	requireWriterState(t, s, `SELECT count(*)=5 AND bool_and(j.date_fact IS NULL
		AND j.first_seen_at='2024-05-01 18:30Z' AND j.posted_at='2024-02-01 18:30Z'
		AND q.posted_on='2024-02-01' AND d.raw_posted_at=j.posted_at AND d.first_seen_at=j.first_seen_at
		AND d.date_value='2024-02-02' AND NOT (d.after_first_seen OR d.approximate)
		AND d.posted_within_eligible=(d.effective_posted_at IS NOT NULL)
		AND d.freshness_eligible=d.posted_within_eligible AND d.newness_eligible=d.posted_within_eligible
		AND d.effective_posted_at IS NOT DISTINCT FROM CASE WHEN NOT d.creation_cluster THEN j.posted_at END
		AND d.date_kind=CASE WHEN d.creation_cluster THEN 'online_since' ELSE 'posted' END
		AND d.date_source=CASE WHEN d.id=9 AND NOT d.creation_cluster THEN 'legacy.posted_at' ELSE 'lever.createdAt' END
		AND d.publication_instant IS NOT DISTINCT FROM CASE WHEN NOT d.creation_cluster AND d.id<>9 THEN j.posted_at END)
		FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id
		JOIN jobs.published_job_dates d ON d.id=j.id WHERE j.id BETWEEN 5 AND 9`)
}

func TestLeverSiblingCutoverOrder(t *testing.T) {
	for _, timing := range []string{"before", "after"} {
		for _, order := range []string{"match-first", "conflict-first"} {
			t.Run(timing+"/"+order, func(t *testing.T) {
				s, _ := cutover047(t)
				migrate := func() {
					t.Helper()
					if err := s.Migrate(t.Context()); err != nil {
						t.Fatal(err)
					}
				}
				if timing == "after" {
					migrate()
				}
				cutoverExec(t, s, leverBoundary)
				first, second := leverMatch, leverConflict
				if order == "conflict-first" {
					first, second = second, first
				}
				cutoverExec(t, s, first)
				if timing == "after" && order == "match-first" {
					leverVotes(t, s, 5)
				}
				cutoverExec(t, s, second)
				if timing == "before" {
					migrate()
				}
				for range 2 {
					leverVotes(t, s, 4)
					migrate()
				}
				requireWriterState(t, s, `SELECT count(*)=2 AND bool_and(date_fact IS NULL
					AND first_seen_at='2024-05-01 18:30Z'
					AND source_posted_at=CASE board_id WHEN 5 THEN '2024-02-01 18:30Z'::timestamptz
						ELSE '2024-02-01 18:30:00.001Z' END)
					FROM jobs.job_sources WHERE job_id=9`)
			})
		}
	}
}

func TestLeverSiblingEdits(t *testing.T) {
	s, _ := cutover047(t)
	cutoverExec(t, s, leverBoundary+";"+leverMatch+";"+leverConflict)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	leverVotes(t, s, 4)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_posted_at='2024-02-01 18:30Z' WHERE board_id=6`)
	leverVotes(t, s, 5)
	for _, edit := range []struct{ name, change, restore string }{
		{"different stamp", "source_posted_at=source_posted_at+interval '1 millisecond'", "source_posted_at='2024-02-01 18:30Z'"},
		{"missing stamp", "source_posted_at=NULL", "source_posted_at='2024-02-01 18:30Z'"},
		{"title", "source_title='Elsewhere'", "source_title='Developer 9'"},
		{"hash", "content_hash='y'", "content_hash='x'"},
		{"link", "apply_url=''", "apply_url='https://cutover.test/dev/9'"},
		{"key", "source_job_id=' '", "source_job_id='second'"},
	} {
		t.Run(edit.name, func(t *testing.T) {
			cutoverExec(t, s, "UPDATE jobs.job_sources SET "+edit.change+" WHERE board_id=6")
			leverVotes(t, s, 4)
			cutoverExec(t, s, "UPDATE jobs.job_sources SET "+edit.restore+" WHERE board_id=6")
			leverVotes(t, s, 5)
		})
	}
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.expired_creation_counts)")
}

func leverGuardFixture(t *testing.T) *Store {
	t.Helper()
	s, _ := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, leverBoundary+";"+leverMatch)
	leverVotes(t, s, 5)
	return s
}

func TestLeverSiblingRekeyAndExpiry(t *testing.T) {
	s := leverGuardFixture(t)
	cutoverExec(t, s, leverConflict)
	leverVotes(t, s, 4)
	// Move the conflicting source to another canonical job. Both sides
	// must change even though the total number of votes stays at four.
	cutoverExec(t, s, "UPDATE jobs.job_sources SET job_id=8,source_job_id='moved' WHERE board_id=6")
	requireWriterState(t, s, `SELECT count(*)=2 AND bool_and(
		(d.id=9 AND d.date_source='lever.createdAt' AND d.publication_instant=d.raw_posted_at)
		OR (d.id=8 AND d.date_source='legacy.posted_at' AND d.publication_instant IS NULL))
		FROM jobs.published_job_dates d WHERE d.id IN (8,9)`)
	cutoverExec(t, s, "UPDATE jobs.job_sources SET job_id=9,source_job_id='second' WHERE board_id=6")
	leverVotes(t, s, 4)
	// Removing a conflict lets the remaining matching link prove exactly
	// one vote. Neither that deletion nor a duplicate earns expiry credit.
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE board_id=6")
	leverVotes(t, s, 5)
	cutoverExec(t, s, leverConflict+"; UPDATE jobs.job_sources SET source_posted_at='2024-02-01 18:30Z' WHERE board_id=6")
	leverVotes(t, s, 5)
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE board_id=6")
	leverVotes(t, s, 5)
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.expired_creation_counts)")
	// cutover047 builds the owner store directly, without Open's hook.
	var departing []Snapshot
	s.SetPreDeleteHook(func(_ context.Context, snaps []Snapshot) error {
		departing = append(departing, snaps...)
		return nil
	})
	// Real expiry removes the last link before the canonical job.
	cutoverExec(t, s, "UPDATE jobs.job_sources SET missed_runs=1 WHERE job_id=9")
	result, err := s.ApplyBoard(t.Context(), ApplyInput{BoardID: 5, CompanyID: 1, Company: "Cutover",
		Platform: platform.Lever, NotModified: true})
	if err != nil || result.Expired != 1 {
		t.Fatal(result, err)
	}
	if len(departing) != 1 || departing[0].JobID != 9 {
		t.Fatalf("unexpected expiry snapshots: %v", departing)
	}
	requireWriterState(t, s, `SELECT (SELECT expired FROM jobs.expired_creation_counts
			WHERE company_id=1 AND creation_day='2024-02-02')=1
		AND (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02')=5
		AND NOT EXISTS (SELECT FROM jobs.jobs WHERE id=9)
		AND count(*)=4 AND bool_and(creation_cluster AND effective_posted_at IS NULL
			AND NOT (newness_eligible OR freshness_eligible OR posted_within_eligible))
		FROM jobs.published_job_dates WHERE id BETWEEN 5 AND 8`)
}

func TestLeverSiblingUndoAndRealPosting(t *testing.T) {
	s := leverGuardFixture(t)
	ctx := t.Context()
	b := seed.Board{Company: "Cutover", Domain: "cutover.test", Platform: platform.Lever, Token: "primary"}
	rows, err := s.PublicationWindow(ctx, b, 5, 8, 1)
	if err != nil || len(rows) != 1 || rows[0].JobID != 9 {
		t.Fatal(rows, err)
	}
	p := platform.Posting{SourceJobID: "main-9", Title: "Developer 9"}
	p.OfferDate("original.firstPublishedAt", "2024-02-01T18:30:00Z")
	rows[0].Assess(b.Platform, p)
	if err := s.PlanPublication(ctx, rows); err != nil || !rows[0].Eligible() || rows[0].CreationCluster {
		t.Fatal(rows, err)
	}
	if err := s.ApplyPublicationWindow(ctx, rows); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, leverConflict)
	expectLegacy(t, s, 5, "posted", "2024-02-02", true, false)
	requireWriterState(t, s, `SELECT date_source='original.firstPublishedAt' AND publication_instant=raw_posted_at
		AND newness_eligible AND freshness_eligible AND posted_within_eligible AND NOT creation_cluster
		FROM jobs.published_job_dates WHERE id=9`)
	if _, err := s.UndoPublication(ctx, 5, rows[0].BatchID); err == nil {
		t.Fatal("undo accepted a new sibling")
	}
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE board_id=6")
	for _, want := range []int{1, 0} {
		if n, err := s.UndoPublication(ctx, 5, rows[0].BatchID); err != nil || n != want {
			t.Fatal(n, err)
		}
	}
	leverVotes(t, s, 5)
	cutoverExec(t, s, leverConflict)
	leverVotes(t, s, 4)
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.expired_creation_counts)")
}

func TestLeverSiblingRiskAndIndependentProof(t *testing.T) {
	s := leverGuardFixture(t)
	cutoverExec(t, s, leverConflict+"; UPDATE jobs.job_sources SET board_id=4 WHERE board_id=6")
	expectLegacy(t, s, 9, "first_seen", "2024-05-02", false, false)
	expectLegacy(t, s, 5, "posted", "2024-02-02", true, false)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET board_id=1,source_posted_at='2024-02-01 18:30Z'
		WHERE source_job_id='second'`)
	expectLegacy(t, s, 9, "posted", "2024-02-02", true, false)
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE source_job_id='second'")
	requireWriterState(t, s, `SELECT date_source='legacy.posted_at' AND NOT creation_cluster AND newness_eligible
		AND (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02')=4
		FROM jobs.published_job_dates WHERE id=9`)
}

func TestLeverSiblingMissingAndLiveEvidence(t *testing.T) {
	s := leverGuardFixture(t)
	cutoverExec(t, s, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,content_hash,last_seen_at)
		VALUES (9,6,'bare','x',now())`)
	leverVotes(t, s, 4)
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE source_job_id='bare'")
	leverVotes(t, s, 5)
	cutoverExec(t, s, `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
		content_hash,source_posted_at,first_seen_at,last_seen_at,date_fact)
		SELECT id,6,'live',title,apply_url,content_hash,posted_at+interval '1 millisecond',first_seen_at,now(),
			'{"kind":"posted","source":"lever.createdAt","creation":true,"precision":"instant","date":"2024-02-02"}'
		FROM jobs.jobs WHERE id=9`)
	leverVotes(t, s, 4)
	cutoverExec(t, s, `UPDATE jobs.job_sources SET source_posted_at='2024-02-01 18:30Z',date_fact=date_fact
		WHERE source_job_id='live'`)
	leverVotes(t, s, 5)
	cutoverExec(t, s, "UPDATE jobs.jobs SET content_hash='different' WHERE id=9")
	leverVotes(t, s, 4)
	cutoverExec(t, s, "UPDATE jobs.jobs SET content_hash='x' WHERE id=9")
	leverVotes(t, s, 5)
	requireWriterState(t, s, `SELECT date_fact->>'source'='lever.createdAt' AND date_fact->>'creation'='true'
		FROM jobs.job_sources WHERE source_job_id='live'`)
}

func TestLeverConflictNoExpiryCredit(t *testing.T) {
	s := leverGuardFixture(t)
	cutoverExec(t, s, leverConflict)
	leverVotes(t, s, 4)
	cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE job_id=9; DELETE FROM jobs.jobs WHERE id=9")
	requireWriterState(t, s, `SELECT NOT EXISTS (SELECT FROM jobs.expired_creation_counts)
		AND (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02')=4
		AND count(*)=4 AND bool_and(NOT creation_cluster AND newness_eligible)
		FROM jobs.published_job_dates WHERE id BETWEEN 5 AND 8`)
}
