package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func TestLegacyLeverApply(t *testing.T) {
	for _, scenario := range []string{"together", "content-change", "split", "agree", "original"} {
		t.Run(scenario, func(t *testing.T) {
			s, _ := cutover047(t)
			cutoverExec(t, s, leverBoundary+";"+leverMatch+";"+leverConflict)
			if scenario == "agree" {
				cutoverExec(t, s, "UPDATE jobs.job_sources SET source_posted_at='2024-02-01 18:30Z' WHERE board_id=6")
			}
			if err := s.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			in := ApplyInput{CompanyID: 1, Company: "Cutover", BoardID: 5, Platform: platform.Lever, Truncated: true}
			p := sample("main-9", "https://cutover.test/dev/9", "")
			p.Title, p.ApplyNorm = "Developer 9", p.ApplyURL
			p = cleanPosting(p)
			// Make the normal hash fast path real, including the installed skill IDs.
			_, digest, skills := s.materialize(p, nil)
			sum := hashPosting(p, digest, skills)
			for _, q := range []string{"UPDATE jobs.jobs SET content_hash=$1 WHERE id=9", "UPDATE jobs.job_sources SET content_hash=$1 WHERE job_id=9"} {
				if _, err := s.pool.Exec(t.Context(), q, sum); err != nil {
					t.Fatal(err)
				}
			}
			want := 4
			if scenario == "agree" {
				want = 5
			}
			leverVotes(t, s, want)
			switch scenario {
			case "split":
				in.BoardID = 6
				p.SourceJobID, p.Title, p.ApplyURL, p.ApplyNorm = "second", "A separate role", "https://cutover.test/other", "https://cutover.test/other"
			case "content-change":
				p.Plain += " Additional duties."
			case "original":
				var proof platform.Posting
				proof.OfferDate("original.firstPublishedAt", "2024-02-01T18:30:00Z")
				p.PostedAt, p.DateFact = proof.PostedAt, proof.ResolveDate(time.Time{})
			}
			for i := 0; i < 2; i++ {
				r := applyQuill(t, s, in, p)
				if (r.New == 1) != (scenario == "split" && i == 0) || r.Merged != 0 {
					t.Fatal("unexpected partition", r)
				}
				t.Logf("pass=%d new=%d %s", i, r.New, cutoverText(t, s, `SELECT jsonb_build_array(
					(SELECT count(*) FROM jobs.job_sources WHERE job_id=9),date_source,date_precision,creation_cluster,
					(SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02'))::text
					FROM jobs.published_job_dates WHERE id=9`))
				switch scenario {
				case "split":
					requireWriterState(t, s, `SELECT count(*)=1 AND bool_and(s.job_id<>9 AND s.first_seen_at=j.first_seen_at AND
						j.posted_at=s.source_posted_at AND j.posted_at='2024-02-01 18:30:00.001Z')
						FROM jobs.job_sources s JOIN jobs.jobs j ON j.id=s.job_id WHERE s.board_id=6`)
					requireWriterState(t, s, `SELECT creation_cluster AND NOT newness_eligible AND date_source='lever.createdAt'
						FROM jobs.published_job_dates WHERE id=9`)
				case "original":
					requireWriterState(t, s, `SELECT date_source='original.firstPublishedAt' AND publication_instant=raw_posted_at
						AND newness_eligible AND freshness_eligible AND NOT creation_cluster
						AND (SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02')=4
						FROM jobs.published_job_dates WHERE id=9`)
				default:
					requireWriterState(t, s, "SELECT count(*)=2 FROM jobs.job_sources WHERE job_id=9")
					leverVotes(t, s, want)
				}
			}
		})
	}
}

// A folded source has its own discovery. Apply first validates against the
// old canonical clock, inserts the new job, then restores the moved clock.
func TestLiveCreationSplitClock(t *testing.T) {
	for _, peers := range []int{3, 4, 5} {
		for _, late := range []bool{true, false} {
			t.Run(fmt.Sprintf("peers%d/late%t", peers, late), func(t *testing.T) {
				s, _ := cutover047(t)
				cutoverExec(t, s, leverBoundary)
				switch peers {
				case 3:
					cutoverExec(t, s, "DELETE FROM jobs.jobs WHERE id IN (5,9)")
				case 4:
					cutoverExec(t, s, "DELETE FROM jobs.jobs WHERE id=9")
				case 5:
					cutoverExec(t, s, leverMatch)
				}
				clock := "2024-02-01 18:30:01Z"
				if late {
					clock = "2024-02-01 18:30:00.999999Z"
				}
				if _, err := s.pool.Exec(t.Context(), `INSERT INTO jobs.job_sources(job_id,board_id,source_job_id,source_title,content_hash,first_seen_at,last_seen_at)
					VALUES(8,6,'moving','Developer 8','x',$1::text::timestamptz,now())`, clock); err != nil {
					t.Fatal(err)
				}
				if err := s.Migrate(t.Context()); err != nil {
					t.Fatal(err)
				}
				in := ApplyInput{CompanyID: 1, Company: "Cutover", BoardID: 6, Platform: platform.Lever}
				p := sample("moving", "https://cutover.test/moved", "")
				p.Title, p.ApplyNorm = "Other Engineer", p.ApplyURL
				var proof platform.Posting
				proof.OfferDate("lever.createdAt", "2024-02-01T18:30:01Z")
				p.PostedAt, p.DateFact = proof.PostedAt, proof.ResolveDate(time.Time{})
				if p.DateFact == nil || !p.DateFact.Creation {
					t.Fatal("missing input proof")
				}
				if r := applyQuill(t, s, in, p); r.New != 1 {
					t.Fatal("expected split", r)
				}
				want := peers
				if !late {
					want++
				}
				var votes, clustered, eligible int
				var intact bool
				err := s.pool.QueryRow(t.Context(), `SELECT
					(SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02'),
					count(*) FILTER(WHERE d.creation_cluster),count(d.effective_posted_at),
					count(*)=$1 AND bool_and(d.freshness_eligible=d.newness_eligible AND d.posted_within_eligible=d.freshness_eligible
						AND d.freshness_eligible=(d.effective_posted_at IS NOT NULL) AND NOT d.after_first_seen
						AND d.first_seen_at=s.first_seen_at AND d.raw_posted_at=s.source_posted_at
						AND (s.board_id<>6 OR (d.first_seen_at=$2::text::timestamptz AND d.raw_posted_at='2024-02-01 18:30:01Z'
							AND d.date_precision='instant' AND d.freshness_eligible=$3 AND d.creation_cluster=$4)))
					FROM jobs.published_job_dates d JOIN jobs.job_sources s ON s.job_id=d.id WHERE s.board_id IN (5,6)`,
					peers+1, clock, !late && want < 5, !late && want >= 5).Scan(&votes, &clustered, &eligible, &intact)
				wantCluster, wantEligible := 0, want
				if want >= 5 {
					wantCluster, wantEligible = want, 0
				}
				if err != nil || !intact || votes != want || clustered != wantCluster || eligible != wantEligible {
					t.Errorf("want votes/cluster/eligible %d/%d/%d got %d/%d/%d intact=%t err=%v", want, wantCluster, wantEligible, votes, clustered, eligible, intact, err)
				}
				b := seed.Board{Company: "Cutover", Domain: "cutover.test", Platform: platform.Lever, Token: "sibling"}
				rows, err := s.StoredPublication(t.Context(), b, 6, 0, 1, false)
				if err != nil || len(rows) != 1 || rows[0].CreationCluster != (!late && want >= 5) {
					t.Errorf("moved source preview disagrees with discovery: %v %v", rows, err)
				}
				s.SetPreDeleteHook(func(context.Context, []Snapshot) error { return nil })
				if a, b := applyQuill(t, s, in), applyQuill(t, s, in); a.Expired != 0 || b.Expired != 1 {
					t.Fatal("expiry", a, b)
				}
				var credit int
				wantCredit := 0
				if !late && want >= 5 {
					wantCredit = 1
				}
				err = s.pool.QueryRow(t.Context(), `SELECT coalesce(sum(expired),0),
					(SELECT votes FROM jobs.creation_day_counts WHERE company_id=1 AND creation_day='2024-02-02')
					FROM jobs.expired_creation_counts`).Scan(&credit, &votes)
				if err != nil || credit != wantCredit || votes != peers+wantCredit {
					t.Errorf("expiry credit=%d votes=%d want credit=%d peers=%d err=%v", credit, votes, wantCredit, peers, err)
				}
			})
		}
	}
}
