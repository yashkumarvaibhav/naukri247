package store_test

import (
	"errors"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/meaning"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// The whole command against PostgreSQL. Only the model is replaced.
func TestJobVectorsRunFillsTheDatabase(t *testing.T) {
	ctx := t.Context()
	s, pool := store.CrawlTestStore(t)
	company, board, err := s.EnsureBoard(ctx, "Acme", "vector-run.test", "greenhouse", "vector-run", "", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	in := store.ApplyInput{BoardID: board, CompanyID: company, Company: "Acme", Platform: "greenhouse"}
	for _, id := range []string{"1", "2", "3"} {
		in.Postings = append(in.Postings, store.Posting{SourceJobID: id, RequisitionID: "REQ-" + id,
			Title: "Engineer " + id, Locations: []string{"Pune"}, CountryCodes: []string{"IN"},
			WorkMode: "onsite", JobType: "full-time", ApplyURL: "https://example.com/" + id,
			ApplyNorm: "https://example.com/" + id, Plain: "Requirements\nKnows Go. Opening " + id, HasPlain: true,
			Domains: []string{"software_it"}, Subdomains: []string{"backend"}})
	}
	if r, err := s.ApplyBoard(ctx, in); err != nil || r.New != 3 {
		t.Fatalf("seed: %+v %v", r, err)
	}
	opt := meaning.Options{Python: "python3", Script: "../meaning/testdata/fake_model.py", Device: "cpu"}

	release, ok, err := s.LockVectorRun(ctx)
	if err != nil || !ok {
		t.Fatalf("lock: %t %v", ok, err)
	}
	if _, err := meaning.Run(ctx, s, opt); !errors.Is(err, meaning.ErrRunning) {
		t.Fatalf("second copy: %v", err)
	}
	release()

	result, err := meaning.Run(ctx, s, opt)
	if err != nil || result.Pending != 3 || result.Saved != 3 || result.Counts != (store.VectorCounts{Published: 3, WithVector: 3}) {
		t.Fatalf("first run: %+v %v", result, err)
	}
	var planned float64
	if err := pool.QueryRow(ctx, `SELECT reltuples FROM pg_class WHERE oid = 'jobs.job_vectors'::regclass`).Scan(&planned); err != nil || planned != 3 {
		t.Fatalf("statistics after the run: %v %v", planned, err)
	}
	in.Postings[1].Title = "Backend Engineer 2"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if counts, err := s.CountVectors(ctx, meaning.Model, meaning.Recipe); err != nil || counts.WithVector != 2 {
		t.Fatalf("after a new title: %+v %v", counts, err)
	}
	// A broken answer changes neither the vectors nor the record of the last finished run.
	broken := opt
	broken.Device = "short"
	if _, err := meaning.Run(ctx, s, broken); err == nil {
		t.Fatal("a short answer was accepted")
	}
	if result, err = meaning.Run(ctx, s, opt); err != nil || result.Pending != 1 || result.Counts.WithVector != 3 {
		t.Fatalf("second run: %+v %v", result, err)
	}
	var distinct, finished int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT vector), (SELECT jobs_with_vector FROM jobs.job_vector_state)
		FROM jobs.job_vectors`).Scan(&distinct, &finished); err != nil || distinct != 3 || finished != 3 {
		t.Fatalf("stored: %d %d %v", distinct, finished, err)
	}
}
