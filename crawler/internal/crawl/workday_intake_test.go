package crawl

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

type intakeFixture struct {
	fakeApply
	now               time.Time
	state             string
	readErr, writeErr error
	applies           string
}

func (a *intakeFixture) LoadWorkdayIntake(context.Context) (string, error) { return a.state, a.readErr }
func (a *intakeFixture) SaveWorkdayIntake(_ context.Context, before, after string) error {
	if before != a.state {
		return errors.New("stale intake")
	}
	if a.writeErr == nil {
		a.state = after
	}
	return a.writeErr
}
func (*intakeFixture) EnsureBoard(_ context.Context, _, _, _, _, tenant, _, _ string, _ bool) (int64, int64, error) {
	return 1, int64(tenant[0]), nil
}
func (*intakeFixture) BoardETag(_ context.Context, id int64) (string, string, error) {
	if id == 'p' || id == 'q' || id == 'u' {
		return "", filter.RulesVersion, nil
	}
	return "", "", nil
}
func (*intakeFixture) ListExclusions(_ context.Context, id int64) ([]string, error) {
	if id == 'u' {
		return []string{unfinishedPrefix + "1"}, nil
	}
	return nil, nil
}
func (a *intakeFixture) ApplyBoard(ctx context.Context, in store.ApplyInput) (store.ApplyResult, error) {
	a.applies += in.Company
	return a.fakeApply.ApplyBoard(ctx, in)
}

const plain403 = "HTTP/1.1 403 Forbidden\r\n\r\nblocked"

// Each invocation builds a fresh client and scheduler. Only the fake store survives.
func (a *intakeFixture) run(t *testing.T, seeds, refuse, response, want, applied string) {
	t.Helper()
	var mu sync.Mutex
	var calls string
	opt := lateFixture(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		name := r.URL.Path[1:2]
		if strings.HasSuffix(r.URL.Path, "/robots.txt") {
			calls += name
			if name == refuse {
				_, _ = io.WriteString(w, response)
				return
			}
			_, _ = io.WriteString(w, lateAllow)
			return
		}
		calls += strings.ToUpper(name)
		_, _ = io.WriteString(w, lateJobs)
	})
	opt.Seeds = nil
	for _, c := range seeds {
		opt.Seeds = append(opt.Seeds, lateSeed(string(c)))
	}
	opt.Applier = a
	opt.workdayNow = func() time.Time { return a.now }
	a.applies = ""
	sum, err := Run(context.Background(), opt)
	mu.Lock()
	defer mu.Unlock()
	if (err != nil) != (a.readErr != nil || a.writeErr != nil) || calls != want || a.applies != applied || sum.Expired != 0 {
		t.Fatalf("seeds=%s calls=%q want=%q applied=%q want=%q expired=%d err=%v log=%s", seeds, calls, want, a.applies, applied, sum.Expired, err, opt.Out.(*bytes.Buffer))
	}
}

func TestWorkdayIntakeOrderAndExpiry(t *testing.T) {
	a := &intakeFixture{now: time.Unix(1800000000, 0)}
	a.run(t, "apuqb", "u", plain403, "pPqQaAu", "pqa")
	a.now = a.now.Add(7*24*time.Hour - time.Nanosecond)
	a.run(t, "ubp", "", "", "pPbB", "pb")
	a.now = a.now.Add(time.Nanosecond)
	a.run(t, "up", "", "", "pPuU", "pu")
}

func TestWorkdayIntakePause(t *testing.T) {
	for _, response := range []string{"HTTP/1.1 429 Slow\r\n\r\nslow", "HTTP/1.1 200 OK\r\n\r\n<title>Just a moment...</title>", plain403 + " verify you are human"} {
		a := &intakeFixture{now: time.Unix(1800000000, 0)}
		a.run(t, "pa", "p", response, "p", "")
		a.now = a.now.Add(24*time.Hour - time.Nanosecond)
		a.run(t, "aq", "", "", "qQ", "q")
		a.now = a.now.Add(time.Nanosecond)
		a.run(t, "aq", "", "", "qQaA", "qa")
	}
}

func TestWorkdayIntakeStreak(t *testing.T) {
	a := &intakeFixture{now: time.Unix(1800000000, 0)}
	a.run(t, "pa", "p", plain403, "p", "")
	a.run(t, "abc", "a", plain403, "a", "")
	a.run(t, "abcp", "b", plain403, "pPb", "p")
	a.run(t, "abc", "", "", "cC", "c")
	a.run(t, "de", "d", plain403, "d", "")
	a.run(t, "ef", "e", plain403, "e", "")
	a.run(t, "fg", "f", plain403, "f", "")
	a.now = a.now.Add(30 * 24 * time.Hour)
	a.run(t, "gp", "", "", "pP", "p")
}

func TestWorkdayIntakeStorage(t *testing.T) {
	a := &intakeFixture{now: time.Unix(1800000000, 0), readErr: errors.New("read")}
	a.run(t, "a", "", "", "", "")
	a.readErr = nil
	a.writeErr = errors.New("write")
	a.run(t, "ab", "a", plain403, "a", "")
}

// Legacy single-run fixtures do not simulate durable refusal state.
func (*fakeApply) LoadWorkdayIntake(context.Context) (string, error)       { return "", nil }
func (*fakeApply) SaveWorkdayIntake(context.Context, string, string) error { return nil }

func TestWorkdayIntakeRepeatAndNew429(t *testing.T) {
	a := &intakeFixture{now: time.Unix(1800000000, 0)}
	a.run(t, "ab", "a", "HTTP/1.1 429 Slow\r\n\r\nslow", "a", "")
	a.run(t, "bp", "", "", "pP", "p")
	a.now = a.now.Add(7 * 24 * time.Hour)
	a.run(t, "ab", "a", plain403, "a", "")
	a.run(t, "abc", "b", plain403, "b", "")
	// The repeated employer is still one refusal. A third distinct
	// refusal is needed, even if the third crawl reads a present site.
	a.run(t, "abcp", "c", plain403, "pPc", "p")
	a.run(t, "dp", "", "", "pP", "p")
}

func TestWorkdayIntakeShares(t *testing.T) {
	t.Setenv("WORKDAY_NEW_DETAILS_PER_CRAWL", "1")
	a := &intakeFixture{now: time.Unix(1800000000, 0)}
	a.run(t, "a", "a", plain403, "a", "")
	held, other := lateSeed("a"), lateSeed("b")
	sibling := lateSeed("c")
	sibling.Domain = "A"
	i := workdayIntake{now: func() time.Time { return a.now }}
	shares := i.shares(context.Background(), a, []seed.Board{held, sibling, other})
	if shares[held].skip == "" || shares[sibling].skip == "" || !shares[other].take() {
		t.Fatal("held employer consumed a detail slot")
	}
}
