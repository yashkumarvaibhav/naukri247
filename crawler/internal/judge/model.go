// Package judge exchanges only the allowlisted prompt inputs and numeric grades.
package judge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const Version = "qwen3-8b-awq/facts-1"
const BatchSize = 32

type Input struct {
	Facts     string   `json:"facts"`
	Title     string   `json:"title"`
	Min       *int     `json:"experience_min"`
	Max       *int     `json:"experience_max"`
	Locations []string `json:"locations"`
	Mode      *string  `json:"work_mode"`
	Text      string   `json:"text"`
}

type Model struct {
	Python, Adapter string
	cmd             *exec.Cmd
	in              io.WriteCloser
	pipe            io.ReadCloser
	out             *bufio.Reader
	sequence        int
	// Tests use a stand-in without needing user namespaces or GPUs on the CI host.
	script       string
	start, batch time.Duration
}

var errModel = errors.New("judge unavailable or invalid reply")

func (m *Model) launch(ctx context.Context) error {
	script := m.script
	if script == "" {
		script = "tools/judge/model.py"
	}
	cmd := exec.CommandContext(ctx, m.Python, "-I", "-B", script, "--adapter", m.Adapter) // #nosec G204 -- operator-supplied interpreter and model path only
	cmd.Env = []string{"CUDA_VISIBLE_DEVICES=0", "HF_HUB_OFFLINE=1", "TRANSFORMERS_OFFLINE=1", "VLLM_NO_USAGE_STATS=1", "DO_NOT_TRACK=1", "VLLM_LOGGING_LEVEL=ERROR", "VLLM_HOST_IP=127.0.0.1", "TOKENIZERS_PARALLELISM=false", "OMP_NUM_THREADS=2"}
	for _, key := range []string{"PATH", "HOME", "LANG", "TMPDIR", "LD_LIBRARY_PATH", "HF_HOME", "HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE", "XDG_CACHE_HOME", "CUDA_CACHE_PATH", "TORCH_HOME", "VLLM_CACHE_ROOT", "TRITON_HOME", "TRITON_CACHE_DIR", "FLASHINFER_WORKSPACE_BASE", "TORCHINDUCTOR_CACHE_DIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	if m.script == "" {
		// No route to the host or outside. Only private loopback for vLLM's local workers.
		cmd.SysProcAttr.Cloneflags = syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET
		cmd.SysProcAttr.UidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}}
		cmd.SysProcAttr.GidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}}
	}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	in, err := cmd.StdinPipe()
	if err != nil {
		return errModel
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		_ = in.Close()
		return errModel
	}
	if err = cmd.Start(); err != nil {
		return errModel
	}
	m.cmd, m.in, m.pipe, m.out = cmd, in, out, bufio.NewReaderSize(out, 8192)
	if m.start == 0 {
		m.start = 3 * time.Minute
	}
	if m.batch == 0 {
		m.batch = time.Minute
	}
	return m.within(ctx, m.start, func() error {
		line, e := m.out.ReadSlice('\n')
		if e != nil || string(line) != Version+"\n" {
			return errModel
		}
		return nil
	})
}

func (m *Model) Close() {
	if m.cmd != nil {
		_ = m.cmd.Cancel()
		_ = m.in.Close()
		_ = m.cmd.Wait()
		m.cmd = nil
	}
}

func (m *Model) within(ctx context.Context, d time.Duration, fn func() error) error {
	wait, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		return err
	case <-wait.Done():
		_ = m.cmd.Cancel()
		_ = m.in.Close()
		_ = m.pipe.Close()
		<-done
		return errModel
	}
}

func (m *Model) Grade(ctx context.Context, inputs []Input) ([]float64, error) {
	if len(inputs) == 0 || len(inputs) > BatchSize {
		return nil, errModel
	}
	if m.cmd == nil {
		if err := m.launch(ctx); err != nil {
			return nil, err
		}
	}
	m.sequence++
	var grades []float64
	err := m.within(ctx, m.batch, func() error {
		if json.NewEncoder(m.in).Encode(struct {
			Batch  int
			Inputs []Input
		}{m.sequence, inputs}) != nil {
			return errModel
		}
		line, e := m.out.ReadSlice('\n')
		if e != nil {
			return errModel
		}
		var result struct {
			Batch  int
			Grades []*float64
		}
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&result) != nil || decoder.Decode(new(any)) != io.EOF || result.Batch != m.sequence || len(result.Grades) != len(inputs) {
			return errModel
		}
		for _, v := range result.Grades {
			if v == nil || math.IsNaN(*v) || *v < 0 || *v > 3 {
				return errModel
			}
			grades = append(grades, *v)
		}
		return nil
	})
	return grades, err
}
