package judge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGPUZeroOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	var model Model
	if model.GPUReady(t.Context()) {
		t.Fatal("missing driver accepted")
	}
	for _, tc := range []struct {
		command string
		ready   bool
	}{
		{"echo 0", true}, {"echo 15000", true}, {"echo 15001", false}, {"echo N/A", false}, {"echo 1; echo 2", false}, {"echo -1", false}, {"echo 1; exit 1", false}, {"exit 0", false},
	} {
		script := `#!/bin/sh
[ "$*" = "--id=0 --query-gpu=memory.used --format=csv,noheader,nounits" ] || exit 1
[ -z "$DATABASE_URL" ] || exit 1
` + tc.command + "\n"
		if err := os.WriteFile(filepath.Join(dir, "nvidia-smi"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		if model.GPUReady(t.Context()) != tc.ready {
			t.Errorf("probe case %s", tc.command)
		}
	}
}
