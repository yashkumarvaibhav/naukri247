package httpclient

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
)

// ErrCareerRequest marks a URL outside the public career source's scope.
var ErrCareerRequest = errors.New("refusing out-of-scope career request")

type careerRequestsKey struct{}
type careerNoRedirectsKey struct{}
type eightfoldRequestsKey struct{}

// WithCareerRequests restricts a connector to public career requests. The
// restriction also covers robots and redirects, before any network attempt.
func WithCareerRequests(ctx context.Context) context.Context {
	return context.WithValue(ctx, careerRequestsKey{}, true)
}

// WithEightfoldRequests applies the career rules and the shared Eightfold
// pacing gate, even when the employer uses a custom domain.
func WithEightfoldRequests(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequests(ctx), eightfoldRequestsKey{}, true)
}

// WithCareerRequestsNoRedirects limits a source to the exact requested URLs,
// including the origin's robots.txt. It prevents portal handoffs to sign-in,
// other tenants or unreviewed routes.
func WithCareerRequestsNoRedirects(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequests(ctx), careerNoRedirectsKey{}, true)
}

func careerRequests(ctx context.Context) bool {
	return ctx.Value(careerRequestsKey{}) == true
}

func checkCareerURL(ctx context.Context, u *url.URL) error {
	if !careerRequests(ctx) {
		return nil
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	p := strings.ToLower(path.Clean(u.Path))
	if inHostFamily(host, "myworkdayjobs.com") || BannedCareerHost(host) {
		return ErrCareerRequest
	}
	if strings.Contains(p+"/", "/wday/cxs/") ||
		strings.HasPrefix(p+"/", "/api/apply/v2/jobs/") {
		return ErrCareerRequest
	}
	return nil
}

func (c *Client) careerStop(ctx context.Context, host string) error {
	if !careerRequests(ctx) {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if stop := c.careerStops[challengeKey(host)]; stop != nil {
		return stop
	}
	return nil
}

func (c *Client) stopCareer(ctx context.Context, host string, status *StatusError) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.careerStops[challengeKey(host)] = status
	if original, _ := ctx.Value(robotsRequestKey{}).(string); original != "" {
		c.careerStops[challengeKey(original)] = status
	}
}

// BannedCareerHost is shared by seed checks and the pre-request guard.
func BannedCareerHost(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	for _, domain := range []string{"linkedin.com", "indeed.com", "naukri.com", "ycombinator.com", "workatastartup.com", "wellfound.com", "foundit.in", "freshersworld.com", "internshala.com", "shine.com", "timesjobs.com", "apna.co"} {
		if inHostFamily(host, domain) {
			return true
		}
	}
	for _, label := range strings.Split(host, ".") {
		switch label {
		case "glassdoor", "hirist", "instahyre", "cutshort":
			return true
		}
	}
	return false
}
