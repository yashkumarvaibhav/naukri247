package httpclient

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"
)

func TestJobTransportEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"authority", x509.UnknownAuthorityError{}, "tls"},
		{"reset", syscall.ECONNRESET, "connection"},
		{"refused", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, "connection"},
		{"lookup", &net.OpError{Op: "dial", Err: &net.DNSError{Name: "fake.invalid"}}, "dns"},
		{"wire timeout", context.DeadlineExceeded, "timeout"},
		{"dns timeout", &net.DNSError{IsTimeout: true}, "timeout"},
		{"private peer", &net.OpError{Op: "dial", Err: ErrCareerRequest}, ""},
		{"cancellation", context.Canceled, ""},
		{"text", errors.New("certificate signed by unknown authority"), ""},
		{"generic receive", &CurlError{Code: 56, Message: "receive trouble"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := New(Options{HostRPS: 1000})
			c.http.Transport = fakeWires(c, func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == "/robots.txt" {
					return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("User-agent: *\nAllow: /"))}, nil
				}
				return nil, tc.err
			})
			_, err := c.Get(context.Background(), "https://fake.invalid/jobs", nil)
			wrapped := fmt.Errorf("list: %w", err)
			if got := JobTransportCategory(wrapped); got != tc.want || !errors.Is(wrapped, tc.err) {
				t.Fatalf("category=%q err=%v", got, err)
			}
			if JobTransportCategory(tc.err) != "" {
				t.Fatal("bare errors cannot establish a job request")
			}
			if tc.want != "" {
				c.markChallenge("fake.invalid", 403, false)
				if c.RetryChallenge(wrapped) == nil {
					t.Fatal("retry ignored a later challenge")
				}
			}
		})
	}
}
