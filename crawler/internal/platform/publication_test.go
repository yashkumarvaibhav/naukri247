package platform

import (
	"testing"
	"time"
)

func TestPublicationEvidence(t *testing.T) {
	for _, raw := range []string{"03/04/2025", "March 2024", "2025-12", "0001-01-01T00:00:00", "1970-01-01T00:00:00Z", "9999-12-31", "2025-02-29"} {
		if PublicationTime(raw) != nil {
			t.Error(raw)
		}
	}
	p := Posting{}
	p.OfferDate("posted", "2024-03-01T00:30:00+05:30")
	if p.PostedAt == nil || p.PostedAt.UTC().Format(time.RFC3339) != "2024-02-29T19:00:00Z" {
		t.Fatal(p)
	}
	p.LabelledDates("Posted: 2024-03-02")
	if !p.DateConflict || p.PostedAt != nil {
		t.Fatal(p)
	}
	p.OfferDate("original.firstPublished", "2016-02-29")
	if p.DateConflict || p.PostedAt == nil || p.PostedAt.UTC().Format(time.DateOnly) != "2016-02-29" {
		t.Fatal(p)
	}
}
