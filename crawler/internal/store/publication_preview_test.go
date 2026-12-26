package store

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestPublicationPreviewIncludesUnpublishedAndUnchanged(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, board, err := s.EnsureBoard(ctx, "Fixtures", "fixture.test", "greenhouse", "fixture", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	a := sample("1", "https://fixture.test/1", "R1")
	b := sample("2", "https://fixture.test/2", "R2")
	b.ApplyNorm, b.Title, b.TechUnsure = b.ApplyURL, "Principal Engineer - Rail Track Design", true
	if _, err := s.ApplyBoard(ctx, ApplyInput{
		BoardID: board, CompanyID: company, Company: "Fixtures", Platform: "greenhouse", Postings: []Posting{a, b},
	}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := s.PublicationPreview(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	rows := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(rows) != 2 {
		t.Fatalf("got %d rows", len(rows))
	}
	for _, row := range rows {
		var r struct {
			Title     string
			Published bool
			Old, New  struct {
				Decision string
			}
		}
		if err := json.Unmarshal(row, &r); err != nil {
			t.Fatal(err)
		}
		switch r.Title {
		case a.Title:
			if !r.Published || r.Old.Decision != "keep" || r.New.Decision != "keep" {
				t.Errorf("unexpected unchanged row %s", row)
			}
		case b.Title:
			if r.Published || r.Old.Decision != "unsure" || r.New.Decision != "drop" {
				t.Errorf("unexpected hidden row %s", row)
			}
		default:
			t.Errorf("unexpected title %q", r.Title)
		}
	}
}
