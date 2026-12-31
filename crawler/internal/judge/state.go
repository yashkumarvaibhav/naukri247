package judge

import (
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"time"
)

const stateFile = "naukri247-judge.state"

var (
	errState  = errors.New("judge state unavailable")
	errPaused = errors.New("judge paused")
	errDaily  = errors.New("judge daily run limit")
)

// RunJudge holds the database advisory lock throughout this read/modify/write.
type runState struct {
	day    string
	runs   int
	resume int64
}

func (s runState) encode() string {
	data := fmt.Sprintf("%s %d %d", s.day, s.runs, s.resume)
	return fmt.Sprintf("%s %08x\n", data, crc32.ChecksumIEEE([]byte(data)))
}

func (m *Remote) reserve(now time.Time) error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return errState
	}
	root, err := os.OpenRoot(m.dir)
	if err != nil {
		return errState
	}
	defer root.Close()
	var s runState
	f, err := root.Open(stateFile)
	if err == nil {
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 129))
		if e != nil || len(b) > 128 {
			return errState
		}
		if _, e = fmt.Sscan(string(b), &s.day, &s.runs, &s.resume); e != nil || s.encode() != string(b) || s.runs < 1 || s.resume < 0 {
			return errState
		}
		if _, e = time.Parse(time.DateOnly, s.day); e != nil {
			return errState
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errState
	}
	day := now.UTC().Format(time.DateOnly)
	if s.day > day {
		return errState
	}
	if now.UnixNano() < s.resume {
		return errPaused
	}
	if s.day != day {
		s = runState{day: day}
	}
	if s.runs >= m.limit {
		return errDaily
	}
	s.runs++
	m.state = s
	return m.save()
}

func (m *Remote) save() error {
	f, err := os.CreateTemp(m.dir, ".judge-*")
	if err != nil {
		return errState
	}
	name := f.Name()
	defer os.Remove(name)
	_, err = f.WriteString(m.state.encode())
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errState
	}
	if os.Rename(name, filepath.Join(m.dir, stateFile)) != nil {
		return errState
	}
	return nil
}
