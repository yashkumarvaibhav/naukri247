package store

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

func TestCompanyLadderCrawlAndReextract(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Fixture", "ladder.test", "greenhouse", "ladder", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	var posts []Posting
	add := func(id, text string) {
		t.Helper()
		url := "https://ladder.test/jobs/" + id
		p := sample(id, url, id)
		p.ApplyNorm = url
		p.Title, p.Plain = "Senior Software Engineer", text
		facts := extract.Run(extract.Input{Title: p.Title, Text: p.Plain, Employment: p.JobType})
		p.ExpMin, p.ExpMax = facts.YearBounds()
		p.Details, p.Fresher, p.Seniority = facts.DetailsJSON, facts.Fresher, facts.Seniority
		p.ExtractionVersion = extract.Version
		posts = append(posts, p)
	}
	for i := range 4 {
		add(fmt.Sprintf("stated-%d", i), "Minimum 3 years of experience.")
	}
	add("unstated", "Build internal services.")
	add("maximum-only", "Up to 9 years of experience.")
	add("contradiction", "Who can apply: Freshers cannot apply.")
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Fixture", Platform: "greenhouse", Postings: posts}

	firstRun := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	load := func(started time.Time) *extract.CompanyLadder {
		t.Helper()
		ladder, err := s.LoadCompanyLadder(ctx, started)
		if err != nil {
			t.Fatal(err)
		}
		return ladder
	}
	in.Ladder = load(firstRun)
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.New != 7 {
		t.Fatalf("seed result %+v, err=%v", got, err)
	}
	suggestion := func(sourceID string) *extract.SuggestedExperience {
		t.Helper()
		var details []byte
		if err := s.pool.QueryRow(ctx, `
			SELECT j.details
			FROM jobs.jobs j JOIN jobs.job_sources src ON src.job_id = j.id
			WHERE src.source_job_id = $1`, sourceID).Scan(&details); err != nil {
			t.Fatal(err)
		}
		return extract.StoredSuggestion(details)
	}
	if got := suggestion("unstated"); got == nil || got.MinYears != 5 || got.MaxYears != 7 ||
		got.EvidenceEmployers != 39 || got.EvidencePosts != 100 || got.EvidenceDate != "2026-12-02" {
		t.Fatalf("initial fallback = %+v", got)
	}
	// The stored maximum-only statement must not count as a minimum.
	add("stated-4", "Minimum 3 years of experience.")
	in.Postings, in.Ladder = posts, load(firstRun)
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.New != 1 || got.Updated != 0 {
		t.Fatalf("four-sample snapshot %+v, err=%v", got, err)
	}

	rowCTID, err := s.jobCTID(ctx, 5)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := s.Reextract(ctx, true, true, 2)
	if err != nil || preview.SuggestionsChanged != 1 || preview.Eligible != 1 || preview.Updated != 0 ||
		!strings.Contains(preview.FormatCalibration(), "cohort=senior stated=5 company_predicted=0") {
		t.Fatalf("preview=%+v err=%v\n%s", preview, err, preview.FormatCalibration())
	}
	if got, err := s.jobCTID(ctx, 5); err != nil || got != rowCTID {
		t.Fatalf("preview rewrote row %s to %s, err=%v", rowCTID, got, err)
	}

	// A normal crawl can refresh this same posting without refetching its JD.
	p := &posts[4]
	p.HasPlain, p.Plain = false, ""
	p.StoredExtractionVersion = extract.Version
	in.Ladder = load(firstRun)
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.Updated != 1 {
		t.Fatalf("five-sample snapshot %+v, err=%v", got, err)
	}
	if got := suggestion("unstated"); got == nil || got.MinYears != 3 || got.MaxYears != 3 ||
		got.Label != extract.SuggestedExperienceLabel || !strings.Contains(got.Method, "company ladder") ||
		got.EvidenceEmployers != 1 || got.EvidencePosts != 5 || got.EvidenceDate != "2026-12-04" {
		t.Fatalf("company suggestion = %+v", got)
	}
	for _, id := range []string{"stated-0", "maximum-only", "contradiction"} {
		if got := suggestion(id); got != nil {
			t.Errorf("%s incorrectly inferred %+v", id, got)
		}
	}
	in.Ladder = load(firstRun.AddDate(0, 0, 1))
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.Updated != 0 {
		t.Fatalf("unchanged receipt %+v, err=%v", got, err)
	}

	// Removing one stated job restores the fallback for an already-current row.
	if _, err := s.pool.Exec(ctx, `DELETE FROM jobs.jobs WHERE id = 8`); err != nil {
		t.Fatal(err)
	}
	applied, err := s.Reextract(ctx, false, false, 2)
	if err != nil || applied.Updated != 1 {
		t.Fatalf("reextract %+v, err=%v", applied, err)
	}
	if got := suggestion("unstated"); got == nil || got.EvidenceDate != "2026-12-02" || got.MinYears != 5 {
		t.Fatalf("restored fallback = %+v", got)
	}
	var filtersUntouched bool
	if err := s.pool.QueryRow(ctx, `
		SELECT j.experience_min IS NULL AND j.experience_max IS NULL AND NOT j.fresher_friendly
		       AND q.experience_min IS NULL AND q.experience_max IS NULL AND NOT q.fresher_friendly
		FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id = j.id WHERE j.id = 5
	`).Scan(&filtersUntouched); err != nil || !filtersUntouched {
		t.Fatalf("filter fields untouched=%t err=%v", filtersUntouched, err)
	}

	// Replay the original seven sources without the removed ladder sample.
	// The calibration-only refresh must agree with a crawl using stored text.
	in.Postings, in.Ladder = posts[:7], load(firstRun)
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.Unchanged != 7 {
		t.Fatalf("calibration replay %+v, err=%v", got, err)
	}
	// A source fact can change independently of the description.
	salary := int32(2500000)
	p.SalaryMin = &salary
	if got, err := s.ApplyBoard(ctx, in); err != nil || got.Updated != 1 || got.Unchanged != 6 {
		t.Fatalf("salary-only change %+v, err=%v", got, err)
	}
}

func TestCompanyLadderCost(t *testing.T) {
	if testing.Verbose() {
		t.Run("PostingDateUpgrade", measurePostingDateUpgrade)
	}
	t.Run("ReextractBatchTrips", measureReextractBatchTrips)
	t.Run("ReextractWithVectors", measureStoredJobUpdateWithVectors)
	t.Run("RoleRefresh", measureRoleRefresh)
	s := testStore(t)
	ctx := context.Background()
	for _, size := range []int{4200, 8000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			if err := s.reset(ctx); err != nil {
				t.Fatal(err)
			}
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO jobs.companies (name, domain)
				SELECT 'Fixture ' || n, 'ladder-' || n || '.test' FROM generate_series(1, 50) AS n
			`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO jobs.jobs (company_id, title, work_mode, job_type, experience_min,
				                       description_hash, content_hash, details)
				SELECT 1 + (n % 50),
				       (ARRAY['Senior', 'Junior', 'Mid-level', 'Principal', 'Staff', 'Director of', ''])[1 + (n % 7)]
				           || ' Software Engineer ' || n,
				       'onsite', 'full-time', CASE WHEN n % 4 <> 0 THEN n % 12 END,
				       ''::bytea, ''::bytea,
				       CASE WHEN n % 4 <> 0 THEN '{"employer_numeric_experience":true}'::jsonb ELSE '{}'::jsonb END
				FROM generate_series(1, $1::integer) AS n
			`, size); err != nil {
				t.Fatal(err)
			}
			var loadTotal, scoreTotal time.Duration
			const samples = 7
			for range samples {
				start := time.Now()
				ladder, err := s.LoadCompanyLadder(ctx, start)
				loadTotal += time.Since(start)
				if err != nil {
					t.Fatal(err)
				}
				start = time.Now()
				calibration := ladder.LeaveOneOut()
				scoreTotal += time.Since(start)
				if len(calibration) != 6 {
					t.Fatalf("cohorts = %+v", calibration)
				}
			}
			t.Logf("catalogue_jobs=%d samples=%d mean_query_and_ladder=%s mean_leave_one_out=%s",
				size, samples, loadTotal/samples, scoreTotal/samples)
		})
	}
}
