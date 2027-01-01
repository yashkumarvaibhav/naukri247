package httpclient

import "context"

type enterpriseKey struct{}

// WithEnterpriseRequests keeps job requests on the seed origin and checks public peers on every hop.
func WithEnterpriseRequests(ctx context.Context) context.Context {
	return context.WithValue(WithPublicPeers(WithCareerRequests(ctx)), enterpriseKey{}, true)
}

// WithEnterpriseLoopback is used only for explicit 127.0.0.1 httptest overrides.
func WithEnterpriseLoopback(ctx context.Context) context.Context {
	return context.WithValue(WithCareerRequests(ctx), enterpriseKey{}, true)
}
