package config

import "testing"

func TestLoadCapsPoliteness(t *testing.T) {
	t.Setenv("NAUKRI247_ENV_FILE", "")
	t.Setenv("HOST_CONCURRENCY", "10")
	t.Setenv("HOST_RPS", "50")
	t.Setenv("GLOBAL_CONCURRENCY", "4")
	t.Setenv("DATABASE_URL", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HostConcurrency != 2 {
		t.Fatalf("host concurrency %d", c.HostConcurrency)
	}
	if c.HostRPS != 1 {
		t.Fatalf("host rps %v", c.HostRPS)
	}
	if c.GlobalConcurrency != 4 {
		t.Fatalf("global %d", c.GlobalConcurrency)
	}
	if c.MaxRetries != 3 {
		t.Fatalf("retries %d", c.MaxRetries)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("NAUKRI247_ENV_FILE", "")
	t.Setenv("HOST_CONCURRENCY", "")
	t.Setenv("HOST_RPS", "")
	t.Setenv("GLOBAL_CONCURRENCY", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HostConcurrency != 2 || c.HostRPS != 1 || c.GlobalConcurrency != 16 {
		t.Fatalf("defaults %+v", c)
	}
}
