package store

import (
	"context"
	"testing"
)

func TestPresentSourceDoesNotAccrueAbsence(t *testing.T) {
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
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{a, b}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Postings = []Posting{a}
	in.PresentSourceIDs = []string{"a", "b"}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var missed int
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 0 {
		t.Fatalf("present source accrued a miss: %d", missed)
	}
	in.PresentSourceIDs = []string{"a"}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'b'`).Scan(&missed); err != nil {
		t.Fatal(err)
	}
	if missed != 1 {
		t.Fatalf("genuine absence missed=%d", missed)
	}
}

func TestScopeUpdateUnpublishesWithoutDeleting(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("scope", "https://example.com/scope", "SCOPE")
	p.ApplyNorm = "https://example.com/scope"
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := s.pool.QueryRow(ctx, `SELECT job_id FROM jobs.job_sources WHERE source_job_id = 'scope'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	in.Postings = nil
	in.PresentSourceIDs = []string{"scope"}
	in.ScopeUpdates = []ScopeUpdate{{
		SourceJobID: "scope", RoleEvidence: []byte(`{"version":1,"decision":"drop","reason":"contrary_duties","evidence_strength":"contrary","primary":[],"co_primary":[],"secondary":[]}`),
	}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var domains []string
	var jobs, published, missed int
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, id).Scan(&domains); err != nil {
		t.Fatal(err)
	}
	if len(domains) != 0 {
		t.Fatalf("domains=%v", domains)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE id = $1`, id).Scan(&jobs); err != nil || jobs != 1 {
		t.Fatalf("jobs=%d err=%v", jobs, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = $1`, id).Scan(&published); err != nil || published != 0 {
		t.Fatalf("published=%d err=%v", published, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'scope'`).Scan(&missed); err != nil || missed != 0 {
		t.Fatalf("missed=%d err=%v", missed, err)
	}
}

func TestPublicationHoldPlanApplyRollback(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	kept := sample("held-keep", "https://example.com/held-keep", "KEEP")
	kept.ApplyNorm = "https://example.com/held-keep"
	clinical := sample("held-drop", "https://example.com/held-drop", "DROP")
	clinical.ApplyNorm = "https://example.com/held-drop"
	clinical.Title = "Consultant"
	clinical.Department = "Weekday's Client via platform"
	clinical.Plain = "Requirements\nProvide clinical consultation and bedside patient care.\n"
	clinical.HasPlain = true
	in := ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{kept, clinical}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for _, src := range []string{"held-keep", "held-drop"} {
		var id int64
		if err := s.pool.QueryRow(ctx, `SELECT job_id FROM jobs.job_sources WHERE source_job_id = $1`, src).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[src] = id
	}
	manifest := HoldManifest{BatchID: "synthetic-ci", Jobs: []HoldJob{
		{JobID: ids["held-keep"], Action: "hold", Reason: "synthetic hold without a label change"},
		{JobID: ids["held-drop"], Action: "hold", Reason: "synthetic clinical scope", Relabel: true},
	}}
	var before int64
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	plan, err := s.PlanPublicationHolds(ctx, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.DryRun || plan.Counts.Jobs != 2 || plan.Counts.Holds != 2 || plan.Counts.Relabels != 1 || plan.Counts.Sources != 2 || plan.Counts.Missing != 0 {
		t.Fatalf("plan %+v", plan)
	}
	var revision int64
	var holds int
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&revision); err != nil || revision != before {
		t.Fatalf("plan wrote revision %d", revision)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.publication_holds`).Scan(&holds); err != nil || holds != 0 {
		t.Fatalf("plan wrote holds=%d", holds)
	}
	for i := range manifest.Jobs {
		if !manifest.Jobs[i].Relabel {
			continue
		}
		for _, row := range plan.Jobs {
			if row.JobID == manifest.Jobs[i].JobID {
				after := row.After
				manifest.Jobs[i].After = &after
			}
		}
		if manifest.Jobs[i].After == nil || len(manifest.Jobs[i].After.Domains) != 0 {
			t.Fatalf("reviewed after %+v", manifest.Jobs[i].After)
		}
	}
	res, err := s.ApplyPublicationHolds(ctx, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied != 2 || res.Relabeled != 1 || res.Revision != before+1 {
		t.Fatalf("apply %+v", res)
	}
	var published int
	var domains []string
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = ANY($1)`, []int64{ids["held-keep"], ids["held-drop"]}).Scan(&published); err != nil || published != 0 {
		t.Fatalf("published=%d err=%v", published, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, ids["held-keep"]).Scan(&domains); err != nil || len(domains) != 1 {
		t.Fatalf("hold-only labels changed %v", domains)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, ids["held-drop"]).Scan(&domains); err != nil || len(domains) != 0 {
		t.Fatalf("relabel domains %v", domains)
	}
	again, err := s.ApplyPublicationHolds(ctx, manifest)
	if err != nil || again.Applied != 0 {
		t.Fatalf("reapply %+v %v", again, err)
	}
	rolled, err := s.RollbackPublicationHolds(ctx, manifest.BatchID)
	if err != nil || rolled.Released != 2 {
		t.Fatalf("rollback %+v %v", rolled, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = ANY($1)`, []int64{ids["held-keep"], ids["held-drop"]}).Scan(&published); err != nil || published != 2 {
		t.Fatalf("restored published=%d err=%v", published, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, ids["held-drop"]).Scan(&domains); err != nil || len(domains) != 1 || domains[0] != "software_it" {
		t.Fatalf("restored domains %v", domains)
	}
	var active int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.publication_holds WHERE active`).Scan(&active); err != nil || active != 0 {
		t.Fatalf("active=%d", active)
	}
	if _, err := s.pool.Exec(ctx, `DO $$ BEGIN IF to_regrole('naukri247_api') IS NULL THEN CREATE ROLE naukri247_api NOLOGIN; END IF; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `GRANT SELECT ON jobs.published_hold_revision TO naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var holdRead, revisionRead bool
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.publication_holds', 'SELECT')`).Scan(&holdRead); err != nil || holdRead {
		t.Fatalf("api can read holds: %v %v", holdRead, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.published_hold_revision', 'SELECT')`).Scan(&revisionRead); err != nil || !revisionRead {
		t.Fatalf("api revision grant %v %v", revisionRead, err)
	}
}
