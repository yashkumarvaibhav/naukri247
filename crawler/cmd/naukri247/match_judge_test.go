package main

import (
	"strings"
	"testing"
)

func TestJudgeOptions(t *testing.T) {
	t.Setenv("NAUKRI247_JUDGE_MODAL_KEY", "synthetic")
	t.Setenv("NAUKRI247_JUDGE_MODAL_SECRET", "synthetic")
	for _, args := range []string{"", "--python py", "--adapter dir", "--url https://example.test", "--state dir --url http://example.test", "--state dir --url https://user@example.test", "--url https://example.test --state dir --python py --adapter dir", "--url https://example.test --state dir --daily-runs 0"} {
		if judgeOptions(strings.Fields(args)) != nil {
			t.Fatal("invalid options")
		}
	}
	for _, args := range []string{"--python py --adapter dir", "--url https://example.test --state dir"} {
		m := judgeOptions(strings.Fields(args))
		if m == nil {
			t.Fatal("valid options")
		}
		m.Close()
	}
	t.Setenv("NAUKRI247_JUDGE_MODAL_SECRET", "")
	if judgeOptions(strings.Fields("--url https://example.test --state dir")) != nil {
		t.Fatal("missing secret")
	}
}
