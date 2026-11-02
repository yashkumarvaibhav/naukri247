package store

import (
	"strings"
	"testing"
)

func TestFormatIncludesBoardEffort(t *testing.T) {
	text := Stats{
		OpenJobs:         2,
		EffortDurationMS: 9,
		EffortRequests:   4,
		LatestRunMS:      3,
		ByJobType:        []Count{{Label: "full-time", N: 2}},
		PlatformEffort:   []PlatformEffort{{Platform: "workday", Boards: 1, DurationMS: 9, Requests: 4}},
		Boards:           []BoardEffort{{Label: "workday/adobe", DurationMS: 9, Requests: 4}},
	}.Format()
	for _, want := range []string{
		"job_type full-time=2",
		"board_duration_sum_ms=9 board_requests=4 latest_run_ms=3",
		"platform_time workday boards=1 duration_ms=9 requests=4",
		"board workday/adobe duration_ms=9 requests=4",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in %s", want, text)
		}
	}
}
