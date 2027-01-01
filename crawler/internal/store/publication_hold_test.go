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
		for _, row := range plan.Jobs {
			if row.JobID != manifest.Jobs[i].JobID {
				continue
			}
			basis := row.Basis
			manifest.Jobs[i].Basis = &basis
			if manifest.Jobs[i].Relabel || manifest.Jobs[i].Action == "relabel" {
				after := row.After
				manifest.Jobs[i].After = &after
				manifest.Jobs[i].Evidence = append([]byte(nil), row.Evidence...)
			}
		}
		if manifest.Jobs[i].Basis == nil || len(manifest.Jobs[i].Basis.SourceIDs) == 0 {
			t.Fatalf("basis %+v", manifest.Jobs[i].Basis)
		}
		if manifest.Jobs[i].Relabel && (manifest.Jobs[i].After == nil || len(manifest.Jobs[i].After.Domains) != 0 || len(manifest.Jobs[i].Evidence) == 0) {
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
	if err != nil || again.Applied != 0 || again.Revision != res.Revision {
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
	if _, err := s.pool.Exec(ctx, `GRANT SELECT ON jobs.published_hold_revision, jobs.published_role_evidence TO naukri247_api`); err != nil {
		t.Fatal(err)
	}
	var holdRead, revisionRead, evidenceRead, jobsRead bool
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.publication_holds', 'SELECT')`).Scan(&holdRead); err != nil || holdRead {
		t.Fatalf("api can read holds: %v %v", holdRead, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.published_hold_revision', 'SELECT')`).Scan(&revisionRead); err != nil || !revisionRead {
		t.Fatalf("api revision grant %v %v", revisionRead, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.published_role_evidence', 'SELECT')`).Scan(&evidenceRead); err != nil || !evidenceRead {
		t.Fatalf("api evidence grant %v %v", evidenceRead, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT has_table_privilege('naukri247_api', 'jobs.jobs', 'SELECT')`).Scan(&jobsRead); err != nil || jobsRead {
		t.Fatalf("api can read jobs: %v %v", jobsRead, err)
	}
}

func TestRelabelStaysPublishedAndRejectsAStaleBasis(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardID, err := s.EnsureBoard(ctx, "Intel", "intel.test", "greenhouse", "intel", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("intel", "https://example.com/intel", "SOC")
	p.ApplyNorm = "https://example.com/intel"
	p.Title = "SOC Functional Validation"
	p.Department = "Engineering"
	p.Plain = "Requirements\nC, C++, and Python.\n"
	p.HasPlain = true
	p.Domains = []string{"software_it"}
	p.Subdomains = []string{"software_general"}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Intel", Platform: "greenhouse", Postings: []Posting{p}}); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := s.pool.QueryRow(ctx, `SELECT job_id FROM jobs.job_sources WHERE source_job_id = 'intel'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	manifest := HoldManifest{BatchID: "intel-relabel", Jobs: []HoldJob{{
		JobID: id, Action: "relabel", Reason: "SOC functional validation is chips work",
	}}}
	plan, err := s.PlanPublicationHolds(ctx, manifest)
	if err != nil || len(plan.Jobs) != 1 || plan.Counts.Holds != 0 || plan.Counts.Relabels != 1 {
		t.Fatalf("plan %+v %v", plan, err)
	}
	row := plan.Jobs[0]
	if len(row.SourceIDs) != 1 || row.Before.JobType == "" || len(row.After.Domains) == 0 {
		t.Fatalf("preview %+v", row)
	}
	basis := row.Basis
	after := row.After
	manifest.Jobs[0].Basis = &basis
	manifest.Jobs[0].After = &after
	manifest.Jobs[0].Evidence = append([]byte(nil), row.Evidence...)
	var before int64
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	var legacyBefore string
	if err := s.pool.QueryRow(ctx, `
		SELECT role_evidence->>'legacy_flat' FROM jobs.published_role_evidence WHERE id = $1`, id).Scan(&legacyBefore); err != nil || legacyBefore != "true" {
		t.Fatalf("legacy evidence %s %v", legacyBefore, err)
	}
	res, err := s.ApplyPublicationHolds(ctx, manifest)
	if err != nil || res.Relabeled != 1 || res.Applied != 0 || res.Revision != before+1 {
		t.Fatalf("apply %+v %v", res, err)
	}
	var published int
	var domains, subs []string
	var legacy string
	var primary string
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = $1`, id).Scan(&published); err != nil || published != 1 {
		t.Fatalf("published=%d err=%v", published, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains, subdomains FROM jobs.jobs WHERE id = $1`, id).Scan(&domains, &subs); err != nil || len(domains) != 1 || domains[0] != "hardware_electronics" || len(subs) != 1 || subs[0] != "post_silicon_validation" {
		t.Fatalf("labels %v %v", domains, subs)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT role_evidence->>'legacy_flat', role_evidence#>>'{primary,0,id}'
		FROM jobs.published_role_evidence WHERE id = $1`, id).Scan(&legacy, &primary); err != nil || legacy != "false" || primary != "post_silicon_validation" {
		t.Fatalf("evidence legacy=%s primary=%s err=%v", legacy, primary, err)
	}
	again, err := s.ApplyPublicationHolds(ctx, manifest)
	if err != nil || again.Relabeled != 0 || again.Revision != res.Revision {
		t.Fatalf("retry %+v %v", again, err)
	}
	rolled, err := s.RollbackPublicationHolds(ctx, manifest.BatchID)
	if err != nil || rolled.Released != 1 {
		t.Fatalf("rollback %+v %v", rolled, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, id).Scan(&domains); err != nil || len(domains) != 1 || domains[0] != "software_it" {
		t.Fatalf("restored %v", domains)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = $1`, id).Scan(&published); err != nil || published != 1 {
		t.Fatalf("restored published=%d", published)
	}
	var sources int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources WHERE job_id = $1`, id).Scan(&sources); err != nil || sources != 1 {
		t.Fatalf("sources=%d", sources)
	}
	stale := manifest
	stale.BatchID = "intel-stale"
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET title = 'Changed title' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	var rev int64
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyPublicationHolds(ctx, stale); err == nil {
		t.Fatal("stale apply wrote")
	}
	var revAfter int64
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&revAfter); err != nil || revAfter != rev {
		t.Fatalf("stale bumped %d -> %d", rev, revAfter)
	}
}

func TestDedupedScopeAndRepeatDoNotChurn(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardA, err := s.EnsureBoard(ctx, "Acme", "acme.test", "greenhouse", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	_, boardB, err := s.EnsureBoard(ctx, "Acme", "acme.test", "lever", "acme", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	keep := sample("keep", "https://example.com/shared", "SHARED")
	keep.ApplyNorm = "https://example.com/shared"
	other := keep
	other.SourceJobID = "drop"
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardA, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{keep}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Acme", Platform: "lever", Postings: []Posting{other}}); err != nil {
		t.Fatal(err)
	}
	var id int64
	var revision int64
	if err := s.pool.QueryRow(ctx, `SELECT job_id FROM jobs.job_sources WHERE source_job_id = 'keep'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	drop := scopeDrop("drop")
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Acme", Platform: "lever", PresentSourceIDs: []string{"drop"}, ScopeUpdates: []ScopeUpdate{drop}}); err != nil {
		t.Fatal(err)
	}
	var domains []string
	var published, sources, missed int
	var updated string
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, id).Scan(&domains); err != nil || len(domains) != 1 {
		t.Fatalf("drop hid the keep %v %v", domains, err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.published_jobs WHERE id = $1`, id).Scan(&published); err != nil || published != 1 {
		t.Fatalf("published=%d", published)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources WHERE job_id = $1`, id).Scan(&sources); err != nil || sources != 2 {
		t.Fatalf("sources=%d", sources)
	}
	if err := s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE source_job_id = 'drop'`).Scan(&missed); err != nil || missed != 0 {
		t.Fatalf("missed=%d", missed)
	}
	var afterDrop int64
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&afterDrop); err != nil || afterDrop != revision {
		t.Fatalf("rejection bumped %d -> %d", revision, afterDrop)
	}
	if err := s.pool.QueryRow(ctx, `SELECT updated_at::text FROM jobs.jobs WHERE id = $1`, id).Scan(&updated); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Acme", Platform: "lever", PresentSourceIDs: []string{"drop"}, ScopeUpdates: []ScopeUpdate{drop}}); err != nil {
		t.Fatal(err)
	}
	var updatedAgain string
	var revisionAgain int64
	if err := s.pool.QueryRow(ctx, `SELECT updated_at::text, (SELECT revision FROM jobs.publication_hold_state) FROM jobs.jobs WHERE id = $1`, id).Scan(&updatedAgain, &revisionAgain); err != nil {
		t.Fatal(err)
	}
	if updatedAgain != updated || revisionAgain != afterDrop {
		t.Fatalf("repeat rewrote %s -> %s revision %d -> %d", updated, updatedAgain, afterDrop, revisionAgain)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Acme", Platform: "lever", NotModified: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT revision FROM jobs.publication_hold_state`).Scan(&revisionAgain); err != nil || revisionAgain != afterDrop {
		t.Fatalf("304 bumped %d", revisionAgain)
	}
	company2, boardC, err := s.EnsureBoard(ctx, "Beta", "beta.test", "greenhouse", "beta", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	_, boardD, err := s.EnsureBoard(ctx, "Beta", "beta.test", "lever", "beta", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	first := sample("first", "https://example.com/beta", "BETA")
	first.ApplyNorm = "https://example.com/beta"
	second := first
	second.SourceJobID = "second"
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardC, CompanyID: company2, Company: "Beta", Platform: "greenhouse", Postings: []Posting{first}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardD, CompanyID: company2, Company: "Beta", Platform: "lever", Postings: []Posting{second}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardC, CompanyID: company2, Company: "Beta", Platform: "greenhouse", PresentSourceIDs: []string{"first"}, ScopeUpdates: []ScopeUpdate{scopeDrop("first")}}); err != nil {
		t.Fatal(err)
	}
	var betaDomains []string
	if err := s.pool.QueryRow(ctx, `SELECT j.domains FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id = j.id WHERE s.source_job_id = 'second'`).Scan(&betaDomains); err != nil || len(betaDomains) != 1 {
		t.Fatalf("opposite order %v %v", betaDomains, err)
	}
	keepDrop := scopeDrop("keep")
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardA, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", PresentSourceIDs: []string{"keep"}, ScopeUpdates: []ScopeUpdate{keepDrop}}); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT domains FROM jobs.jobs WHERE id = $1`, id).Scan(&domains); err != nil || len(domains) != 0 {
		t.Fatalf("both rejected domains %v", domains)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs WHERE id = $1`, id).Scan(&sources); err != nil || sources != 1 {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.job_sources WHERE job_id = $1`, id).Scan(&sources); err != nil || sources != 2 {
		t.Fatalf("sources after both drops %d", sources)
	}
}

func TestLastSourceDisappearanceStillExpires(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	companyID, boardA, err := s.EnsureBoard(ctx, "Gamma", "gamma.test", "greenhouse", "gamma", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	_, boardB, err := s.EnsureBoard(ctx, "Gamma", "gamma.test", "lever", "gamma", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	only := sample("only", "https://example.com/only", "ONLY")
	only.ApplyNorm = "https://example.com/only"
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardA, CompanyID: companyID, Company: "Gamma", Platform: "greenhouse", Postings: []Posting{only}}); err != nil {
		t.Fatal(err)
	}
	gone := ApplyInput{BoardID: boardA, CompanyID: companyID, Company: "Gamma", Platform: "greenhouse"}
	if _, err := s.ApplyBoard(ctx, gone); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, gone); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id = j.id WHERE s.source_job_id = 'only'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("last source still present %d %v", left, err)
	}
	keep := sample("keeper", "https://example.com/gamma", "GAMMA")
	keep.ApplyNorm = "https://example.com/gamma"
	other := keep
	other.SourceJobID = "reject"
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardA, CompanyID: companyID, Company: "Gamma", Platform: "greenhouse", Postings: []Posting{keep}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Gamma", Platform: "lever", Postings: []Posting{other}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardB, CompanyID: companyID, Company: "Gamma", Platform: "lever", PresentSourceIDs: []string{"reject"}, ScopeUpdates: []ScopeUpdate{scopeDrop("reject")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, gone); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyBoard(ctx, gone); err != nil {
		t.Fatal(err)
	}
	var domains []string
	var published, sources int
	if err := s.pool.QueryRow(ctx, `
		SELECT j.domains FROM jobs.jobs j
		JOIN jobs.job_sources s ON s.job_id = j.id
		WHERE s.source_job_id = 'reject'`).Scan(&domains); err != nil || len(domains) != 0 {
		t.Fatalf("survivor domains %v %v", domains, err)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM jobs.published_jobs p
		JOIN jobs.job_sources s ON s.job_id = p.id
		WHERE s.source_job_id = 'reject'`).Scan(&published); err != nil || published != 0 {
		t.Fatalf("survivor published=%d", published)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM jobs.job_sources s
		JOIN jobs.job_sources keeper ON keeper.job_id = s.job_id
		WHERE s.source_job_id = 'reject'`).Scan(&sources); err != nil || sources != 1 {
		t.Fatalf("survivor sources=%d %v", sources, err)
	}
}

func scopeDrop(id string) ScopeUpdate {
	return ScopeUpdate{
		SourceJobID:  id,
		RoleEvidence: []byte(`{"version":1,"decision":"drop","reason":"contrary_duties","evidence_strength":"contrary","primary":[],"co_primary":[],"secondary":[]}`),
	}
}

func TestReopenIdenticalPosting(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	company, board, err := s.EnsureBoard(ctx, "Lilac", "lilac.test", "greenhouse", "lilac", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://example.com/one", "ONE")
	p.ListSignature = "original"
	open := ApplyInput{BoardID: board, CompanyID: company, Company: "Lilac", Platform: "greenhouse", Postings: []Posting{p}}
	shut := open
	shut.Postings = nil
	shut.PresentSourceIDs = []string{"one"}
	shut.ScopeUpdates = []ScopeUpdate{{SourceJobID: "one", RoleEvidence: []byte(`{"reason":"closed"}`)}}
	var original int64
	for i, in := range []ApplyInput{open, shut, shut, open} {
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		var id int64
		var visible bool
		if err := s.pool.QueryRow(ctx, `SELECT j.id, cardinality(j.domains)>0 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id WHERE s.board_id=$1`, board).Scan(&id, &visible); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			original = id
		}
		if id != original || visible != (i == 0 || i == 3) {
			t.Fatalf("step %d id=%d visible=%v", i, id, visible)
		}
	}
}
