package meaning

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// memoryStore keeps jobs and answers in maps. Saving can fail like a lost database would.
type memoryStore struct {
	texts    map[int64]store.VectorText
	vectors  map[int64][]byte
	busy     bool
	released bool
	finished int
	saves    int
	failSave int
}

func newMemoryStore(n int) *memoryStore {
	m := &memoryStore{texts: map[int64]store.VectorText{}, vectors: map[int64][]byte{}}
	for i := range n {
		id := int64(i + 1)
		m.texts[id] = store.VectorText{ID: id, Title: fmt.Sprint("Engineer ", id), Text: "Builds things.\nLine two.", Hash: []byte{byte(id)}}
	}
	return m
}

func (m *memoryStore) LockVectorRun(context.Context) (func(), bool, error) {
	return func() { m.released = true }, !m.busy, nil
}

func (m *memoryStore) PendingVectors(_ context.Context, model, recipe string) ([]int64, error) {
	if model != Model || recipe != Recipe {
		return nil, errors.New("unexpected model or recipe")
	}
	var ids []int64
	for id := int64(len(m.texts)); id > 0; id-- {
		if m.vectors[id] == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (m *memoryStore) VectorTexts(_ context.Context, ids []int64) ([]store.VectorText, error) {
	var out []store.VectorText
	for _, id := range ids {
		out = append(out, m.texts[id])
	}
	return out, nil
}

func (m *memoryStore) SaveVectors(_ context.Context, _, _ string, vectors []store.JobVector) (int, error) {
	m.saves++
	if m.saves == m.failSave {
		return 0, errors.New("connection lost")
	}
	for _, v := range vectors {
		m.vectors[v.ID] = v.Vector
	}
	return len(vectors), nil
}

func (m *memoryStore) FinishVectorRun(context.Context, string, string) (store.VectorCounts, error) {
	m.finished++
	return store.VectorCounts{Published: len(m.texts), WithVector: len(m.vectors)}, nil
}

func options(mode string) Options {
	return Options{Python: "python3", Script: "testdata/fake_model.py", Device: mode}
}

func TestRunFillsEveryPendingJobInBatches(t *testing.T) {
	m := newMemoryStore(BatchSize + 5)
	result, err := Run(t.Context(), m, options("cpu"))
	if err != nil || result.Pending != BatchSize+5 || result.Saved != BatchSize+5 || result.Counts.WithVector != BatchSize+5 {
		t.Fatalf("%+v %v", result, err)
	}
	if m.saves != 2 || m.finished != 1 || !m.released {
		t.Errorf("saves=%d finished=%d released=%t", m.saves, m.finished, m.released)
	}
	// Each job gets the answer for its own text.
	sum := sha256.Sum256([]byte("Engineer 3|Builds things.\nLine two."))
	if got := m.vectors[3]; len(got) != store.VectorSize || !strings.HasPrefix(string(got), string(sum[:])) {
		t.Error("job 3 has another job's vector")
	}

	// Nothing pending: the model is not started, the run still counts as finished.
	result, err = Run(t.Context(), m, Options{Python: "/does/not/exist"})
	if err != nil || result.Pending != 0 || m.finished != 2 {
		t.Fatalf("idle run: %+v %v", result, err)
	}
}

func TestRunHonoursTheLimitAndASecondCopy(t *testing.T) {
	m := newMemoryStore(9)
	opt := options("cpu")
	opt.Limit = 4
	if result, err := Run(t.Context(), m, opt); err != nil || result.Pending != 9 || result.Saved != 4 || m.vectors[9] == nil || m.vectors[1] != nil {
		t.Fatalf("limit: %+v %v", result, err)
	}
	// Five jobs are left, so this was not a finished run and must not feed the API's safety stop.
	if m.finished != 0 {
		t.Error("a run cut short by the limit counts as finished")
	}
	opt.Limit = 5
	if result, err := Run(t.Context(), m, opt); err != nil || result.Saved != 5 || m.finished != 1 {
		t.Fatalf("a limit that leaves nothing behind: %+v %v finished=%d", result, err, m.finished)
	}
	busy := newMemoryStore(3)
	busy.busy = true
	if _, err := Run(t.Context(), busy, options("cpu")); !errors.Is(err, ErrRunning) || busy.finished != 0 || busy.saves != 0 {
		t.Fatalf("second copy: %v", err)
	}
}

func TestRunWritesNothingFromABrokenBatch(t *testing.T) {
	for _, mode := range []string{"crash", "recipe", "short", "size", "zero"} {
		m := newMemoryStore(3)
		if _, err := Run(t.Context(), m, options(mode)); err == nil || m.saves != 0 || m.finished != 0 || !m.released {
			t.Errorf("%s: err=%v saves=%d finished=%d", mode, err, m.saves, m.finished)
		}
	}
}

func TestRunKeepsFinishedBatchesWhenLaterOnesFail(t *testing.T) {
	m := newMemoryStore(BatchSize + 5)
	if result, err := Run(t.Context(), m, options("dies-later")); err == nil || result.Saved != BatchSize || len(m.vectors) != BatchSize || m.finished != 0 {
		t.Fatalf("model died: %+v %v", result, err)
	}
	// The next run picks up only what is missing.
	if result, err := Run(t.Context(), m, options("cpu")); err != nil || result.Pending != 5 || result.Saved != 5 {
		t.Fatalf("next run: %+v %v", result, err)
	}
	lost := newMemoryStore(BatchSize + 5)
	lost.failSave = 2
	if result, err := Run(t.Context(), lost, options("cpu")); err == nil || result.Saved != BatchSize || lost.finished != 0 {
		t.Fatalf("database lost: %+v %v", result, err)
	}
}

// The fake model fails when it finds a variable outside its own short list.
func TestTheModelGetsNoCredentials(t *testing.T) {
	for _, name := range []string{"DATABASE_URL", "NAUKRI247_ENV_FILE", "NAUKRI247_R2_SECRET", "PGPASSWORD", "AWS_SECRET_ACCESS_KEY", "HTTPS_PROXY"} {
		t.Setenv(name, "postgres://user:synthetic-secret@db.example/jobs")
	}
	t.Setenv("HF_HOME", "/models")
	m := newMemoryStore(3)
	if result, err := Run(t.Context(), m, options("environment")); err != nil || result.Saved != 3 {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	m := newMemoryStore(3)
	if _, err := Run(ctx, m, options("cpu")); err == nil || m.finished != 0 {
		t.Fatalf("cancelled run: %v", err)
	}
}
