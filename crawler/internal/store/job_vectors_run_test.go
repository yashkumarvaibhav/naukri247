package store_test

import (
	"errors"
	"strings"
	"testing"
	"time"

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
	// Neither does a model that hangs, and the lock is free again afterwards.
	hanging := opt
	hanging.Device, hanging.Start = "hangs-at-start", time.Second
	if _, err := meaning.Run(ctx, s, hanging); err == nil || errors.Is(err, meaning.ErrRunning) {
		t.Fatalf("hanging model: %v", err)
	}
	if result, err = meaning.Run(ctx, s, opt); err != nil || result.Pending != 1 || result.Counts.WithVector != 3 {
		t.Fatalf("second run: %+v %v", result, err)
	}
	// A run cut short by its limit leaves the time of the last finished run alone.
	in.Postings[0].Title, in.Postings[2].Title = "Backend Engineer 1", "Backend Engineer 3"
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	var before, after time.Time
	if err := pool.QueryRow(ctx, `SELECT finished_at FROM jobs.job_vector_state`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	limited := opt
	limited.Limit = 1
	if result, err := meaning.Run(ctx, s, limited); err != nil || !result.Partial || result.Saved != 1 || result.Counts.WithVector != 2 {
		t.Fatalf("limited run: %+v %v", result, err)
	}
	if err := pool.QueryRow(ctx, `SELECT finished_at FROM jobs.job_vector_state`).Scan(&after); err != nil || !after.Equal(before) {
		t.Fatalf("the limited run moved the time from %s to %s: %v", before, after, err)
	}
	if result, err := meaning.Run(ctx, s, opt); err != nil || result.Partial || result.Saved != 1 {
		t.Fatalf("run without a limit: %+v %v", result, err)
	}
	if err := pool.QueryRow(ctx, `SELECT finished_at FROM jobs.job_vector_state`).Scan(&after); err != nil || !after.After(before) {
		t.Fatalf("the finished run did not move the time: %v", err)
	}
	var distinct, finished int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT vector), (SELECT jobs_with_vector FROM jobs.job_vector_state)
		FROM jobs.job_vectors`).Scan(&distinct, &finished); err != nil || distinct != 3 || finished != 3 {
		t.Fatalf("stored: %d %d %v", distinct, finished, err)
	}

	// The oldest job is shown. A newer pair straddles the length threshold
	// in Unicode characters, while both are well over 200 bytes.
	in.Postings[0].Plain = "A different posting."
	for i := 1; i <= 2; i++ {
		in.Postings[i].Plain = strings.Repeat("क", 198+i)
		in.Postings[i].TechUnsure = true
	}
	if _, err := s.ApplyBoard(ctx, in); err != nil {
		t.Fatal(err)
	}
	if result, err := meaning.Run(ctx, s, limited); err != nil || !result.Partial || result.Pending != 3 || result.Counts != (store.VectorCounts{Published: 1, WithVector: 1}) {
		t.Fatalf("shown job did not go first: %+v %v", result, err)
	}
	if result, err := meaning.Run(ctx, s, opt); err != nil || result.Saved != 2 || result.RolesWritten != 2 || result.Counts.Published != 1 {
		t.Fatalf("unsure pass: %+v %v", result, err)
	}
	var valid bool
	if err := pool.QueryRow(ctx, `SELECT array_agg(text_chars ORDER BY job_id)='{199,200}' AND count(lead)=2 AND count(job_level)=2
		FROM jobs.job_vectors JOIN jobs.job_roles USING(job_id) WHERE job_id IN (2,3)`).Scan(&valid); err != nil || !valid {
		t.Fatalf("missing lead, level or character count: %v", err)
	}
}
