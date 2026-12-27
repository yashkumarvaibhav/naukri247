package store

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestPublicationAssessment(t *testing.T) {
	first := time.Date(2024, 5, 19, 18, 30, 0, 0, time.UTC)
	edit := platform.PublicationTime("2024-05-21")
	original := platform.PublicationTime("2024-05-20")
	p := platform.Posting{SourceJobID: "42", Title: "Data Engineer", PostedAt: original, LegacyDate: edit, DateEvidence: "original.first_published"}
	r := PublicationRow{SourceJobID: "42", FirstSeen: first, Stored: edit, SourceDate: edit, title: p.Title}
	check := func(want string) {
		t.Helper()
		r.Assess(platform.Greenhouse, p)
		if r.Status != want {
			t.Fatalf("got %+v want %s", r, want)
		}
	}
	check("correct_edit")
	p.LegacyDate = nil
	check("conflict")
	r.FirstSeen = first.Add(-time.Second)
	check("after_first_seen")
	r.FirstSeen = first
	r.Stored, r.SourceDate = original, original
	check("unchanged")
	r.Stored, r.SourceDate = nil, nil
	r.shared = true
	check("shared_review")
	r.shared = false
	check("fill")
	p.PostedAt = nil
	check("unsupported")
	p.DateConflict = true
	check("conflict")
	p.Title = "Data Analyst"
	check("identity_conflict")
}

func TestRepostPreviewProtectsStoredDate(t *testing.T) {
	p := platform.Posting{Title: "Data Engineer", SourceJobID: "A"}
	p.OfferDate("phenom.postedDate", "2025-12-12")
	p.OfferDate("jsonld.datePosted", "2025-09-10")
	r := PublicationRow{title: p.Title, SourceJobID: "A", FirstSeen: time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)}
	r.Assess(platform.Phenom, p)
	if r.Status != "fill" || r.Evidence != "jsonld.datePosted+reposted" || r.Proposed == nil || r.Proposed.Format(time.DateOnly) != "2025-09-10" {
		t.Fatal(r)
	}
	r.Stored = platform.PublicationTime("2025-09-12")
	r.Assess(platform.Phenom, p)
	if r.Status != "conflict" || r.Stored.Format(time.DateOnly) != "2025-09-12" {
		t.Fatal(r)
	}
}

func TestPublicationHistoryAndProjection(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	c, b, err := s.EnsureBoard(ctx, "Acme", "acme.test", "freshteam", "acme.freshteam.com", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "r1")
	for _, day := range []string{"2023-02-01", "2022-01-04", "2024-04-01", "", "304"} {
		p.PostedAt = platform.PublicationTime(day)
		in := ApplyInput{CompanyID: c, BoardID: b, Company: "Acme", Platform: "freshteam", Postings: []Posting{p}}
		if day == "304" {
			in.NotModified = true
			in.Postings = nil
		}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		if day == "2023-02-01" {
			continue
		}
		var ok bool
		err = s.pool.QueryRow(ctx, `SELECT j.posted_at=s.source_posted_at AND q.posted_on=DATE '2022-01-04'
 AND j.posted_at=p.posted_at AND j.posted_at=m.posted_at AND j.posted_at=r.posted_at
 AND d.date_kind='posted' AND d.date_value='2022-01-04' AND NOT d.approximate
 FROM jobs.jobs j JOIN jobs.job_sources s ON s.job_id=j.id JOIN jobs.job_search q ON q.job_id=j.id
 JOIN jobs.published_jobs p ON p.id=j.id JOIN jobs.published_matching_jobs m ON m.id=j.id
 JOIN jobs.published_ready_matching_jobs r ON r.id=j.id JOIN jobs.published_job_dates d ON d.id=j.id`).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("history on %q: %v %v", day, ok, err)
		}
	}
}

func TestFirstSeenGuards(t *testing.T) {
	for _, name := range []string{platform.Freshteam, platform.ZohoRecruit, platform.Keka} {
		r := PublicationRow{FirstSeen: *platform.PublicationTime("2024-03-01"), SourceJobID: "42", title: "Developer"}
		p := platform.Posting{SourceJobID: "42", Title: r.title, DateEvidence: "ashby.publishedAt", PostedAt: platform.PublicationTime("2024-03-02")}
		r.Assess(name, p)
		if r.Status != "after_first_seen" {
			t.Error(name, r)
		}
	}
}

func TestPublicationAgeIsDisplayOnly(t *testing.T) {
	st := testStore(t)
	ctx := t.Context()
	c, b, err := st.EnsureBoard(ctx, "Acme", "acme.test", "workday", "acme", "acme", "Careers", "wd1", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("age", "https://example.com/jobs/1", "r")
	for _, step := range []struct{ age, kind, day string }{
		{"", "first_seen", ""}, {"30+ Days Ago", "online_since", "2024-01-02"}, {"10+ Days Ago", "online_since", "2024-01-02"}, {"", "online_since", "2024-01-02"},
	} {
		var src platform.Posting
		src.OfferDate("workday.postedOn", step.age)
		p.DateFact = src.ResolveDate(*platform.PublicationTime("2024-02-01"))
		if _, err := st.ApplyBoard(ctx, ApplyInput{CompanyID: c, BoardID: b, Platform: platform.Workday, Company: "Acme", Postings: []Posting{p}}); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := st.pool.QueryRow(ctx, `SELECT d.date_kind=$1 AND j.posted_at IS NULL AND s.source_posted_at IS NULL AND q.posted_on IS NULL AND d.publication_instant IS NULL
 AND p.listed_at=d.first_seen_at AND CASE WHEN $2::text='' THEN NOT d.approximate AND d.date_value=(d.first_seen_at AT TIME ZONE 'Asia/Kolkata')::date ELSE d.approximate AND d.date_value::text=$2 AND d.observed_at IS NOT NULL END
 FROM jobs.jobs j JOIN jobs.job_sources s ON j.id=s.job_id JOIN jobs.job_search q ON j.id=q.job_id JOIN jobs.published_jobs p ON j.id=p.id JOIN jobs.published_job_dates d ON j.id=d.id`, step.kind, step.day).Scan(&ok)
		if err != nil || !ok {
			t.Fatal(step, ok, err)
		}
	}
}
