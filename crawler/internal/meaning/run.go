// Package meaning fills the job vectors for matching by meaning. The model runs in a separate
// Python process that gets public job texts only, neither the address of the database nor any
// credentials.
package meaning

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
	"unicode/utf8"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// Model and Recipe must match tools/meaning/recipe.py and the API's meaning-table.json.
const (
	Model  = "BAAI/bge-small-en-v1.5"
	Recipe = "r1"
	// BatchSize jobs are sent to the model and written in one short transaction.
	BatchSize = 200
	// StartLimit covers loading the model, BatchLimit the answer to one batch. On 2 busy CPU cores
	// the start took 4 seconds and a batch of the longest texts 48, so a run at a limit is stuck.
	StartLimit = 2 * time.Minute
	BatchLimit = 5 * time.Minute
	// An answer to a full batch has about 100 KB.
	answerLimit = 1 << 20
)

// modelEnvironment is everything the model process may see of this process's environment: where
// Python, its libraries, the model files and the caches are.
var modelEnvironment = []string{
	"PATH", "HOME", "LANG", "LC_ALL", "TMPDIR", "XDG_CACHE_HOME", "LD_LIBRARY_PATH", "OMP_NUM_THREADS",
	"HF_HOME", "HUGGINGFACE_HUB_CACHE", "TORCH_HOME", "CUDA_CACHE_PATH",
}

// ErrRunning means that another job-vectors command is at work.
var ErrRunning = errors.New("another job-vectors run is active")

// Store is the part of the job database a run needs.
type Store interface {
	LockVectorRun(ctx context.Context) (release func(), ok bool, err error)
	PendingVectors(ctx context.Context, model, recipe string) ([]int64, error)
	VectorTexts(ctx context.Context, ids []int64) ([]store.VectorText, error)
	SaveVectors(ctx context.Context, model, recipe string, vectors []store.JobVector) (int, error)
	CountVectors(ctx context.Context, model, recipe string) (store.VectorCounts, error)
	RefreshRoles(ctx context.Context, model, recipe string) (int, error)
	FinishVectorRun(ctx context.Context, model, recipe string) (store.VectorCounts, error)
}

// Options name the model process. Limit 0 means all pending jobs. The two times are for tests, 0
// means StartLimit and BatchLimit.
type Options struct {
	Python, Script, Device string
	Limit                  int
	Start, Batch           time.Duration
}

// Result counts what a run found and stored. Partial means that Limit left jobs behind. Counts remain
// available when only the final role pass failed.
type Result struct {
	Pending, Saved, RolesWritten int
	Partial                      bool
	Counts                       store.VectorCounts
}

// Run gives every published job and otherwise eligible unsure job without a current vector a new one. Finished batches stay when a
// later one fails, and the next run continues with the rest. Only a run that went through all
// pending jobs renews the time of the last finished run, which the API's safety stop looks at.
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
		result.Partial = true
	}
	if len(ids) > 0 {
		if err := fill(ctx, st, opt, ids, &result); err != nil {
			return result, err
		}
	}
	if result.Partial {
		result.Counts, err = st.CountVectors(ctx, Model, Recipe)
	} else {
		result.Counts, err = st.FinishVectorRun(ctx, Model, Recipe)
	}
	if err != nil {
		return result, err
	}
	// Leave the run record committed even when the independent role pass fails.
	result.RolesWritten, err = st.RefreshRoles(ctx, Model, Recipe)
	if err != nil {
		return result, fmt.Errorf("role refresh after vector pass: %w", err)
	}
	return result, nil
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
	ctx    context.Context
	cancel context.CancelCauseFunc
	cmd    *exec.Cmd
	in     io.WriteCloser
	pipe   io.ReadCloser
	out    *bufio.Reader
	batch  time.Duration
}

func start(ctx context.Context, opt Options) (*process, error) {
	p := &process{batch: cmp.Or(opt.Batch, BatchLimit)}
	p.ctx, p.cancel = context.WithCancelCause(ctx)
	p.cmd = exec.CommandContext(p.ctx, opt.Python, "-I", "-B", opt.Script, "--device", opt.Device) // #nosec G204 -- the operator's own flags
	p.cmd.Stderr = os.Stderr
	p.cmd.Env = environment()
	var err error
	if p.in, err = p.cmd.StdinPipe(); err != nil {
		p.cancel(nil)
		return nil, err
	}
	if p.pipe, err = p.cmd.StdoutPipe(); err != nil {
		p.cancel(nil)
		return nil, err
	}
	p.out = bufio.NewReader(p.pipe)
	if err := p.cmd.Start(); err != nil {
		p.cancel(nil)
		return nil, fmt.Errorf("start the model: %w", err)
	}
	var hello struct {
		Model, Recipe string
		Size          int
	}
	if err := p.within(cmp.Or(opt.Start, StartLimit), func() error { return p.read(&hello) }); err != nil {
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

// environment is never nil, because a nil list would hand over everything.
func environment() []string {
	env := []string{}
	for _, name := range modelEnvironment {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

// within ends the process when the step takes longer than the limit or the run is cancelled.
// Closing the pipes also ends a read or write that some child of the process would keep waiting.
func (p *process) within(limit time.Duration, step func() error) error {
	timer := time.AfterFunc(limit, func() { p.cancel(fmt.Errorf("no answer from the model within %s", limit)) })
	defer timer.Stop()
	defer context.AfterFunc(p.ctx, func() {
		_ = p.in.Close()
		_ = p.pipe.Close()
	})()
	err := step()
	if err != nil && p.ctx.Err() != nil {
		return context.Cause(p.ctx)
	}
	return err
}

func (p *process) stop() {
	_ = p.in.Close()
	p.cancel(nil)
	_ = p.cmd.Wait()
}

// read takes one line of at most answerLimit bytes.
func (p *process) read(into any) error {
	var line []byte
	for {
		part, err := p.out.ReadSlice('\n')
		line = append(line, part...)
		if len(line) > answerLimit {
			return fmt.Errorf("the model step sent more than %d bytes in one answer", answerLimit)
		}
		if err == nil {
			return json.Unmarshal(line, into)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return fmt.Errorf("the model step stopped: %w", err)
		}
	}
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
	var answer struct{ Vectors [][]byte }
	err := p.within(p.batch, func() error {
		if err := json.NewEncoder(p.in).Encode(question); err != nil {
			return fmt.Errorf("ask the model: %w", err)
		}
		return p.read(&answer)
	})
	if err != nil {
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
		vectors[i] = store.JobVector{ID: texts[i].ID, Hash: texts[i].Hash, Vector: vector, TextChars: utf8.RuneCountInString(texts[i].Text)}
	}
	return vectors, nil
}
