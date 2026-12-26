package httpclient

import (
	"context"
	"testing"
	"time"
)

func TestSmallGates(t *testing.T) {
	c := New(Options{})
	ctx := WithEnterpriseRequests(context.Background())
	r := c.requestFamily(ctx, "fern.ripplehire.com")
	k := c.requestFamily(ctx, "careers.kula.ai")
	if r != c.requestFamily(ctx, "tree.ripplehire.com") || r == k || cap(r.slot) != 1 || cap(k.slot) != 1 || k.gap < time.Second {
		t.Fatal("family gates")
	}
	if !publicPeersOnly(WithPublicPeers(WithCareerRequestsNoRedirects(context.Background()))) || checkEnterprisePeer("tcp", "10.5.4.3:443", nil) == nil {
		t.Fatal("private careerpage peer")
	}
}
