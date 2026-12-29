package store

import (
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

// Exercise the writer and the stored-only preview independently of HTTP.
// These are synthetic old rows without a saved observation clock or markup.
func TestReaderStoredDates(t *testing.T) {
	for _, tc := range []struct{ name, token, source string }{
		{platform.SuccessFactors, "jobs.fable.test", "sf.jobDate"},
		{platform.Freshteam, "acme.freshteam.com", "jsonld.datePosted"},
		{platform.ZohoRecruit, "acme.zohorecruit.in", "Date_Opened"},
		{platform.Keka, "acme", "publishedOn"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			st := testStore(t)
			b := seed.Board{Company: "Quill Orchard", Domain: "quill.test", Platform: tc.name, Token: tc.token}
			company, board, err := st.EnsureBoard(ctx, b.Company, b.Domain, b.Platform, b.Token, "", "", "", true)
			if err != nil {
				t.Fatal(err)
			}
			in := ApplyInput{CompanyID: company, BoardID: board, Company: b.Company, Platform: b.Platform}
			texts := []string{
				"Posted on 2024-02-29\nUpdated 2024-04-01",
				"Posted 3 days ago",
				"Modified 2024-03-04\nApply by 2024-05-05",
				"Posted 2024-01-02\nPublished 2024-02-03",
				"Related jobs\nPosted 2024-03-01",
				"Posted 2099-01-02",
				"2024-03-01",
			}
			titles := []string{"Software Engineer", "Data Analyst", "Developer", "Architect", "Tester", "Designer", "Manager"}
			var jobs []Posting
			for i, text := range texts {
				job := quillJob(i+1, titles[i])
				job.Plain = text
				jobs = append(jobs, job)
			}
			// Reader inputs can contain a future day. It must not survive
			// applyFull, even if accompanied by a valid-looking DateFact.
			future := &jobs[5]
			future.PostedAt = platform.PublicationTime("2099-01-02")
			future.DateFact = &platform.DateFact{Kind: "posted", Source: tc.source, Date: "2099-01-02", Precision: "day"}
			applyQuill(t, st, in, jobs...)
			rows, err := st.StoredPublication(ctx, b, board, 0, len(jobs), false)
			if err != nil || len(rows) != len(jobs) {
				t.Fatalf("stored preview returned %d rows, err %v", len(rows), err)
			}
			for _, r := range rows {
				if r.Stored != nil || r.SourceDate != nil || r.StoredFact != nil || r.SourceFact != nil {
					t.Errorf("unexpected stored evidence for %s: %v %v %+v %+v", r.SourceJobID, r.Stored, r.SourceDate, r.StoredFact, r.SourceFact)
				}
				switch r.SourceJobID {
				case "1":
					if r.Status != "fill" || r.Proposed == nil || r.Proposed.UTC().Format(time.RFC3339) != "2024-02-29T00:00:00Z" ||
						r.Fact == nil || r.Fact.Source != "text.label" || r.Fact.Precision != "day" || r.Fact.Approximate {
						t.Errorf("label status %s, proposed %v fact %+v", r.Status, r.Proposed, r.Fact)
					}
				case "4":
					if r.Status != "conflict" || r.Eligible() || r.Proposed != nil || r.Fact != nil {
						t.Errorf("conflicting labels: %s %v %+v", r.Status, r.Proposed, r.Fact)
					}
				case "6":
					if r.Status != "after_first_seen" || r.Eligible() {
						t.Errorf("future cached label: %s", r.Status)
					}
				default:
					if r.Status != "unsupported" || r.Proposed != nil || r.Fact != nil {
						t.Errorf("cached %s: %s %v %+v", r.SourceJobID, r.Status, r.Proposed, r.Fact)
					}
				}
			}
		})
	}
}
