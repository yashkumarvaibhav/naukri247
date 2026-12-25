package store

import (
	"context"
	"slices"
	"testing"
	"time"
)

const hiddenModel = "BAAI/bge-small-en-v1.5"

func TestHiddenTechPublication(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 4)
	exec := func(q string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	enabled := func(want bool) {
		t.Helper()
		if on, err := s.HiddenTechEnabled(ctx); err != nil || on != want {
			t.Fatalf("enabled %t, want %t: %v", on, want, err)
		}
	}
	enabled(false)
	defer func() { exec("UPDATE jobs.hidden_tech SET enabled=false") }()
	exec(`
 INSERT INTO jobs.last_checked_backfill DEFAULT VALUES;
 UPDATE jobs.jobs SET tech_unsure=true,first_seen_at=now()-interval '10 days',posted_at=now()-interval '11 days' WHERE id>1;
 UPDATE jobs.jobs SET apply_by='2000-01-01' WHERE id=4`)
	if ids, err := s.PendingVectors(ctx, hiddenModel, "r1"); err != nil || !slices.Equal(ids, []int64{1, 3, 2}) {
		t.Fatalf("pending %v: %v", ids, err)
	}
	texts, err := s.VectorTexts(ctx, []int64{1, 3, 2})
	if err != nil || len(texts) != 3 || texts[0].ID != 1 {
		t.Fatalf("batch order %v: %v", texts, err)
	}
	var vectors []JobVector
	for _, text := range texts {
		vectors = append(vectors, JobVector{ID: text.ID, Hash: text.Hash, Vector: vectorOf(7), TextChars: 200})
	}
	if n, err := s.SaveVectors(ctx, hiddenModel, "r1", vectors); err != nil || n != 3 {
		t.Fatalf("vectors %d: %v", n, err)
	}
	if c, err := s.FinishVectorRun(ctx, hiddenModel, "r1"); err != nil || c.Published != 1 || c.WithVector != 1 {
		t.Fatalf("denominator %+v %v", c, err)
	}
	if n, err := s.RefreshRoles(ctx, hiddenModel, "r1"); err != nil || n != 3 {
		t.Fatalf("predictions %d: %v", n, err)
	}
	check := func(query string) {
		t.Helper()
		var ok bool
		if err := s.pool.QueryRow(ctx, query).Scan(&ok); err != nil || !ok {
			t.Fatalf("%s: %v", query, err)
		}
	}
	check(`SELECT count(lead)=3 AND count(job_level)=3 FROM jobs.job_roles`)
	check(`SELECT published_jobs=1 AND jobs_with_vector=1 AND level_published_jobs=1 AND jobs_with_level=1 FROM jobs.job_vector_state`)
	exec(`UPDATE jobs.job_roles SET best='embedded_firmware',labels='{embedded_firmware}',lead=0.2 WHERE job_id=2;
 UPDATE jobs.job_roles SET best='none',labels=NULL,lead=-0.1 WHERE job_id=3`)
	rev := func() int64 {
		var n int64
		if err := s.pool.QueryRow(ctx, "SELECT revision FROM jobs.publication_hold_state").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := rev()
	old := readVectors(t, s, 0)[2]
	picks, err := s.PreviewHiddenTech(ctx)
	if err != nil || len(picks) != 1 || picks[0].ID != 2 || picks[0].Lead != 0.2 || !slices.Equal(picks[0].Fields, []string{"software_it", "hardware_electronics"}) || rev() != before {
		t.Fatalf("preview %+v: %v", picks, err)
	}
	enabled(false)
	check("SELECT count(*)=1 FROM jobs.published_jobs")
	if old.vector != nil {
		t.Fatal("hidden bytes")
	}
	set := func(on bool) {
		t.Helper()
		if err := s.SetHiddenTech(ctx, on); err != nil {
			t.Fatal(err)
		}
		enabled(on)
	}
	set(true)
	set(true)
	if rev() != before+1 || readVectors(t, s, old.revision)[2].vector == nil {
		t.Fatal("switch revision")
	}
	check(`SELECT count(*)=2 FROM jobs.published_jobs`)
	check(`SELECT p.subdomains='{embedded_firmware}' AND p.domains='{software_it,hardware_electronics}'
 AND j.subdomains='{software_general}' AND j.domains='{software_it}' AND j.tech_unsure
 AND p.first_seen_at=j.first_seen_at AND p.listed_at=j.posted_at AND p.posted_at=j.posted_at
 FROM jobs.published_matching_jobs p JOIN jobs.jobs j USING(id) WHERE id=2`)
	check(`SELECT publication_reason='role_table' AND publication_lead=0.2 AND publication_roles='embedded_firmware' FROM jobs.catalog_admin_jobs WHERE id=2`)
	if c, _, err := s.CheckVectorsAndRoles(ctx, hiddenModel, "r1"); err != nil || c.Published != 2 || c.WithVector != 2 || c.WithLevel != 2 {
		t.Fatalf("shown %+v %v", c, err)
	}
	// Start every case from a single valid prediction. Each veto must work alone.
	for name, stmt := range map[string]string{
		"lead":       "UPDATE jobs.job_roles SET lead=0.19 WHERE job_id=2",
		"none":       "UPDATE jobs.job_roles SET best='none',labels=NULL WHERE job_id=2",
		"absent":     "DELETE FROM jobs.job_vectors WHERE job_id=2",
		"no vector":  "UPDATE jobs.job_vectors SET vector=NULL WHERE job_id=2",
		"short":      "UPDATE jobs.job_vectors SET text_chars=199 WHERE job_id=2",
		"recipe":     "UPDATE jobs.job_vectors SET recipe='old' WHERE job_id=2",
		"model":      "UPDATE jobs.job_vectors SET model='old' WHERE job_id=2",
		"wrong hash": "UPDATE jobs.job_vectors SET text_hash='wrong' WHERE job_id=2",
		"domain":     "UPDATE jobs.jobs SET domains='{}' WHERE id=2",
		"country":    "UPDATE jobs.jobs SET country_codes='{US}' WHERE id=2",
		"closed":     "DELETE FROM jobs.jobs WHERE id=2",
		"stale":      "UPDATE jobs.job_sources SET last_seen_at=now()-interval '8 days' WHERE job_id=2",
		"no source":  "DELETE FROM jobs.job_sources WHERE job_id=2",
		"moderated":  "INSERT INTO jobs.job_moderation(job_id,hidden,reason) VALUES(2,true,'fixture hide')",
		"quarantine": "INSERT INTO jobs.board_quarantine(board_id,reason) SELECT board_id,'fixture hold' FROM jobs.job_sources WHERE job_id=2",
		"deadline":   "UPDATE jobs.jobs SET apply_by='2000-01-01' WHERE id=2",
		"title":      "UPDATE jobs.jobs SET title='Different' WHERE id=2",
		"text":       "UPDATE jobs.jobs SET description_hash='different' WHERE id=2",
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := s.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if err := lockJobWrites(ctx, tx); err != nil {
				t.Fatal(err)
			}
			if _, err = tx.Exec(ctx, stmt); err != nil {
				t.Fatal(err)
			}
			// Even an explicit prediction write cannot certify a stale or short vector.
			if _, err = tx.Exec(ctx, `INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead)
 SELECT job_id,'{backend}','backend',0.1,'v1',0.2 FROM jobs.job_vectors WHERE job_id=2
 ON CONFLICT DO NOTHING`); err != nil {
				t.Fatal(err)
			}
			var gone bool
			if err = tx.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM jobs.published_jobs WHERE id=2)
 AND NOT EXISTS(SELECT FROM jobs.published_matching_jobs WHERE id=2)
 AND NOT EXISTS(SELECT FROM jobs.published_job_vectors WHERE job_id=2 AND vector IS NOT NULL)
 AND NOT EXISTS(SELECT FROM jobs.published_hold_revision WHERE resolved_digest IS NOT NULL)`).Scan(&gone); err != nil || !gone {
				t.Fatalf("still shown: %v", err)
			}
		})
	}
	manifest := HoldManifest{BatchID: "returned", Jobs: []HoldJob{{JobID: 2, Action: "hold", Reason: "fixture hold after recovery"}}}
	plan, err := s.PlanPublicationHolds(ctx, manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Jobs[0].Basis = &plan.Jobs[0].Basis
	if _, err = s.ApplyPublicationHolds(ctx, manifest); err != nil {
		t.Fatal(err)
	}
	check("SELECT count(*)=1 FROM jobs.published_jobs")
	if _, err = s.RollbackPublicationHolds(ctx, manifest.BatchID); err != nil {
		t.Fatal(err)
	}
	check("SELECT count(*)=2 FROM jobs.published_jobs")
	set(false)
	check("SELECT count(*)=1 FROM jobs.published_jobs")
}

func TestHiddenTechDuringCrawl(t *testing.T) {
	s := testStore(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	in := vectorBoard(t, s, 1)
	if _, err := s.pool.Exec(ctx, `UPDATE jobs.jobs SET tech_unsure=true;
 INSERT INTO jobs.job_vectors(job_id,model,recipe,text_hash,vector,text_chars)
 SELECT id,'BAAI/bge-small-en-v1.5','r1',jobs.job_text_hash(title,description_hash),decode(repeat('01',384),'hex'),200 FROM jobs.jobs;
 INSERT INTO jobs.job_roles(job_id,labels,best,gap,table_version,lead) VALUES(1,'{fpga}','fpga',0.3,'v1',0.25)`); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.SetHiddenTech(ctx, false) }()
	if err := s.SetHiddenTech(ctx, true); err != nil {
		t.Fatal(err)
	}
	// Simulate a slow model response while a real board update and a
	// switch change queue behind the same job-write transaction.
	stale, err := s.VectorTexts(ctx, []int64{1})
	if err != nil || len(stale) != 1 {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = lockJobWrites(ctx, tx); err != nil {
		t.Fatal(err)
	}
	in.Postings[0].Plain += " New requirements."
	in.Postings[0].TechUnsure = true
	done := make(chan error, 2)
	go func() { _, err := s.ApplyBoard(ctx, in); done <- err }()
	go func() { done <- s.SetHiddenTech(ctx, false) }()
	if p, err := s.PreviewHiddenTech(ctx); err != nil || len(p) != 1 || !slices.Equal(p[0].Fields, []string{"hardware_electronics"}) {
		t.Fatalf("snapshot %v: %v", p, err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = <-done; err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.SaveVectors(ctx, hiddenModel, "r1", []JobVector{{ID: 1, Hash: stale[0].Hash, Vector: vectorOf(1), TextChars: 200}}); err != nil || n != 0 {
		t.Fatalf("stale write %d %v", n, err)
	}
	if err = s.SetHiddenTech(ctx, true); err != nil {
		t.Fatal(err)
	}
	if p, err := s.PreviewHiddenTech(ctx); err != nil || len(p) != 0 {
		t.Fatalf("stale prediction %v %v", p, err)
	}
}
