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
