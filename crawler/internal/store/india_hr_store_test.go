package store

import (
	"context"
	"testing"
)

// Migration 010 admits keka and zohorecruit boards. They share the store's
// requisition/URL dedup, two-successful-miss expiry, pre-delete hook and
// fingerprints with every other platform; a truncated or failed board never
// advances misses.
func TestKekaAndZohoBoardsDedupAndExpire(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	company, kekaBoard, err := s.EnsureBoard(ctx, "Acme", "acme.keka.com", "keka", "acme", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	_, zohoBoard, err := s.EnsureBoard(ctx, "Acme", "acme.keka.com", "zohorecruit", "acme.zohorecruit.in", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	p := sample("101", "https://acme.keka.com/careers/jobdetails/101", "ACME-12")
	res, err := s.ApplyBoard(ctx, ApplyInput{BoardID: kekaBoard, CompanyID: company, Company: "Acme", Platform: "keka", Postings: []Posting{p}})
	if err != nil || res.New != 1 {
		t.Fatalf("initial %+v %v", res, err)
	}
	// Same company and requisition id on the other system: another source, not a new job.
	z := sample("900000000000001", "https://acme.zohorecruit.in/jobs/Careers/900000000000001/Software-Engineer?source=CareerSite", "ACME-12")
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: zohoBoard, CompanyID: company, Company: "Acme", Platform: "zohorecruit", Postings: []Posting{z}})
	if err != nil || res.Merged != 1 || res.New != 0 {
		t.Fatalf("merge %+v %v", res, err)
	}
	// A repeat sees the same job, not a new one.
	res, err = s.ApplyBoard(ctx, ApplyInput{BoardID: kekaBoard, CompanyID: company, Company: "Acme", Platform: "keka", Postings: []Posting{p}})
	if err != nil || res.New != 0 {
		t.Fatalf("repeat %+v %v", res, err)
	}
	for i := 0; i < 3; i++ {
		if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: zohoBoard, CompanyID: company, Company: "Acme", Platform: "zohorecruit", Truncated: true}); err != nil {
			t.Fatal(err)
		}
		if err = s.MarkBoardFailure(ctx, zohoBoard, "error", "zohorecruit page has no careers portal data"); err != nil {
			t.Fatal(err)
		}
	}
	var missed int
	if err = s.pool.QueryRow(ctx, `SELECT missed_runs FROM jobs.job_sources WHERE board_id=$1`, zohoBoard).Scan(&missed); err != nil || missed != 0 {
		t.Fatalf("missed=%d err=%v", missed, err)
	}
	hooks := 0
	s.SetPreDeleteHook(func(context.Context, []Snapshot) error { hooks++; return nil })
	for _, b := range []struct {
		id       int64
		platform string
	}{{kekaBoard, "keka"}, {zohoBoard, "zohorecruit"}} {
		for i := 0; i < 2; i++ {
			if _, err = s.ApplyBoard(ctx, ApplyInput{BoardID: b.id, CompanyID: company, Company: "Acme", Platform: b.platform}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if hooks != 1 {
		t.Fatalf("hooks=%d", hooks)
	}
	st, err := s.Stats(ctx)
	if err != nil || st.OpenJobs != 0 || st.DupURL != 0 || st.DupReq != 0 {
		t.Fatalf("stats=%+v err=%v", st, err)
	}
	var fingerprints int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM jobs.expired_jobs`).Scan(&fingerprints); err != nil || fingerprints < 1 {
		t.Fatalf("fingerprints=%d err=%v", fingerprints, err)
	}
}
