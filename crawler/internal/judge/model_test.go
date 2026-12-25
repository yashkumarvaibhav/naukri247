package judge

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestPromptParity(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "../../tools/judge/parity_test.py")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
}

func TestPipe(t *testing.T) {
	t.Setenv("DATABASE_URL", "forbidden")
	t.Setenv("NAUKRI247_DATABASE_URL", "forbidden")
	for _, mode := range []string{"ok", "start", "batch", "version", "sequence", "junk", "large", "null", "-1", "3.01", "1,2", "true"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			m := &Model{Python: "python3", Adapter: mode, script: "../../tools/judge/fake.py", start: 2 * time.Second, batch: 200 * time.Millisecond}
			if mode == "start" {
				m.start = 150 * time.Millisecond
			}
			defer m.Close()
			for range 2 {
				values, err := m.Grade(ctx, []Input{{Facts: "Target roles: Backend\nSkills: Python\nExperience searched: any years\nCities: Pune. Work mode: hybrid. Remote from India: yes.", Title: "TitleCanary", Text: "TextCanary"}})
				if mode != "ok" {
					if err == nil || ctx.Err() != nil {
						t.Fatal("bad response or hang not bounded")
					}
					return
				}
				if err != nil || len(values) != 1 || values[0] != 1.99 {
					t.Fatal("fake model protocol")
				}
			}
		})
	}
}
