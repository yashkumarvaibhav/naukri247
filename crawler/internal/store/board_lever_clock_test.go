package store

import (
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// 047 attaches the moved link before restoring discovery from the source.
// One microsecond either side of the creation clock stays on the same IST day.
func movedLeverClock(t *testing.T, four, earlier bool) *Store {
	t.Helper()
	s, _ := cutover047(t)
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	cutoverExec(t, s, leverBoundary)
	if four {
		cutoverExec(t, s, "DELETE FROM jobs.jobs WHERE id=5")
	}
	cutoverExec(t, s, `
		UPDATE jobs.jobs SET posted_at='2024-02-01 18:30:01Z',
			first_seen_at='2024-02-01 18:30:01.000001Z' WHERE id=9;
		INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,apply_url,
			content_hash,source_posted_at,first_seen_at,last_seen_at)
		SELECT 8,6,'moved',title,apply_url,content_hash,posted_at,
			posted_at-interval '1 microsecond',now() FROM jobs.jobs WHERE id=9`)
	if !earlier {
		cutoverExec(t, s, `
			UPDATE jobs.jobs SET first_seen_at=posted_at-interval '1 microsecond' WHERE id=9;
			UPDATE jobs.job_sources SET first_seen_at=source_posted_at WHERE board_id=6`)
	}
	cutoverExec(t, s, "UPDATE jobs.job_sources SET job_id=9 WHERE board_id=6")
	return s
}

const restoreLeverClock = `UPDATE jobs.jobs SET first_seen_at=(
	SELECT min(first_seen_at) FROM jobs.job_sources WHERE job_id=9) WHERE id=9`

func checkLeverClock(t *testing.T, s *Store, jobs int, valid, late bool) {
	t.Helper()
	want := jobs
	if !valid {
		want--
	}
	cluster := want == 5
	var votes, clusters, eligible int
	var intact bool
	err := s.pool.QueryRow(t.Context(), `
		SELECT (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02'),
			count(*) FILTER (WHERE d.creation_cluster),count(d.effective_posted_at),
			count(*)=$1 AND bool_and(j.date_fact IS NULL AND s.date_fact IS NULL
			AND d.first_seen_at=j.first_seen_at AND d.raw_posted_at=j.posted_at
			AND j.posted_at=s.source_posted_at AND q.posted_on='2024-02-01'
			AND NOT (d.after_first_seen OR d.approximate)
			AND d.date_value='2024-02-02' AND d.creation_cluster=$2
			AND d.date_source=CASE WHEN j.id=9 AND NOT $3 THEN 'legacy.posted_at' ELSE 'lever.createdAt' END
			AND d.posted_within_eligible=(NOT $2 AND (j.id<>9 OR NOT $4))
			AND d.freshness_eligible=d.posted_within_eligible AND d.newness_eligible=d.posted_within_eligible
			AND d.effective_posted_at IS NOT DISTINCT FROM CASE WHEN d.newness_eligible THEN j.posted_at END
			AND d.publication_instant IS NOT DISTINCT FROM CASE WHEN NOT $2 AND (j.id<>9 OR $3) THEN j.posted_at END)
		FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id
		JOIN jobs.job_search q ON q.job_id=j.id JOIN jobs.published_job_dates d ON d.id=j.id
		WHERE j.id BETWEEN 5 AND 9`, jobs, cluster, valid, late).Scan(&votes, &clusters, &eligible, &intact)
	if err != nil || votes != want || !intact {
		t.Errorf("want %d votes for %d jobs, got %d votes, %d clustered, %d eligible, intact=%t: %v",
			want, jobs, votes, clusters, eligible, intact, err)
	}
	for _, board := range []struct {
		id    int64
		token string
	}{{5, "primary"}, {6, "sibling"}} {
		b := seed.Board{Company: "Cutover", Domain: "cutover.test", Platform: platform.Lever, Token: board.token}
		rows, err := s.StoredPublication(t.Context(), b, board.id, 0, 1, false)
		if err != nil || len(rows) != 1 {
			t.Fatal(board.token, len(rows), err)
		}
		r := rows[0]
		creation := r.StoredFact != nil && r.StoredFact.Creation
		if creation != (board.id == 5 || valid) || r.CreationCluster != cluster ||
			(r.EffectiveKind == "online_since") != cluster || r.Eligible() ||
			(board.id == 6 && !valid && r.LegacyReview != "legacy.lever.unverified") {
			t.Errorf("%s preview id=%d creation=%t cluster=%t kind=%s review=%s",
				board.token, r.JobID, creation, r.CreationCluster, r.EffectiveKind, r.LegacyReview)
		}
	}
}

func TestLeverMoveDiscoveryOnly(t *testing.T) {
	for _, tc := range []struct {
		name    string
		jobs    int
		earlier bool
	}{
		{"four/earlier", 4, true}, {"four/tie", 4, false},
		{"five/earlier", 5, true}, {"five/tie", 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := movedLeverClock(t, tc.jobs == 4, tc.earlier)
			checkLeverClock(t, s, tc.jobs, tc.earlier, !tc.earlier)
			cutoverExec(t, s, restoreLeverClock)
			checkLeverClock(t, s, tc.jobs, !tc.earlier, tc.earlier)
			if err := s.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			cutoverExec(t, s, restoreLeverClock)
			checkLeverClock(t, s, tc.jobs, !tc.earlier, tc.earlier)
			var raw bool
			err := s.pool.QueryRow(t.Context(), `SELECT j.first_seen_at=s.first_seen_at
				AND j.posted_at='2024-02-01 18:30:01Z' AND s.source_posted_at=j.posted_at
				AND s.first_seen_at=CASE WHEN $1 THEN j.posted_at-interval '1 microsecond' ELSE j.posted_at END
				AND NOT EXISTS (SELECT FROM jobs.expired_creation_counts)
				FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id WHERE j.id=9`, tc.earlier).Scan(&raw)
			if err != nil || !raw {
				t.Fatal("move clocks or expiry credit", err)
			}
			cutoverExec(t, s, "DELETE FROM jobs.job_sources WHERE job_id=9; DELETE FROM jobs.jobs WHERE id=9")
			var credit int
			if err := s.pool.QueryRow(t.Context(), "SELECT coalesce(sum(expired),0) FROM jobs.expired_creation_counts").Scan(&credit); err != nil ||
				(credit != 0 && (tc.jobs == 4 || tc.earlier)) || (tc.jobs == 5 && !tc.earlier && credit != 1) {
				t.Errorf("unexpected expiry credit %d: %v", credit, err)
			}
			for id := 6; id <= 8; id++ {
				if tc.jobs == 5 && !tc.earlier {
					expectLegacy(t, s, id, "online_since", "2024-02-02", false, true)
				} else {
					expectLegacy(t, s, id, "posted", "2024-02-02", true, false)
				}
			}
		})
	}
}

func TestLeverMoveNonemptyURL(t *testing.T) {
	s := movedLeverClock(t, false, true)
	cutoverExec(t, s, "UPDATE jobs.job_sources SET apply_url='https://cutover.test/dev/other' WHERE job_id=9")
	checkLeverClock(t, s, 5, false, false)
	cutoverExec(t, s, restoreLeverClock)
	checkLeverClock(t, s, 5, false, true)
	cutoverExec(t, s, "UPDATE jobs.jobs SET first_seen_at=posted_at WHERE id=9")
	checkLeverClock(t, s, 5, false, false)
	cutoverExec(t, s, "UPDATE jobs.jobs SET apply_url='https://cutover.test/dev/other' WHERE id=9")
	checkLeverClock(t, s, 5, true, false)
	cutoverExec(t, s, "UPDATE jobs.jobs SET apply_url='https://cutover.test/dev/9' WHERE id=9")
	checkLeverClock(t, s, 5, false, false)
}
