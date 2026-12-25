package store

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

func TestReextractPreviewAndResume(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "coverage.test", "greenhouse", "coverage", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	posted := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	first := sample("1", "https://example.com/jobs/1", "REQ-1")
	first.PostedAt = &posted
	// A row refreshed by the original audit binary must still be eligible.
	first.ExtractionVersion = extract.Version - 1
	first.Fresher = true
	first.Plain = "Technical skills: Proficient in Microsoft Excel and SQL.\nMinimum 2 years of experience.\nNice to have: Python."
	first.Details = []byte(`{"salary_min":{"value":2000000,"source":"api","confidence":"high"}}`)
	second := sample("2", "https://example.com/jobs/2", "REQ-2")
	second.ApplyNorm = second.ApplyURL
	second.Title, second.Plain = "Senior Software Engineer", "Build services on our team."
	zero, one := int16(0), int16(1)
	second.ExpMin, second.ExpMax = &zero, &one
	second.Fresher = true
	second.ExtractionVersion = extract.Version - 1
	second.Details = []byte(`{"fresher_friendly":{"value":true,"source":"rules","confidence":"high"},"fresher_friendly_reason":{"value":"early_career_title","source":"title","confidence":"high"}}`)
	third := sample("3", "https://example.com/jobs/3", "REQ-3")
	third.ApplyNorm = third.ApplyURL
	third.ExtractionVersion = extract.Version + 1
	third.ExpMin, third.ExpMax = nil, nil
	fourth := sample("4", "https://example.com/jobs/4", "REQ-4")
	fourth.ApplyNorm = fourth.ApplyURL
	fourth.ExpMin, fourth.ExpMax = nil, nil
	fourth.Plain = "Who can apply: Freshers can apply."
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Postings: []Posting{first, second, third, fourth}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}

	snapshot := func() (frozen, jobs string) {
		t.Helper()
		if err := s.pool.QueryRow(ctx, `
			SELECT
			  (SELECT jsonb_agg(jsonb_build_array(j.id,j.posted_at,j.first_seen_at,j.apply_url,
			       j.description,j.details->'salary_min',p.listed_at,s.posted_on) ORDER BY j.id)::text
			   FROM jobs.jobs j JOIN jobs.job_search s ON s.job_id = j.id JOIN jobs.published_jobs p ON p.id = j.id)
			  || (SELECT jsonb_agg(to_jsonb(src) - 'content_hash' ORDER BY src.id)::text FROM jobs.job_sources src),
			  (SELECT jsonb_agg(to_jsonb(j) ORDER BY j.id)::text FROM jobs.jobs j)
		`).Scan(&frozen, &jobs); err != nil {
			t.Fatal(err)
		}
		return
	}
	frozen, _ := snapshot()
	// This setup simulates an older archive with an additive field unknown to this crawler.
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET details = details || '{"future_fact":{"value":1}}' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	_, before := snapshot()

	preview, err := s.Reextract(ctx, true, false, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := "after jobs=4 years_employer_stated=2 years_employer_numeric=1 years_early_career=1 years_suggested=1 years_none=1 years_legacy_0_1=0 years_unmarked_other=0 years_or_suggestion=3 with_required_skills=1 with_preferred_skills=1 with_any_skill=1 fresher_friendly=1 fresher_friendly_min_2plus=0 fresher_friendly_senior_title=0\n"
	if preview.Eligible != 3 || preview.Scanned != 4 || preview.Updated != 0 ||
		preview.Before.Legacy01 != 1 || preview.Before.UnmarkedYears != 1 || preview.After.Format("after") != want ||
		preview.Before.Fresher != 2 || preview.Before.FresherWithTwoYearMin != 1 || preview.Before.FresherWithSeniorTitle != 1 {
		t.Fatalf("preview %+v\n%s", preview, preview.After.Format("after"))
	}
	if got := preview.FormatYearChanges(); got != "years_gained=1 years_lost=1 years_raised=0 years_lowered=0\n" {
		t.Fatalf("published differences %s", got)
	}
	if got := preview.FormatSkillChanges(); !strings.Contains(got, "jobs_gaining_skills=1") || !strings.Contains(got, `gained="Microsoft Excel" jobs=1`) {
		t.Errorf("missing skill delta %s", got)
	}
	if a, b := snapshot(); a != frozen || b != before {
		t.Fatal("dry run changed stored rows")
	}

	if _, _, n, err := s.writeReextractBatch(ctx, 0, 1, extract.NewCompanyLadder(time.Now())); err != nil || n != 1 {
		t.Fatalf("first batch count=%d err=%v", n, err)
	}
	ctid, err := s.jobCTID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	applied, err := s.Reextract(ctx, false, false, 1)
	if err != nil || applied.Updated != 2 {
		t.Fatalf("resume %+v err=%v", applied, err)
	}
	if again, err := s.jobCTID(ctx, 1); err != nil || again != ctid {
		t.Fatalf("resume rewrote completed row %s to %s: %v", ctid, again, err)
	}
	if a, _ := snapshot(); a != frozen {
		t.Fatal("write changed listing dates, links, descriptions, compensation or sources")
	}

	var minYears *int16
	var details string
	var names []string
	var parity bool
	if err := s.pool.QueryRow(ctx, `
		SELECT j.experience_min, j.details::text,
		       ARRAY(SELECT k.name FROM jobs.job_skills x JOIN jobs.skills k ON k.id=x.skill_id
		             WHERE x.job_id=j.id ORDER BY k.name),
		       j.experience_min IS NOT DISTINCT FROM q.experience_min
		       AND j.experience_max IS NOT DISTINCT FROM q.experience_max
		       AND q.skill_ids = ARRAY(SELECT x.skill_id FROM jobs.job_skills x WHERE x.job_id=j.id ORDER BY x.skill_id)
		FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id=1
	`).Scan(&minYears, &details, &names, &parity); err != nil {
		t.Fatal(err)
	}
	if minYears == nil || *minYears != 2 || !parity || !strings.Contains(details, "future_fact") ||
		strings.Join(names, ",") != "Microsoft Excel,Python,SQL" {
		t.Fatalf("stored min=%v details=%s names=%v parity=%v", minYears, details, names, parity)
	}
	var suggestion string
	if err := s.pool.QueryRow(ctx, `SELECT suggested_label FROM jobs.published_jobs WHERE id=2`).Scan(&suggestion); err != nil || suggestion != extract.SuggestedExperienceLabel {
		t.Fatalf("published suggestion %q err=%v", suggestion, err)
	}

	var fresherReason string
	var correctlyFlagged bool
	if err := s.pool.QueryRow(ctx, `
		SELECT j.details #>> '{fresher_friendly_reason,value}', j.fresher_friendly AND q.fresher_friendly
		FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id=4
	`).Scan(&fresherReason, &correctlyFlagged); err != nil || !correctlyFlagged || fresherReason != "freshers_can_apply" {
		t.Fatalf("written fresher=%t reason=%q err=%v", correctlyFlagged, fresherReason, err)
	}
	var staleFresherEvidence bool
	if err := s.pool.QueryRow(ctx, `
		SELECT j.fresher_friendly OR q.fresher_friendly OR j.details ? 'fresher_friendly_reason'
		FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id WHERE j.id=2
	`).Scan(&staleFresherEvidence); err != nil || staleFresherEvidence {
		t.Fatalf("stale fresher evidence=%t err=%v", staleFresherEvidence, err)
	}

	if got, err := s.Reextract(ctx, false, false, 1); err != nil || got.Updated != 0 {
		t.Fatalf("repeat %+v err=%v", got, err)
	}
	if got, err := s.Reextract(ctx, true, false, 2); err != nil || got.Eligible != 0 || got.Before != preview.After || got.After != got.Before {
		t.Fatalf("post-write preview %+v err=%v", got, err)
	}
}

func TestCrawlRefreshesCoverageFromStoredBody(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "refresh.test", "greenhouse", "refresh", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	p.Plain = "Requirements: Experience with Go and Python."
	in := ApplyInput{CompanyID: company, BoardID: board, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	p.HasPlain = false
	p.Plain = ""
	p.Title = "Senior Software Engineer"
	p.ExtractionVersion = extract.Version
	in.Postings = []Posting{p}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var details string
	var version int
	if err := s.pool.QueryRow(ctx, `SELECT extraction_version, details::text FROM jobs.jobs`).Scan(&version, &details); err != nil {
		t.Fatal(err)
	}
	if version != extract.Version || !strings.Contains(details, "skills_required") ||
		!strings.Contains(details, extract.SuggestedExperienceLabel) {
		t.Fatalf("version %d, details %s", version, details)
	}
	got, err := s.ApplyBoard(ctx, in)
	if err != nil || got.Unchanged != 1 {
		t.Fatalf("repeat %+v err=%v", got, err)
	}
}

func TestYearChanges(t *testing.T) {
	var r ReextractResult
	missing := reextractFacts{}
	low := reextractFacts{Min: new(int16(0)), Max: new(int16(2))}
	high := reextractFacts{Min: new(int16(8))}
	capOnly := reextractFacts{Max: new(int16(6))}
	r.countYearChange(missing, low)
	r.countYearChange(missing, capOnly)
	r.countYearChange(high, missing)
	r.countYearChange(low, high)
	r.countYearChange(high, low)
	r.countYearChange(low, capOnly)
	r.countYearChange(low, reextractFacts{Min: low.Min})
	r.countYearChange(missing, missing)
	if got := r.FormatYearChanges(); got != "years_gained=2 years_lost=1 years_raised=1 years_lowered=1\n" {
		t.Fatal(got)
	}
}

func TestSkillChangesPerJob(t *testing.T) {
	var changes skillChanges
	changes.record(map[string]bool{"A": true, "B": true, "C": true}, map[string]bool{"A": true})
	changes.record(map[string]bool{"C": true}, nil)
	changes.record(map[string]bool{"B": true}, map[string]bool{"B": true})
	var out strings.Builder
	changes.writeTop(&out, "lost")
	if changes.jobs != 2 || out.String() != "lost=\"C\" jobs=2\nlost=\"B\" jobs=1\n" {
		t.Fatal(changes, out.String())
	}
}

func TestReextractNoSkillToSomeAndDutiesRecompute(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "duties-reextract.test", "greenhouse", "duties-reextract", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	rule2Job := sample("101", "https://example.com/jobs/101", "REQ-101")
	rule2Job.ExtractionVersion = extract.Version - 1
	rule2Job.Plain = "Key Responsibilities\nExperience in Go and PostgreSQL."
	rule2Job.Details = []byte(`{"skills_duties":{"value":["StaleSkill"],"source":"rules","confidence":"high"}}`)

	rule4Job := sample("102", "https://example.com/jobs/102", "REQ-102")
	rule4Job.ApplyNorm = rule4Job.ApplyURL
	rule4Job.ExtractionVersion = extract.Version - 1
	rule4Job.Plain = "Key Responsibilities\nDesign APIs with Golang and administer Intune."
	rule4Job.Details = []byte(`{"skills_duties":{"value":["StaleSkill"],"source":"rules","confidence":"high"}}`)

	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Postings: []Posting{rule2Job, rule4Job}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}

	preview, err := s.Reextract(ctx, true, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	got := preview.FormatSkillChanges()
	if !strings.Contains(got, "jobs_no_skill_to_some=2") ||
		!strings.Contains(got, "no_skill_to_some_rule2=1") ||
		!strings.Contains(got, "no_skill_to_some_rule4=1") {
		t.Fatalf("missing no-skill-to-some split in %q", got)
	}

	applied, err := s.Reextract(ctx, false, false, 10)
	if err != nil || applied.Updated != 2 {
		t.Fatalf("reextract apply %+v err=%v", applied, err)
	}

	var d1, d2 string
	if err := s.pool.QueryRow(ctx, `
		SELECT j.details::text
		FROM jobs.jobs j JOIN jobs.job_sources js ON js.job_id = j.id
		WHERE js.source_job_id = '101'`).Scan(&d1); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT j.details::text
		FROM jobs.jobs j JOIN jobs.job_sources js ON js.job_id = j.id
		WHERE js.source_job_id = '102'`).Scan(&d2); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d1, "skills_duties") || strings.Contains(d1, "StaleSkill") {
		t.Fatalf("stale skills_duties not cleared on job 1: %s", d1)
	}
	var details extract.Details
	if err := json.Unmarshal([]byte(d2), &details); err != nil {
		t.Fatal(err)
	}
	req, duty := details.SkillsRequired, details.SkillsDuties
	if req == nil || duty == nil || req.Source != "duties" || req.Confidence != "medium" ||
		!slices.Equal(req.Value, []string{"Go", "Microsoft Intune"}) ||
		!slices.Equal(duty.Value, []string{"API design", "Go", "Microsoft Intune"}) ||
		details.SkillsPreferred == nil || !slices.Equal(details.SkillsPreferred.Value, []string{"API design"}) {
		t.Fatalf("skills_duties not recomputed on job 2: %s", d2)
	}
}

func TestTitleBackfillKeepsListing(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "title.test", "greenhouse", "title", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	p.Title, p.ExtractionVersion = "R&amp;D &amp;amp; QA Engineer", 7
	p.Plain = "Requirements: SQL\nDuties: Use Java"
	p.Details = []byte(`{}`)
	in := ApplyInput{CompanyID: company, BoardID: board, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	identity := func() (string, string) {
		t.Helper()
		var ids, title string
		if err := s.pool.QueryRow(ctx, `SELECT jsonb_agg(jsonb_build_array(j.id, j.first_seen_at, p.listed_at, s.id, s.source_job_id))::text, min(j.title)
			FROM jobs.jobs j JOIN jobs.published_jobs p ON p.id=j.id JOIN jobs.job_sources s ON s.job_id=j.id`).Scan(&ids, &title); err != nil {
			t.Fatal(err)
		}
		return ids, title
	}
	initial, _ := identity()
	for range 2 {
		if _, err := s.Reextract(ctx, false, false, 10); err != nil {
			t.Fatal(err)
		}
		if ids, title := identity(); ids != initial || title != "R&D &amp; QA Engineer" {
			t.Fatalf("before=%s after=%s title=%q", initial, ids, title)
		}
	}
	p.Title, p.ExtractionVersion, p.HasPlain = "R&D &amp; QA Engineer", extract.Version, false
	in.Postings = []Posting{p}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if ids, title := identity(); ids != initial || title != p.Title {
		t.Fatalf("repeat crawl before=%s after=%s title=%q", initial, ids, title)
	}
}
