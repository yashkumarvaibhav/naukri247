package store

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/roles"
)

func TestSecondJudge(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	vectorBoard(t, s, 3)
	exec := func(q string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	switchTo := func(on bool) {
		t.Helper()
		if _, err := s.SetSecondJudge(ctx, on); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO jobs.judge_lines VALUES ('fixture','jd_role',-0.8,-0.7,-0.04),('fixture','title_role:strong',-0.9,-0.85,-0.04)")
	defer exec("DELETE FROM jobs.judge_lines WHERE table_version='fixture'")
	defer switchTo(false)
	requireWriterState(t, s, "SELECT NOT judge_enabled FROM jobs.publication_hold_state")
	fillVectors(t, s, 7)
	exec(`
		UPDATE jobs.jobs SET details=jsonb_set(coalesce(details,'{}'),'{role_evidence}','{"reason":"jd_role"}');
		UPDATE jobs.job_vectors SET model='BAAI/bge-small-en-v1.5',recipe='r1',
			text_chars=CASE WHEN job_id=2 THEN 0 ELSE 250 END;
		INSERT INTO jobs.job_roles(job_id,best,gap,table_version,judge_body,lead)
			SELECT id,'none',1,'fixture',-0.1,CASE WHEN id=3 THEN -0.01 ELSE -1 END FROM jobs.jobs`)
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.publication_holds WHERE active)")
	var preview bytes.Buffer
	if err := s.PreviewSecondJudge(ctx, &preview); err != nil || strings.Count(preview.String(), "\n") != 2 ||
		!strings.Contains(preview.String(), "Acme") || !strings.Contains(preview.String(), "jd_role") {
		t.Fatalf("preview %q: %v", preview.String(), err)
	}
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_jobs")
	requireWriterState(t, s, "SELECT NOT judge_enabled FROM jobs.publication_hold_state")
	requireWriterState(t, s, "SELECT NOT EXISTS (SELECT FROM jobs.publication_holds WHERE active)")
	exec("SELECT jobs.prepare_browse()")
	switchTo(true)
	switchTo(true)
	requireWriterState(t, s, "SELECT count(*)=2 AND min(id)=2 FROM jobs.published_jobs")
	table, err := roles.Load()
	if err != nil {
		t.Fatal(err)
	}
	version := table.Version
	held := func(want bool) {
		t.Helper()
		query := "SELECT EXISTS (SELECT FROM jobs.publication_holds WHERE active AND job_id=1 AND batch_id='automatic-judge')"
		if !want {
			query = strings.Replace(query, "SELECT EXISTS", "SELECT NOT EXISTS", 1)
		}
		requireWriterState(t, s, query)
		checkBrowseIDs(t, s)
	}
	exec("UPDATE jobs.job_roles SET table_version='unknown' WHERE job_id=1")
	held(false)
	exec("UPDATE jobs.job_roles SET table_version='" + version + "',lead=-0.39,judge_body=-0.04 WHERE job_id=1")
	held(false)
	exec("UPDATE jobs.job_roles SET lead=-0.40 WHERE job_id=1")
	held(true)
	exec("UPDATE jobs.job_roles SET lead=-0.39 WHERE job_id=1")
	held(true)
	exec("UPDATE jobs.job_roles SET lead=-0.389 WHERE job_id=1")
	held(false)
	exec("UPDATE jobs.job_roles SET lead=-0.40,judge_body=-0.039 WHERE job_id=1")
	held(false)
	exec("UPDATE jobs.job_roles SET table_version='fixture',lead=-1,judge_body=-0.1 WHERE job_id=1")
	held(true)
	exec("UPDATE jobs.job_roles SET judge_body=NULL WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_jobs")
	exec("UPDATE jobs.job_roles SET judge_body=-0.04,lead=-0.8 WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=2 FROM jobs.published_jobs")
	exec("UPDATE jobs.job_roles SET lead=-0.75 WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=2 FROM jobs.published_jobs")
	exec("UPDATE jobs.job_roles SET best='backend',labels=ARRAY['backend'],lead=0.5 WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_jobs")
	exec("UPDATE jobs.job_roles SET best='none',labels=NULL,lead=-1 WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=2 FROM jobs.published_jobs")
	exec(`UPDATE jobs.jobs SET details='{"role_evidence":{"reason":"title_role","evidence_strength":"supporting"}}' WHERE id=1`)
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_jobs")
	exec(`UPDATE jobs.jobs SET details='{"role_evidence":{"reason":"title_role","evidence_strength":"strong"}}' WHERE id=1`)
	requireWriterState(t, s, "SELECT count(*)=2 FROM jobs.published_jobs")
	exec("UPDATE jobs.job_roles SET table_version='" + version + "',lead=-0.50,judge_body=0.061 WHERE job_id=1")
	held(false)
	exec("UPDATE jobs.job_roles SET judge_body=0.06 WHERE job_id=1")
	held(true)
	exec("UPDATE jobs.job_roles SET lead=-0.49 WHERE job_id=1")
	held(true)
	exec("UPDATE jobs.job_vectors SET vector=NULL WHERE job_id=1")
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.published_jobs")
	exec(`UPDATE jobs.job_roles SET lead=-1 WHERE job_id=3;
		INSERT INTO jobs.publication_holds(job_id,batch_id,reason) VALUES (3,'review','manual review'),(3,'automatic-age','age hold')`)
	requireWriterState(t, s, "SELECT count(*)=3 FROM jobs.publication_holds WHERE active")
	if _, err := s.RefreshRoles(ctx, hiddenModel, "r1"); err != nil {
		t.Fatal(err)
	}
	requireWriterState(t, s, "SELECT table_version<>'fixture' FROM jobs.job_roles WHERE job_id=3")
	switchTo(false)
	requireWriterState(t, s, "SELECT count(*)=2 AND bool_and(batch_id IN ('review','automatic-age')) FROM jobs.publication_holds WHERE active")

	// Even when vector metadata reports enough text, corrupt bytes must
	// leave the ordinary prediction without corroboration.
	changes := []roleChange{{id: 3}}
	if err := s.judgeBodies(ctx, table, map[int64]int{3: 0}, changes); err != nil || changes[0].body == nil {
		t.Fatalf("missing control verdict: %v", err)
	}
	exec("UPDATE jobs.jobs SET description='invalid'::bytea WHERE id=3")
	changes[0].body = nil
	if err := s.judgeBodies(ctx, table, map[int64]int{3: 0}, changes); err != nil {
		t.Fatal(err)
	}
	if changes[0].body != nil {
		t.Fatal("corrupt description supplied a judge verdict")
	}
}

type failingJudgeRows struct {
	pgx.Rows
	count int
	err   error
}

func (r *failingJudgeRows) Next() bool { return r.count < 3 }
func (r *failingJudgeRows) Err() error { return r.err }
func (r *failingJudgeRows) Scan(dest ...any) error {
	r.count++
	*dest[1].(*string) = strings.Repeat("x", 5000)
	return nil
}

func TestJudgePreviewReadFailure(t *testing.T) {
	rows := &failingJudgeRows{err: errors.New("read interrupted")}
	var out bytes.Buffer
	if err := writeJudgePreview(rows, &out); !errors.Is(err, rows.err) || rows.count != 3 || out.Len() != 0 {
		t.Fatalf("read %d rows, emitted %d bytes, error %v", rows.count, out.Len(), err)
	}
}
