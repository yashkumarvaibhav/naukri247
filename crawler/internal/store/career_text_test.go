package store

import (
	"strings"
	"testing"
)

func TestCareerTextVisibility(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	company, board, err := s.EnsureBoard(ctx, "Coral Finch", "coral.test", "careerpage", "https://coral.test/work", "", "page", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("one", "https://coral.test/jobs/one", "ONE")
	in := ApplyInput{BoardID: board, CompanyID: company, Company: "Coral Finch", Platform: "careerpage", Postings: []Posting{p}}
	apply := func(n int) {
		t.Helper()
		in.Postings[0].Plain = strings.Repeat("é", n) + "    "
		if _, err := s.ApplyBoard(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	visible := func(want int) {
		t.Helper()
		var got int
		if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.published_jobs").Scan(&got); err != nil || got != want {
			t.Fatalf("visible %d want %d: %v", got, want, err)
		}
	}
	apply(99)
	visible(0)
	apply(100)
	visible(1)
	// Simulate a visible pre-upgrade row.
	body, _ := gzipText(strings.Repeat("é", 99))
	if _, err := s.pool.Exec(ctx, "UPDATE jobs.jobs SET description=$1", body); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := s.PreviewCareerText(ctx, &out); err != nil || !strings.Contains(out.String(), "Coral Finch,") || !strings.Contains(out.String(), ",99\n") {
		t.Fatalf("preview %q: %v", out.String(), err)
	}
	visible(1)
}
