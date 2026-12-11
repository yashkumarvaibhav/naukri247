package store

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRemoteRelabelBatchPreservesPublicationAndMetadata(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Remote fixture", "remote.test", "greenhouse", "remote-fixture", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	const remoteCount = 40
	postings := make([]Posting, 0, remoteCount+1)
	for i := range remoteCount {
		key := fmt.Sprintf("remote-%02d", i)
		p := sample(key, "https://remote.test/"+key, key)
		p.Title = "Backend Engineer Intern"
		p.ApplyNorm = p.ApplyURL
		p.Locations = []string{"Remote"}
		p.WorkMode, p.JobType = "remote", "contract"
		if i%2 == 0 {
			p.CountryCodes, p.RemoteScope = []string{"IN"}, "india"
		} else {
			p.CountryCodes, p.RemoteScope = []string{}, "worldwide"
		}
		postings = append(postings, p)
	}
	explicitHold := sample("hold", "https://remote.test/hold", "hold")
	explicitHold.Title = "Pharmacy Intern"
	explicitHold.ApplyNorm = explicitHold.ApplyURL
	postings = append(postings, explicitHold)
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Remote fixture", Platform: "greenhouse", Postings: postings,
	}); err != nil {
		t.Fatal(err)
	}

	preview, err := s.PreviewReclassify(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Dropped != 1 || preview.Relabeled != remoteCount ||
		strings.Count(preview.Format(), "location_would_change=false") != remoteCount ||
		!strings.Contains(preview.Format(), "relabel_location_changes=0\n") {
		t.Fatalf("unexpected preview\n%s", preview.Format())
	}
	manifest := preview.Manifests(time.Now())[0]
	plan, err := s.PlanPublicationHolds(ctx, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Counts.Relabels != remoteCount || plan.Counts.Holds != 1 {
		t.Fatalf("unexpected plan counts %+v", plan.Counts)
	}
	scopes := map[string]int{}
	var remoteIDs []int64
	lastRelabel := -1
	for i, row := range plan.Jobs {
		manifest.Jobs[i].Basis = &row.Basis
		if row.Action != "relabel" {
			continue
		}
		if row.LocationWouldChange || !sameHoldLocation(row.Before, row.After) || row.Before.WorkMode != "remote" ||
			row.Before.JobType != "contract" || row.After.JobType != row.Before.JobType {
			t.Fatalf("plan changed metadata for job %d: %+v", row.JobID, row)
		}
		scopes[row.Before.RemoteScope]++
		remoteIDs = append(remoteIDs, row.JobID)
		manifest.Jobs[i].After, manifest.Jobs[i].Evidence = &row.After, row.Evidence
		lastRelabel = i
	}
	if scopes["india"] != 20 || scopes["worldwide"] != 20 {
		t.Fatalf("incorrect fixture distribution %v", scopes)
	}

	snapshot := func() string {
		t.Helper()
		var value string
		if err := s.pool.QueryRow(ctx, `
			SELECT jsonb_build_array(
				(SELECT jsonb_agg(to_jsonb(j) ORDER BY j.id) FROM jobs.jobs j),
				(SELECT jsonb_agg(to_jsonb(j) ORDER BY j.job_id) FROM jobs.job_search j),
				(SELECT jsonb_agg(to_jsonb(h) ORDER BY h.job_id) FROM jobs.publication_holds h),
				(SELECT revision FROM jobs.publication_hold_state),
				(SELECT jsonb_build_array(last_value, is_called) FROM jobs.publication_holds_id_seq)
			)::text`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	before := snapshot()
	for _, tc := range []struct {
		name, want string
		edit       func(*HoldLabels)
	}{
		{"blanked location", "stored location", func(labels *HoldLabels) {
			labels.CountryCodes, labels.RemoteScope, labels.WorkMode = nil, "", "unknown"
		}},
		{"changed job type", "stored job type", func(labels *HoldLabels) { labels.JobType = "internship" }},
		{"published domain removed", "no publishable domain", func(labels *HoldLabels) { labels.Domains = []string{"obsolete"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := HoldManifest{BatchID: manifest.BatchID, Jobs: append([]HoldJob(nil), manifest.Jobs...)}
			after := *bad.Jobs[lastRelabel].After
			tc.edit(&after)
			bad.Jobs[lastRelabel].After = &after
			if _, err := s.ApplyPublicationHolds(ctx, bad); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected rejection for %s, got %v", tc.name, err)
			}
			if snapshot() != before {
				t.Fatal("rejected batch wrote catalog state")
			}
		})
	}

	result, err := s.ApplyPublicationHolds(ctx, manifest)
	if err != nil || result.Relabeled != remoteCount || result.Applied != 1 {
		t.Fatalf("apply %+v, err %v", result, err)
	}
	var published int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = ANY($1)`, remoteIDs).Scan(&published); err != nil || published != remoteCount {
		t.Fatalf("remote jobs published=%d, err=%v", published, err)
	}
	var copies int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM jobs.publication_holds h JOIN jobs.jobs j ON j.id = h.job_id
		WHERE h.batch_id = $1 AND h.kind = 'relabel'
		  AND j.locations = ARRAY['Remote']::text[]
		  AND j.subdomains = ARRAY['backend']::text[]
		  AND j.details->'role_evidence' IS NOT NULL
		  AND ROW(j.country_codes, j.remote_scope, j.location_unknown, j.work_mode, j.job_type)
		      IS NOT DISTINCT FROM ROW(h.before_country_codes, h.before_remote_scope, h.before_location_unknown, h.before_work_mode, h.before_job_type)
		  AND ROW(j.country_codes, j.remote_scope, j.location_unknown, j.work_mode, j.job_type)
		      IS NOT DISTINCT FROM ROW(h.after_country_codes, h.after_remote_scope, h.after_location_unknown, h.after_work_mode, h.after_job_type)
	`, manifest.BatchID).Scan(&copies); err != nil || copies != remoteCount {
		t.Fatalf("classification-only changes=%d, err=%v", copies, err)
	}

	// Simulate a later crawl for a current receipt and the old writer for
	// a legacy receipt. Rollback must preserve the former and repair the latter.
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET job_type = 'full-time' WHERE id = $1
	`, remoteIDs[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET country_codes = '{}', remote_scope = '', work_mode = 'unknown' WHERE id = $1
	`, remoteIDs[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.publication_holds SET after_country_codes = '{}', after_remote_scope = '', after_work_mode = 'unknown'
		WHERE batch_id = $1 AND job_id = $2
	`, manifest.BatchID, remoteIDs[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RollbackPublicationHolds(ctx, manifest.BatchID); err != nil {
		t.Fatal(err)
	}
	var jobType string
	if err := s.pool.QueryRow(ctx, `SELECT job_type FROM jobs.jobs WHERE id = $1`, remoteIDs[0]).Scan(&jobType); err != nil || jobType != "full-time" {
		t.Fatalf("rollback changed the later job type: %s, %v", jobType, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs`).Scan(&published); err != nil || published != remoteCount+1 {
		t.Fatalf("rollback restored %d published jobs, err=%v", published, err)
	}
}
