package store

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/judge"
)

type testJudge func([]judge.Input) ([]float64, error)

func (testJudge) Close()                        {}
func (testJudge) GPUReady(context.Context) bool { return true }

type busyJudge struct{ testJudge }

func (busyJudge) GPUReady(context.Context) bool { return false }

func (fn testJudge) Grade(_ context.Context, in []judge.Input) ([]float64, error) { return fn(in) }

func TestJudgeConsumption(t *testing.T) {
	ctx := t.Context()
	s := testStore(t)
	vectorBoard(t, s, 4)
	sql := func(q string) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	sql("UPDATE jobs.judge_state SET answered=0, last_run=NULL")
	unexpected := testJudge(func([]judge.Input) ([]float64, error) { t.Fatal("unexpected model start"); return nil, nil })
	run := func(model testJudge, limit, want int) {
		t.Helper()
		if n, err := s.RunJudge(ctx, model, limit); err != nil || n != want {
			t.Fatalf("saved %d, want %d: %v", n, want, err)
		}
	}
	run(unexpected, 3, 0)
	sql(`INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
 SELECT gen_random_uuid(),id,text_version,'` + judge.Version + `','Skills: Python'
 FROM jobs.published_matching_jobs`)
	// Even a stale item that normal startup would prune survives GPU deferral.
	sql(`INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
 SELECT gen_random_uuid(),id,text_version+1,'` + judge.Version + `','Skills: Python'
 FROM jobs.published_matching_jobs LIMIT 1`)
	sql("UPDATE jobs.judge_state SET last_run='2026-12-01 01:00:00+00'")
	if saved, err := s.RunJudge(ctx, busyJudge{unexpected}, 3); saved != 0 || !errors.Is(err, ErrGPUBusy) || err.Error() != "judge waits: GPU busy" {
		t.Fatal("busy result")
	}
	var untouched bool
	if err := s.pool.QueryRow(ctx, `SELECT last_run='2026-12-01 01:00:00+00' AND answered=0
    AND (SELECT count(*) FROM jobs.judge_requests)=5 FROM jobs.judge_state`).Scan(&untouched); err != nil || !untouched {
		t.Fatal("busy probe changed queue or heartbeat", err)
	}
	if _, err := s.RunJudge(ctx, testJudge(func([]judge.Input) ([]float64, error) { return nil, errors.New("no answer") }), 3); err == nil {
		t.Fatal("expected failure")
	}
	first := true
	model := testJudge(func(in []judge.Input) ([]float64, error) {
		run(unexpected, 3, 0) // overlapping command must not start
		if first {
			if len(in) != 3 {
				t.Fatal("daily cap")
			}
			first = false
			sql("DELETE FROM jobs.judge_requests WHERE job_id=(SELECT min(job_id) FROM jobs.judge_requests)")
		}
		grades := make([]float64, len(in))
		for i, row := range in {
			if row.Facts != "Skills: Python" || row.Title != "Software Engineer" || row.Text == "" {
				t.Fatal("unexpected model input")
			}
			grades[i] = 2
		}
		return grades, nil
	})
	run(model, 3, 3)
	sql(`INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
 SELECT gen_random_uuid(),id,text_version,'` + judge.Version + `','Skills: Python'
 FROM jobs.published_matching_jobs LIMIT 1`)
	run(unexpected, 3, 0)
	sql("UPDATE jobs.judge_state SET utc_day=utc_day-1")
	run(model, 3, 1)
	var count int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.judge_answers").Scan(&count); err != nil || count != 4 {
		t.Fatal("lost or resurrected work", err)
	}
	sql(`INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
 SELECT gen_random_uuid(),id,text_version+1,'` + judge.Version + `','Skills: Python' FROM jobs.published_matching_jobs`)
	run(unexpected, 3, 0)
	sql("UPDATE jobs.judge_state SET answered=0, last_run=NULL")
}

func TestJudgeEmptyAndAccountDeletion(t *testing.T) {
	ctx := t.Context()
	s := testStore(t)
	vectorBoard(t, s, 1)
	t.Setenv("NAUKRI247_JUDGE_MODAL_KEY", "synthetic")
	t.Setenv("NAUKRI247_JUDGE_MODAL_SECRET", "synthetic")
	dir := t.TempDir()
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("empty poll contacted server") }))
	defer server.Close()
	m, err := judge.NewRemote(server.URL, dir, 12)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.RunJudge(ctx, m, JudgeDaily); err != nil || n != 0 {
		t.Fatal("empty poll")
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("empty poll spent a start")
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO jobs.judge_requests(token,job_id,text_version,judge_version,facts)
 SELECT gen_random_uuid(),id,text_version,$1,'Skills: Python' FROM jobs.published_matching_jobs LIMIT 1`, judge.Version)
	if err != nil {
		t.Fatal(err)
	}
	model := testJudge(func(in []judge.Input) ([]float64, error) {
		// Simulate account cleanup on another connection during inference.
		tag, err := s.pool.Exec(ctx, "DELETE FROM jobs.judge_requests")
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatal("cleanup")
		}
		return []float64{3}, nil
	})
	if n, err := s.RunJudge(ctx, model, JudgeDaily); err != nil || n != 0 {
		t.Fatal("published after deletion")
	}
	var count int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM jobs.judge_answers").Scan(&count); err != nil || count != 0 {
		t.Fatal("resurrected answer")
	}
}
