// Package config loads crawler settings from the environment and an env file.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
)

// Config is the process configuration. Secrets stay in EnvFile / the environment.
type Config struct {
	DatabaseURL        string
	EnvFile            string
	GlobalConcurrency  int
	HostConcurrency    int
	HostRPS            float64
	HTTPTimeoutSec     int
	WorkdayPageCap     int
	WorkdayGapMillis   int
	EightfoldGapMillis int
	RobotsCacheDir     string
	SRPageCap          int
	RetryAfterMaxSec   int
	MaxRetries         int
	HealthchecksURL    string
	SeedPath           string
	WebBotAuthKeyFile  string
}

// Load reads NAUKRI247_ENV_FILE (if set) and then the environment.
// Values already in the environment win over the file.
// Host concurrency is capped at 2 and host rate at 2 requests/second (CR-2).
func Load() (Config, error) {
	file := os.Getenv("NAUKRI247_ENV_FILE")
	if file != "" {
		if err := loadFile(file); err != nil {
			return Config{}, err
		}
	}
	c := Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		EnvFile:            file,
		GlobalConcurrency:  envInt("GLOBAL_CONCURRENCY", 16),
		HostConcurrency:    envInt("HOST_CONCURRENCY", 2),
		HostRPS:            envFloat("HOST_RPS", 1),
		HTTPTimeoutSec:     envInt("HTTP_TIMEOUT_SECONDS", 60),
		WorkdayPageCap:     envInt("WORKDAY_PAGE_CAP", 100),
		WorkdayGapMillis:   envInt("WORKDAY_MIN_GAP_MILLIS", int(httpclient.FamilyMinGap/time.Millisecond)),
		EightfoldGapMillis: envInt("EIGHTFOLD_MIN_GAP_MILLIS", int(httpclient.EightfoldMinGap/time.Millisecond)),
		RobotsCacheDir:     envStr("ROBOTS_CACHE_DIR", filepath.Join(os.Getenv("N247_HOME"), "out", "robots-cache")),
		SRPageCap:          envInt("SR_PAGE_CAP", 50),
		RetryAfterMaxSec:   envInt("RETRY_AFTER_MAX_SECONDS", 120),
		MaxRetries:         3,
		HealthchecksURL:    os.Getenv("HEALTHCHECKS_PING_URL"),
		SeedPath:           envStr("SEED_PATH", "data/seed_boards.csv"),
		WebBotAuthKeyFile:  os.Getenv("NAUKRI247_WBA_KEY_FILE"),
	}
	if c.GlobalConcurrency < 1 {
		c.GlobalConcurrency = 1
	}
	if c.GlobalConcurrency > 64 {
		c.GlobalConcurrency = 64
	}
	if c.HostConcurrency < 1 {
		c.HostConcurrency = 1
	}
	if c.HostConcurrency > 2 {
		c.HostConcurrency = 2
	}
	if !(c.HostRPS > 0 && c.HostRPS <= 1) {
		c.HostRPS = 1
	}
	if c.HTTPTimeoutSec < 5 {
		c.HTTPTimeoutSec = 5
	}
	c.WorkdayGapMillis = max(int(httpclient.FamilyMinGap/time.Millisecond), min(c.WorkdayGapMillis, 300_000))
	c.EightfoldGapMillis = max(int(httpclient.EightfoldMinGap/time.Millisecond), min(c.EightfoldGapMillis, 300_000))
	if c.WorkdayPageCap < 1 {
		c.WorkdayPageCap = 1
	}
	if c.SRPageCap < 1 {
		c.SRPageCap = 1
	}
	if c.RetryAfterMaxSec < 1 {
		c.RetryAfterMaxSec = 120
	}
	return c, nil
}

// CrawlerSigner loads the key once before a command sends requests or writes data.
func (c Config) CrawlerSigner() (*httpclient.WebBotAuth, error) {
	signer, err := httpclient.LoadWebBotAuth(c.WebBotAuthKeyFile)
	if err == nil && signer == nil {
		fmt.Fprintln(os.Stderr, "Web Bot Auth signing off (NAUKRI247_WBA_KEY_FILE is unset)")
	}
	return signer, err
}

// RequireDatabase ensures DATABASE_URL is set and uses TLS except on localhost.
func (c Config) RequireDatabase() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	cfg, err := pgxpool.ParseConfig(c.DatabaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL could not be parsed")
	}
	host := cfg.ConnConfig.Host
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if !local && cfg.ConnConfig.TLSConfig == nil {
		return fmt.Errorf("DATABASE_URL must use sslmode=require for non-local hosts")
	}
	return nil
}

func loadFile(path string) error {
	f, err := os.Open(path) // #nosec G304 G703 -- path comes from NAUKRI247_ENV_FILE, the documented secret file.
	if err != nil {
		return fmt.Errorf("open env file: %w", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if k == "" || os.Getenv(k) != "" {
			continue
		}
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	return sc.Err()
}

func envStr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envFloat(k string, def float64) float64 {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return n
}
