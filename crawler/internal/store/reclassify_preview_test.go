package store

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"
)

func TestReclassifyPreviewAndPlan(t *testing.T) {
	t.Run("mixed duties", checkMixedDuties)
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Preview", "preview.test", "greenhouse", "preview", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	body := "The enterprise platform applies Java, Terraform and Kubernetes in infrastructure spanning the entire customer fleet across many regions."
	var postings []Posting
	for i, title := range []string{"Operations Coordinator", "Backend Engineer", "ASIC Engineer", "Specialist"} {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://preview.test/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.Title = p.ApplyURL, title
		p.Plain = body + "\n\nThis posting is for " + title + "."
		if i == 0 {
			p.Plain += "\nResponsibilities\nProcess invoices and reconcile the general ledger."
		}
		if i == 3 {
			p.Plain = ""
		}
		postings = append(postings, p)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Preview", Platform: "greenhouse", Postings: postings,
	}); err != nil {
		t.Fatal(err)
	}
	cohort, err := s.LoadEmployerBoilerplate(ctx, company, board, []string{"3"})
	if err != nil {
		t.Fatal(err)
	}
	if cohort.Remove(body) != body {
		t.Fatal("the upcoming refresh was counted in its archived form")
	}
	cohort.Observe(body)
	if cohort.Remove(body) != "" {
		t.Fatal("unchanged listings on the same board did not supply employer evidence")
	}
	snapshot := func() string {
		t.Helper()
		var value string
		if err := s.pool.QueryRow(ctx, `
			SELECT jsonb_build_array(
				(SELECT jsonb_agg(to_jsonb(j) ORDER BY j.id) FROM jobs.jobs j),
				(SELECT jsonb_agg(to_jsonb(j) ORDER BY j.job_id) FROM jobs.job_search j),
				(SELECT jsonb_agg(to_jsonb(j) ORDER BY j.id) FROM jobs.job_sources j),
				(SELECT revision FROM jobs.publication_hold_state),
				(SELECT count(*) FROM jobs.publication_holds)
			)::text`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	before := snapshot()
	r, err := s.PreviewReclassify(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r.Dropped != 1 || r.Relabeled != 3 || r.before.jobs != 4 || r.after.jobs != 3 ||
		r.after.domains["hardware_electronics"] != 1 || r.after.causes["drop/contrary_duties"] != 1 || r.after.causes["insufficient_role_evidence"] != 1 {
		t.Fatalf("%+v\n%s", r, r.Format())
	}
	batches := r.Manifests(time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC))
	plan, err := s.PlanPublicationHolds(ctx, batches[0])
	if err != nil || plan.Counts.Holds != 1 || plan.Counts.Relabels != 3 || plan.Counts.Missing != 0 {
		t.Fatalf("plan %+v, %v", plan, err)
	}
	if plan.Jobs[0].Reason != "contrary_duties" || len(plan.Jobs[0].After.Domains) != 0 ||
		!sameSet(plan.Jobs[2].After.Subdomains, []string{"asic_digital_design"}) ||
		plan.Jobs[3].Action != "relabel" || !plan.Jobs[3].After.Unsure {
		t.Fatalf("plan differs from preview: %+v", plan.Jobs)
	}
	if before != snapshot() {
		t.Fatal("preview or plan changed the catalog")
	}
}

func TestReclassifyManifestsRespectPlanLimit(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	var p ReclassPreview
	empty := p.Manifests(now)
	if len(empty) != 1 || validateManifest(empty[0], false) != nil || validateManifest(empty[0], true) == nil {
		t.Fatalf("empty manifest %+v", empty)
	}
	for i := 1; i <= MaxPublicationHoldBatch+1; i++ {
		p.changes = append(p.changes, HoldJob{JobID: int64(i), Action: "hold", Reason: "excluded"})
	}
	batches := p.Manifests(now)
	if len(batches) != 2 || len(batches[0].Jobs) != MaxPublicationHoldBatch || len(batches[1].Jobs) != 1 ||
		batches[0].BatchID == batches[1].BatchID {
		t.Fatalf("batch count %d", len(batches))
	}
	for _, batch := range batches {
		if err := validateManifest(batch, false); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReextractReportsDictionaryChanges(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Skills", "skills.test", "greenhouse", "dictionary", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("skills", "https://skills.test/job", "SKILLS")
	p.ApplyNorm = p.ApplyURL
	p.Plain = "Requirements\nUnderstand how to support customer retention and cross-functional teams.\nExperience with Python."
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Skills", Platform: "greenhouse", Postings: []Posting{p},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs.jobs SET extraction_version=4, details=details ||
			'{"skills_required":{"value":["Python","Understand","Retention","Teams"]}}'`); err != nil {
		t.Fatal(err)
	}
	preview, err := s.Reextract(ctx, true, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	out := preview.FormatSkillChanges()
	for _, skill := range []string{"Understand", "Retention", "Teams"} {
		if !strings.Contains(out, fmt.Sprintf("skill=%q before_jobs=1 after_jobs=0", skill)) {
			t.Errorf("missing removal of %s:\n%s", skill, out)
		}
	}
	if preview.Scanned != 1 || preview.Eligible != 1 || preview.Updated != 0 ||
		preview.After.RequiredSkill != 1 {
		t.Fatalf("preview %+v", preview)
	}
	t.Logf("version=5 dry_run=true scanned=%d eligible=%d updated=%d\n%s%s%s",
		preview.Scanned, preview.Eligible, preview.Updated, preview.Before.Format("before"), preview.After.Format("after"), out)
}

func TestPreviewLegacyTitleEvidence(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Legacy", "legacy.test", "greenhouse", "legacy", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	var postings []Posting
	for i, title := range []string{"Data Entry Assistant", "Backend Engineer (Saudi Arabia)", "Backend Engineer - Dubai"} {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://legacy.test/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.Title, p.Plain = p.ApplyURL, title, "Use Excel and CRM. "+title
		postings = append(postings, p)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Legacy", Platform: "greenhouse", Postings: postings,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET details = details - 'role_evidence',
		locations = '{}', country_codes = '{}', location_unknown = true WHERE title LIKE '%(Saudi Arabia)'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET details = details - 'role_evidence' WHERE company_id = $1`, company); err != nil {
		t.Fatal(err)
	}
	r, err := s.PreviewReclassify(ctx)
	if err != nil || r.before.causes["legacy"] != 3 || r.Dropped != 2 || r.after.causes["drop/foreign_worksite"] != 1 {
		t.Fatalf("%+v err=%v", r, err)
	}
}

func TestMixedWorksitePreviewAndPlan(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Mixed", "mixed.test", "workable", "mixed", "", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	const required = "Candidates must work in Saudi Arabia."
	var postings []Posting
	for i, body := range []string{required, required + " Chennai is also an option.", "", required, "Our client is based in Saudi Arabia."} {
		id := fmt.Sprint(i + 1)
		p := sample(id, "https://mixed.test/jobs/"+id, "REQ-"+id)
		p.ApplyNorm, p.Title, p.Plain = p.ApplyURL, "Backend Engineer "+id+" (Saudi Arabia)", body
		p.CountryCodes = []string{"IN", "SA"}
		if i == 3 {
			p.WorkMode, p.RemoteScope = "remote", "worldwide"
		}
		postings = append(postings, p)
	}
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Mixed", Platform: "workable", Postings: postings,
	}); err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewReclassify(ctx)
	if err != nil || preview.before.jobs != 5 || preview.Dropped != 1 || preview.after.causes["drop/foreign_worksite"] != 1 {
		t.Fatalf("preview=%+v err=%v", preview, err)
	}
	plan, err := s.PlanPublicationHolds(ctx, preview.Manifests(time.Now())[0])
	if err != nil || plan.Counts.Holds != 1 {
		t.Fatalf("plan=%+v err=%v", plan, err)
	}
	for _, row := range plan.Jobs {
		if row.Action != "hold" {
			continue
		}
		if row.Basis.Title != postings[0].Title || !strings.Contains(string(row.Evidence), `"reason":"foreign_worksite"`) {
			t.Fatalf("wrong hold: %+v", row)
		}
		// A later preview must use the replacement description.
		body, hash := gzipText("Work location: Bengaluru.")
		if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET description=$1, description_hash=$2 WHERE id=$3", body, hash, row.JobID); err != nil {
			t.Fatal(err)
		}
	}
	if fresh, err := s.PreviewReclassify(ctx); err != nil || fresh.Dropped != 0 {
		t.Fatalf("stale preview=%+v err=%v", fresh, err)
	}
}

func TestWorksiteHybridTitle(t *testing.T) {
	const required = "Candidates must work in Saudi Arabia."
	body, _ := gzipText(required)
	cities := []string{"Chennai", "Al Khobar"}
	labels := HoldLabels{CountryCodes: []string{"IN", "SA"}, WorkMode: "unknown"}
	for _, tc := range []struct {
		title   string
		exclude bool
	}{
		{"Engineer (Hybrid) (Saudi Arabia)", false},
		{"Hybrid Cloud Engineer (Saudi Arabia)", true},
	} {
		d := classifyStored(tc.title, "", "", cities, labels, body, jd.Boilerplate{})
		if d.Keep == tc.exclude || (d.DropReason == "foreign_worksite") != tc.exclude {
			t.Errorf("%q: want foreign exclusion=%t, got %+v", tc.title, tc.exclude, d)
		}
	}
}

func TestWorksiteJobLocation(t *testing.T) {
	const title = "Piping Engineer (Saudi Arabia)"
	body, _ := gzipText("If selected, the job location would be onsite at Saudi Arabia.")
	cities := []string{"Chennai", "Delhi NCR", "Mumbai"}
	labels := HoldLabels{CountryCodes: []string{"IN"}, WorkMode: "unknown"}
	d := classifyStored(title, "", "", cities, labels, body, jd.Boilerplate{})
	if d.Keep || d.DropReason != "foreign_worksite" {
		t.Fatalf("expected foreign worksite in stored preview: %+v", d)
	}
}
