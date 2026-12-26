package store

import (
	"context"
	"slices"
	"testing"
)

func TestQuillSharedApply(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	// The migration-gap fixture can leave the platform check at 027 while
	// 044 is marked applied. Start this careerpage test on a fresh schema.
	installMigrationFixture(t, ctx, s, nil)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	const link = "https://quill.test/work"
	company, board, err := s.EnsureBoard(ctx, "Quill Orchard", "quill.test", "careerpage", link, "", "page", "", true)
	if err != nil {
		t.Fatal(err)
	}
	page := ApplyInput{CompanyID: company, BoardID: board, Company: "Quill Orchard", Platform: "careerpage"}
	shared := func(n int, title string) Posting {
		p := quillJob(n, title)
		// Store contract of applyIdentity for a SharedApply posting.
		p.ApplyURL, p.ApplyNorm = link, ""
		return p
	}
	var jobs []Posting
	for i, title := range []string{"Backend Engineer", "Data Engineer", "Cloud Engineer", "Mobile Engineer", "Software Engineer", "Senior Software Engineer"} {
		jobs = append(jobs, shared(i+1, title))
	}
	preview := func(entries, count int) {
		t.Helper()
		var reports []FoldedCompany
		if err := s.FoldedJobs(ctx, func(r FoldedCompany) error { reports = append(reports, r); return nil }); err != nil {
			t.Fatal(err)
		}
		if len(reports) != 1 || reports[0].Entries != entries || reports[0].Today != count || reports[0].After != count || !slices.Equal(reports[0].Titles, reports[0].Projected) {
			t.Fatalf("preview: %+v", reports)
		}
	}
	for pass := 0; pass < 2; pass++ {
		applyQuill(t, s, page, jobs...)
		preview(6, 6)
	}
	// Exercise the pre-045 SELECT with the migration marker hidden in the test database.
	t.Run("legacy preview", func(t *testing.T) {
		if _, err := s.pool.Exec(ctx, "UPDATE jobs.schema_migrations SET version='999' WHERE version='045'"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := s.pool.Exec(ctx, "UPDATE jobs.schema_migrations SET version='045' WHERE version='999'"); err != nil {
				t.Fatal(err)
			}
		})
		preview(6, 6)
	})
	t.Run("no link tie breaker", func(t *testing.T) {
		rows, err := s.pool.Query(ctx, entrySQL+" WHERE s.board_id=$1", board)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			_, _, e, err := readEntry(rows)
			if err != nil || e.url != "" || e.link != "" {
				t.Fatalf("read shared URL %q canonical %q: %v", e.url, e.link, err)
			}
			count++
		}
		if err := rows.Err(); err != nil || count != 6 {
			t.Fatalf("read %d: %v", count, err)
		}
	})
	city := shared(7, jobs[0].Title)
	city.Locations = []string{"Pune"}
	jobs = append(jobs, city)
	if r := applyQuill(t, s, page, jobs...); r.Merged != 1 || r.New != 0 {
		t.Fatalf("city copy: %+v", r)
	}
	applyQuill(t, s, page, jobs...)
	preview(7, 6)
	var cities []string
	if err := s.pool.QueryRow(ctx, "SELECT locations FROM jobs.jobs WHERE title=$1", city.Title).Scan(&cities); err != nil || !sameSet(cities, []string{"Bengaluru", "Pune"}) {
		t.Fatalf("city union %v: %v", cities, err)
	}

	// The other board treats this exact address as an individual job link.
	// Using a different URL would not exercise the old false positive.
	other := quillBoard(t, s, "lever")
	p := quillJob(8, "Security Engineer")
	p.ApplyURL, p.ApplyNorm = link, link
	if r := applyQuill(t, s, other, p); r.New != 1 || r.Merged != 0 {
		t.Fatalf("second board: %+v", r)
	}
	preview(8, 7)
}
