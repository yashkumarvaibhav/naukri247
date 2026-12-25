package judge

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const MaxUsedMiB = 15000

// GPUReady asks for one number from device zero only. Never echo driver output.
func (*Model) GPUReady(ctx context.Context) bool {
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probe, "nvidia-smi", "--id=0", "--query-gpu=memory.used", "--format=csv,noheader,nounits")
	cmd.Env = []string{"LC_ALL=C"}
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	used, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 32)
	return err == nil && used <= MaxUsedMiB
}
