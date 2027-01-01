package httpclient

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestEnterpriseGuards(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:443", "[::1]:443", "[::ffff:10.1.1.1]:443", "[fc00::1]:443", "169.254.169.254:443", "192.168.0.1:443", "100.64.1.1:443"} {
		if checkEnterprisePeer("tcp", addr, nil) == nil {
			t.Fatal(addr)
		}
	}
	ctx := WithEnterpriseRequests(context.Background())
	c := New(Options{})
	a := c.requestFamily(ctx, "a.fa.oraclecloud.com")
	if a != c.requestFamily(ctx, "b.oraclecloud.com") || a.gap < time.Second || cap(a.slot) != 1 {
		t.Fatal("Oracle family")
	}
	sf := c.requestFamily(ctx, "jobs.fable.test")
	if sf == a || sf.gap < time.Second || sf == c.requestFamily(ctx, "other.test") {
		t.Fatal("per-host gate")
	}
	ctx = context.WithValue(ctx, robotsRequestKey{}, "jobs.fable.test")
	from, err := http.NewRequestWithContext(ctx, "GET", "https://jobs.fable.test/robots.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	to, err := http.NewRequestWithContext(ctx, "GET", "https://unrelated.test/robots.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.redirectPolicy(to, []*http.Request{from}); err != nil {
		t.Fatal(err)
	}
	to = to.WithContext(WithEnterpriseRequests(context.Background()))
	if c.redirectPolicy(to, []*http.Request{from}) == nil {
		t.Fatal("off-origin redirect")
	}
}
