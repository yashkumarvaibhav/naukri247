package httpclient

import "context"

type enterpriseKey struct{}

// WithEnterpriseRequests keeps robots and all subsequent hops on the seed origin.
func WithEnterpriseRequests(ctx context.Context) context.Context {
	return context.WithValue(WithPublicPeers(WithCareerRequests(ctx)), enterpriseKey{}, true)
}
