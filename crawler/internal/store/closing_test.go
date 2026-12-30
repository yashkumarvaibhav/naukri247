package store

import (
	"context"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
)

func TestReextractClosingDay(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "closing.test", "greenhouse", "closing", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	var today time.Time
	if err := s.pool.QueryRow(ctx, "SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date").Scan(&today); err != nil {
		t.Fatal(err)
	}
	a := sample("1", "https://example.com/jobs/1", "REQ-1")
	a.ExtractionVersion = extract.Version - 1
	a.Plain = "Closing Date " + today.Format("02-Jan-2006")
	b := sample("2", "https://example.com/jobs/2", "REQ-2")
	b.ApplyNorm = b.ApplyURL
	b.ExtractionVersion = a.ExtractionVersion
	b.Plain = "Applications close on " + today.AddDate(0, 0, -1).Format("02-Jan-2006")
	c := sample("3", "https://example.com/jobs/3", "REQ-3")
	c.ApplyNorm = c.ApplyURL
	c.ExtractionVersion = a.ExtractionVersion
	c.Plain = "Apply by 1 January 2020"
	c.ApplyBy = &today
	c.Details = []byte(`{"apply_by":{"source":"jsonld.validThrough","confidence":"high","value":"` + today.Format(time.DateOnly) + `"}}`)
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Postings: []Posting{a, b, c}}); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=3 FROM jobs.published_matching_jobs`)
	requireWriterState(t, s, `SELECT count(*)=2 FROM jobs.jobs WHERE apply_by IS NULL`)
	if _, err := s.Reextract(ctx, false, false, 10); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=3 AND bool_and(j.apply_by IS NOT NULL AND j.apply_by IS NOT DISTINCT FROM s.apply_by
		AND j.details->'apply_by'->>'value' IS NOT DISTINCT FROM j.apply_by::text AND
		j.apply_by=(now() AT TIME ZONE 'Asia/Kolkata')::date - CASE WHEN j.apply_url LIKE '%/2' THEN 1 ELSE 0 END)
		FROM jobs.jobs j JOIN jobs.job_search s ON s.job_id=j.id`)
	requireWriterState(t, s, `SELECT count(*)=2 AND bool_and(j.apply_url NOT LIKE '%/2')
		FROM jobs.published_matching_jobs p JOIN jobs.jobs j ON j.id=p.id`)
}

func TestIncompleteReadCannotClose(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "closing.test", "greenhouse", "closing", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	p.ExtractionVersion = extract.Version - 1
	p.HasPlain, p.Plain = false, ""
	ex := extract.Run(extract.Input{Text: p.Plain})
	p.ApplyBy, p.Details = ex.ApplyBy, ex.DetailsJSON
	if _, err := s.ApplyBoard(ctx, ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Truncated: true, Postings: []Posting{p}}); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=1 FROM jobs.jobs WHERE apply_by IS NULL`)
	if _, err := s.Reextract(ctx, false, false, 10); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=1 FROM jobs.jobs WHERE apply_by IS NULL`)
}

func TestClosingWithRetainedPostingDay(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "closing.test", "greenhouse", "closing", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	posted := time.Now().UTC().AddDate(0, 0, -5)
	p.PostedAt = &posted
	p.ExtractionVersion = extract.Version
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Postings: []Posting{p}}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	p.PostedAt = nil
	p.Plain = "Closing Date " + posted.AddDate(0, 0, -2).Format("02-Jan-2006")
	ex := extract.Run(extract.Input{Text: p.Plain})
	p.ApplyBy, p.Details = ex.ApplyBy, ex.DetailsJSON
	in.Postings = []Posting{p}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=1 FROM jobs.jobs WHERE posted_at IS NOT NULL AND apply_by IS NULL AND NOT details ? 'apply_by'`)
}

func TestLandingHashClosingIndependence(t *testing.T) {
	d := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	p.ExtractionVersion = extract.Version - 1
	p.ApplyBy = &d
	p.Details = []byte(`{"apply_by":{"value":"2026-11-17","source":"rules","confidence":"high"}}`)
	basis := partialBasis{Version: p.ExtractionVersion, ApplyBy: p.ApplyBy, Closing: p.Details}
	desc := []byte("same description hash")
	want := hashPosting(p, desc, nil)
	p.ExtractionVersion = extract.Version
	p.ApplyBy = nil
	p.Details = []byte(`{}`)
	if !basis.matchesContent(p, desc, want) {
		t.Fatal("closing evidence changed the landing identity")
	}
	p.Title = "Different Engineer"
	if basis.matchesContent(p, desc, want) {
		t.Fatal("different content accepted")
	}
}

func TestPartialBoardClosingEvidence(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Acme", "closing.test", "greenhouse", "closing", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("1", "https://example.com/jobs/1", "REQ-1")
	p.ExtractionVersion = extract.Version
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse", Truncated: true}
	day := extract.IndiaDay(time.Now())
	check := func(want time.Time) {
		t.Helper()
		in.Postings = []Posting{p}
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err := s.pool.QueryRow(ctx, `SELECT count(*)=1 FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id
			WHERE j.apply_by=$1::date AND q.apply_by=j.apply_by AND j.details->'apply_by'->>'value'=j.apply_by::text`, want).Scan(&ok)
		if err != nil || !ok {
			t.Fatalf("want %s: %v", want, err)
		}
	}
	for _, offset := range []int{1, 10, 3} {
		d := day.AddDate(0, 0, offset)
		p.Plain = "Closing date " + d.Format("02-Jan-2006")
		ex := extract.Run(extract.Input{Text: p.Plain})
		p.ApplyBy, p.Details = ex.ApplyBy, ex.DetailsJSON
		check(d)
	}
	p.HasPlain, p.Plain, p.ApplyBy, p.Details = false, "", nil, nil
	check(day.AddDate(0, 0, 3))
	next := day.AddDate(0, 0, 14)
	ex := extract.Run(extract.Input{ApplyBy: &next})
	p.ApplyBy, p.Details = ex.ApplyBy, ex.DetailsJSON
	check(next)
	p.ApplyBy, p.Details = nil, nil
	check(next)
	// A complete replacement description without a deadline can clear
	// the previous one, even while other jobs are missing from the list.
	p.HasPlain, p.Plain = true, "Applications are open."
	p.Details = extract.Run(extract.Input{Text: p.Plain}).DetailsJSON
	in.Postings = []Posting{p}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, `SELECT count(*)=1 FROM jobs.jobs j JOIN jobs.job_search q ON q.job_id=j.id
		WHERE j.apply_by IS NULL AND q.apply_by IS NULL AND NOT j.details ? 'apply_by'`)
}
