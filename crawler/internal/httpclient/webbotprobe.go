package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// ProbeWebBotAuth sends one request per transport to Cloudflare's dedicated
// diagnostic. It has a fixed URL and does not follow redirects or retry.
func (c *Client) ProbeWebBotAuth(ctx context.Context) (goStatus, curlStatus int, err error) {
	if !c.WebBotAuthEnabled() {
		return 0, 0, errors.New("a signing key is required for the Web Bot Auth probe")
	}
	target := &url.URL{Scheme: "https", Host: "crawltest.com", Path: "/cdn-cgi/web-bot-auth"}
	wire := c.http.Transport.(politeTransport)
	probe := *c.http
	probe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	goResult, goErr := c.onceWithClient(ctx, &probe, http.MethodGet, target, nil, nil)
	wire.next = c.curl
	probe.Transport = wire
	curlResult, curlErr := c.onceWithClient(ctx, &probe, http.MethodGet, target, nil, nil)
	return goResult.Status, curlResult.Status, errors.Join(goErr, curlErr)
}
