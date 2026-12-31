package store

import (
	"context"
	"testing"
)

func TestReclassifyTitleOnly(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	company, board, err := s.EnsureBoard(ctx, "Titles", "titles.test", "greenhouse", "titles", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	var posts []Posting
	for i, title := range []string{"JDE Technical", "Technical Lead", "Boomi Technical Consultant"} {
		id := []string{"one", "two", "three"}[i]
		p := sample(id, "https://titles.test/"+id, "REQ-"+id)
		p.ApplyNorm, p.Title, p.TechUnsure, p.Plain = p.ApplyURL, title, true, ""
		if i == 0 {
			p.Plain = "Area(s) of responsibility . Area(s) of responsibility ."
		}
		if i == 2 {
			p.Plain = "The company is hiring."
		}
		posts = append(posts, p)
	}
	if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: board, CompanyID: company, Company: "Titles", Platform: "greenhouse", Postings: posts}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		dry             bool
		changes, unsure int
	}{{true, 1, 3}, {false, 1, 2}, {false, 0, 2}} {
		n, err := s.ReclassifyTitleOnly(ctx, tc.dry)
		if err != nil || n != tc.changes {
			t.Fatalf("changes %d: %v", n, err)
		}
		var unsure, total int
		if err := s.pool.QueryRow(ctx, "SELECT count(*) FILTER (WHERE tech_unsure), count(*) FROM jobs.jobs WHERE company_id=$1", company).Scan(&unsure, &total); err != nil || unsure != tc.unsure || total != 3 {
			t.Fatalf("unsure %d total %d: %v", unsure, total, err)
		}
	}
}
