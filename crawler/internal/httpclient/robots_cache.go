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
	set         *robots.Set
	expires     time.Time
	failedSince time.Time
	late        bool
	err         error
}

type robotsRecord struct {
	FailedSince time.Time
	Fetched     time.Time
	Expires     time.Time
	Status      int
	Body        string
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
		if errors.As(err, &failure) && failure.Transient() {
			c.robots[origin] = &robotsEntry{policy: robotsPolicy{late: true, err: err}}
		} else if _, limited := RateLimitUntil(err); limited {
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
			if !e.policy.late && (e.policy.expires.IsZero() || time.Now().Before(e.policy.expires)) {
				c.mu.Unlock()
				return e.policy
			}
		}

		e := &robotsEntry{ready: make(chan struct{})}
		c.robots[origin] = e
		c.mu.Unlock()
		var last robotsPolicy
		if previous != nil {
			last = previous.policy
		}
		policy, finding := c.loadRobots(ctx, u.Host, origin+"/robots.txt", last)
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

func (c *Client) loadRobots(ctx context.Context, host, rawURL string, last robotsPolicy) (robotsPolicy, Finding) {
	f := Finding{Host: host, RobotsURL: rawURL}
	var prior robotsRecord
	path := ""
	if c.cacheDir != "" {
		hash := sha256.Sum256([]byte(rawURL))
		path = filepath.Join(c.cacheDir, hex.EncodeToString(hash[:])+".json")
		rec, ok, readErr := readRobotsRecord(path, time.Now())
		prior = rec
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
	retries := c.maxRetries
	if last.late {
		retries = 0
	}
	ctx = context.WithValue(ctx, robotsRequestKey{}, u.Host)
	res, err := c.fetch(ctx, http.MethodGet, u, nil, nil, retries)
	if ctx.Value(avatureKey{}) == true && res.Status == http.StatusAccepted {
		f.Status, f.DisallowAll = res.Status, true
		return robotsPolicy{err: &StatusError{Status: res.Status, Path: u.Path}}, f
	}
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
	if err != nil || !usableRobotsStatus(res.Status) {
		f.DisallowAll = true
		failure := &RobotsFailure{}
		var status *StatusError
		var cooldown *FamilyCooldownError
		var network net.Error
		switch {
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
		if failure.Transient() {
			now := time.Now()
			if prior.FailedSince.IsZero() || (!last.failedSince.IsZero() && last.failedSince.Before(prior.FailedSince)) {
				prior.FailedSince = last.failedSince
				if prior.FailedSince.IsZero() {
					prior.FailedSince = now
				}
				if path != "" && saveRobotsRecord(path, prior) != nil {
					f.CacheError = true
				}
			}
			// A refresh already has a usable policy. A cold lookup must
			// still wait for the late pass before consulting stale disk data.
			if last.set != nil || last.late {
				deadline := prior.FailedSince.Add(72 * time.Hour)
				if now.Before(deadline) && (last.set != nil || prior.Status != 0) {
					f.CacheHit = true
					f.Error += "; retained previous robots rules"
					if last.set != nil {
						f.CrawlDelay = last.set.CrawlDelay(c.ua)
						f.DisallowAll = !last.set.Allowed(c.ua, "/")
						last.failedSince, last.expires = prior.FailedSince, deadline
						return last, f
					}
				} else {
					prior.Body = ""
					deadline = time.Time{}
					f.Error += "; proceeding without rules"
				}
				policy, finding := c.useRobots(prior, f)
				finding.Status = f.Status
				policy.failedSince, policy.expires = prior.FailedSince, deadline
				return policy, finding
			}
		}
		return robotsPolicy{err: failure}, f
	}
	now := time.Now()
	rec := robotsRecord{Status: res.Status, Fetched: now, Expires: now.Add(robotsFreshness(res.Header))}
	if res.Status >= 200 && res.Status < 300 {
		rec.Body, _, _ = splitRobots(string(res.Body))
	}
	if path != "" {
		// A new no-store response also supersedes any older outage state.
		if !rec.Expires.After(now) {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				f.CacheError = true
			}
		} else if saveRobotsRecord(path, rec) != nil {
			f.CacheError = true
		}
	}
	return c.useRobots(rec, f)
}

// Keep markup out of both the stored policy and the rules parser.
// A nonempty user-agent starts a group even after managed comments.
func splitRobots(raw string) (body, markup string, rules bool) {
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
	body = raw
	for rest := raw; rest != ""; {
		line, next, _ := strings.Cut(rest, "\n")
		if i := strings.IndexByte(line, '<'); i >= 0 && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			markup = rest[i:]
			body = strings.TrimSpace(raw[:len(raw)-len(markup)])
			line = line[:i]
		}
		directive, _, _ := strings.Cut(line, "#")
		key, value, _ := strings.Cut(directive, ":")
		if strings.EqualFold(strings.TrimSpace(key), "user-agent") && strings.TrimSpace(value) != "" {
			rules = true
		}
		if markup != "" {
			break
		}
		rest = next
	}
	return body, markup, rules
}

func usableRobotsStatus(status int) bool {
	return (status >= 200 && status < 300) || (status >= 400 && status < 500 && status != http.StatusForbidden && status != http.StatusTooManyRequests)
}

func (c *Client) useRobots(rec robotsRecord, f Finding) (robotsPolicy, Finding) {
	// Older cache entries can still contain an appended home page.
	body, _, _ := splitRobots(rec.Body)
	set := robots.Parse(body)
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
	return robotsPolicy{set: set, expires: expires}, f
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
	if json.NewDecoder(io.LimitReader(f, 6*maxRobotsBody+1024)).Decode(&rec) != nil || rec.FailedSince.After(now) {
		return robotsRecord{}, false, true
	}
	if rec.Status == 0 && !rec.FailedSince.IsZero() {
		return robotsRecord{FailedSince: rec.FailedSince}, false, false
	}
	if !usableRobotsStatus(rec.Status) || rec.Fetched.IsZero() || rec.Fetched.After(now) ||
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
