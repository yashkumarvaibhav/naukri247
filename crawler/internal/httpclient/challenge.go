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

	"golang.org/x/net/html"
)

var ErrWorkdayChallengeStop = errors.New("workday challenge stopped the family for this run")

// ChallengeError records a response that closed a host for this run.
type ChallengeError struct {
	Host    string
	Status  int
	BotPage bool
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

func (c *Client) markChallenge(host string, status int, botPage bool) *ChallengeError {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := challengeKey(host)
	if c.challenged[key] == nil {
		c.challenged[key] = &ChallengeError{Host: host, Status: status, BotPage: botPage}
	}
	c.workdayStopped = c.workdayStopped || c.isWorkdayHost(host)
	return c.challenged[key]
}

func hasChallengeEvidence(req *http.Request, res *http.Response, workday bool) bool {
	if _, present := res.Header[http.CanonicalHeaderKey("cf-mitigated")]; present {
		return true
	}
	refused := res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests
	inspectHTML := (workday || careerRequests(req.Context())) && strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "text/html")
	if workday && res.StatusCode == http.StatusTooManyRequests {
		return false
	}
	robotsHost, _ := req.Context().Value(robotsRequestKey{}).(string)
	if !workday && robotsHost == "" && !refused && !inspectHTML {
		return false
	}
	if !workday && refused && (robotsHost != "" || req.URL.Path == "/robots.txt") {
		return true
	}
	// Sniff a bounded prefix and replay it when the response is not a challenge.
	maxPrefix := int64(32 << 10)
	if robotsHost != "" {
		maxPrefix = maxRobotsBody
	}
	limited := &io.LimitedReader{R: res.Body, N: maxPrefix}
	wire, readErr := io.ReadAll(limited)
	var tail io.Reader = res.Body
	// A short prefix can consume curl's entire pipe and reap the
	// subprocess. Replay the terminal result, including transfer failures.
	if limited.N > 0 || readErr != nil {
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
	if robotsHost != "" && !workday {
		_, markup, rules := splitRobots(page)
		if res.StatusCode == http.StatusOK && rules {
			return false
		}
		if vendorChallenge(page) {
			return true
		}
		if markup != "" {
			return robotsInterstitial(markup)
		}
	}
	if workday && robotsHost != "" && strings.Contains(page, "<") {
		for _, marker := range []string{"captcha", "turnstile", "security check", "security verification",
			"are you human", "are you a robot", "unusual traffic", "enable javascript and cookies",
			"request blocked", "access denied", "<title>sign in", "<title>login", "bot detection"} {
			if strings.Contains(page, marker) {
				return true
			}
		}
		// A script-only interstitial has no identifiable ordinary page.
		if strings.Contains(page, "<script") && !strings.Contains(page, "<title>") &&
			!strings.Contains(page, "<main") && !strings.Contains(page, "<h1") {
			return true
		}
	}
	return vendorChallenge(page) ||
		strings.Contains(page, "<title>just a moment") || strings.Contains(page, "<title>access denied") ||
		strings.Contains(page, "verify you are human") ||
		strings.Contains(page, "verify that you are human") || strings.Contains(page, "checking your browser")
}

func vendorChallenge(page string) bool {
	return strings.Contains(page, "/cdn-cgi/challenge-platform/") ||
		strings.Contains(page, "cf-chl-") || strings.Contains(page, "cf_chl_opt")
}

// Inspect page labels separately from widgets and scripts embedded in normal pages.
func robotsInterstitial(markup string) bool {
	doc, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		return true
	}
	var title, heading, body strings.Builder
	var script, widget bool
	var visit func(*html.Node, *strings.Builder)
	visit = func(n *html.Node, dst *strings.Builder) {
		switch n.Type {
		case html.TextNode:
			dst.WriteString(n.Data)
			dst.WriteByte(' ')
		case html.ElementNode:
			switch n.Data {
			case "script":
				script = true
				return
			case "style", "template", "noscript":
				return
			case "title":
				dst = &title
			case "h1":
				dst = &heading
			}
			for _, attr := range n.Attr {
				if strings.Contains(attr.Val, "captcha") || strings.Contains(attr.Val, "turnstile") {
					widget = true
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child, dst)
		}
	}
	visit(doc, &body)
	normalize := func(b *strings.Builder) string { return strings.Join(strings.Fields(b.String()), " ") }
	t, h, b := normalize(&title), normalize(&heading), normalize(&body)
	for _, marker := range []string{"captcha", "turnstile", "security check", "security verification",
		"are you human", "are you a robot", "unusual traffic", "enable javascript and cookies",
		"request blocked", "access denied", "bot detection", "just a moment", "verify you are human",
		"verify that you are human", "checking your browser", "sign in", "login", "log in", "sign-in",
		"forbidden", "too many requests", "access blocked", "authentication required"} {
		if strings.Contains(t, marker) || strings.Contains(h, marker) {
			return true
		}
	}
	if t != "" || h != "" {
		return false
	}
	switch strings.TrimRight(b, ".!?…") {
	case "verify you are human", "verify that you are human", "checking your browser", "access denied", "captcha", "turnstile":
		return true
	case "":
		return script || widget
	}
	return false
}

type prefixedBody struct {
	io.Reader
	io.Closer
}

type terminalRead struct{ err error }

func (r terminalRead) Read([]byte) (int, error) { return 0, r.err }
