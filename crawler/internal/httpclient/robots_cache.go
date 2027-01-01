package httpclient

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/robots"
)

const (
	robotsFloor   = time.Hour
	robotsMaxAge  = 24 * time.Hour
	maxRobotsBody = 512 << 10
)

type robotsEntry struct {
	ready  chan struct{}
	policy robotsPolicy
}

type robotsPolicy struct {
	set      *robots.Set
	expires  time.Time
	deadline time.Time
	err      error
}

type robotsRecord struct {
	Fetched time.Time
	Expires time.Time
	Status  int
	Body    string
}

func robotsOrigin(u *url.URL) string {
	return u.Scheme + "://" + strings.ToLower(u.Host)
}

func (c *Client) checkRobots(ctx context.Context, u *url.URL) error {
	policy := c.robotsFor(ctx, u)
	return c.checkPath(u, policy)
}

// RecheckLateRobots opens a single second phase after the first board
// pass. Every affected origin still needs a usable robots policy before jobs.
func (c *Client) RecheckLateRobots() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for origin, entry := range c.robots {
		if entry.ready != nil {
			continue
		}
		err := entry.policy.err
		var failure *RobotsFailure
		if _, limited := RateLimitUntil(err); limited || (errors.As(err, &failure) && failure.Transient()) {
			delete(c.robots, origin)
		}
	}
}

func (c *Client) robotsFor(ctx context.Context, u *url.URL) robotsPolicy {
	origin := robotsOrigin(u)
	for {
		if err := ctx.Err(); err != nil {
			return robotsPolicy{err: err}
		}
		c.mu.Lock()
		previous := c.robots[origin]
		if e := previous; e != nil {
			if e.ready != nil {
				ready := e.ready
				c.mu.Unlock()
				select {
				case <-ready:
					// A cancelled caller cannot publish its incomplete result.
					if errors.Is(e.policy.err, context.Canceled) || errors.Is(e.policy.err, context.DeadlineExceeded) {
						continue
					}
					return e.policy
				case <-ctx.Done():
					return robotsPolicy{err: ctx.Err()}
				}
			}
			if e.policy.expires.IsZero() || time.Now().Before(e.policy.expires) {
				c.mu.Unlock()
				return e.policy
			}
		}

		e := &robotsEntry{ready: make(chan struct{})}
		c.robots[origin] = e
		c.mu.Unlock()
		policy, finding := c.loadRobots(ctx, u.Host, origin+"/robots.txt")
		if previous != nil && ctx.Err() == nil {
			policy, finding = c.retainRobots(previous.policy, policy, finding, time.Now())
		}
		c.mu.Lock()
		e.policy = policy
		close(e.ready)
		e.ready = nil
		if ctx.Err() != nil {
			if previous != nil {
				c.robots[origin] = previous
			} else {
				delete(c.robots, origin)
			}
		}
		c.finding[u.Host] = finding
		c.mu.Unlock()
		return policy
	}
}

// Keep the original deadline across failures. A failed refresh must never
// restart the 24-hour clock or replace a restriction with an empty policy.
func (c *Client) retainRobots(old, next robotsPolicy, f Finding, now time.Time) (robotsPolicy, Finding) {
	var failure *RobotsFailure
	if old.set == nil || !now.Before(old.deadline) || !errors.As(next.err, &failure) {
		return next, f
	}
	if !failure.Transient() && !(failure.category == "http" && f.Status >= 500 && f.Status < 600) {
		return next, f
	}
	old.expires = old.deadline
	f.Error = "refresh failed (" + f.Error + "); retained previous robots rules"
	f.DisallowAll = !old.set.Allowed(c.ua, "/")
	f.CrawlDelay = old.set.CrawlDelay(c.ua)
	return old, f
}

func (c *Client) loadRobots(ctx context.Context, host, rawURL string) (robotsPolicy, Finding) {
	f := Finding{Host: host, RobotsURL: rawURL}
	path := ""
	if c.cacheDir != "" {
		hash := sha256.Sum256([]byte(rawURL))
		path = filepath.Join(c.cacheDir, hex.EncodeToString(hash[:])+".json")
		rec, ok, readErr := readRobotsRecord(path, time.Now())
		f.CacheError = readErr
		if ok {
			f.CacheHit = true
			return c.useRobots(rec, f)
		}
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return robotsPolicy{err: err}, f
	}
	res, err := c.fetch(ctx, http.MethodGet, u, nil, nil, true)
	f.Status = res.Status
	var challenge *ChallengeError
	if errors.As(err, &challenge) || errors.Is(err, ErrWorkdayChallengeStop) {
		f.DisallowAll, f.Error = true, ErrWorkdayChallengeStop.Error()
		if challenge != nil {
			f.Status, f.Error = challenge.Status, challenge.Error()
			return robotsPolicy{err: challenge}, f
		}
		return robotsPolicy{err: ErrWorkdayChallengeStop}, f
	}
	if ctx.Err() != nil {
		f.Error, f.DisallowAll = transportCategory(ctx.Err()), true
		return robotsPolicy{err: ctx.Err()}, f
	}
	if ctx.Value(careerNoRedirectsKey{}) == true && res.Status == http.StatusOK &&
		(strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "text/html") ||
			strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(string(res.Body), "\ufeff")), "<")) {
		f.DisallowAll, f.Error = true, "HTML returned instead of robots.txt"
		return robotsPolicy{err: &RobotsFailure{category: "html", detail: f.Error}}, f
	}
	if err != nil || !usableRobotsStatus(res.Status) {
		f.DisallowAll = true
		failure := &RobotsFailure{}
		var status *StatusError
		var cooldown *FamilyCooldownError
		var network net.Error
		switch {
		case workdayCheck(ctx) != nil && errors.As(err, &status):
			f.Status = status.Status
			failure.category, f.Error = "http", fmt.Sprintf("status %d", status.Status)
		case res.Status != 0:
			failure.category, f.Error = "http", fmt.Sprintf("status %d", res.Status)
		case errors.As(err, &cooldown):
			f.Status = cooldown.Status
			failure.category, f.Error = "cooldown", cooldown.Error()
		case errors.Is(err, ErrCurlUnavailable):
			failure.category, f.Error = "curl_unavailable", "curl unavailable"
		default:
			failure.category = transportCategory(err)
			f.Error = failure.category
		}
		if errors.Is(err, ErrRetryAfterTooLong) {
			f.Error += "; retry-after exceeds cap"
		}
		failure.detail = f.Error
		// Keep the same signals visible to callers and robots waiters. In
		// particular, don't unwrap an arbitrary cancelled transport error as
		// cancellation of the caller that owns the shared entry.
		switch {
		case errors.As(err, &status), cooldown != nil, errors.Is(err, ErrCurlUnavailable):
			failure.cause = err
		case res.Status != 0:
			failure.cause = &StatusError{Status: res.Status, Path: "/robots.txt"}
		case errors.As(err, &network) && network.Timeout():
			failure.cause = err
		}
		return robotsPolicy{err: failure}, f
	}
	now := time.Now()
	rec := robotsRecord{Status: res.Status, Fetched: now, Expires: now.Add(robotsFreshness(res.Header))}
	if res.Status >= 200 && res.Status < 300 {
		rec.Body = string(res.Body)
	}
	if path != "" && rec.Expires.After(now) {
		if saveRobotsRecord(path, rec) != nil {
			f.CacheError = true
		}
	}
	return c.useRobots(rec, f)
}

func usableRobotsStatus(status int) bool {
	return (status >= 200 && status < 300) || (status >= 400 && status < 500 && status != http.StatusForbidden && status != http.StatusTooManyRequests)
}

func (c *Client) useRobots(rec robotsRecord, f Finding) (robotsPolicy, Finding) {
	set := robots.Parse(rec.Body)
	f.Status = rec.Status
	f.CrawlDelay = set.CrawlDelay(c.ua)
	f.DisallowAll = !set.Allowed(c.ua, "/")
	c.tuneDelay(f.Host, f.CrawlDelay)
	deadline := rec.Fetched.Add(robotsMaxAge)
	expires := rec.Expires
	if floor := time.Now().Add(robotsFloor); expires.Before(floor) {
		expires = floor
		if expires.After(deadline) {
			expires = deadline
		}
	}
	return robotsPolicy{set: set, expires: expires, deadline: deadline}, f
}

func (c *Client) checkPath(u *url.URL, policy robotsPolicy) error {
	if policy.err != nil {
		return policy.err
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	if policy.set != nil && policy.set.Allowed(c.ua, path) {
		return nil
	}
	c.mu.Lock()
	f := c.finding[u.Host]
	if f.Error == "" {
		f.Error = "disallows " + u.Path
		c.finding[u.Host] = f
	}
	c.mu.Unlock()
	return fmt.Errorf("%w: %s", ErrRobotsDisallowed, u.Host+u.Path)
}

func robotsFreshness(h http.Header) time.Duration {
	ttl := robotsMaxAge
	for _, directive := range strings.Split(strings.Join(h.Values("Cache-Control"), ","), ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(directive), "=")
		switch strings.ToLower(key) {
		case "no-cache", "no-store":
			return 0
		case "max-age":
			if seconds, err := strconv.ParseUint(strings.Trim(value, `"`), 10, 64); err == nil && seconds <= uint64(robotsMaxAge/time.Second) {
				ttl = min(ttl, time.Duration(seconds)*time.Second) // #nosec G115 -- bounded by 24 hours.
			}
		}
	}
	if age, err := strconv.ParseUint(h.Get("Age"), 10, 64); err == nil {
		ttl -= time.Duration(min(age, uint64(robotsMaxAge/time.Second))) * time.Second // #nosec G115 -- bounded by 24 hours.
	}
	return max(0, ttl)
}

// Missing and expired records are ordinary misses. A read or validation
// failure is diagnostic only and still falls through to the same fetch.
func readRobotsRecord(path string, now time.Time) (rec robotsRecord, hit, cacheError bool) {
	f, err := os.Open(path) // #nosec G304 G703 -- cache directory is operator-configured, basename is a SHA-256 digest.
	if err != nil {
		return robotsRecord{}, false, !errors.Is(err, os.ErrNotExist)
	}
	defer f.Close()
	// JSON may escape each character into up to six bytes.
	if json.NewDecoder(io.LimitReader(f, 6*maxRobotsBody+1024)).Decode(&rec) != nil ||
		!usableRobotsStatus(rec.Status) || rec.Fetched.IsZero() || rec.Fetched.After(now) ||
		!rec.Expires.After(rec.Fetched) || rec.Expires.Sub(rec.Fetched) > robotsMaxAge || len(rec.Body) > maxRobotsBody {
		return robotsRecord{}, false, true
	}
	return rec, rec.Expires.After(now), false
}

func saveRobotsRecord(path string, rec robotsRecord) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".robots-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(rec)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(f.Name(), path)
}
