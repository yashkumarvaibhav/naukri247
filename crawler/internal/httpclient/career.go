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

// WithCareerRequestsNoRedirects prevents job page handoffs. Public robots
// redirects still follow the shared five-hop policy.
func WithCareerRequestsNoRedirects(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequests(ctx), careerNoRedirectsKey{}, true)
}

func careerRequests(ctx context.Context) bool {
	return ctx.Value(careerRequestsKey{}) == true
}

func checkCareerURL(ctx context.Context, u *url.URL) error {
	if ctx.Value(avatureKey{}) == true && strings.Contains(strings.ToLower(u.String()), "qtvc=") {
		return ErrCareerRequest
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	p := strings.ToLower(path.Clean(u.Path))
	// Applies even outside career contexts and before robots or redirect hops.
	if host == "careers.qualcomm.com" && p != "/robots.txt" && p != "/careers/sitemap.xml" && !strings.HasPrefix(p, "/careers/job/") {
		return ErrCareerRequest
	}
	if !careerRequests(ctx) {
		return nil
	}
	for _, excluded := range []string{"myworkdayjobs.com", "linkedin.com", "indeed.com", "naukri.com"} {
		if inHostFamily(host, excluded) {
			return ErrCareerRequest
		}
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

type careerDetailKey struct{}

// WithCareerDetail returns the redirect response to the page reader without
// following it. Robots lookups use the shared redirect policy.
func WithCareerDetail(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequestsNoRedirects(ctx), careerDetailKey{}, true)
}

// WithAvatureRequests confines even robots to the reviewed host and path.
// Search offsets and numeric job routes are built by the reader.
func WithAvatureRequests(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequestsNoRedirects(ctx), avatureKey{}, true)
}

type avatureKey struct{}
