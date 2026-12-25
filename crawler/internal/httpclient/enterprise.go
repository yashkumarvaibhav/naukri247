package httpclient

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"syscall"
)

type enterpriseKey struct{}

// WithEnterpriseRequests keeps robots and all subsequent hops on the seed origin.
func WithEnterpriseRequests(ctx context.Context) context.Context {
	return context.WithValue(WithPublicPeers(WithCareerRequests(ctx)), enterpriseKey{}, true)
}

// Use a separate pool. Control sees the numeric peer after resolution and
// before connect, including each address tried by Happy Eyeballs.
func publicTransport(base *http.Transport) *http.Transport {
	tr := base.Clone()
	dialer := net.Dialer{Control: checkEnterprisePeer}
	tr.DialContext = dialer.DialContext
	return tr
}

func checkEnterprisePeer(_, addr string, _ syscall.RawConn) error {
	peer, err := netip.ParseAddrPort(addr)
	ip := peer.Addr().Unmap()
	if err != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
		return ErrCareerRequest
	}
	return nil
}

type publicPeersKey struct{}

// WithPublicPeers selects the DNS-checked transport for every hop, including robots.
func WithPublicPeers(ctx context.Context) context.Context {
	return context.WithValue(ctx, publicPeersKey{}, true)
}

func publicPeersOnly(ctx context.Context) bool {
	return ctx.Value(publicPeersKey{}) == true
}
