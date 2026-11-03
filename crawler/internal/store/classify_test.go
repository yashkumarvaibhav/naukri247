package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
)

func TestClassifyQueueCacheRescueAndFallback(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	model := filter.ModelVersion("")
	companyID, boardID, err := s.EnsureBoard(ctx, "Acme", "acme.example", "greenhouse", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	kept := sample("se-1", "https://example.com/jobs/se", "R1")
	kept.ApplyNorm = "https://example.com/jobs/se"
	kept.Department = "Engineering"
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", Postings: []Posting{kept}}); err != nil {
		t.Fatal(err)
	}
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: kept.SourceJobID, Title: kept.Title, Department: "Engineering", Plain: kept.Plain,
			Requirements: "Build Go APIs.", Purpose: filter.RouteSubdomains, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"software_general"}, RulesStage: filter.StageTitle,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportClassify(ctx, model, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(exported) != 1 || !strings.Contains(exported[0].System, "software_general") || !strings.Contains(exported[0].User, "Software Engineer") {
		t.Fatalf("export %+v", exported)
	}
	stats, err := s.ApplyClassify(ctx, model, []RawAnswer{{
		DescriptionHash: exported[0].DescriptionHash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["backend"],"confidence":0.91,"reason":"Server APIs."}`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Cached != 1 || stats.Relabeled != 1 {
		t.Fatalf("apply %+v", stats)
	}
	var subs []string
	var unsure bool
	if err := s.pool.QueryRow(ctx, `SELECT subdomains, tech_unsure FROM jobs.jobs WHERE title = 'Software Engineer'`).Scan(&subs, &unsure); err != nil {
		t.Fatal(err)
	}
	if len(subs) != 1 || subs[0] != "backend" || unsure {
		t.Fatalf("labels %v unsure %v", subs, unsure)
	}
	again, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(again) != 0 {
		t.Fatalf("cache did not close the queue: %v %v", again, err)
	}

	rescue := sample("assoc-1", "https://example.com/jobs/assoc", "R2")
	rescue.Title = "Associate"
	rescue.ApplyNorm = "https://example.com/jobs/assoc"
	rescue.Plain = "Map the procurement process for the vendor team."
	rescue.Domains = nil
	rescue.Subdomains = nil
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: rescue.SourceJobID, Title: rescue.Title, Department: "", Plain: rescue.Plain,
			Requirements: rescue.Plain, Purpose: filter.RouteDecide, RulesKeep: false, RulesStage: filter.StageJD,
			RulesReason: "jd_not_tech", Rescue: &rescue,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	var jobs int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 1 {
		t.Fatalf("rescue stored early: %d", jobs)
	}
	pending, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending %v %v", pending, err)
	}
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{
		DescriptionHash: pending[0].DescriptionHash,
		Text:            `{"keep":true,"domains":["software_it"],"subdomains":["it_systems"],"confidence":0.8,"reason":"Systems work."}`,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 2 {
		t.Fatalf("rescue missing: %d", jobs)
	}

	provisional := sample("an-1", "https://example.com/jobs/an", "R3")
	provisional.Title = "Analyst"
	provisional.ApplyNorm = "https://example.com/jobs/an"
	provisional.Plain = "Build the warehouse SQL and the Power BI reports."
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse",
		Postings: []Posting{kept, rescueStored(rescue), provisional},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.EnqueueClassify(ctx, ClassifyBatch{
		BoardID: boardID, CompanyID: companyID, Company: "Acme", Platform: "greenhouse", ModelVersion: model,
		Items: []ClassifyItem{{
			SourceJobID: provisional.SourceJobID, Title: provisional.Title, Plain: provisional.Plain,
			Requirements: provisional.Plain, Purpose: filter.RouteDecide, RulesKeep: true,
			RulesDomains: []string{"software_it"}, RulesSubdomains: []string{"data_analytics"}, RulesStage: filter.StageJD,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	var uns bool
	if err := s.pool.QueryRow(ctx, `SELECT tech_unsure FROM jobs.jobs WHERE title = 'Analyst'`).Scan(&uns); err != nil {
		t.Fatal(err)
	}
	if !uns {
		t.Fatal("undecided job was not marked unsure")
	}
	bad, err := s.ExportClassify(ctx, model, 10)
	if err != nil || len(bad) != 1 {
		t.Fatalf("bad export %v %v", bad, err)
	}
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: bad[0].DescriptionHash, Text: "not json"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyClassify(ctx, model, []RawAnswer{{DescriptionHash: bad[0].DescriptionHash, Text: "still not json"}}); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM jobs.classify_queue WHERE source_job_id = 'an-1'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "fallback" {
		t.Fatalf("status %s", status)
	}
	if err := s.pool.QueryRow(ctx, `SELECT tech_unsure FROM jobs.jobs WHERE title = 'Analyst'`).Scan(&uns); err != nil {
		t.Fatal(err)
	}
	if !uns {
		t.Fatal("fallback cleared unsure")
	}
	if err := s.RecordBurst(ctx, BurstRecord{
		Started: time.Now().Add(-time.Minute), Finished: time.Now(), ModelVersion: model,
		Skipped: true, SkipReason: "gpu busy",
	}); err != nil {
		t.Fatal(err)
	}
	counts, err := s.ClassifyStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Fallback < 1 || counts.OpenJobs < 2 {
		t.Fatalf("open=%d fallback=%d", counts.OpenJobs, counts.Fallback)
	}
}

func rescueStored(p Posting) Posting {
	p.Domains = []string{"software_it"}
	p.Subdomains = []string{"it_systems"}
	p.HasPlain = true
	return p
}
