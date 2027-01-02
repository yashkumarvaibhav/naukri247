package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Exercise 40 separate clients, even though ApplyBoard already serializes
// writers via (247,13). Alternate the control to avoid comparing cold vs warm.
func TestBrowseFortySites(t *testing.T) {
	s := testStore(t)
	rollbackWide(t, s)
	// ApplyBoard always reads these nullable fields, even for the single-city
	// postings here. Supply only writer storage, keeping the pre-059 views.
	cutoverExec(t, s, "ALTER TABLE jobs.jobs ADD COLUMN place_line text, ADD COLUMN wide_city text")
	ctx := t.Context()
	cfg := s.pool.Config()
	cfg.MaxConns = 42
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	inputs := make([]ApplyInput, 40)
	for i := range inputs {
		token := fmt.Sprintf("site%d", i)
		company, board, err := s.EnsureBoard(ctx, token, token+".test", "greenhouse", token, "", "", "", true)
		if err != nil {
			t.Fatal(err)
		}
		in := ApplyInput{CompanyID: company, BoardID: board, Company: token, Platform: "greenhouse"}
		for j := range 50 {
			id := fmt.Sprint(j)
			p := sample(id, "https://"+token+".test/"+id, token+"-"+id)
			p.ApplyNorm, p.Title = p.ApplyURL, token+" engineer "+id
			in.Postings = append(in.Postings, p)
		}
		if r, err := s.ApplyBoard(ctx, in); err != nil || r.New != 50 {
			t.Fatalf("seed %d: %+v %v", i, r, err)
		}
		inputs[i] = in
	}
	exec := func(sql string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO jobs.last_checked_backfill DEFAULT VALUES; ANALYZE jobs.jobs; ANALYZE jobs.job_sources")
	up, _ := speedScripts(t)
	addIndex, removeIndex := companyIndexScripts(t)
	// Compare only the live 057 baseline against 057+058 in A B B A order.
	// Keep one warm-up and one trigger-off run outside the comparison.
	round := 0
	runMode := func(mode string) float64 {
		t.Helper()
		exec(removeIndex)
		exec(up)
		if mode == "057+058" {
			exec(addIndex)
		}
		action := "ENABLE"
		if mode == "off" {
			action = "DISABLE"
		}
		exec(fmt.Sprintf(`DO $$ DECLARE r record; BEGIN
			FOR r IN SELECT tgrelid::regclass AS tbl,tgname FROM pg_trigger
				WHERE tgfoid='jobs.dirty_browse()'::regprocedure LOOP
				EXECUTE format('ALTER TABLE %%s %s TRIGGER %%I',r.tbl,r.tgname);
			END LOOP;
		END $$`, action))
		// Each site changes a title and advances every source across midnight.
		// Keep control setup, including a fresh baseline, outside the timer.
		exec("UPDATE jobs.job_sources SET last_seen_at=now()-interval '1 day'")
		exec("DELETE FROM jobs.browse_state; SELECT jobs.prepare_browse()")
		round++
		for i := range inputs {
			inputs[i].Postings[0].Title = fmt.Sprintf("site%d engineer revision %d", i, round)
		}
		start := make(chan struct{})
		done := make(chan error, len(inputs))
		for _, in := range inputs {
			go func() {
				worker := &Store{pool: pool, dict: s.dict, skillID: s.skillID, hook: s.hook}
				<-start
				got, err := worker.ApplyBoard(ctx, in)
				if err == nil && (got.Unchanged != 49 || got.Updated != 1) {
					err = fmt.Errorf("unexpected confirmation result %+v", got)
				}
				done <- err
			}()
		}
		begin := time.Now()
		close(start)
		for range inputs {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
		ms := float64(time.Since(begin)) / float64(time.Millisecond)
		if mode != "off" && mode != "warm" {
			requireWriterState(t, s, "SELECT count(*)=40 FROM jobs.browse_changes")
			checkBrowseIDs(t, s)
		}
		return ms
	}
	_ = runMode("warm")
	offMs := runMode("off")
	t.Logf("40 sites x 50 jobs mode=off ms=%.2f", offMs)
	res := compareABBA(3, 5, func(cand bool) float64 {
		if cand {
			return runMode("057+058")
		}
		return runMode("057")
	}, func(base float64) float64 {
		return base * 1.05
	})
	exec(up)
	exec(addIndex)
	ratio := 0.0
	if res.baseMed > 0 {
		ratio = res.candMed / res.baseMed
	}
	t.Logf("058 on 057 median writer ratio %.4f (057=%.2fms 057+058=%.2fms retried=%t 057_samples=%.2f 057+058_samples=%.2f)",
		ratio, res.baseMed, res.candMed, res.retried, res.base, res.cand)
	if !res.ok {
		t.Errorf("058 on 057 writer slowdown %.2f%% exceeds 5%% (057=%.2fms 057+058=%.2fms retried=%t)",
			(ratio-1)*100, res.baseMed, res.candMed, res.retried)
	}
}
