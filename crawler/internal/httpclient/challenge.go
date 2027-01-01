package httpclient

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

var ErrWorkdayChallengeStop = errors.New("workday challenge stopped the family for this run")

// ChallengeError records a response that closed a host for this run.
type ChallengeError struct {
	Host   string
	Status int
}

func (e *ChallengeError) Error() string {
	return fmt.Sprintf("host %s challenged (http %d)", e.Host, e.Status)
}

func challengeKey(host string) string {
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

func (c *Client) challengeBlock(host string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.challenged[challengeKey(host)]; err != nil {
		return err
	}
	if c.workdayStopped && c.isWorkdayHost(host) {
		return ErrWorkdayChallengeStop
	}
	return nil
}

func (c *Client) isWorkdayHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return c.familyFor(host) == &c.workday
}

// RetryChallenge prevents a deferred board from starting a late pass after
// another board has encountered a challenge on its host or stopped Workday.
func (c *Client) RetryChallenge(err error) error {
	var job *jobTransportError
	var limit *rateLimitError
	var cooldown *FamilyCooldownError
	switch {
	case errors.As(err, &job):
		return c.challengeBlock(job.host)
	case errors.As(err, &limit):
		return c.challengeBlock(limit.host)
	case errors.As(err, &cooldown):
		return c.challengeBlock(cooldown.host)
	default:
		return nil
	}
}

func (c *Client) markChallenge(host string, status int) *ChallengeError {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := challengeKey(host)
	if c.challenged[key] == nil {
		c.challenged[key] = &ChallengeError{Host: host, Status: status}
	}
	c.workdayStopped = c.workdayStopped || c.isWorkdayHost(host)
	return c.challenged[key]
}

func isChallenge(req *http.Request, res *http.Response, workday bool) bool {
	if _, present := res.Header[http.CanonicalHeaderKey("cf-mitigated")]; present {
		return true
	}
	refused := res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests
	inspectHTML := (workday || careerRequests(req.Context())) && strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "text/html")
	checking := workdayCheck(req.Context()) != nil
	if !checking && !refused && !inspectHTML {
		return false
	}
	robotsHost, _ := req.Context().Value(robotsRequestKey{}).(string)
	if !checking && refused && (robotsHost != "" || req.URL.Path == "/robots.txt") {
		return true
	}
	// Sniff a bounded prefix and replay it when the response is not a challenge.
	const maxPrefix = 32 << 10
	limited := &io.LimitedReader{R: res.Body, N: maxPrefix}
	wire, readErr := io.ReadAll(limited)
	var tail io.Reader = res.Body
	if checking && (limited.N > 0 || readErr != nil) {
		// Curl reaps the process on EOF. Replay the original terminal
		// result instead of reading its closed stdout pipe a second time.
		if readErr == nil {
			readErr = io.EOF
		}
		tail = terminalRead{readErr}
	}
	res.Body = prefixedBody{Reader: io.MultiReader(bytes.NewReader(wire), tail), Closer: res.Body}
	prefix := wire
	if strings.EqualFold(res.Header.Get("Content-Encoding"), "gzip") {
		reader, err := gzip.NewReader(bytes.NewReader(wire))
		if err != nil {
			return false
		}
		defer reader.Close()
		prefix, _ = io.ReadAll(io.LimitReader(reader, maxPrefix))
	}
	page := strings.ToLower(string(prefix))
	return strings.Contains(page, "/cdn-cgi/challenge-platform/") ||
		strings.Contains(page, "cf-chl-") || strings.Contains(page, "cf_chl_opt") ||
		strings.Contains(page, "<title>just a moment") || strings.Contains(page, "<title>access denied") ||
		strings.Contains(page, "verify you are human") ||
		strings.Contains(page, "verify that you are human") || strings.Contains(page, "checking your browser")
}

type prefixedBody struct {
	io.Reader
	io.Closer
}

type terminalRead struct{ err error }

func (r terminalRead) Read([]byte) (int, error) { return 0, r.err }
