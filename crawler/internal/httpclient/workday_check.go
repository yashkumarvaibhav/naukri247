package httpclient

import (
	"context"
	"errors"
)

// WorkdayCheck belongs to one files-only run. Only the serial Workday
// worker mutates it, and the report is read after both passes have joined.
type WorkdayCheck struct {
	Limit      int
	Attempts   int
	StopReason string
}

type workdayCheckKey struct{}

func WithWorkdayCheck(ctx context.Context, check *WorkdayCheck) context.Context {
	return context.WithValue(ctx, workdayCheckKey{}, check)
}

func workdayCheck(ctx context.Context) *WorkdayCheck {
	check, _ := ctx.Value(workdayCheckKey{}).(*WorkdayCheck)
	return check
}

// Reaching N on a successful final hop is complete. Only demand for
// another hop exhausts the budget. Never overwrite a refusal on hop N.
func (w *WorkdayCheck) Stopped() bool {
	if w == nil {
		return false
	}
	if w.StopReason == "" && w.Attempts >= w.Limit {
		w.StopReason = "budget"
	}
	return w.StopReason != ""
}

var errCheckStopped = errors.New("workday check stopped")
