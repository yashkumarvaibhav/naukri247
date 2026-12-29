package store

import (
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
