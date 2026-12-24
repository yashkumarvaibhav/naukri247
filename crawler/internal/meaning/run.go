// Package meaning fills the job vectors for matching by meaning. The model runs in a separate
// Python process that sees public job texts only and has no access to the database.
package meaning

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Model and Recipe must match tools/meaning/recipe.py and the API's meaning-table.json.
const (
	Model  = "BAAI/bge-small-en-v1.5"
	Recipe = "r1"
	// BatchSize jobs are sent to the model and written in one short transaction.
	BatchSize = 200
)

// ErrRunning means that another job-vectors command is at work.
var ErrRunning = errors.New("another job-vectors run is active")

// Store is the part of the job database a run needs.
type Store interface {
	LockVectorRun(ctx context.Context) (release func(), ok bool, err error)
	PendingVectors(ctx context.Context, model, recipe string) ([]int64, error)
	VectorTexts(ctx context.Context, ids []int64) ([]store.VectorText, error)
	SaveVectors(ctx context.Context, model, recipe string, vectors []store.JobVector) (int, error)
	FinishVectorRun(ctx context.Context, model, recipe string) (store.VectorCounts, error)
}

// Options name the model process. Limit 0 means all pending jobs.
type Options struct {
	Python, Script, Device string
	Limit                  int
}

// Result counts what a run found and stored. Counts is set only by a finished run.
type Result struct {
	Pending, Saved int
	Counts         store.VectorCounts
}

// Run gives every published job without a current vector a new one. Finished batches stay when a
// later one fails, and the next run continues with the rest.
func Run(ctx context.Context, st Store, opt Options) (Result, error) {
	var result Result
	release, ok, err := st.LockVectorRun(ctx)
	if err != nil {
		return result, err
	}
	if !ok {
		return result, ErrRunning
	}
	defer release()
	ids, err := st.PendingVectors(ctx, Model, Recipe)
	if err != nil {
		return result, err
	}
	result.Pending = len(ids)
	if opt.Limit > 0 && len(ids) > opt.Limit {
		ids = ids[:opt.Limit]
	}
	if len(ids) > 0 {
		if err := fill(ctx, st, opt, ids, &result); err != nil {
			return result, err
		}
	}
	result.Counts, err = st.FinishVectorRun(ctx, Model, Recipe)
	return result, err
}

func fill(ctx context.Context, st Store, opt Options, ids []int64, result *Result) error {
	model, err := start(ctx, opt)
	if err != nil {
		return err
	}
	defer model.stop()
	for len(ids) > 0 {
		n := min(BatchSize, len(ids))
		texts, err := st.VectorTexts(ctx, ids[:n])
		if err != nil {
			return err
		}
		ids = ids[n:]
		if len(texts) == 0 {
			continue
		}
		vectors, err := model.embed(texts)
		if err != nil {
			return err
		}
		saved, err := st.SaveVectors(ctx, Model, Recipe, vectors)
		if err != nil {
			return err
		}
		result.Saved += saved
	}
	return nil
}

type process struct {
	cancel context.CancelFunc
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
}

func start(ctx context.Context, opt Options) (*process, error) {
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, opt.Python, "-I", "-B", opt.Script, "--device", opt.Device) // #nosec G204 -- the operator's own flags
	cmd.Stderr = os.Stderr
	p := &process{cancel: cancel, cmd: cmd}
	var err error
	if p.in, err = cmd.StdinPipe(); err != nil {
		cancel()
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	p.out = bufio.NewReader(out)
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start the model: %w", err)
	}
	var hello struct {
		Model, Recipe string
		Size          int
	}
	if err := p.read(&hello); err != nil {
		p.stop()
		return nil, err
	}
	if hello.Model != Model || hello.Recipe != Recipe || hello.Size != store.VectorSize {
		p.stop()
		return nil, fmt.Errorf("the model step answers for %s %s with %d numbers, want %s %s with %d",
			hello.Model, hello.Recipe, hello.Size, Model, Recipe, store.VectorSize)
	}
	return p, nil
}

func (p *process) stop() {
	_ = p.in.Close()
	p.cancel()
	_ = p.cmd.Wait()
}

func (p *process) read(into any) error {
	line, err := p.out.ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("the model step stopped: %w", err)
	}
	return json.Unmarshal(line, into)
}

func (p *process) embed(texts []store.VectorText) ([]store.JobVector, error) {
	type job struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	}
	question := struct {
		Jobs []job `json:"jobs"`
	}{Jobs: make([]job, len(texts))}
	for i, text := range texts {
		question.Jobs[i] = job{text.Title, text.Text}
	}
	if err := json.NewEncoder(p.in).Encode(question); err != nil {
		return nil, fmt.Errorf("ask the model: %w", err)
	}
	var answer struct{ Vectors [][]byte }
	if err := p.read(&answer); err != nil {
		return nil, err
	}
	if len(answer.Vectors) != len(texts) {
		return nil, fmt.Errorf("%d answers for %d jobs", len(answer.Vectors), len(texts))
	}
	vectors := make([]store.JobVector, len(texts))
	for i, vector := range answer.Vectors {
		if len(vector) != store.VectorSize || bytes.Count(vector, []byte{0}) == len(vector) {
			return nil, fmt.Errorf("unusable answer for job %d", texts[i].ID)
		}
		vectors[i] = store.JobVector{ID: texts[i].ID, Hash: texts[i].Hash, Vector: vector}
	}
	return vectors, nil
}
