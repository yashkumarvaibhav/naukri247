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

// WithCareerRequestsNoRedirects prevents job requests from following handoffs
// to sign-in, other tenants or unreviewed routes. Robots uses the shared
// redirect policy. The one-second minimum applies to every hop.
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
	for _, excluded := range []string{"myworkdayjobs.com", "linkedin.com", "indeed.com", "naukri.com"} {
		if inHostFamily(host, excluded) {
			return ErrCareerRequest
		}
	}
	if strings.Contains(p+"/", "/wday/cxs/") ||
		strings.HasPrefix(p+"/", "/api/apply/v2/jobs/") {
		return ErrCareerRequest
	}
	if ctx.Value(careerNoRedirectsKey{}) == true {
		// A public policy may land on a plain login page. Stop before an
		// identity-provider handoff or a URL carrying authentication state.
		q := u.Query()
		if host == "accounts.google.com" || q.Has("SAMLRequest") || q.Has("SAMLResponse") ||
			q.Has("client_id") || q.Has("access_token") || q.Has("id_token") {
			return ErrCareerRequest
		}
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
